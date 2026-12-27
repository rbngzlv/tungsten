package admin_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/widget"
)

// datedTrip is a trip whose day is a time.Time, as an app writes one that
// does not know the framework's date.Date.
type datedTrip struct {
	ID     int64
	Name   string
	LeftOn *time.Time
	Fare   int64
}

func (datedTrip) TableName() string { return "trips" }

type datedTrips struct{ admin.Base[datedTrip] }

func (datedTrips) Meta() admin.Meta { return admin.Meta{Slug: "dated"} }
func (datedTrips) Table() []column.Column {
	return []column.Column{column.Text("name"), column.Date("left_on")}
}
func (datedTrips) Form() []field.Field {
	return []field.Field{field.Text("name"), field.Date("left_on"), field.Number("fare")}
}

// A day without a time is that day in every zone. "Today" on a user's
// dashboard took in tomorrow's records on SQLite and yesterday's east of
// Greenwich on PostgreSQL, and west of it every bar of a chart stood a day
// early, while the list's filter was right.
func TestChartsOverAColumnOfDaysCountEachDay(t *testing.T) {
	for _, zone := range []string{"UTC", "America/New_York", "Europe/Istanbul"} {
		t.Run(zone, func(t *testing.T) {
			loc, err := time.LoadLocation(zone)
			if err != nil {
				t.Skip("no time zones here:", err)
			}
			local := time.Local
			time.Local = loc
			t.Cleanup(func() { time.Local = local })

			client := newAuthApp(t, func(c *admin.Config) {
				c.Resources = []admin.Resource{plannedTrips{}, datedTrips{}}
				c.Dashboards = true
				c.Widgets = []widget.Widget{
					widget.CountPerDay("Trips", "trips", "left_on", 3),
					widget.CountPerDay("Dated", "dated", "left_on", 3),
					widget.TableCountPerDay("Table", "trips", "left_on", 3),
				}
			})
			client.TravelTo(time.Date(2026, 12, 27, 21, 30, 0, 0, loc))
			signIn(t, client, "admin@example.com")
			for day, n := range map[string]int{"2026-12-26": 1, "2026-12-27": 2, "2026-12-28": 4} {
				for i := range n {
					client.PostJSON("/admin/api/r/trips", map[string]any{"name": fmt.Sprint(day, " ", i), "left_on": day, "fare": 1}).AssertCreated()
				}
			}

			widgets := client.GetJSON("/admin/api/widgets").AssertOK()
			for w := range 3 {
				for i, want := range []int{0, 1, 2} {
					widgets.AssertJSONPath(fmt.Sprintf("widgets.%d.data.values.%d", w, i), want)
				}
			}
			for _, slug := range []string{"trips", "dated"} {
				id := jsonID(t, client.PostJSON("/admin/api/dashboards", map[string]any{"name": slug, "widgets": []any{
					map[string]any{"id": "1", "label": "Today", "type": "stat", "resource": slug, "metric": "count", "date": "left_on", "days": 1},
					map[string]any{"id": "2", "label": "By day", "type": "bar", "resource": slug, "metric": "count", "date": "left_on", "days": 3, "interval": "day"},
					map[string]any{"id": "3", "label": "By month", "type": "bar", "resource": slug, "metric": "count", "date": "left_on", "days": 1, "interval": "month"},
				}}))
				data := client.GetJSON(fmt.Sprintf("/admin/api/dashboards/%d/data", id)).AssertOK().
					AssertJSONPath("data.0.data.value", 2).AssertJSONPath("data.0.data.delta", 100). // one yesterday
					AssertJSONPath("data.2.data.values.0", 3)
				for i, want := range []int{0, 1, 2} {
					data.AssertJSONPath(fmt.Sprintf("data.1.data.values.%d", i), want)
				}
			}
		})
	}
}
