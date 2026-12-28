---
date: 2026-12-28
topics: Go, Laravel for Go, Support
search-title: Sign in as a user in Laravel Go (impersonation)
description: Add "Sign in as" to a Laravel for Go app so support can see what a user sees, with a banner, one click back, a log of who did it, and rules on who may.
image: sign-in-as
image-alt: An admin signed in as an editor: the panel shows the editor's menu, with a banner and Back to my account above it
caption: Signed in as an editor in the demo app.
lead: "It does not work for me" is hard to debug from your own account. Sign in as the user, see it, and go back in one click.
---

# Sign In as a User in Laravel Go

A user writes that a button is missing. On your account it is there. The difference is in their role, their team or their data, and the quickest way to find it is to look at the app as them.

Asking for their password is not an option. This post adds "Sign in as" instead, with the impersonation plugin of [Tungsten](https://github.com/tungstengo/tungsten), the admin panel I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta.

## Install it

In an app that already has the panel ([the tutorial](../laravel-go-admin-panel-tutorial/) sets one up):

```shell
go get github.com/tungstengo/tungsten/plugins/impersonate
```

Build it once for your user model, add it to the panel, and give your users resource its row action:

```go
var Impersonate = impersonate.New[models.User]()

c.Plugins = []admin.Plugin{Impersonate}

func (Users) Actions() []action.Action { return []action.Action{Impersonate.Action()} }
```

No migration: the plugin keeps who started it in the session.

## What happens

**Sign in as** asks first, then signs you in as that user and sends the browser to `/`. From then on the app treats you as that user everywhere. You see their menu, and what they cannot do, you cannot either.

While it lasts the panel shows a banner, "You are signed in as Ada.", with **Back to my account**. The way back is an app route, so it works even when the user you became may not open the panel at all.

You cannot sign in as yourself, or as someone else while you already are someone else.

## Who may, and as whom

This is the part to get right, because the feature is a way around every permission you wrote. With the panel's roles on, only the super role may start one. Without roles, nobody may until `Allow` says who. It sees both users, so it can also keep admins from being impersonated:

```go
impersonate.New[models.User]().Allow(func(r *web.Request, target *models.User) error {
    return auth.Allow(models.CurrentUser(r).IsAdmin && !target.IsAdmin)
})
```

Losing your rights does not end one that is under way, unless `While` says so:

```go
Impersonate.While(func(_ *web.Request, by *models.User) error {
    return auth.Allow(by.IsAdmin)
})
```

It ends by itself when your account is deleted or its password changes.

## The trail it leaves

Each start and return is logged at warning level with both users' IDs. With the panel's activity log on, what you change as someone else is logged under both names: `Ada Admin → Cem Customer`. Nobody can change a record as a customer and leave only the customer's name on it.

## The "new sign-in" email

Starting one dispatches Laravel for Go's sign-in events, as a real sign-in does. A listener that mails "new sign-in to your account" should leave these out, or your user gets an email each time support looks:

```go
laravel.Listen(func(ctx context.Context, e auth.LoggedIn[models.User]) error {
    if impersonate.Switching(ctx) {
        return nil
    }
    // A person signed in.
    return nil
})
```

This works in listeners that run in the request, not in queued ones.

The plugin's page in the docs is [Impersonation](../../docs/impersonation/), with two-factor sign-in and the other options.
