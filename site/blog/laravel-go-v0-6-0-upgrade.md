---
date: 2026-12-27
topics: Laravel Go, Upgrading, Security
search-title: Laravel Go v0.6.0: what to check before you upgrade
description: Laravel for Go v0.6.0 renames default tables, limits sign-ins and adds two-factor. What the compiler does not tell you, and a test for each model.
image: laravel-go-v0-6-0
image-alt: Three table names before and after the upgrade: feedbacks becomes feedback, lens becomes lenses, energy becomes energies
caption: Three of the twenty names that changed among the 310 I tried.
lead: I moved an admin panel and its four example apps to Laravel for Go v0.6.0 the evening it came out. One change stopped the build. The ones that did not are the reason for this post.
---

# Laravel Go v0.6.0: What to Check Before You Upgrade

Laravel for Go v0.6.0 came out on 26 December. It brings personal access tokens for APIs, two-factor sign-in with an authenticator app, and a limit on sign-in attempts that is on by default.

I maintain [Tungsten](https://github.com/tungstengo/tungsten), an open-source admin panel for Laravel for Go, so I upgraded the same evening. Three of my four example apps stopped compiling, all for one renamed field. That took a minute to fix. What took the evening were the changes that compile.

If you only have five minutes: check your table names, then look for `auth.Login(` in your code.

## A model may read another table now

A model without a `TableName` method reads the plural of its name: `Order` reads `orders`. v0.6.0 has new rules for English plurals. Most names come out the same. Some do not, and then your model asks for a table you do not have.

Laravel's upgrade guide shows six examples. I wanted to know how common this is, so I ran 310 names a business app might use through both versions. Twenty changed:

| Model | v0.5.0 | v0.6.0 |
| --- | --- | --- |
| `Agenda` | `agenda` | `agendas` |
| `Appendix` | `appendices` | `appendixes` |
| `CameraLens` | `camera_lens` | `camera_lenses` |
| `Cash` | `cash` | `cashes` |
| `Energy` | `energy` | `energies` |
| `Evidence` | `evidences` | `evidence` |
| `Feedback` | `feedbacks` | `feedback` |
| `Furniture` | `furnitures` | `furniture` |
| `Knowledge` | `knowledges` | `knowledge` |
| `Lens` | `lens` | `lenses` |
| `Luggage` | `luggages` | `luggage` |
| `Mail` | `mail` | `mails` |
| `Medium` | `mediums` | `media` |
| `Memorandum` | `memorandums` | `memoranda` |
| `Money` | `monies` | `money` |
| `Progress` | `progresses` | `progress` |
| `Schema` | `schemata` | `schemas` |
| `Travel` | `travels` | `travel` |
| `Weather` | `weathers` | `weather` |
| `Wheat` | `wheats` | `wheat` |

`Feedback` is the one I would bet on. Many apps have it.

The fix is to keep the table you have and name it on the model:

```go
func (Feedback) TableName() string { return "feedbacks" }
```

To find the models that need it, list the files that do not name their table, and read the names:

```sh
grep -L "TableName()" models/*.go
```

A test is better, because it does not depend on your eye. This one asks each model for one row:

```go
func hasTable[T any](t *testing.T, ctx context.Context) {
	t.Helper()
	if _, err := model.Query[T]().Limit(1).Get(ctx); err != nil {
		t.Errorf("%T: %v", *new(T), err)
	}
}

func TestEveryModelHasItsTable(t *testing.T) {
	ctx := tests.New(t).Context()
	hasTable[models.User](t, ctx)
	hasTable[models.Feedback](t, ctx)
}
```

It works because the test database is built by your migrations, and those still say `feedbacks`. On v0.5.0 it passes. On v0.6.0:

```out
--- FAIL: TestEveryModelHasItsTable (0.71s)
    tables_test.go:23: models.Feedback: SQL logic error: no such table: feedback
```

Two more places follow the same rules. In a migration, `table.ForeignID("feedback_id").Constrained()` now points at `feedback`; write `.References("feedbacks")` there. And a resource route such as `caches` has another parameter name, `{cache}` instead of `{cach}`.

## auth.Login does not ask for the code

This is the one that got me.

Two-factor sign-in is opt-in: your user model gets a column and two methods, and your login handler stays as it is. When the password is right and the user has two-factor on, `auth.Attempt` returns `auth.ErrTwoFactorRequired`, and nobody is signed in yet.

`auth.Login` is different. It signs in the user you hand it, at once, whoever they are. The documentation says so. But look at a login handler that checks something of its own between the two steps:

```go
user, err := auth.Validate[models.User](r, form.Email, form.Password)
if err != nil {
	return web.Fail(err)
}
if user.Suspended {
	return web.Fail(auth.Deny("This account is suspended."))
}
if err := auth.Login(r, user, form.Remember); err != nil {
	return web.Fail(err)
}
```

This was fine on v0.5.0. On v0.6.0, once your users can turn on two-factor, it lets each of them in with the password alone. Nothing fails and nothing is logged.

My panel had this path. It has a two-factor sign-in of its own, from before Laravel had one, and to ask for its code it checks the password first and signs in later. In an app that offered both, a user who had turned on only Laravel's got in without a code. I found it by writing the test for it: sign in with the right password, and expect to be a guest still. It failed.

The fix is one name:

```go
if err := auth.LoginWithTwoFactor(r, user, form.Remember); err != nil {
	return web.Fail(err)
}
```

For a user without two-factor it does what `auth.Login` does. For the others it returns `auth.ErrTwoFactorRequired`, and `web.Fail` sends the browser to your challenge page.

So search for `auth.Login(`. After registration it is right. After a password check, a reset link or a "sign in with" button, ask yourself whether the code should come next.

## The sixth sign-in in a minute gets another answer

`auth.Attempt` and `auth.Validate` now allow five attempts a minute for each email from the same network. A right password clears the count.

If you had a limit of your own with `rate.Attempt`, you can take it out, or keep it if it is stricter. What I had to change was how I read the error. The sixth attempt returns a `*web.Error` with status 429, and that error wraps a `*web.InputError`, the same type a wrong password returns. Code that asks only for the second one gives the wrong answer:

```go
if _, wrong := errors.AsType[*web.InputError](err); wrong {
	// also true for the sixth attempt, whose password nobody looked at
}
```

My panel told people that their password was wrong when they should have waited. Ask for the limit first:

```go
if e, ok := errors.AsType[*web.Error](err); ok && e.Status == http.StatusTooManyRequests {
	wait := e.Header.Get("Retry-After") // seconds
	// ...
}
```

If you hand every error to `web.Fail`, there is nothing to do. A JSON client of yours should expect a 429 there, where it got a 422 before.

## Three changes to your data

I did not run into these. They are in the upgrade guide, and none of them stops a build:

- **Upserts on MySQL and MariaDB.** A row that clashes on a unique index other than the one you named is now an error. Before, it updated that other row. If an import of yours begins to fail, it may have been changing the wrong records until now.
- **`Limit` inside a relationship filter,** such as `HasWhere`, now counts for each parent. It used to count once for all of them, so such a query can return other rows than before.
- **A unique job that is already waiting** returns an empty `queue.JobID`. Check for `""` before you store it.

## What does stop you

- `m.Proxies` in `bootstrap/app.go` is now `m.TrustedProxies`. The compiler finds it.
- A command, job or workflow with an optional method that has the wrong signature stops the app when it starts, and the error names the method. Before, some of these were ignored without a word. I like this one: I wrote about [the same mistake in my own code](../go-optional-interface-never-called/) three days earlier.

## What the new tokens do not open

Personal access tokens are for `routes/api.go`. You turn them on with `m.Tokens = true`, and a route that starts a session ignores them.

An admin panel lives on session routes, so a token should be no way in. I wrote that down as a test: the same token gets a 200 from an API route and a 401 from the panel. If parts of your app must never open to a script, a test like that is three lines.

## The order I would do it in

1. Upgrade on a branch: `go get go.laravel.com@v0.6.0`, then `go mod tidy`.
2. Fix what the compiler names.
3. Run the table test above, before anything else runs.
4. Search for `auth.Login(` and `InputError`.
5. Read [Laravel's upgrade guide](https://github.com/laravel/go-framework/blob/v0.6.0/docs/upgrade.md#v0-6-0) to the end. It is short, and the second half is where the quiet changes are.

If you use Tungsten, `admin/v0.1.0-alpha.47` is the release for v0.6.0, and [Upgrading](../../docs/upgrading/#your-app-moves-to-laravel-for-go-v0-6-0) has what to look at.
