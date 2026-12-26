// Every answer writes the session cookie. When a write gives the browser
// another session, as signing in as another user and going back do, the
// answer to a read asked before it would write the old one back, and the next
// page is the sign-in page. So such reads are dropped and asked again with
// the new cookie; who waits for one notices nothing.
let reads = new AbortController();
let changing: Promise<unknown> | undefined;

// askAgain drops the reads under way, and each asks again.
export function askAgain(): void {
    reads.abort();
    reads = new AbortController();
}

// read asks until an answer comes that was not dropped.
export async function read<T>(ask: (signal: AbortSignal) => Promise<T>): Promise<T> {
    for (;;) {
        await changing;
        const { signal } = reads;
        try {
            return await ask(signal);
        } catch (err) {
            if (!signal.aborted) throw err;
        }
    }
}

// changeSession runs a write that gives the browser another session, with no
// read beside it.
export function changeSession<T>(write: () => Promise<T>): Promise<T> {
    askAgain();
    const answer = write();
    const done = () => (changing = undefined);
    changing = answer.then(done, done);
    return answer;
}
