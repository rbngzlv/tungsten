package admin

import (
	"testing"

	"go.laravel.com/numeric"

	"github.com/tungstengo/tungsten/admin/field"
)

// A Money column keeps cents: its limit is told as the amount one types.
func TestAMoneyColumnsLimitIsAnAmount(t *testing.T) {
	most := numeric.FromInt(2147483647)
	for currency, want := range map[string]string{"EUR": "21474836.47", "JPY": "2147483647", "KWD": "2147483.647"} {
		if got := shownLimit(fieldDef(field.Money("price").Currency(currency)), most); got != want {
			t.Errorf("%s: %s, want %s", currency, got, want)
		}
	}
	if got := shownLimit(fieldDef(field.Number("price")), most); got != "2147483647" {
		t.Errorf("a number: %s", got)
	}
}
