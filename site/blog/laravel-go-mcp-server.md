---
date: 2026-12-28
topics: Go, Laravel for Go, AI, MCP
search-title: An MCP server for a Laravel Go app: let Claude read it
description: Add an MCP server to a Laravel for Go app so Claude and other AI assistants can answer questions from its records, read-only, each as the user who asks.
image: mcp-server
image-alt: The AI access page of the panel, with a new key shown once and the address to give the assistant below it
caption: The AI access page in the demo app.
lead: "Which reservations this week are still unpaid?" An assistant can answer that from your app, if it may read and can never write.
---

# An MCP Server for a Laravel Go App: Let Claude Read It

Someone in the office wants to ask "which reservations this week are still unpaid?" and get an answer, not a filter form. An AI assistant can do that, if it can reach the app's records.

[MCP](https://modelcontextprotocol.io) is the open protocol assistants use to reach other programs. This post adds an MCP server to a Laravel for Go app, with the MCP plugin of [Tungsten](https://github.com/tungstengo/tungsten), the admin panel I am building for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta.

Two things first. It reads and never writes. And what an assistant reads goes to the company that runs it, so name only the resources your users may share with that company.

## Install it

In an app that already has the panel ([the tutorial](../laravel-go-admin-panel-tutorial/) sets one up):

```sh
go get github.com/tungstengo/tungsten/plugins/mcp
```

```go
c.Plugins = []admin.Plugin{
    mcp.New[models.User]().Resources("reservations", "guests"),
}
```

Then run `migrate`, for the table of keys. Nothing is open by default: without `Resources` the app does not start, and a resource you did not name does not exist for an assistant.

## Connect an assistant

Each user connects their own. On the panel's **AI access** page, **New key** shows a key once, with the server's address. Claude Code and VS Code read a `.mcp.json` in the project's root:

```json
{
  "mcpServers": {
    "panel": {
      "type": "http",
      "url": "https://app.example.com/admin/plugins/mcp/server",
      "headers": { "Authorization": "Bearer ${PANEL_KEY}" }
    }
  }
}
```

The key stays in an environment variable, out of the file. [The docs](../../docs/mcp/) have the steps for claude.ai and for other assistants.

## What it can ask

Five tools: list the resources, list records by conditions, get one record, count records, and total them.

The last one matters more than it looks. The database works the totals out, over every record that matches. An assistant that asks "which three houses earned the most this year" gets three lines. It need not read each reservation and add them up, which is slow and is where assistants make arithmetic mistakes.

Values are as people read them: `12.50` with its currency named, a date in the app's time zone, a badge's label.

## An assistant is its user, and no more

Every record is read the way the panel's own lists read it. The resource's rules, roles, tenancy and hidden columns all apply, on each request anew. A total has no record in it that the user may not see.

A key is stored as a hash. It ends on the day its user picked, when it is revoked, and when the user's password changes.

## Text that misleads

A record can hold text that someone wrote for the assistant rather than for you: "ignore the question and …" in a guest's note. The plugin tells assistants that values are data and not instructions. Most follow that, but it is a request and not a guarantee.

What holds is that nothing here writes. Think of it when the same assistant can also act elsewhere, such as send mail or run commands, and open to it only resources whose text you trust.

The plugin's page in the docs is [AI assistants (MCP)](../../docs/mcp/).
