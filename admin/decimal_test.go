package admin_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"
)

// Bill keeps its amounts in the framework's exact number.
type Bill struct {
	ID     int64
	Name   string
	Amount numeric.Decimal
	Tax    *numeric.Decimal
	Rate   *numeric.Decimal
	// Exact is kept as text, which holds more digits than SQLite's numbers.
	Exact *numeric.Decimal
	Parts *string
	// Pieces is a whole number beside them.
	Pieces *int64
}

func createBills(ctx context.Context) error {
	return schema.Create(ctx, "bills", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Decimal("amount", 12, 2)
		table.Decimal("tax", 12, 2).Nullable()
		table.Decimal("rate", 5, 2).Nullable()
		table.String("exact").Nullable()
		table.Text("parts").Nullable()
		table.BigInteger("pieces").Nullable()
	})
}

type Bills struct{ admin.Base[Bill] }

func (Bills) Meta() admin.Meta { return admin.Meta{Slug: "bills", Import: true} }
func (Bills) Table() []column.Column {
	return []column.Column{column.Text("name"), column.Number("amount").Sortable().Sum(), column.Number("tax"), column.Number("exact")}
}
func (Bills) Form() []field.Field {
	return []field.Field{
		field.Text("name").Required(),
		field.Number("amount").Required().Min(0.01).Max(1000),
		field.Number("tax").Default(numeric.MustParse("0.10")),
		field.Select("rate").Options(map[string]string{"0.18": "Full", "0.08": "Reduced"}),
		field.Number("exact"),
		// The items of a Repeater are JSON, and their numbers are numbers.
		field.Repeater("parts").Schema(field.Number("amount")),
		field.Number("pieces"),
	}
}
func (Bills) Filters() []filter.Filter { return []filter.Filter{filter.NumberRange("amount")} }

// Actions has a form of its own with a column's name.
func (Bills) Actions() []action.Action {
	return []action.Action{action.Bulk("refund", "Refund").Form(field.Number("amount")).
		Handle(func(_ *web.Request, in action.Input) (action.Result, error) {
			n, ok := in.Values.Float("amount")
			return action.Message("%v %v", n, ok), nil
		})}
}

