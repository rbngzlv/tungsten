package admin_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/page"
)

// Orderers is a resource over categories whose action asks for lines.
type Orderers struct{ Categories }

var ordered action.Values

func order(_ *web.Request, in action.Input) (action.Result, error) {
	ordered = in.Values
	return action.Message("Ordered"), nil
}

func orderForm() []field.Field {
	return []field.Field{
		field.Repeater("lines").Required().MaxItems(2).Schema(
			field.Text("code").Required(), field.Number("count").Min(1).Required(), field.Hidden("source").Default("panel"),
		),
		field.Hidden("channel").Default("desk"),
	}
}

func (Orderers) Actions() []action.Action {
	return []action.Action{action.Header("order", "Order").Form(orderForm()...).Handle(order)}
}

// A Repeater and a Hidden field work in the forms that are no record's as
// they do in one: the items are checked one by one, and what a request
// leaves out comes from the default.
func TestActionsPagesAndSettingsTakeARepeaterAndAHiddenField(t *testing.T) {
	form := orderForm()
	client := laraveltest.New(t, laravel.Options{
		Drivers: testDrivers, Migrations: testMigrations,
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = allow
			c.CanSettings = allow
			c.Resources = []admin.Resource{Orderers{}, Companies{}}
			c.Pages = []page.Page{page.New("desk", "Desk").Blocks(page.Form("order", "Order", order).With(form[0], form[1]))}
			c.Settings = orderForm()
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": testDatabaseURL()}), resetIDs, laraveltest.RefreshDatabase)

	line := func(code string, count any) map[string]any { return map[string]any{"code": code, "count": count} }
	good, bad := []any{line("A1", 2), line("B2", 1)}, []any{line("A1", 2), line("", 0)}
	const stored = `[{"code":"A1","count":2,"source":"panel"},{"code":"B2","count":1,"source":"panel"}]`
	for url, body := range map[string]func(values map[string]any) map[string]any{
		"/admin/api/r/categories/actions/order": func(v map[string]any) map[string]any { return map[string]any{"ids": []any{}, "values": v} },
		"/admin/api/pages/desk/forms/order":     func(v map[string]any) map[string]any { return v },
	} {
		ordered = nil
		client.PostJSON(url, body(map[string]any{"lines": bad})).AssertUnprocessable().
			AssertSee("lines.1.code").AssertSee("lines.1.count")
		client.PostJSON(url, body(map[string]any{"lines": []any{}})).AssertUnprocessable().AssertSee("required")
		if ordered != nil {
			t.Fatalf("%s ran on refused values: %v", url, ordered)
		}
		client.PostJSON(url, body(map[string]any{"lines": good})).AssertOK()
		if ordered.String("lines") != stored || ordered.String("channel") != "desk" {
			t.Errorf("%s: %v", url, ordered)
		}
	}

	client.PatchJSON("/admin/api/settings", map[string]any{"lines": bad}).AssertUnprocessable().AssertSee("lines.1.code")
	client.PatchJSON("/admin/api/settings", map[string]any{"lines": good, "channel": "web"}).AssertOK()
	if got := admin.SettingString(client.Context(), "lines", ""); got != stored {
		t.Errorf("the setting: %s", got)
	}
	client.GetJSON("/admin/api/settings").AssertOK().AssertJSONPath("data.lines", stored).AssertJSONPath("data.channel", "web")
}
