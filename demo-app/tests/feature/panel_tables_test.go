package feature_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/database/migrations"
	"app/tests"
)

// The demo has every official plugin, so its database has every table the
// panel and the plugins make. This test holds them, with the names of the
// migrations, as they were released: an app's database notes the migrations
// it has run by name, and never runs a changed one again. So a line that is
// in testdata/panel_tables.<database>.txt stays as it is; a new table or
// column comes with a new migration, and adds lines. With UPDATE_TABLES=1 the
// test writes the file.
func TestReleasedTablesAreFrozen(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	file := map[db.Dialect]string{db.SQLite: "sqlite", db.Postgres: "postgres"}[db.From(ctx).Dialect()]
	if file == "" {
		t.Skip("held for SQLite and PostgreSQL")
	}
	file = "testdata/panel_tables." + file + ".txt"
	got, err := packageTables(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_TABLES") != "" {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	held, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	was, is := strings.Split(strings.ReplaceAll(string(held), "\r\n", "\n"), "\n"), strings.Split(got, "\n")
	for _, line := range was {
		if !slices.Contains(is, line) {
			t.Errorf("released, and changed or gone: %s", line)
		}
	}
	for _, line := range is {
		if !slices.Contains(was, line) {
			t.Errorf("not held in %s: %s", file, line)
		}
	}
}

// packageTables describes what the packages' migrations made, one line for
// each migration, column and index.
func packageTables(ctx context.Context) (string, error) {
	var out strings.Builder
	ran, err := db.Table("migrations").OrderBy("migration").Pluck[string](ctx, "migration")
	if err != nil {
		return "", err
	}
	for _, name := range ran {
		if !slices.ContainsFunc(migrations.All, func(m db.Migration) bool { return m.Name == name }) {
			fmt.Fprintln(&out, "migration", name)
		}
	}
	tables, err := schema.Tables(ctx)
	if err != nil {
		return "", err
	}
	for _, table := range tables {
		if !slices.ContainsFunc([]string{"admin_", "health_", "log_", "mcp_", "queue_panel_"}, func(p string) bool { return strings.HasPrefix(table.Name, p) }) {
			continue
		}
		columns, err := schema.Columns(ctx, table.Name)
		if err != nil {
			return "", err
		}
		for _, c := range columns {
			line := fmt.Sprintf("%s.%s %s", table.Name, c.Name, c.Type)
			if c.Nullable {
				line += " null"
			}
			if c.Default != nil && !c.AutoIncrement {
				line += " default " + *c.Default
			}
			fmt.Fprintln(&out, line)
		}
		indexes, err := schema.Indexes(ctx, table.Name)
		if err != nil {
			return "", err
		}
		for _, i := range indexes {
			kind := "index"
			switch {
			case i.Primary:
				kind = "primary"
			case i.Unique:
				kind = "unique"
			}
			fmt.Fprintf(&out, "%s %s %s (%s)\n", table.Name, kind, i.Name, strings.Join(i.Columns, ", "))
		}
	}
	return out.String(), nil
}
