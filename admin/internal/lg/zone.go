package lg

import "time"

// ZoneEnd is when the stretch of its zone that t is in ends, zero when it
// never does: a loop goes from one end to the next.
//
// It is the end time.ZoneBounds gives, except on the last day of a leap year
// with a Go before 1.27.5. That counts every year as 365 days, in a zone with
// summer time, and gives an end that is not after t: a loop never got past it.
func ZoneEnd(t time.Time) time.Time {
	_, end := t.ZoneBounds()
	return endAfter(t, end)
}

// endAfter is end, or a day after t when end is not after it. The offset is
// the same on both sides, so a loop only takes one step more.
func endAfter(t, end time.Time) time.Time {
	if end.IsZero() || end.After(t) {
		return end
	}
	return t.AddDate(0, 0, 1)
}
