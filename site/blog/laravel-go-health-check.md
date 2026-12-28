---
date: 2026-12-28
topics: Go, Laravel for Go, Production
search-title: A health check page for a Laravel Go app
description: A page that checks a Laravel for Go app's database, cache, disk, queue, scheduler and production settings each time it opens, and says what is wrong.
image: system-health
image-alt: The System health page of the panel: checks passing, memory, uptime and goroutines above each check with its status and how long it took
caption: The System health page in the demo app.
lead: /up tells a load balancer that the app started. This page tells a person what works: six checks, each with what it found.
---

# A Health Check Page for a Laravel Go App

Laravel for Go has `/up`. It answers whether the app started, which is what a load balancer needs to know. It does not say whether the cache store is one that your two servers share, or whether the scheduler has run since Tuesday.

Those are questions a person asks, usually while something is already wrong. This post adds a page that answers them: the system health plugin of [Tungsten](https://github.com/tungstengo/tungsten), the admin panel I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta.

## Install it

In an app that already has the panel ([the tutorial](../laravel-go-admin-panel-tutorial/) sets one up):

```shell
go get github.com/tungstengo/tungsten/plugins/health
```

```go
c.Plugins = []admin.Plugin{health.New()}
```

Then `go run . migrate`, for one table that holds the scheduler's heartbeat. The page is in the menu's **System** group.

## Six checks

Every check runs each time the page opens.

- **Database.** It counts the `migrations` table. A query over 200 ms is a warning, an error is a failure.
- **Cache.** It puts a value in the default store, reads it back and forgets it. In production, an `array` or `memory` store is a warning, because servers and processes do not share it.
- **Storage.** It writes a file to the default disk, reads it back and deletes it.
- **Queue.** It checks the default connection and counts the jobs. When the oldest pending job has waited over 10 minutes, that is a warning: a worker is probably not running.
- **Scheduler.** The plugin schedules a task every minute and reads when it last ran. Never, or not for 2 minutes, is a failure: `schedule:run` is not in cron.
- **Production settings.** In production only: `APP_DEBUG` on, or an `APP_URL` without https, is a failure.

Beside them the page shows heap memory, uptime, goroutines and the running build: the Go version, the commit, and the versions of Laravel for Go and of the panel. That last line answers "is the fix deployed?" without a shell.

## An app without a queue

An app that runs no worker or scheduler would see the scheduler check fail for good. Leave those out:

```go
health.New().Skip("queue", "scheduler")
```

A name that is not a check stops the app at startup, so a typing mistake cannot turn a check off without anyone noticing.

## From your own code

`health.Run(ctx)` runs every check and returns the results. Use it for an endpoint a monitoring service calls, a command, or a scheduled task that mails you when one fails.

## Who may see it

With the panel's roles on, the page is the super role's. Without roles, everyone the panel lets in sees it. `Can` narrows it:

```go
health.New().Can(func(r *web.Request) error {
    return auth.Allow(models.CurrentUser(r).IsAdmin)
})
```

The plugin's page in the docs is [System health](../../docs/system-health/). To watch the queue itself, with failed jobs and Retry, see [the queue monitor](../laravel-go-queue-monitor/).