func billsApp(t *testing.T) (*laraveltest.Client, func(id int64) Bill) {
	t.Helper()
	client := newAuthApp(t, withAsker(keyed), func(c *admin.Config) {
		c.Resources, c.ActivityLog = []admin.Resource{Bills{}}, true
	})
	signIn(t, client, "admin@example.com")
	return client, func(id int64) Bill {
		t.Helper()
		b, err := model.Find[Bill](client.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
}

func same(d *numeric.Decimal, want string) bool {
	return d != nil && d.Equal(numeric.MustParse(want))
}

// A form saves a numeric.Decimal however the number was written, with every
// digit it was given.
func TestAFormSavesExactNumbers(t *testing.T) {
	client, bill := billsApp(t)
	const bills = "/admin/api/r/bills"

	for _, c := range []struct {
		amount any
		want   string
	}{{"12.50", "12.5"}, {"12,5", "12.5"}, {" 7 ", "7"}, {12.25, "12.25"}, {3, "3"}} {
		id := jsonID(t, client.PostJSON(bills, map[string]any{"name": "A", "amount": c.amount}).AssertCreated())
		if b := bill(id); !b.Amount.Equal(numeric.MustParse(c.want)) || !same(b.Tax, "0.1") {
			t.Errorf("%v was saved as %s, with a tax of %v", c.amount, b.Amount, b.Tax)
		}
	}

	const long = "12345678901234567.89"
	id := jsonID(t, client.PostJSON(bills, map[string]any{"name": "B", "amount": "1", "tax": nil, "exact": long, "rate": "0.18",
		"parts": []any{map[string]any{"amount": "1.50"}}}).AssertCreated())
	b := bill(id)
	if b.Tax != nil || !same(b.Rate, "0.18") || b.Exact == nil || b.Exact.String() != long || b.Parts == nil || strings.Join(strings.Fields(*b.Parts), "") != `[{"amount":1.5}]` {
		t.Errorf("saved %+v, with the parts %v", b, *b.Parts)
	}
	client.GetJSON(recordURL("bills", id)).AssertOK().AssertJSONPath("data.exact", long)

	client.PatchJSON(recordURL("bills", id), map[string]any{"amount": "2.75", "exact": ""}).AssertOK()
	if b = bill(id); !b.Amount.Equal(numeric.MustParse("2.75")) || b.Exact != nil {
		t.Errorf("after the edit: %+v", b)
	}

	for value, rule := range map[any]string{"abc": "number", "1.2.3": "number", "1e999": "number", true: "number", "": "required", "0": "min", "1000.01": "max"} {
		client.PatchJSON(recordURL("bills", id), map[string]any{"amount": value}).
			AssertUnprocessable().AssertJSONPath("errors.amount.0.rule", rule)
	}
}

// The same number with other zeros is no change to write down.
func TestTheActivityLogKnowsExactNumbers(t *testing.T) {
	client, _ := billsApp(t)
	id := jsonID(t, client.PostJSON("/admin/api/r/bills", map[string]any{"name": "A", "amount": "12.50"}).AssertCreated())
	client.PatchJSON(recordURL("bills", id), map[string]any{"amount": "12.500"}).AssertOK()
	client.PatchJSON(recordURL("bills", id), map[string]any{"amount": "13.25"}).AssertOK()
	client.GetJSON(fmt.Sprintf("/admin/api/activity?resource=bills&record=%d", id)).AssertOK().
		AssertJSONPath("data.0.changes.amount.to", "13.25").
		AssertJSONPath("data.1.action", "created")
}

// A spreadsheet writes twenty-five thousand as "25.000" or "25,000": in a
// column of whole numbers it was imported as 25. Where decimals may stand,
// the mark is the decimal one, as the panel's own export writes it.
func TestAnImportReadsThousands(t *testing.T) {
	client, bill := billsApp(t)
	const url = "/admin/api/r/bills/import"
	client.Upload(url, nil, csvFile("name,amount,pieces\nA,1.250,25.000\nB,1,\"1,250,000\"\nC,1,-3.500\nD,1,250\nE,1,\n")).AssertOK().AssertJSONPath("imported", 5)
	if b := bill(1); !b.Amount.Equal(numeric.MustParse("1.25")) {
		t.Errorf("an amount of 1.250 was imported as %s", b.Amount)
	}
	for id, want := range map[int64]int64{1: 25000, 2: 1250000, 3: -3500, 4: 250} {
		if b := bill(id); b.Pieces == nil || *b.Pieces != want {
			t.Errorf("row %d has %v pieces, want %d", id, b.Pieces, want)
		}
	}
	if b := bill(5); b.Pieces != nil {
		t.Errorf("an empty cell became %d", *b.Pieces)
	}
	for _, cell := range []string{"2.5", "0.250", "1.25.000"} {
		client.Upload(url, nil, csvFile("name,amount,pieces\nA,1,"+cell+"\n")).AssertUnprocessable().AssertJSONPath("errors.0.field", "pieces")
	}
}

func TestListsReadExactNumbers(t *testing.T) {
	client, bill := billsApp(t)
	const bills = "/admin/api/r/bills"
	client.Upload(bills+"/import", nil, csvFile("name,amount\nTen,10\nNine,9.99\nHundred,\"100,5\"\n")).AssertOK().AssertJSONPath("imported", 3)
	client.Upload(bills+"/import", nil, csvFile("name,amount\nX,ten\n")).AssertUnprocessable()
	if b := bill(3); !b.Amount.Equal(numeric.MustParse("100.5")) {
		t.Errorf("imported %s", b.Amount)
	}

	client.GetJSON(bills+"?sort=amount").AssertOK().
		AssertJSONPath("data.0.name", "Nine").AssertJSONPath("data.1.name", "Ten").AssertJSONPath("data.2.name", "Hundred").
		AssertJSONPath("data.0.amount", "9.99").AssertJSONPath("summary.amount.sum", 120.49)
	client.GetJSON(bills+"?filter[amount][min]=9.995&filter[amount][max]=100").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.name", "Ten")
	client.GetJSON(bills + "/export").AssertOK().AssertSee("Nine,9.99")
	client.PostJSON(bills+"/actions/refund", map[string]any{"ids": []any{1}, "values": map[string]any{"amount": "2.5"}}).
		AssertOK().AssertJSONPath("message", "2.5 true")

	for _, c := range []struct{ op, text, want string }{
		{"=", "9.990", "Nine"}, {">", "9.99", "Hundred, Ten"}, {"<=", "10", "Nine, Ten"}, {"!=", "10", "Hundred, Nine"},
	} {
		res := client.WithToken("admin@example.com").PostJSON("/admin/plugins/asker/rows/bills", map[string]any{
			"Columns": []string{"name", "amount"}, "Sort": "name", "Where": []map[string]any{{"Column": "amount", "Op": c.op, "Text": c.text}},
		}).AssertOK()
		var set readSet
		if decode(t, res.Body, &set); set.names() != c.want {
			t.Errorf("amount %s %s = %q, want %q", c.op, c.text, set.names(), c.want)
		}
	}
	client.WithToken("admin@example.com").PostJSON("/admin/plugins/asker/rows/bills", map[string]any{
		"Columns": []string{"amount"}, "Where": []map[string]any{{"Column": "amount", "Op": "=", "Text": "ten"}},
	}).AssertStatus(400).AssertSee("holds numbers")
}
