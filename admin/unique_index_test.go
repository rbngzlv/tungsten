package admin_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/page"
)

// People edits users with no Unique rule on the email, though the table has
// a unique index on it: the database is what refuses the second address.
type People struct{ admin.Base[User] }

func (People) Meta() admin.Meta       { return admin.Meta{Slug: "people", Import: true} }
func (People) Table() []column.Column { return []column.Column{column.Text("name")} }
func (People) Form() []field.Field {
	return []field.Field{field.Text("name"), field.Email("email"), field.Password("password")}
}

// A write that breaks a unique index answers as the form's own error on the
// field, on every driver, and never shows the database's message.
func TestUniqueIndexIsAFormError(t *testing.T) {
	client := newAuthApp(t, func(c *admin.Config) { c.Resources = append(c.Resources, People{}) })
	signIn(t, client, "admin@example.com")
	body := client.PostJSON("/admin/api/r/people", map[string]any{"name": "Twin", "email": "admin@example.com", "password": "secret123"}).
		AssertUnprocessable().AssertJSONPath("errors.email.0.rule", "unique").Body
	if strings.Contains(body, "insert") || strings.Contains(body, "constraint") {
		t.Errorf("the database's message reached the browser: %s", body)
	}

	id := jsonID(t, client.PostJSON("/admin/api/r/people", map[string]any{"name": "Other", "email": "other@example.com", "password": "secret123"}).AssertCreated())
	client.PatchJSON(recordURL("people", id), map[string]any{"email": "admin@example.com"}).
		AssertUnprocessable().AssertJSONPath("errors.email.0.rule", "unique")
}

// addUser is an action's or a page form's own write.
func addUser(r *web.Request, in action.Input) (action.Result, error) {
	return action.Message("added"), model.Create(r, &User{Name: "x", Email: in.Values.String("email"), Password: "x"})
}

func (People) Actions() []action.Action {
	return []action.Action{
		action.Header("add", "Add").Form(field.Email("email")).Handle(addUser),
		action.Header("copy", "Copy").Handle(func(r *web.Request, _ action.Input) (action.Result, error) {
			return action.Message("copied"), model.Create(r, &User{Name: "x", Email: "user@example.com", Password: "x"})
		}),
	}
}

// Every other way to write says the same of a value another record has: an
// import, with the line, the profile, an action and a page's form. Each was a
// server error.
func TestATakenValueIsNoServerError(t *testing.T) {
	client := newAuthApp(t, func(c *admin.Config) {
		c.Resources = append(c.Resources, People{})
		c.Profile = admin.Profile[User](field.Text("name"), field.Email("email").Required())
		c.Pages = []page.Page{page.New("tools", "Tools").Can(func(*web.Request) error { return nil }).
			Blocks(page.Form("add", "Add", addUser).With(field.Email("email")))}
	})
	signIn(t, client, "admin@example.com")
	const sentence = "A record with these values already exists."

	file := csvFile("name,email,password\nNew,new@example.com,secret123\nTwin,user@example.com,secret123\n")
	for _, query := range []string{"?dry_run=1", ""} {
		client.Upload("/admin/api/r/people/import"+query, nil, file).AssertUnprocessable().
			AssertJSONCount("errors", 1).AssertJSONPath("errors.0.line", 3).
			AssertJSONPath("errors.0.field", "email").AssertJSONPath("errors.0.rule", "unique")
	}
	client.AssertDatabaseMissing("users", db.Values{"email": "new@example.com"}) // all or nothing

	taken := map[string]any{"email": "user@example.com"}
	for name, res := range map[string]*webtest.Response{
		"profile":     client.PatchJSON("/admin/api/profile", map[string]any{"name": "A", "email": "user@example.com", "current_password": "password"}),
		"action":      client.PostJSON("/admin/api/r/people/actions/add", map[string]any{"values": taken}),
		"page's form": client.PostJSON("/admin/api/pages/tools/forms/add", taken),
	} {
		if res.Status != http.StatusUnprocessableEntity || !strings.Contains(res.Body, `"errors":{"email":[{"rule":"unique"`) {
			t.Errorf("%s: %d %s", name, res.Status, res.Body)
		}
	}
	// With no field to name, a sentence.
	client.PostJSON("/admin/api/r/people/actions/copy", map[string]any{}).AssertUnprocessable().AssertJSONPath("message", sentence)
}

type binnedCompanies struct{ admin.Base[Company] }

func (binnedCompanies) Meta() admin.Meta       { return admin.Meta{Slug: "companies", SoftDeletes: true} }
func (binnedCompanies) Table() []column.Column { return []column.Column{column.Text("name")} }
func (binnedCompanies) Form() []field.Field    { return []field.Field{field.Text("name")} }

// A record in the trash gives its name up to another where the index leaves
// deleted rows out: bringing it back is then refused with a sentence too.
func TestRestoringATakenNameIsNoServerError(t *testing.T) {
	client := newAuthApp(t, func(c *admin.Config) { c.Resources = []admin.Resource{binnedCompanies{}} })
	signIn(t, client, "admin@example.com")
	ctx := client.Context()
	if d := db.From(ctx).Dialect(); d == db.MySQL || d == db.MariaDB {
		t.Skip("no partial index here")
	}
	if _, err := db.Exec(ctx, "create unique index companies_live_name on companies (name) where deleted_at is null"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(ctx, "drop index if exists companies_live_name") })

	first := jsonID(t, client.PostJSON("/admin/api/r/companies", map[string]any{"name": "Ada"}).AssertCreated())
	client.PostJSON("/admin/api/r/companies/actions/delete", map[string]any{"ids": []any{first}}).AssertOK()
	client.PostJSON("/admin/api/r/companies", map[string]any{"name": "Ada"}).AssertCreated()
	client.PostJSON("/admin/api/r/companies/actions/restore", map[string]any{"ids": []any{first}}).
		AssertUnprocessable().AssertDontSee("companies_live_name").AssertDontSee("update")
}
