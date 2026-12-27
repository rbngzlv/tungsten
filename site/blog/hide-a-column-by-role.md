---
date: 2026-12-28
topics: Go, Security, Permissions
search-title: Hide a column by role, and every place it still leaks
description: Hiding a column from some users leaves the edit form, the export, the log and the filters. Where a hidden value leaks from, and one place to close them.
image: hidden-price
image-alt: A product list without a price column, and next to it the edit form of the same product with the price filled in
caption: The list a clerk saw, and the form behind it. A sketch, not a screenshot.
lead: Hiding a value from some users is not one change. Here are the places it leaks from, and how 16 filter questions read a hidden price.
---

# I Hid the Price Column. The Edit Form Still Showed It.

A shop has managers and clerks. Managers set prices. Clerks count stock and should not see what a product costs. In my admin panel that is one call on the column:

```go
column.Money("price").Currency("EUR").VisibleTo(isManager)
```

The column disappears from the clerk's list. Then the clerk opens a product to correct the stock, and there is the price, in an input, ready to be changed. The small program was run on the Go Playground, and the rest comes from my project's repository.

The panel is [Tungsten](https://github.com/tungstengo/tungsten), which I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta. Until 22 December, `VisibleTo` on a column did not touch the form's field of the same name. The docs said it did, "everywhere at once", with the form in the list. If you had put `VisibleTo` on the field as well, as the example under that sentence did, you were fine. If you had believed the sentence, you were not.

A review of the code found it. The fix was a few lines. The interesting part is how many places one value can come out of.

## Where a hidden value gets out

A column in a list is only the most visible place. The same value can also come out through:

- **The record page**, which often shows more than the list.
- **The edit form.** This was mine.
- **The export.** A CSV file is easy to forget, because nobody looks at it while testing roles.
- **The API under the screen.** If the server sends the value and the interface leaves it out, it is not hidden. It is one press of F12 away.
- **The activity log.** "Price changed from 12.50 to 14.00" says it twice.
- **Other screens** that use the value as a label.
- **Search, sorting and filters.** These never show the value. They only answer questions about it.

The last one is the one people argue with, so here is a program. The list no longer has a price column. It still accepts a filter on the price, and it says how many records it found:

```go
package main

import "fmt"

type product struct {
	name  string
	price int // cents; the list no longer shows it
}

var products = []product{{"Mug", 1250}, {"Teapot", 3499}, {"Kettle", 6900}}

// total is what the list says above the table: "1 record".
func total(search string, minPrice int) (n int) {
	for _, p := range products {
		if p.name == search && p.price >= minPrice {
			n++
		}
	}
	return n
}

func main() {
	low, high, asked := 0, 100_000, 0
	for low < high {
		middle := (low + high + 1) / 2
		asked++
		if total("Teapot", middle) == 1 {
			low = middle
		} else {
			high = middle - 1
		}
	}
	fmt.Printf("the teapot costs %d cents, found with %d filters\n", low, asked)
}
```

```out
the teapot costs 3499 cents, found with 16 filters
```

Is it at least 500 euros? No. At least 250? No. Each answer halves what is left, and after 16 questions the exact price is there, without the page ever showing it. Sorting is slower but works the same way: sort by the hidden column and see who stands next to whom.

The panel already refused these before the fix. For a clerk the price filter did not exist, sorting by the price did nothing, and searching for one found nothing.

## One place to decide

You can handle such a list with an `if` in each handler. Then the next handler is the one that forgets.

In the panel, no handler reads a screen's columns or fields directly. They all ask for them through a few small functions that know the user. The bug was that the one for the form looked only at the fields. This is it after the fix:

```go
// formFor is the resource's form as this user may see and write it.
func formFor(r *web.Request, res Resource) []field.Field {
	hidden := hiddenColumns(r, res)
	form := slices.DeleteFunc(visibleFields(r, formOf(res)), func(f field.Field) bool {
		return fieldDef(f).IsInput() && slices.Contains(hidden, fieldDef(f).Name)
	})
	return tenantFields(r, res, form)
}
```

It drops the fields this user may not see, and now also every field whose column is hidden. Because the save, the import and the import's template ask the same function what the form is, they got the fix along with it. A price that a clerk sends anyway is ignored.

## My own example had it backwards

The repository has a small shop as an example, with exactly these two roles. Its README said:

> Clerks keep stock up to date but never see prices. The price field is the manager's (`VisibleTo`), so for clerks the editable price column is plain text and the API ignores a price they send.

Read the two sentences again. The first says clerks never see prices. The second says that the price column is plain text for them, which means they see it.

The code did what the second sentence says. `VisibleTo` was on the field and not on the column, so clerks could not change a price and could read every one of them.

There was a test for it too, with a name that sounds complete: `TestClerksKeepStockButNotPrices`. It sent a price as a clerk and checked that the database did not change. It never asked whether the clerk could see one.

## Two questions, not one

I had been treating "hidden" as a single thing. It is two questions: who may read this value, and who may change it?

Sometimes both have the same answer. Then the rule belongs on the column, and the form follows:

```go
column.Money("cost").Currency("EUR").VisibleTo(isManager)
field.Money("cost").Currency("EUR")
```

Sometimes many people may read a value and few may change it. Then the rule belongs on the field, and the column stays. For the others it is plain text, even if it can be edited in the list:

```go
column.Money("price").Currency("EUR").Editable()
field.Money("price").Currency("EUR").VisibleTo(isManager)
```

The third combination, may change but may not read, is the one my bug produced. The list hid the price, and the form handed it over with a Save button. I cannot think of a case where anyone wants that.

## Test what they see

The shop's test now begins with reading:

```go
// The price is not the clerk's: not in the list, the form or the order lines.
clerk.GetJSON("/admin/api/r/products").AssertOK().AssertJSONMissingPath("data.0.price")
clerk.GetJSON("/admin/api/r/products/" + itoa(p.ID)).AssertOK().AssertJSONMissingPath("data.price")
clerk.GetJSON("/admin/api/r/order_items").AssertOK().AssertJSONMissingPath("data.0.unit_price")
clerk.PatchJSON("/admin/api/r/products/"+itoa(p.ID), map[string]any{"stock": 42, "price": 1}).AssertOK()
client.AssertDatabaseHas("products", db.Values{"id": p.ID, "stock": 42, "price": p.Price})
```

It checks the answer of the server, not the page. And the third line is the one that is easy to miss: an order's lines carry the unit price of each product, on a different screen, under a different name.

## What is still open

No setting on a column can cover everything, and it is better to say so.

An order's total is still visible to clerks in that example, because they ship the orders. An order with a single item tells them roughly what it costs. That is a decision, not a bug, but someone has to make it.

And code you write yourself is outside of all this. A dashboard number, a page of your own, a button that runs a query: none of them go through the column, so none of them know it is hidden.

If you have a value like this in your own app, sign in as the person who should not see it and walk through the list above. Start with the export. The panel's rules are in [`admin/visible.go`](https://github.com/tungstengo/tungsten/blob/main/admin/visible.go), and the fix is in `v0.1.0-alpha.37` and later.
