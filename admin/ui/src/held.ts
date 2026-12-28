import { useState } from 'react';

// useHeld is the answer a form shows: the newest one, until the user changes
// something, and from then on the one they started from. A newer one may
// arrive while they type, and a form that took it would begin again and lose
// what they typed. What someone else saved meanwhile is told on saving.
export function useHeld<T>(latest: T) {
    const [typed, setTyped] = useState(false);
    const [held, setHeld] = useState(latest);
    if (!typed && held !== latest) setHeld(latest);
    return { data: typed ? held : latest, typed, setTyped };
}
