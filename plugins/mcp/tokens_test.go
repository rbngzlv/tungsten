package mcp_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// An app may give its users Laravel for Go's own access tokens, for its API.
// One of those is not a way into the panel, whoever's it is: it says nothing
// of a code or an idle session, and its scopes are the API's. Nor does it
// open the assistants' address, whose keys work as before beside it.
func TestLaravelsTokensOpenNeitherThePanelNorTheServer(t *testing.T) {
	o := options(plugin())
	o.Middleware = func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(auth.Session[User]{})
		m.Tokens = true
	}
	o.Migrations = append(o.Migrations, db.Migration{Name: "0002_create_personal_access_tokens_table", Run: auth.CreateTokensTable})
	o.Routes = laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
		route.Get("/me", func(r *web.Request) *web.Response { return web.Text(auth.User[User](r).Name) }).Middleware(auth.Authenticate{})
	}}
	client := start(t, o)

	boss, err := model.Query[User]().WhereEq("email", ada).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	made, err := auth.CreateToken(client.Context(), &boss, "Everything")
	if err != nil {
		t.Fatal(err)
	}
	token := made.PlainText()

	withToken := func() *laraveltest.Client { return client.NewBrowser().WithToken(token) }
	withToken().GetJSON("/api/me").AssertOK().AssertSee("Ada") // the token is a good one
	withToken().GetJSON("/admin/api/schema").AssertUnauthorized()
	withToken().GetJSON("/admin/api/r/visits").AssertUnauthorized()
	withToken().Get("/admin").AssertRedirect("/admin/login?next=%2Fadmin")
	send(client, token).AssertUnauthorized()

	desk := connect(t, client, makeKey(t, signedIn(t, client, ada), "Laptop"))
	if got := call(t, desk, "list_resources", nil); !strings.Contains(got, `"visits"`) {
		t.Errorf("with a key of the panel's: %s, want visits", got)
	}
}
