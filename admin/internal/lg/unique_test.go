package lg_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/db"

	"github.com/tungstengo/tungsten/admin/internal/lg"
)

// The one field a broken unique index is about, from what each database says:
// SQLite the columns, PostgreSQL and MySQL the index's name alone.
func TestTakenColumn(t *testing.T) {
	const (
		lite   = "constraint failed: UNIQUE constraint failed: %s (2067)"
		pg     = `ERROR: duplicate key value violates unique constraint "%s" (SQLSTATE 23505)`
		my     = "Error 1062 (23000): Duplicate entry 'x_name_unique' for key 'seats.%s'"
		maria  = "Error 1062 (23000): Duplicate entry '1-1' for key '%s'"
		insert = `insert into "seats" ("tenant_id", "hall", "number", "name", "first_name") values ($1, $2, $3, $4, $5)`
		update = "update `seats` set `name` = ? where `seats`.`id` = ?"
	)
	for _, c := range []struct {
		name, message, about, sql string
		form                      []string
		want                      string
	}{
		{"one column", lite, "seats.hall", insert, []string{"hall", "number"}, "hall"},
		{"one column", pg, "seats_hall_unique", insert, []string{"hall", "number"}, "hall"},
		{"one column", my, "seats_hall_unique", update, []string{"hall", "name"}, "hall"},
		{"one column", maria, "seats_hall_unique", update, []string{"hall", "name"}, "hall"},
		{"two of the form's", lite, "seats.hall, seats.number", insert, []string{"hall", "number"}, ""},
		{"two of the form's", pg, "seats_hall_number_unique", insert, []string{"hall", "number"}, ""},
		{"two of the form's", my, "seats_hall_number_unique", update, []string{"hall", "number"}, ""},
		{"one is not in the form", lite, "seats.tenant_id, seats.name", insert, []string{"hall", "name"}, "name"},
		{"one is not in the form", pg, "seats_tenant_id_name_unique", insert, []string{"hall", "name"}, "name"},
		{"a longer name ends the same", lite, "seats.first_name", insert, []string{"name", "first_name"}, "first_name"},
		{"a longer name ends the same", pg, "seats_first_name_unique", insert, []string{"name", "first_name"}, "first_name"},
		{"the longer one is not in the form", pg, "seats_first_name_unique", insert, []string{"name"}, ""},
		{"the table has a field's name", pg, "hall_name_unique", `insert into "hall" ("hall", "name") values ($1, $2)`, []string{"hall", "name"}, "name"},
		{"twice in the form", pg, "seats_hall_unique", insert, []string{"hall", "hall"}, "hall"},
		{"capitals", pg, "seats_halno_unique", `insert into "seats" ("HalNo") values ($1)`, []string{"HalNo"}, "HalNo"},
		{"no field of the form", lite, "seats.code", insert, []string{"hall"}, ""},
		{"an index with a name of its own", pg, "seats_live", insert, []string{"hall"}, ""},
		{"an expression", lite, "index 'seats_name_unique'", insert, []string{"hall", "name"}, "name"},
	} {
		message := fmt.Sprintf(c.message, c.about)
		t.Run(c.name+": "+message, func(t *testing.T) {
			err := error(&db.QueryError{SQL: c.sql, Err: errors.New(message), Failure: db.UniqueViolation})
			if got := lg.TakenColumn(fmt.Errorf("saving: %w", err), c.form); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
