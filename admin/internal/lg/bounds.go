package lg

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/schema"
)

// Bounds is what a column takes: a number from Least to Most, once rounded to
// its Places decimals, or a text of at most Length characters (0: it is no
// text, or has no limit).
type Bounds struct {
	Number      bool
	Least, Most numeric.Decimal
	Places      int
	Length      int
}

// ColumnBounds are what the columns of table take, by the types the database gives
// them; a column it holds to nothing is left out. SQLite holds none to its
// type, and an unknown table ("") has none.
func ColumnBounds(ctx context.Context, table string) (map[string]Bounds, error) {
	if table == "" || db.From(ctx).Dialect() == db.SQLite {
		return nil, nil
	}
	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return nil, err
	}
	out := map[string]Bounds{}
	for _, c := range columns {
		if l, ok := boundsOf(c.Type); ok {
			out[c.Name] = l
		}
	}
	return out, nil
}

// sizedType is a column's type as PostgreSQL ("numeric(12,2)", "character
// varying(255)") and MySQL ("decimal(12,2) unsigned", "int") write it.
var sizedType = regexp.MustCompile(`^([a-z ]+?)\s*(?:\((\d+)(?:,\s*(\d+))?\))?( unsigned)?$`)

// integerBits is the size of each type of whole numbers.
var integerBits = map[string]int{
	"tinyint": 8, "smallint": 16, "mediumint": 24, "int": 32, "integer": 32, "bigint": 64,
}

func boundsOf(columnType string) (Bounds, bool) {
	m := sizedType.FindStringSubmatch(strings.ToLower(strings.TrimSpace(columnType)))
	if m == nil {
		return Bounds{}, false
	}
	name, unsigned := m[1], m[4] != ""
	size, _ := strconv.Atoi(m[2])
	places, _ := strconv.Atoi(m[3])
	switch name {
	case "character varying", "varchar", "character", "char":
		return Bounds{Length: size}, size > 0
	case "numeric", "decimal":
		if size == 0 || places > size {
			return Bounds{}, false // numeric without a size holds any number
		}
		text := strings.Repeat("9", size-places) + "." + strings.Repeat("9", places)
		most, err := numeric.Parse(strings.TrimSuffix("0"+text, "."))
		if err != nil {
			return Bounds{}, false
		}
		least := most.Neg()
		if unsigned {
			least = numeric.Decimal{}
		}
		return Bounds{Number: true, Least: least, Most: most, Places: places}, true
	}
	bits, ok := integerBits[name]
	if !ok {
		return Bounds{}, false
	}
	return wholeBounds(bits, unsigned), true
}

// wholeBounds is what a whole number of so many bits holds.
func wholeBounds(bits int, unsigned bool) Bounds {
	one := numeric.FromInt(1)
	half := one
	for range bits - 1 {
		half = half.Add(half)
	}
	if unsigned {
		return Bounds{Number: true, Most: half.Add(half).Sub(one)}
	}
	return Bounds{Number: true, Least: half.Neg(), Most: half.Sub(one)}
}

// TypeBounds is what the model type's own field for column holds, when that
// is a whole number (int32, *int64, ...): Set refuses anything more. An
// unsigned one is set through an int64, which is its limit then.
func TypeBounds(t reflect.Type, column string) (Bounds, bool) {
	if !IsInteger(t, column) {
		return Bounds{}, false
	}
	ft, _ := FieldType(t, column)
	unsigned := ft.Kind() >= reflect.Uint && ft.Kind() <= reflect.Uint64
	limit := wholeBounds(ft.Bits(), unsigned)
	if signed := wholeBounds(64, false); limit.Most.Cmp(signed.Most) > 0 {
		limit.Most = signed.Most
	}
	return limit, true
}

// Holds reports whether a column of this limit takes n.
func (l Bounds) Holds(n numeric.Decimal) bool {
	n = n.Round(l.Places)
	return n.Cmp(l.Least) >= 0 && n.Cmp(l.Most) <= 0
}

// IsTooLarge reports whether a write was refused because a value, a number
// or a text, is larger than its column.
func IsTooLarge(err error) bool {
	if pg, ok := errors.AsType[interface {
		error
		SQLState() string
	}](err); ok && (pg.SQLState() == "22003" || pg.SQLState() == "22001") {
		return true
	}
	q, ok := errors.AsType[*db.QueryError](err)
	if !ok {
		return false
	}
	// MySQL's own, and PostgreSQL's driver, which reads a whole number for
	// its column before it sends it.
	text := q.Err.Error()
	for _, part := range []string{"Error 1264 ", "Error 1406 ", "is greater than maximum value for", "is less than minimum value for"} {
		if strings.Contains(text, part) {
			return true
		}
	}
	return false
}
