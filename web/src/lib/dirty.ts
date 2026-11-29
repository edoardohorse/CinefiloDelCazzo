/**
 * Canonical string for a form's state, for "unsaved changes" checks: equal strings mean
 * nothing to save. Entries are sorted, so toggling a repeated field (platforms) off and
 * back on counts as unchanged; files compare by name and size.
 */
export function formSnapshot(form: FormData, extra: Record<string, unknown> = {}): string {
  const entries = [...form].map(([key, value]): [string, string] => [
    key,
    typeof value === 'string' ? value : `${value.name}:${value.size}`,
  ]);
  entries.sort(([ka, va], [kb, vb]) => (ka === kb ? (va < vb ? -1 : va > vb ? 1 : 0) : ka < kb ? -1 : 1));
  return JSON.stringify({ entries, extra });
}
