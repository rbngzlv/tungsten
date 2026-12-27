package admin_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
)

// Who made the other change is told to the one it stops, whatever they may
// read of the activity log it comes from.
func TestAConflictNamesWhoMadeTheChange(t *testing.T) {
	client := newAuthApp(t, func(c *admin.Config) {
		c.ActivityLog = true
		c.ActivityAccess = func(r *web.Request) admin.ActivityAccess {
			if as("boss")(r) {
				return admin.ActivitySeen
			}
			return admin.ActivityNone
		}
		c.Resources = []admin.Resource{auditCompanies{table: []column.Column{column.Text("name")}, form: []field.Field{field.Text("name")}}}
	})
	signIn(t, client, "admin@example.com")
	id := jsonID(t, client.PostJSON("/admin/api/r/companies", map[string]any{"name": "Ada"}).AssertCreated())
	mine := map[string]any{"name": "Mine", "_version": "2020-01-01T00:00:00Z"}
	client.PatchJSON(recordURL("companies", id)+"?as=boss", mine).AssertStatus(409).AssertJSONPath("changed_by", "Ayşe Admin").AssertSee("changed_at")
	client.GetJSON("/admin/api/activity").AssertStatus(403)
	client.PatchJSON(recordURL("companies", id), mine).AssertStatus(409).AssertJSONPath("changed_by", "Ayşe Admin").AssertSee("changed_at")
}

func TestEditConflict(t *testing.T) {
	client := newApp(t, allow)
	seed(t, client, 1)

	var record struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(client.GetJSON("/admin/api/r/companies/1").AssertOK().Body), &record); err != nil {
		t.Fatal(err)
	}
	version := record.Version
	if version == "" {
		t.Fatal("no version for a model with updated_at")
	}

	// Someone else saves first.
	client.PatchJSON("/admin/api/r/companies/1", map[string]any{"name": "Theirs", "_version": version}).AssertOK()

	// So a save made on the old version is refused, and nothing changes.
	client.PatchJSON("/admin/api/r/companies/1", map[string]any{"name": "Mine", "_version": version}).
		AssertStatus(409).AssertJSONPath("message", "This record was changed after you opened it.")
	client.AssertDatabaseHas("companies", db.Values{"id": 1, "name": "Theirs"})

	// Choosing to overwrite sends no version.
	client.PatchJSON("/admin/api/r/companies/1", map[string]any{"name": "Mine"}).AssertOK()
	client.AssertDatabaseHas("companies", db.Values{"id": 1, "name": "Mine"})
}

// The form sends every field and names those the user changed. The others
// are checked but not written, so what the app set while the form was open,
// with a write that leaves updated_at alone, is not put back.
func TestAnEditWritesOnlyWhatTheUserChanged(t *testing.T) {
	client := newRuleApp(t)
	client.PostJSON("/admin/api/r/companies", map[string]any{"name": "Bora", "tier": "gold", "notes": "VIP"}).AssertCreated()
	if _, err := db.Table("companies").WhereEq("id", 1).Update(client.Context(), db.Values{"city": "İzmir"}); err != nil {
		t.Fatal(err)
	}

	form := func(changes map[string]any, changed ...string) map[string]any {
		out := map[string]any{"name": "Bora", "city": "Ankara", "tier": "gold", "notes": "VIP", "_changed": append([]string{}, changed...)}
		for name, v := range changes {
			out[name] = v
		}
		return out
	}
	client.PatchJSON("/admin/api/r/companies/1", form(map[string]any{"notes": "Calls back"}, "notes")).AssertOK()
	client.AssertDatabaseHas("companies", db.Values{"id": 1, "notes": "Calls back", "city": "İzmir"})

	// Saved without a change, nothing is written.
	client.PatchJSON("/admin/api/r/companies/1", form(nil)).AssertOK()
	client.AssertDatabaseHas("companies", db.Values{"id": 1, "notes": "Calls back", "city": "İzmir"})

	// The rules look at the whole form: a field that a change brings into
	// view is required, though the user did not touch it.
	client.PostJSON("/admin/api/r/companies", map[string]any{"name": "Ada"}).AssertCreated()
	client.PatchJSON("/admin/api/r/companies/2", form(map[string]any{"name": "Ada", "notes": ""}, "tier")).
		AssertUnprocessable().AssertJSONPath("errors.notes.0.rule", "required")
	client.PatchJSON("/admin/api/r/companies/2", form(map[string]any{"name": ""}, "tier")).
		AssertUnprocessable().AssertJSONPath("errors.name.0.rule", "required")
}

func TestRadioCanBeCleared(t *testing.T) {
	client := newApp(t, allow)
	seed(t, client, 1)

	client.PatchJSON("/admin/api/r/companies/1", map[string]any{"tier": "pro"}).AssertOK()
	client.AssertDatabaseHas("companies", db.Values{"id": 1, "tier": "pro"})
	client.PatchJSON("/admin/api/r/companies/1", map[string]any{"tier": nil}).AssertOK()
	client.AssertDatabaseHas("companies", db.Values{"id": 1, "tier": nil})
}
