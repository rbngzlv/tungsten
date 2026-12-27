---
date: 2026-12-28
topics: Accessibility, JavaScript, React
search-title: Skip links, focus and page titles in a single-page app
description: What a single-page app takes from keyboard and screen reader users: skip links, focus after a page change, titles and row labels, with tests for them.
image: tab-presses
image-alt: Past the menu: before, 22 presses of the Tab key; after the fix, one press of Tab and one of Enter
caption: Getting past the menu, before and after.
lead: The mouse hid it. So did a green test suite. What broke for keyboard and screen reader users, and the small fixes.
---

# My Admin Panel Took 22 Tab Presses to Reach the Content

Until 22 December, this is what a list in my admin panel was like without a mouse. The first press of Tab landed in the menu. So did the second. It took 22 presses to get past the menu, on every page, every time.

With a mouse you never notice. The browser tests did not notice either, because they click. The small pages were run in Edge, and the rest comes from my project's repository.

The panel is [Tungsten](https://github.com/tungstengo/tungsten), an open-source admin panel for Laravel for Go. Tungsten is in public alpha, and Laravel for Go is in beta. The interface is a single-page app in React, but almost nothing below is about React. It is about what a browser does for you on a normal page, and what you have to do yourself once you take that away.

## 22 presses become two

The fix for the menu is old and small: a link that is the first thing on the page, invisible until Tab reaches it.

```typescript
<a
    href="#content"
    onClick={(e) => {
        e.preventDefault();
        (content.current?.querySelector('h1') ?? content.current)?.focus();
    }}
    className="sr-only focus:not-sr-only focus:fixed ..."
>
    {t.skipToContent}
</a>
```

Press Tab, and "Skip to content" appears. Press Enter, and you are at the title of the page. The next Tab is the search box of the list.

One detail is easy to miss. A heading does not take the focus by itself. It needs `tabindex="-1"`, which means "not a stop for Tab, but a script may put the focus here". Without it, `focus()` does nothing, and it does not complain.

## The page changed, and nobody said so

This one I find more interesting, because it comes with every single-page app that does not deal with it.

On a normal website, a click on a link loads a page. The tab gets a new title, and a screen reader starts to read the new page. In a single-page app a script swaps some elements and changes the address. Here is a very small one:

```xml
<!doctype html>
<title>Shop</title>
<nav><a href="#list">Products</a></nav>
<main></main>
<script>
const main = document.querySelector('main')
const pages = {
  list: '<h1>Products</h1><a href="#teapot">Teapot</a>',
  teapot: '<h1>Teapot</h1><a href="#list">All products</a>',
}
function show() {
  main.innerHTML = pages[location.hash.slice(1)] ?? pages.list
}
show()
addEventListener('hashchange', () => {
  show()
  console.log(document.activeElement.tagName, '|', document.title)
})
</script>
```

Tab to "Teapot", press Enter, and look at the console:

```out
BODY | Shop
```

The link you pressed is gone, together with the old page. The focus was on it, so now it is on nothing, which the browser calls `BODY`. The title of the tab still says "Shop". On the screen a new page has appeared. For someone who listens to the page, nothing has happened.

To be fair to the browser: Edge remembers where the link was, and the next Tab went to the right place. But you have to press Tab to find out that you are somewhere else.

Four lines after `show()` fix it:

```javascript
const title = main.querySelector('h1')
document.title = title.textContent + ' · Shop'
title.tabIndex = -1
title.focus()
```

```out
H1 | Teapot · Shop
```

Now the focus is on the heading of the new page, so that is what a screen reader has to read, and Tab goes on from there.

## When not to move the focus

In a real app, those four lines are too eager. The panel moves the focus only when the page really changes, and there are three cases where it leaves it alone:

- **On the first load.** The browser announces that page itself.
- **When only the search changes.** Typing in the search box of a list changes the address too. If that counted as a new page, the focus would jump out of the box while you type. So the panel compares the path and ignores the rest.
- **When the user is already ahead.** If a page takes a moment to load and the user has moved on into it, or into a dialog, pulling them back to the title is rude.

This is the function that decided, as the fix left it:

```typescript
export function arrive(title: HTMLElement | null) {
    if (left === undefined) return;
    const now = document.activeElement;
    const busy = now !== left && now?.closest('main, dialog[open], [role=dialog]');
    left = undefined;
    if (!busy) title?.focus({ preventScroll: true });
}
```

`left` is whatever had the focus at the moment the panel moved. If the focus has not gone into the page or a dialog since, the title takes it. It has learned one more case since then: after Back from a record, the focus goes to that record's row in the list, not to the title.

## The same button, 25 times

A list shows 25 records. Each row has a checkbox and a menu, and they were called "Select row" and "Row actions". On the screen that is fine, because you see which row they are in. Read out one after another, it is the same two names 25 times.

They now say whose they are: "Row actions: Harbour Market".

A cell that can be edited in place had the opposite problem. It was a button with the label "Edit City", and that label replaced what the button showed. You could hear that there was a city to edit, but not which one. The button now points at two things, its value and then its label, and reads as "Lisbon Edit City":

```typescript
<button id={id} aria-label="Edit City" aria-labelledby={`${id}-value ${id}`}>
    <span id={`${id}-value`}>Lisbon</span>
</button>
```

An element may name itself in `aria-labelledby`. It looks odd, it is allowed, and it is just what you want here.

Two more things were visible and silent. A sorted column showed an arrow but did not say how it was sorted, which is what `aria-sort` is for. And when a search changed the number of records above the list, only the screen knew. That line has `role="status"` now, so a change in it is read out.

## My tests had been telling me

The filters of a list opened a small list of options. Each option was a list item with a button inside. That makes every option a stop for Tab, the arrow keys did nothing, and after picking one, the button you had pressed was gone and the focus with it.

This is how the tests picked a city:

```typescript
await page.getByRole('option', { name: 'Berlin' }).getByRole('button').click();
```

Find the option, then find the button inside the option. The line says out loud that the markup is odd. The test was green, so nobody read it that way.

Now an option is one element. The focus stays on the list, or in the search box above it, and `aria-activedescendant` names the option the arrows are on. Enter picks it, and the focus goes back to the filter it came from. The test got shorter:

```typescript
await page.getByRole('option', { name: 'Berlin' }).click();
```

## One that had nothing to do with the keyboard

While checking the colours I also found this. When rows are selected, a bar appears with a red "Delete" in it. The bar is dark in light mode and light in dark mode. The red was one fixed, pale red, chosen for the dark bar.

In light mode the contrast was 9 to 1. In dark mode it was pale red on almost white, at 1.6 to 1. The accessibility guidelines (WCAG) ask for 4.5 for normal text. If you pick a colour for a surface that changes sides, the colour has to change sides too.

## Tests that use the keyboard

The tests for all this press keys instead of clicking, and ask where the focus is:

```typescript
test('the menu can be skipped', async ({ page }) => {
    await page.goto('r/companies');
    await expect(rows(page).first()).toBeVisible();
    await page.keyboard.press('Tab');
    const skip = page.getByRole('link', { name: 'Skip to content' });
    await expect(skip).toBeFocused();
    expect((await skip.boundingBox())!.width).toBeGreaterThan(80);
    await page.keyboard.press('Enter');
    await expect(page.getByRole('heading', { name: 'Companies', level: 1 })).toBeFocused();
    await page.keyboard.press('Tab');
    await expect(page.getByRole('main').getByRole('searchbox')).toBeFocused();
});
```

The line with the width is there because a skip link that never becomes visible would pass everything else.

These tests hold the names and the focus in place. They do not tell you whether the panel is pleasant to use with a screen reader. Only a person who uses one can tell you that, and if you are one and try it, I would like to hear what is still wrong.

## Five minutes on your own app

- Load a page and press Tab until you are in the content. Count.
- Follow a link with Enter, then type `document.activeElement` in the console. If it says `body`, you have the bug above.
- Look at the browser tab. Does it name the page you are on?
- Open a dropdown with the keyboard, pick something, and see where the focus is afterwards.
- Read the labels of the buttons in one table, one after another, without looking at the rows.

None of this needed a library or a redesign. It needed someone to put the mouse away. The tests are in [`a11y.spec.ts`](https://github.com/tungstengo/tungsten/blob/main/admin/ui/e2e/a11y.spec.ts), the focus code is in [`router.ts`](https://github.com/tungstengo/tungsten/blob/main/admin/ui/src/router.ts), and the fixes are in `v0.1.0-alpha.37` and later.
