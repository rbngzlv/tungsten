package lg

import (
	"context"
	"reflect"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/schema"
)

// HoldsDays reports whether column of table holds a day without a time,
// which is that day in every zone: moved by a zone's offset, or compared
// with the time a day starts at, it would count for the day before or after.
// model is the table's model, or nil where only the table is known: a
// date.Date holds a day whatever its column's type.
func HoldsDays(ctx context.Context, model reflect.Type, table, column string) (bool, error) {
	if column == "created_at" || column == "updated_at" {
		return false, nil // the framework's own times: not worth a question
	}
	if model != nil {
		if t, _ := FieldType(model, column); t == reflect.TypeFor[date.Date]() {
			return true, nil
		}
	}
	days, err := DateColumns(ctx, table)
	return days[column], err
}

// DateColumns are the columns of table that hold a date without a time (a
// DATE column, which Laravel for Go reads as midnight UTC), by the type the
// database gives them. A time that falls at midnight UTC looks the same once
// read, so only the column can say which it is. An unknown table ("") has
// none.
func DateColumns(ctx context.Context, table string) (map[string]bool, error) {
	out := map[string]bool{}
	if table == "" {
		return out, nil
	}
	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return nil, err
	}
	for _, c := range columns {
		if strings.EqualFold(strings.TrimSpace(c.Type), "date") {
			out[c.Name] = true
		}
	}
	return out, nil
}
