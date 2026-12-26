package health

import (
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

// A quick query reads "under a millisecond", not "0s".
func TestWords(t *testing.T) {
	ctx := laraveltest.New(t, laravel.Options{}).Context()
	for d, want := range map[time.Duration]string{300 * time.Microsecond: "under a millisecond", 12400 * time.Microsecond: "12ms"} {
		if got := queryTime(ctx, d); got != want {
			t.Errorf("queryTime(%v) = %q, want %q", d, got, want)
		}
	}
}
