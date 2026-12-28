---
date: 2026-12-28
topics: Go, Laravel for Go, Calendar
search-title: A calendar for Laravel Go: records by month and week
description: Show reservations, appointments or deliveries of a Laravel for Go app on a calendar by month, by week or as a list, with each user seeing only their own.
image: records-calendar
image-alt: A hotel's stays in December by month: guests' names on each day, coloured by status, with how many more each day holds
caption: The hotel example's stays by month.
lead: Anything with a date reads better on a calendar than in a table. One call per resource puts it there, by month, week or list.
---

# A Calendar for Laravel Go: Records by Month and Week

A table of reservations answers "what is the status of booking 4812". It does not answer "how full are we next weekend". That question wants days across and guests down, which is a calendar.

This post puts the records of a Laravel for Go app on one, with the calendar plugin of [Tungsten](https://github.com/tungstengo/tungsten), the admin panel I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta.

## Install it

In an app that already has the panel ([the tutorial](../laravel-go-admin-panel-tutorial/) sets one up):

```shell
go get github.com/tungstengo/tungsten/plugins/calendar
```

```go
c.Plugins = []admin.Plugin{
    calendar.New().
        Show("reservations", "arrival").Until("departure").Title("guest_id").
        Tone("status", map[string]string{"confirmed": "accent", "cancelled": "danger"}),
}
```

A **Calendar** page joins the menu. There is no migration and no new table: the calendar reads the records you already have.

## Four calls

- **Show(resource, column)** puts a resource's records on the day of a date or date-time column. Call it again for another resource, such as deliveries next to appointments.
- **Until(column)** gives an end column. A record then covers every day from its start to its end, as a hotel stay does. Without it a record takes one day.
- **Title(column)** is the text on the calendar. It reads as in the list: a guest's name rather than an id.
- **Tone(column, map)** colours each record by a column's value, in the panel's tones, so it follows the user's theme and dark mode.

## Three views

The month shows up to three records a day and how many more. A click on "more" opens that week, and the week shows every record of its days. The list, which is where a phone starts, writes each record once with the days it covers. A date-time stands on its day in the user's own time zone, and each record links to its own page.

## Nobody sees more than their list shows

A calendar is a second door to the same records, and second doors are where permissions leak. This one reads records the same way the resource's list does. So the resource's own rules, the panel's roles, tenancy and hidden columns all apply. In the hotel example, a house manager sees only their own house's stays.

A resource the user may not view is left out. A day offers a new record only to a user who may create one.

## Mistakes stop the app early

A column name that does not exist, a resource the panel does not have, a tone outside the five: each stops the app at startup and says which option to fix. You find out when you deploy, not when someone opens the page in March.

One limit to know: at most 1000 records of each resource are read for the days on screen, and past that the calendar says so.

The plugin's page in the docs is [Calendar](../../docs/calendar/), and [the hotel example](https://hotel.tungstengo.com) has it running on four houses.
