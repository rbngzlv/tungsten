// tagsOf reads the stored "a, b" string, a CheckboxList's JSON array, or
// the array the input keeps.
export function tagsOf(value: unknown): string[] {
    if (Array.isArray(value)) return value.map(String);
    if (typeof value !== 'string' || value.trim() === '') return [];
    if (value.trim().startsWith('[')) {
        try {
            const list: unknown = JSON.parse(value);
            if (Array.isArray(list)) return list.map(String);
        } catch {
            // not JSON after all: read it as "a, b"
        }
    }
    return value.split(',').map((s) => s.trim()).filter(Boolean);
}
