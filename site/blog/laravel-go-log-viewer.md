---
date: 2026-12-28
topics: Go, Laravel for Go, Logging
search-title: A log viewer for Laravel Go: errors in the admin panel
description: Keep a Laravel for Go app's warnings and errors in the database and search them in the admin panel, from the web server and the queue workers alike.
image: log-viewer
image-alt: The Logs list of the panel: level badges, messages and when each was logged, with a level filter
caption: The Logs list in the demo app.
lead: The error is in a file on a server. This puts warnings and errors in the panel, searchable, without changing where the app already logs.
---

# A Log Viewer for Laravel Go: Errors in the Admin Panel

A customer says the invoice page showed an error at about ten. The answer is in a log file on one of two servers, or in a worker's output, and the person who took the call cannot open either.

This post puts the app's warnings and errors where that person already works: in the admin panel. It is the log viewer plugin of [Tungsten](https://github.com/tungstengo/tungsten), the admin panel I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta.

## Install it

In an app that already has the panel ([the tutorial](../laravel-go-admin-panel-tutorial/) sets one up):

```shell
go get github.com/tungstengo/tungsten/plugins/logs
```

```go
c.Plugins = []admin.Plugin{logs.New()}
```

Then `go run . migrate`, for one table, `log_entries`. **Logs** is in the menu's **System** group.

## What you get

Each record has its level, message, fields and host, newest first. The fields include what the framework adds in the app's own log: the request's id, the command, job or task it came from, and your log context. Search covers the message and the fields, so a request id from a customer's screenshot finds its lines. Filters pick a level and a span of days.

Records come from the web server and from the queue workers. With several servers, each writes its own, and a **Host** column, hidden until you show it, names the machine.

## What it does not change

The plugin sees every record through Laravel for Go's log handler hook and passes each one on. Your `stderr` and `daily` channels log exactly as before.

Logging never waits for the database. Records go into a buffer in memory, and each `serve` and `queue:work` process writes them every 2 seconds, and once more when it stops.

And a database that is down does not fill the log with errors about itself. A write that fails is dropped, not retried, and the app's own log hears of it once, until one goes well again.

## Options

By default the viewer keeps warnings and errors for 14 days. Both can change:

```go
logs.New().
    Level(slog.LevelInfo).
    Keep(30 * 24 * time.Hour)
```

`slog.LevelInfo` keeps info lines too, and many more rows. A daily scheduled task deletes what is older than the keep time, so the scheduler must run.

## Who may read them

Logs may hold personal data, and secrets that slipped into a message. Without roles and without `Can`, everyone the panel lets in reads them, exports included. If your panel has users who do not debug the app, say who may:

```go
logs.New().Can(func(r *web.Request) error {
    return auth.Allow(models.CurrentUser(r).IsAdmin)
})
```

With the panel's roles on, the list is in the role matrix and closed to a role until you tick it.

Who changed which record is a different log, the panel's own activity log. The plugin's page in the docs is [Log viewer](../../docs/log-viewer/).
