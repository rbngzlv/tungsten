package admin

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/internal/def"
	"github.com/tungstengo/tungsten/admin/internal/lg"
)

// tooLarge answers a write the database refused for a value larger than its
// column, never with the database's message (which quotes the SQL): on each
// field that holds one, with the most it takes, else above the form. Nil for
// any other error. It looks the columns up only now, so that a save that
// goes through costs nothing more.
func (p *Panel) tooLarge(ctx context.Context, err error, res Resource, fields []field.Field, values map[string]any) *web.Response {
	if !lg.IsTooLarge(err) {
		return nil
	}
	limits, limitErr := lg.ColumnBounds(ctx, res.tableName(ctx))
	if limitErr != nil {
		return failRecord(errors.Join(err, limitErr))
	}
	if errs := overLimits(limits, fields, values); len(errs) > 0 {
		return invalid(errs)
	}
	return refuseTooLarge(ctx)
}

func refuseTooLarge(ctx context.Context) *web.Response {
	return lg.JSON(map[string]any{"message": tooLargeText(ctx)}).WithStatus(http.StatusUnprocessableEntity)
}

// tooLargeText is said where no field can be named: the value was worked out
// by the app, in a model's hook or an action.
func tooLargeText(ctx context.Context) string {
	return tell(ctx, "A value is larger than the database can keep here. Make the numbers smaller or the text shorter.")
}

// overLimits is an error for each value its column does not take.
func overLimits(limits map[string]lg.Bounds, fields []field.Field, values map[string]any) fieldErrors {
	errs := fieldErrors{}
	for _, f := range fields {
		spec := fieldDef(f)
		limit, ok := limits[spec.Name]
		if !ok {
			continue
		}
		if rule, bound := beyond(limit, spec, values[spec.Name]); rule != "" {
			errs.add(spec.Name, rule, bound)
		}
	}
	return errs
}

// beyond is the rule a value to be stored breaks by not fitting limit, with
// its bound; "" when it fits.
func beyond(limit lg.Bounds, spec def.Field, value any) (string, any) {
	if !limit.Number {
		if text, ok := value.(string); ok && utf8.RuneCountInString(text) > limit.Length {
			return "max_length", limit.Length
		}
		return "", nil
	}
	n, ok := exactly(value)
	switch {
	case !ok || limit.Holds(n):
		return "", nil
	case n.Sign() < 0:
		return "min", shownLimit(spec, limit.Least)
	}
	return "max", shownLimit(spec, limit.Most)
}

// exactly is a number to be stored, digit for digit.
func exactly(value any) (numeric.Decimal, bool) {
	switch v := value.(type) {
	case numeric.Decimal:
		return v, true
	case int64:
		return numeric.FromInt(v), true
	case float64:
		return numericOf(v)
	}
	return numeric.Decimal{}, false
}

func numericOf(v float64) (numeric.Decimal, bool) {
	d, rule := decimalOf(v)
	n, ok := d.(numeric.Decimal)
	return n, ok && rule == ""
}

// shownLimit is a column's limit as the field takes it: an amount for Money,
// which the column keeps in minor units.
func shownLimit(spec def.Field, n numeric.Decimal) string {
	if spec.Type != "money" {
		return n.String()
	}
	digits := spec.MinorDigits()
	return n.Div(numeric.MustParse("1"+strings.Repeat("0", digits)), digits).String()
}
