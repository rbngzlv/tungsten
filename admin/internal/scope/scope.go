// Package scope carries, in a panel request's context, the way to read the
// rows of a resource that the user may see: for widgets, which the panel
// imports and so cannot import the panel.
package scope

import (
	"context"
	"errors"

	"go.laravel.com/web"
)

// Rows returns the SQL and bindings of the rows of the resource with the
// given slug that r's user may see, as its list shows them: the resource's
// Query, tenant and Can applied. It goes inside another query as a subquery.
type Rows func(r *web.Request, resource string) (string, []any, error)

// HoldsDays reports whether a column of the resource with the given slug
// holds a day without a time (lg.HoldsDays).
type HoldsDays func(r *web.Request, resource, column string) (bool, error)

// Panel is what a widget may ask the panel.
type Panel struct {
	Rows      Rows
	HoldsDays HoldsDays
}

type key struct{}

// With is ctx carrying p.
func With(ctx context.Context, p Panel) context.Context {
	return context.WithValue(ctx, key{}, p)
}

// ErrOutside is the error of a resource widget used outside the panel.
var ErrOutside = errors.New("a resource widget runs only inside the panel")

// Of is the Panel ctx carries.
func Of(ctx context.Context) (Panel, error) {
	p, ok := ctx.Value(key{}).(Panel)
	if !ok {
		return Panel{}, ErrOutside
	}
	return p, nil
}
