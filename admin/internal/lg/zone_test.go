package lg

import (
	"testing"
	"time"
	_ "time/tzdata" // the same zones on any machine
)

func TestZoneEndIsAfterItsTime(t *testing.T) {
	at := time.Date(2028, 12, 31, 12, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct{ end, want time.Time }{
		"after":     {at.Add(time.Hour), at.Add(time.Hour)},
		"never":     {time.Time{}, time.Time{}},
		"the same":  {at, at.AddDate(0, 0, 1)},
		"before it": {at.Add(-12 * time.Hour), at.AddDate(0, 0, 1)},
	} {
		if got := endAfter(at, c.end); !got.Equal(c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

// A loop from one end to the next gets through leap years, and meets every
// change of the clocks on its way.
func TestZoneEndsLeadThroughLeapYears(t *testing.T) {
	for zone, changes := range map[string]int{"Europe/Berlin": 20, "America/New_York": 20, "Australia/Sydney": 20, "Europe/Istanbul": 0, "UTC": 0} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		from, to := time.Date(2020, 1, 1, 0, 0, 0, 0, loc), time.Date(2030, 1, 1, 0, 0, 0, 0, loc)
		met := 0
		for steps := 0; ; steps++ {
			if steps > 100 {
				t.Fatalf("%s: still at %v after %d steps", zone, from, steps)
			}
			end := ZoneEnd(from)
			if end.IsZero() || !end.Before(to) {
				break
			}
			_, was := from.Zone()
			if _, is := end.Zone(); is != was {
				met++
			}
			from = end
		}
		if met != changes {
			t.Errorf("%s: %d changes, want %d", zone, met, changes)
		}
	}
}
