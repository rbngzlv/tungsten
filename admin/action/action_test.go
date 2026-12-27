package action_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin/action"
)

// A number is text as one writes it, however large.
func TestLargeNumbersAreWrittenOut(t *testing.T) {
	v := action.Values{"whole": 1250000.0, "part": 1234567.25, "cents": int64(125000000), "small": 0.000001}
	for name, want := range map[string]string{"whole": "1250000", "part": "1234567.25", "cents": "125000000", "small": "0.000001"} {
		if got := v.String(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

func TestValues(t *testing.T) {
	v := action.Values{"note": "hi", "count": float64(3), "notify": true, "empty": nil}
	if v.String("note") != "hi" || v.String("empty") != "" || v.String("missing") != "" || v.String("count") != "3" {
		t.Errorf("String: %q %q %q", v.String("note"), v.String("empty"), v.String("count"))
	}
	if n, ok := v.Float("count"); !ok || n != 3 {
		t.Errorf("Float(count) = %v, %v", n, ok)
	}
	if _, ok := v.Float("note"); ok {
		t.Error("Float(note) is ok")
	}
	if !v.Bool("notify") || v.Bool("note") || v.Bool("missing") {
		t.Error("Bool is wrong")
	}
}

func TestResults(t *testing.T) {
	if r := action.Message("%d published", 3); r.Message != "3 published" || r.Redirect != "" {
		t.Errorf("Message: %+v", r)
	}
	if r := action.Redirect("/orders/7"); r.Redirect != "/orders/7" || r.Message != "" {
		t.Errorf("Redirect: %+v", r)
	}
}
