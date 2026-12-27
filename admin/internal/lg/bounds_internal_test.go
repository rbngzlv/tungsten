package lg

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// The types as PostgreSQL and MySQL write them.
func TestBoundsOf(t *testing.T) {
	for columnType, want := range map[string]struct {
		least, most string
		length      int
	}{
		"numeric(12,2)":           {"-9999999999.99", "9999999999.99", 0},
		"decimal(5,2) unsigned":   {"0", "999.99", 0},
		"decimal(10,0)":           {"-9999999999", "9999999999", 0},
		"numeric(4,4)":            {"-0.9999", "0.9999", 0},
		"smallint":                {"-32768", "32767", 0},
		"integer":                 {"-2147483648", "2147483647", 0},
		"int(10) unsigned":        {"0", "4294967295", 0},
		"bigint":                  {"-9223372036854775808", "9223372036854775807", 0},
		"bigint unsigned":         {"0", "18446744073709551615", 0},
		"tinyint(1)":              {"-128", "127", 0},
		"mediumint unsigned":      {"0", "16777215", 0},
		"character varying(255)":  {"", "", 255},
		"VARCHAR(40)":             {"", "", 40},
		"character(3)":            {"", "", 3},
		"numeric":                 {},
		"character varying":       {},
		"double precision":        {},
		"text":                    {},
		"jsonb":                   {},
		"timestamp(0) with zone":  {},
		"enum('a','b')":           {},
		"numeric(3,5)":            {},
		"character varying(20)[]": {},
	} {
		got, ok := boundsOf(columnType)
		if ok != (want.most != "" || want.length > 0) {
			t.Errorf("%s: limited is %v", columnType, ok)
			continue
		}
		if got.Length != want.length || got.Number != (want.most != "") {
			t.Errorf("%s: %+v", columnType, got)
		}
		if want.most != "" && (!got.Most.Equal(numeric.MustParse(want.most)) || !got.Least.Equal(numeric.MustParse(want.least))) {
			t.Errorf("%s: %s to %s, want %s to %s", columnType, got.Least, got.Most, want.least, want.most)
		}
	}
}

// A database rounds to the column's decimals first: 999.995 is 1000.00.
func TestBoundsRound(t *testing.T) {
	l, _ := boundsOf("numeric(5,2)")
	for n, want := range map[string]bool{"999.99": true, "999.994": true, "999.995": false, "1000": false, "-999.99": true, "-1000": false, "0": true} {
		if got := l.Holds(numeric.MustParse(n)); got != want {
			t.Errorf("holds %s: %v", n, got)
		}
	}
}

func TestIsTooLarge(t *testing.T) {
	for text, want := range map[string]bool{
		"Error 1264 (22003): Out of range value for column 'amount' at row 1":              true,
		"Error 1406 (22001): Data too long for column 'name' at row 1":                     true,
		"unable to encode 99999999999: 99999999999 is greater than maximum value for int4": true,
		"Error 1062 (23000): Duplicate entry 'Error 1264' for key 'x'":                     false,
		"UNIQUE constraint failed: bills.name":                                             false,
	} {
		if got := IsTooLarge(&db.QueryError{Err: errors.New(text)}); got != want {
			t.Errorf("%s: %v", text, got)
		}
	}
	if IsTooLarge(nil) || IsTooLarge(errors.New("Error 1264 ")) {
		t.Error("an error that is no database's is not a value too large")
	}
}
