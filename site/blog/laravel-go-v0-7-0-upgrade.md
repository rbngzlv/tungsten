---
date: 2026-12-27
topics: Laravel Go, Upgrading, Testing
search-title: Laravel Go v0.7.0: what to check before you upgrade
description: Two equal amounts were never equal with ==. What Laravel for Go v0.7.0 changes, the comparison that now panics, and what to check before you deploy.
image: laravel-go-v0-7-0
image-alt: The Go expression 149.99 == 149.99 on two numeric.Decimal amounts. On v0.6.0 it is false, on v0.7.0 it does not compile
caption: Two equal amounts of money, compared with == on both versions.
lead: My admin panel needed no change for Laravel for Go v0.7.0. To find out what an app might need, I asked both versions the same questions. The answer that surprised me is about money.
---

# Laravel Go v0.7.0: What to Check Before You Upgrade

Laravel for Go v0.7.0 came out on 27 December, a day after [v0.6.0](../laravel-go-v0-6-0-upgrade/). It is mostly fixes: decimals, prompts, views, and a long list for the AI SDK.

I maintain [Tungsten](https://github.com/tungstengo/tungsten), an open-source admin panel for Laravel for Go. The panel, its seven plugins and its example apps moved without a changed line of code, and the tests passed on SQLite, PostgreSQL and MySQL. That says little about your app, so I wrote a small one and ran it on both versions:

| What I tried | v0.6.0 | v0.7.0 |
| --- | --- | --- |
| `a == b`, both a `numeric.Decimal` of 149.99 | `false` | does not compile |
| The same two amounts, each in an `any` | `false` | panics |
| `{{.Price}}` in a view, the float 1250000.5 | `1.2500005e+06` | `1250000.5` |
| `web.Fail` with the error of an expired link | 500 | 403 |
| A prompt whose default breaks its own rule, with nobody there | goes on with it | fails, exit status 1 |

If you only have five minutes: search for amounts that are compared with `==`, then run your scheduled commands once with `--no-interaction`.

## Two equal amounts were never equal

Look at the first row again. On v0.6.0 this printed `false`:

```go
a := numeric.MustParse("149.99")
b := numeric.MustParse("149.99")
fmt.Println(a == b)
```

A `Decimal` keeps its digits behind a pointer, and `==` compared the two pointers. The package's documentation said to use `Equal`, but the compiler said nothing, so an `if order.Total == refund.Total` could sit in an app for months and never be true.

Now it does not compile, and neither does an amount as a map key. That is the best kind of breaking change: nearly every error it gives you is a bug you already had. When you fix one, ask what the code did until today. If a refund was only marked as complete when the amounts matched, it never was.

```go
if order.Total.Equal(refund.Total) {
```

## The comparison the compiler cannot see

The second row is the one to look for by hand. Go checks a comparison between two `any` values when the program runs, not when it compiles. With an amount in both, v0.6.0 said `false` and v0.7.0 panics.

You rarely write that on purpose. It hides in code that takes any kind of value, such as a function that lists what changed in a record:

```go
func changed(before, after db.Values) []string {
	var names []string
	for name, value := range after {
		if before[name] != value {
			names = append(names, name)
		}
	}
	return names
}
```

I gave it the same total twice. v0.6.0 said that the total had changed. v0.7.0:

```out
panic: runtime error: comparing uncomparable type numeric.Decimal
```

So look at your change logs, caches and "is it dirty" checks. A small function makes them right:

```go
func same(a, b any) bool {
	x, ok := a.(numeric.Decimal)
	y, both := b.(numeric.Decimal)
	if ok && both {
		return x.Equal(y)
	}
	return a == b
}
```

One warning for tests. When a comparison of two structs stops compiling, `reflect.DeepEqual` is the quick way out, and it is the wrong one here: it says that 1.5 and 1.50 differ. I saved 12.5 in a `decimal(12, 2)` column and read it back. SQLite gave `12.5` and PostgreSQL gave `12.50`. A test like that can pass on your machine and fail on the server.

## A command that nobody watches

A prompt can have a default and a rule. This one has a default that breaks the rule:

```go
address, err := c.Ask(ctx, "Which address gets the report?",
	console.Default("admin"),
	console.Validate(func(s string) error {
		if !strings.Contains(s, "@") {
			return errors.New("Enter an email address.")
		}
		return nil
	}),
)
```

A person sees the mistake and types an address. From a schedule nobody does, and v0.6.0 took `admin` and went on. v0.7.0 stops:

```out
the prompt `Which address gets the report?` needs an answer: Enter an email address.
```

I prefer the second. But if you have such a command, you want to learn it before the deploy, not from a report that did not come. Run each scheduled command by hand with `--no-interaction`.

## ASSET_URL is read now

If `ASSET_URL` is set where your app runs, your pages load their built files from that address. Earlier versions ignored it there. An app with an old value in its `.env` could come up without its styles.

Look at the server's environment, not only at your own `.env`. Then either upload `public/build` to that address or take the variable out.

## If you ask for a user yourself

A user provider of your own may now return the query's error as it is, and turn a user away with `auth.ErrUserNotFound`. Laravel understands both as "no such user".

Your own code may not. One of my plugins signs programs in with a key, so it calls the app's provider itself. I tried it with a provider written the new way, one that hides suspended accounts. Nobody got in who should not have, but the answers were wrong: a 404 for the first style and a 500 for the second, where a program expects a 401.

The fix is the function that Laravel uses itself:

```go
user, err := auth.Found(users.Find(ctx, id))
```

It turns both answers into a `nil` user without an error. Search for `.Find(` on your provider, outside of the provider.

## What it found in my own code

The upgrade guide has a section on decimals, and it made me notice that none of my tests had one. So I gave the panel a model with a `numeric.Decimal` and pressed Save. It answered with a 500, on both versions.

The list showed the amount and the export had it. The form read every number as a `float64`, and a `float64` does not go into a `Decimal`. A quick conversion would have hidden the error and kept the problem, because a float has no room for a long amount: `12345678901234567.89` comes out as `12345678901234568`.

So an amount has to stay text from the form to the database:

```go
total, err := numeric.Parse(text)
```

The same goes for JSON. Decoded into a `map[string]any`, a number is a `float64` before your code sees it. Decode into a struct with a `numeric.Decimal` field, or have the client send the amount as a string.

## Also in the guide

I did not run into these, but they are quiet:

- **Chains.** A job you pass to a chain's `Catch` needs a `Catch` method. Without one, `Dispatch` now returns an error and queues nothing. Before, the chain ran and the callback could not.
- **Deadlocks on MySQL and MariaDB.** If your code ignored a deadlock inside a transaction, only the writes after it were saved. Now the transaction returns the deadlock.
- **Empty relationships** that you loaded are `null` in views and broadcasts. They were left out, so check the JavaScript that asks whether the key is there.
- **`workflow:recover`** waits until a run is 15 minutes overdue. If you run it by hand after you clear a queue, run it again later.

## The order I would do it in

1. Upgrade on a branch: `go get go.laravel.com@v0.7.0`, then `go mod tidy`.
2. Fix each `==` the compiler names, and ask what it did until now.
3. Search for comparisons of `any` values that may hold an amount.
4. Run your scheduled commands with `--no-interaction`.
5. Look for `ASSET_URL` on the server.
6. Read [Laravel's upgrade guide](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md#v0-7-0) to the end, above all if you use the AI SDK: a third of the quiet changes are there.

If you use Tungsten, `admin/v0.1.0-alpha.48` is the release for v0.7.0, and [Upgrading](../../docs/upgrading/#your-app-moves-to-laravel-for-go-v0-7-0) has what to look at.
