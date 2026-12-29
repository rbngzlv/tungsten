# Security

The panel aims to be safe without configuration: each protection below is covered by tests and on by default, but for two-factor sign-in and the password reset, which need [a line each](#two-factor-sign-in). What you write, `CanAccess`, `Query` and `Can`, decides who may do what; the panel makes sure nothing gets around it.

## Defaults

| Threat | What the panel does |
| --- | --- |
| Anyone opening `/admin` | Closed until `CanAccess` allows; without it every request is denied |
| Password guessing | Sign-ins limited per email and address (5 a minute), per address (20 wrong passwords a minute, 60 tries of any kind) and per account (30 an hour; anyone can fill it, so a browser that signed in as the account in the last 180 days may still try, and filling it is logged); optional two-factor codes, limited too. A try is counted before it is checked, so requests sent together get no more than one after another |
| Signing in around two-factor | A user with two-factor on gives a code in every session before the panel opens, however the session started: the panel's sign-in, your app's own login, a remember-me cookie. That is the panel's own two-factor, `Config.TwoFactor`. Of Laravel's, a code is asked at the panel's sign-in; for your app's own ways in, such as social login or a link by email, start the session with `auth.LoginWithTwoFactor`, since `auth.Login` skips it |
| An API token used as a sign-in | The panel opens for a browser session only. Laravel for Go's personal access tokens, which your app may give its users for its API, do not open it, whoever they belong to. A plugin may have an address of its own for programs ([`ClientRoutes`](plugins.md#endpoints-for-programs)), as [AI assistants](mcp.md) has with its keys; it is there only if you add the plugin |
| A session left open | Turning two-factor off, new recovery codes, and changing the profile's email or password (an `Email` or `Password` field) ask for the password |
| Password reset abuse | The same answer whether or not an account exists, rate limits on requests and on wrong links, signed single-use links valid for an hour, every session ended after a reset. The email is sent by the queue, so `queue:work` must be running |
| Cross-site scripting | Rich text cleaned on the server on the way out, each language of a translatable field too, Markdown escaped, and a Content-Security-Policy with a per-request nonce: no `unsafe-inline`, no `unsafe-eval`, no frames |
| Clickjacking, sniffing | `frame-ancestors 'self'`, `X-Frame-Options`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin` |
| Records in caches | `Cache-Control: no-store` on every answer of the panel's API, plugin endpoints and the panel's page |
| Cross-site requests | A CSRF token on every write, or a browser that says the request is from the same origin (`Sec-Fetch-Site`), checked by the panel itself, whatever the app's web middleware group holds |
| Reaching records one may not | `Query` narrows every read (lists, counts, exports, search, pickers, dashboards); `Can` decides every operation and sees the record when one is named; on an update it sees it before and after the change |
| Writing hidden columns | Only form fields are written, and of those only what the save changed; a form that would write `id`, timestamps or `deleted_at` stops the app at startup; only declared filters filter, only sortable columns sort |
| Malicious uploads | Type read from the bytes against a list of allowed kinds; HTML, SVG, XML, files that start as a script (`#!/bin/sh`, `<?php`) and unknown binaries refused, other source code, and a `#!` line that names no known interpreter, stored as `.txt`; names signed to their user and field, so a save takes only the record's own files and its user's uploads; 60 uploads a user a minute and 500 MB a day; uploads no save used are deleted after a day ([Production](production.md#the-scheduler)) |
| Keeping the server busy | Exports and imports (10 a minute each), dashboards and pages (60 a minute), searches and filters (120 a minute over every list and picker), and the activity log (120 a minute) are limited per user and address, uploads (60 a minute) per user; a search is cut at 200 characters, a Tags or CheckboxList field takes 500 values unless `MaxItems` says otherwise, and a user 50 dashboards; pictures decode within a shared 192 MB. A panic in your own code is one failed request, not a stopped server, and bytes that are not text, which SQLite keeps, show as `�` in their record |
| Spreadsheet formulas | Exported CSV cells starting with `=`, `+`, `-` or `@` are escaped, their full-width forms too; a cell that is a number, such as `-5`, stays as it is |
| Links in notifications | Only a path on the site or an http(s) address |

A limit of so many a minute is that many at once, then one more every 60 seconds divided by that number: five sign-ins a minute are five at once and then one every 12 seconds.

Where a limit counts an address, that is an IPv4 address or, on IPv6, the `/64` network it is in: one connection has that whole network, so a new address for each try changes nothing.

## Two-factor sign-in

```go
c.TwoFactor = admin.TwoFactor[models.User]()
```

Users turn it on from their Security page with any authenticator app and get recovery codes. Secrets are stored encrypted with your app's key; recovery codes only as HMACs keyed with it and bound to their user, so a leaked table cannot be searched offline. Wrong codes are limited to 5 a minute and 30 in a row at sign-in, then one every 48 minutes, and 5 a minute while turning it on; each code and recovery code works once.

Laravel for Go has a [two-factor sign-in](https://laravel.com/go/docs/two-factor-authentication) of its own, for apps whose users turn it on outside the panel. The panel needs no setting for it: a user who has it on is asked for its code, or one of its recovery codes, at the panel's sign-in too, and Laravel's limits hold (5 codes a minute, ten minutes to enter one). Use one of the two. If your app has pages where users manage their account, take Laravel's and leave `Config.TwoFactor` out; if the panel is all they sign in to, `Config.TwoFactor` gives them the page to turn it on. With both, a user who turned on the panel's is asked for the panel's code, any other for Laravel's.

If your app listens for wrong passwords: with this on, one typed at the panel's sign-in does not dispatch Laravel for Go's `auth.LoginFailed`, as the panel then checks the password apart from signing in, and the framework announces only the two together. A sign-in that succeeds still dispatches `auth.LoggedIn`.

## Password reset

```go
c.PasswordReset = admin.PasswordReset[models.User]()
```

Adds "Forgot password?" to the sign-in page. Your app's mailer sends the link, to the address the user model's `MailAddress()` method returns. A new app's `User` lacks that method: [write it](https://laravel.com/go/docs/mail#recipients) in `models/user.go`.

## Writing safe rules

- **Put row visibility in `Query`, not `Can`.** `Query` narrows every list, count, export and search; `Can` decides what a user may do with a record they reach. A `Can` that refuses to view one record does not take it out of a list.
- **Write `Can` as an allow list** that ends in a refusal, so an operation added later is denied until you decide.
- **Use `VisibleTo` on the column** for a value some users may not see, rather than leaving it out of one screen: it covers the list, the record, the form, exports, search, filters, tabs, related lists and the activity log at once. On a field alone it keeps users from changing the value, not from [seeing its column](resources.md#hiding-a-column-or-field-from-some-users).
- **Make files private** that not everyone may see: a file on the `public` disk opens for whoever has its address. [`.Private()`](media.md#private-files) asks for the sign-in and the record's rules each time.
- **Narrow your own code.** Widgets, pages and action handlers run your queries: check the user and, under tenancy, the tenant. With roles on, a dashboard widget is the super role's until `VisibleTo` says otherwise; `admin.CanView("orders")` shows it to those who may view orders (the role matrix and the resource's `Can`). `widget.Count` and `CountPerDay` count only what the user's list shows and are shown only to users who may view their resource; `TableCount` and `TableCountPerDay` count the whole table of the tenant, trashed rows and rows `Query` hides included; a page's widgets follow the page's `Can`.
- **Keep the profile to the user's own details.** Every Profile field is the user's to change: never a role or a flag that grants rights.
- **Mind the app's side.** HTTPS, secure session cookies, trusted proxies and a shared cache store are the app's settings: [Production](production.md) lists them.
- **Keep `Scripts` your own.** Scripts in `Config.Scripts` run with the signed-in user's rights.

## Reporting a vulnerability

Please report it privately, through **Report a vulnerability** on the repository's [Security tab](https://github.com/tungstengo/tungsten/security), not in a public issue. The repository's `SECURITY.md` lists how each default is tested.
