package admin_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/field"
)

// Setting gives each kind of field as the docs' table says
// (pages-and-settings.md).
func TestWhatSettingReturns(t *testing.T) {
	client := newAuthApp(t, func(c *admin.Config) {
		c.Settings = []field.Field{
			field.Text("text"), field.Toggle("toggle"), field.Number("number"), field.Money("money").Currency("EUR"),
			field.Date("date"), field.DateTime("datetime"), field.Select("select").Options([]field.Option{{Value: "a"}, {Value: "b"}}),
			field.Tags("tags"), field.CheckboxList("boxes").Options([]field.Option{{Value: "a"}, {Value: "b"}}),
			field.KeyValue("pairs"), field.Repeater("rows").Schema(field.Text("name")), field.Text("empty"),
		}
	})
	signIn(t, client, "admin@example.com")
	client.PatchJSON("/admin/api/settings", map[string]any{
		"text": "x", "toggle": true, "number": "2.5", "money": 1250, "date": "2027-01-04", "datetime": "2027-01-04T09:30", "select": "b",
		"tags": []string{"a", "b"}, "boxes": []string{"a", "b"}, "pairs": []any{map[string]any{"key": "k", "value": "v"}}, "rows": []any{map[string]any{"name": "n"}}, "empty": nil,
	}).AssertSuccessful()
	for name, want := range map[string]any{
		"text": "x", "select": "b", "toggle": true, "number": 2.5, "money": 1250.0, "empty": nil,
		"date": "2027-01-04T00:00:00Z", "datetime": "2027-01-04T09:30:00Z",
		"tags": "a, b", "boxes": `["a","b"]`, "pairs": `[{"key":"k","value":"v"}]`, "rows": `[{"name":"n"}]`,
	} {
		if got, ok, err := admin.Setting(client.Context(), name); err != nil || !ok || got != want {
			t.Errorf("%s = %#v, %v, %v; want %#v", name, got, ok, err, want)
		}
	}
}
