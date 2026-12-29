# Testing your panel

The panel's screens read and write through a JSON API under `/admin/api`. A test that asks the same addresses proves what a user can see and do, without a browser. [Quick start](../quick-start/#5-tests) has a first test file, whole; this page is the rest: the addresses, what they answer and what is worth asking.

The addresses are for the panel's own screens and for your tests. A later release may change them, so give another program routes of its own.

## The addresses

| Address | What it answers |
| --- | --- |
| `GET /admin/api/schema` | What this user has in the menu: `resources` with their `table`, `form`, `actions` and `can`, and `pages` |
| `GET /admin/api/r/{resource}` | A page of the list: `data`, `total`, `labels` and `summary` |
| `GET /admin/api/r/{resource}/counts` | How many records the list and its tabs hold: `all`, `tabs` by name, `trash` |
| `GET /admin/api/r/{resource}/export` | The list as CSV, or as Excel with `?format=xlsx` |
| `GET /admin/api/view/{resource}/{id}` | The record's page: `data`, `labels` and `columns` |
| `GET /admin/api/r/{resource}/{id}` | What the edit form opens with |
| `POST /admin/api/r/{resource}` | Creates a record; answers 201 and its `id` |
| `PATCH /admin/api/r/{resource}/{id}` | Saves the fields you send |
| `DELETE /admin/api/r/{resource}/{id}` | Deletes it, or moves it to the trash |
| `POST /admin/api/r/{resource}/actions/{action}` | Runs an action: `ids`, and what its form asks under `values`. The panel's own are `delete`, `restore` and `force_delete`, the last two for the trash |
| `GET /admin/api/r/{resource}/options/{field}` | What a `BelongsTo` picker offers for `?q=` |
| `GET /admin/api/search` | The search over all resources, for `?q=` of two letters or more |
| `GET /admin/api/widgets` | The dashboard's widgets |
| `GET /admin/api/pages/{page}` | A page of your own: its `blocks` |
| `POST /admin/api/pages/{page}/forms/{form}` | Runs a page's form: its fields, not wrapped in `values` |
| `GET /admin/api/activity` | The activity log this user may read |

A list takes `search`, `sort` (`-created_at` for descending), `page`, `per_page`, `tab`, `trashed=1` and filters: `filter[city]=Ankara`, `filter[created_at][from]=2027-01-01`, `filter[price][min]=10`. A filter it does not know is left out without an error, so check a `total` that the filter changes.

## What they answer

| Status | When |
| --- | --- |
| 401 | Nobody is signed in, the user still owes a two-factor code, or the panel's idle time ran out |
| 403 | `CanAccess`, `Can` or a page's `Can` refused, with the message of your `auth.Deny` |
| 404 | No such record, or one outside the resource's `Query` |
| 409 | Someone else saved the record first; or a step of two-factor sign-in came out of turn, such as turning on what is on |
| 422 | A rule was broken: `errors.name.0.rule` is `required`. A delete that other records stop, or an action that refuses, has a `message` and no `errors` |
| 429 | Too many requests, see below |

A widget or a page's block whose function fails does not fail the answer. It carries `"failed": true`, and the error is in the log.

## Ask both ways

A test that only checks what is refused also passes when everything is. Ask for each role what it must not see **and** what it must:

```go
func TestEditorsSeeTheirOwnCompanies(t *testing.T) {
	client := tests.New(t)
	ada, bob := client.Create(factories.User), client.Create(factories.User)
	hers := client.Create(factories.Company, func(c *models.Company) { c.OwnerID = ada.ID })
	his := client.Create(factories.Company, func(c *models.Company) { c.OwnerID = bob.ID })

	as := client.ActingAs(&ada)
	as.GetJSON("/admin/api/r/companies").AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", hers.ID)
	as.GetJSON(fmt.Sprintf("/admin/api/view/companies/%d", his.ID)).AssertNotFound()
}
```

A value you hide with `VisibleTo` is worth looking for everywhere it could show: the list, the record's page, the export, the search, a page of your own and the activity log.

## Limits

The API counts requests per user and address, as it does for a person: 60 a minute for the dashboard and pages, 120 for searching and for the activity log, 10 each for exports and imports. A test that asks more often gets a 429. Let the time pass with `client.Travel(time.Minute)` before the next one.
