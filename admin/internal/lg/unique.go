package lg

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
)

// IsUniqueViolation reports whether a write broke a unique index, on any of
// the drivers.
func IsUniqueViolation(err error) bool { return db.IsUniqueViolation(err) }

var (
	// sqliteUnique is how SQLite names the columns of the index a write
	// broke: "UNIQUE constraint failed: seats.hall, seats.number (2067)".
	// An index over an expression it names itself: "index 'seats_x_unique'".
	sqliteUnique = regexp.MustCompile(`UNIQUE constraint failed: ([^()']+)(?: \(|$)`)
	// uniqueIndex is the index's own name, which is all PostgreSQL and MySQL
	// give. Laravel names it after the table and the columns:
	// seats_hall_number_unique.
	uniqueIndex = regexp.MustCompile("([^\\s\"'`.]+)_unique\\b")
	quotedName  = regexp.MustCompile("[\"`]([^\"`]+)[\"`]")
)

// TakenColumn is the one of a form's columns that the unique index a write
// broke is about, such as the email of an index over tenant_id and email in a
// form with no tenant. It is "" when the index covers none of them, or more
// than one: each value may then be in use, and only the two together are taken.
func TakenColumn(err error, form []string) string {
	msg, sql := err.Error(), ""
	if q, ok := errors.AsType[*db.QueryError](err); ok {
		msg, sql = q.Err.Error(), q.SQL
	}
	var columns []string
	if m := sqliteUnique.FindStringSubmatch(msg); m != nil {
		for _, c := range strings.Split(m[1], ",") {
			columns = append(columns, strings.TrimSpace(c[strings.LastIndexByte(c, '.')+1:]))
		}
	} else if all := uniqueIndex.FindAllStringSubmatch(msg, -1); all != nil {
		// The last one: MySQL quotes the refused value before the index.
		columns = indexColumns(all[len(all)-1][1], sql, form)
	}
	taken := ""
	for _, name := range form {
		if name == taken || !slices.ContainsFunc(columns, func(c string) bool { return strings.EqualFold(c, name) }) {
			continue
		}
		if taken != "" {
			return ""
		}
		taken = name
	}
	return taken
}

// indexColumns reads the columns back from an index's name, where the table's
// comes first and all are joined with "_". The longest is looked for first,
// and the statement's columns with the form's: an index on first_name is not
// one on name.
func indexColumns(index, sql string, form []string) []string {
	known := slices.Clone(form)
	for i, m := range quotedName.FindAllStringSubmatch(sql, -1) {
		if i == 0 { // the table
			index = strings.TrimPrefix(index, strings.ToLower(m[1])+"_")
			continue
		}
		known = append(known, m[1])
	}
	slices.SortStableFunc(known, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
	var columns []string
	rest := "_" + strings.ToLower(index) + "_"
	for _, name := range known {
		part := "_" + strings.ToLower(name) + "_"
		if strings.Contains(rest, part) {
			columns = append(columns, name)
			rest = strings.Replace(rest, part, "_\x00_", 1)
		}
	}
	return columns
}

// IsForeignKeyViolation reports whether a write broke a foreign key, on any
// of the drivers. Laravel for Go v0.3 does not classify SQLite's error for a
// RESTRICT key (code 1811), so that one is told by its text, nor the code
// PostgreSQL 18 gives a RESTRICT key of its own (restrict_violation; 17 and
// older answer 23503 for it too).
func IsForeignKeyViolation(err error) bool {
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return true
	}
	if pg, ok := errors.AsType[interface {
		error
		SQLState() string
	}](err); ok && pg.SQLState() == "23001" {
		return true
	}
	q, ok := errors.AsType[*db.QueryError](err)
	return ok && strings.Contains(q.Err.Error(), "FOREIGN KEY constraint failed")
}
