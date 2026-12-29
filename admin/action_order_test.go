package admin_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
)

// AskCompanies has actions that ask for a reason, and refuses them on some
// companies: by the list's Query, by Can and by an action's When.
type AskCompanies struct{ admin.Base[Company] }

func (AskCompanies) Meta() admin.Meta       { return admin.Meta{Slug: "companies"} }
func (AskCompanies) Table() []column.Column { return []column.Column{column.Text("name")} }
func (AskCompanies) Query(_ *web.Request, q *model.Builder[Company]) *model.Builder[Company] {
	return q.Where("name", "!=", "Elsewhere")
}

func (AskCompanies) Can(r *web.Request, op admin.Op, c *Company) error {
	if op != admin.OpAction {
		return nil
	}
	if admin.ActionName(r) == "close" {
		return auth.Deny("Not this one.")
	}
	return auth.Allow(c == nil || c.Name != "Locked")
}

func (AskCompanies) Actions() []action.Action {
	done := func(*web.Request, action.Input) (action.Result, error) { return action.Message("done"), nil }
	reason := field.Text("reason").Required()
	return []action.Action{
		action.Row("stamp", "Stamp").When("published", true).Form(reason).Handle(done),
		action.Bulk("sort", "Sort").Form(reason).Handle(done),
		action.Header("open", "Open").Form(reason).Handle(done),
		action.Header("close", "Close").Form(reason).Handle(done),
	}
}

// Who may not run an action is told that, whatever they sent with it: what
// its form refuses is for those who may, as the answer names its fields and
// what a value of theirs is held against.
func TestAnActionAsksForTheRightBeforeTheForm(t *testing.T) {
	client := askApp(t, AskCompanies{})
	ids := map[string]int64{}
	for _, c := range []Company{
		{Name: "Open", City: "Bursa", Published: true}, {Name: "Draft", City: "Bursa"},
		{Name: "Locked", City: "Bursa", Published: true}, {Name: "Elsewhere", City: "Bursa", Published: true},
	} {
		if err := model.Create(client.Context(), &c); err != nil {
			t.Fatal(err)
		}
		ids[c.Name] = c.ID
	}
	for _, c := range []struct {
		action string
		on     []string
		want   int
	}{
		{"stamp", []string{"Open"}, 422}, // the form is asked, and refuses
		{"stamp", []string{"Draft"}, 403},
		{"stamp", []string{"Locked"}, 403},
		{"stamp", []string{"Elsewhere"}, 404},
		{"sort", []string{"Open", "Draft"}, 422},
		{"sort", []string{"Open", "Locked"}, 403},
		{"sort", []string{"Open", "Elsewhere"}, 404},
		{"open", nil, 422},
		{"close", nil, 403},
	} {
		body := map[string]any{"values": map[string]any{}}
		if c.on != nil {
			on := []any{}
			for _, name := range c.on {
				on = append(on, ids[name])
			}
			body["ids"] = on
		}
		res := client.PostJSON("/admin/api/r/companies/actions/"+c.action, body)
		if res.Status != c.want {
			t.Errorf("%s on %v without its reason answers %d, want %d: %s", c.action, c.on, res.Status, c.want, res.Body)
		}
	}
}
