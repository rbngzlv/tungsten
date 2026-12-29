import type { QueryClient } from '@tanstack/react-query';

// afterWrite is called after every write to a record. A write shows in more
// places than the one it was made in: a list of another resource, a record's
// page, the numbers, the activity, an app's own page. What is on the screen is
// read again at once, the rest when it is next opened.
//
// inPlace is a value changed right in a list. The list shows it already and
// is not read again under the user: the row could move or leave while they
// are still working on it.
//
// gone is a record that was deleted: its own page and form have nothing left
// to read.
export async function afterWrite(queries: QueryClient, { inPlace = false, gone = false } = {}) {
    // No form opens with what was read before the write: it would send the
    // version of then, and the user be told that someone else had saved.
    queries.removeQueries({ queryKey: ['record'], type: 'inactive' });
    const stale = (key: string, onScreenToo = true) =>
        queries.invalidateQueries({ queryKey: [key], refetchType: onScreenToo ? 'active' : 'none' });
    await Promise.all([
        stale('list', !inPlace),
        stale('record', !gone),
        stale('view', !gone),
        stale('dashboard'),
        stale('activity'),
        stale('page'),
    ]);
}
