---
date: 2026-12-28
topics: Go, Laravel for Go, Queues
search-title: A queue monitor for Laravel Go: failed jobs and retries
description: See a Laravel for Go app's queue in its admin panel: jobs waiting, jobs that failed and why, a Retry button, and whether the scheduler still runs.
image: queue-monitor
image-alt: The Queue page of the panel: jobs pending, delayed, running and failed, the scheduler's last run, and jobs and failures per hour
caption: The Queue page in the demo app.
lead: A queue fails quietly. Here is how to see what waits, what failed and whether the scheduler runs at all, in three lines of Go.
---

# A Queue Monitor for Laravel Go: Failed Jobs, Retries and a Scheduler That Stopped

A queue is the part of an app that fails without telling anyone. The page loads, the order is saved, and the email that should follow sits in a table with an error next to it. You find out when a customer writes.

A scheduler is worse. When cron loses its line after a server move, nothing fails. The nightly task simply stops running, and nothing in the app looks different.

Laravel for Go gives you the queue, the workers and the scheduler. This post adds a place to look at them: the queue monitor plugin of [Tungsten](https://github.com/tungstengo/tungsten), the admin panel I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta.

## Install it

In an app that already has the panel:

```shell
go get github.com/tungstengo/tungsten/plugins/queue
```

```go
import queuepanel "github.com/tungstengo/tungsten/plugins/queue"

admin.New(func(c *admin.Config) {
    c.Plugins = []admin.Plugin{queuepanel.New()}
})
```

Then `go run . migrate`. The plugin adds three tables of its own and reads the `failed_jobs` table that a new app's `create_jobs_table` migration makes. A **Queue** group appears in the panel's menu.

No panel yet? [The tutorial](../laravel-go-admin-panel-tutorial/) sets one up first.

## What waits, and what ran

The Queue page shows the default queue's jobs that are pending, delayed and running, and how many jobs ran and failed in each of the last 24 hours. Under that, each job has its number of runs, its failures and its average time.

The counts of finished jobs come from the queue's own `JobProcessed` event, so your workers record them as they go, on any queue driver. A job that is released or retried counts once, when it ends.

The pending, delayed and running numbers come from the driver. The database and Redis drivers can count. With a driver that cannot, the page says so under the number instead of showing a zero that means nothing.

## Jobs that failed, and Retry

**Failed jobs** is a list of every job that failed for good, newest first. The search covers the error and the payload, and the payload holds the job's name and its data. So "the invoice email for order 4812" is one search.

**Retry** puts a job back onto its queue with a fresh attempt count. It works on one row or on many at once, which is what you want after a mail provider was down for an hour. Delete removes a job for good. Failed jobs cannot be created or edited from the panel.

One limit: Laravel Cloud's managed queues keep their failed jobs in the Cloud dashboard, not in this list.

## Is the scheduler alive?

The plugin schedules one task of its own, every minute. The Queue page shows when it last ran. When that says more than two minutes, `schedule:run` is not in cron.

**Scheduled tasks** lists each run of each of your tasks: OK, failed or skipped, with its duration, its schedule and its error, filtered by status and by day. The runs come from the scheduler's `TaskFinished` and `TaskSkipped` events. A daily task deletes runs and hourly counts older than 14 days.

## Who may see it

A failed job's payload may hold personal data: an email address, an order's lines. With the panel's roles on, the two lists are in the role matrix and the Queue page is the super role's. Without roles, everyone the panel lets in sees them. `Can` narrows the whole monitor:

```go
queuepanel.New().Can(func(r *web.Request) error {
    return auth.Allow(models.CurrentUser(r).IsAdmin)
})
```

## What it needs from you

The monitor watches; it does not run anything. The app still needs a worker (`queue:work`) and `schedule:run` every minute. Without them the counts and the heartbeat stay still, which is at least a clear sign of what is missing.

The plugin's page in the docs is [Queue monitor](../../docs/queue-monitor/), and [the full demo](https://full.tungstengo.com/admin) has it running: sign in as admin@example.com with the password `password`.
