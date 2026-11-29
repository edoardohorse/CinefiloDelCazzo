import { describe, expect, test } from 'vitest';
import { formSnapshot } from './dirty';

function form(entries: [string, string | File][]) {
  const f = new FormData();
  for (const [k, v] of entries) f.append(k, v);
  return f;
}

describe('formSnapshot', () => {
  test('changes when a field changes', () => {
    const before = formSnapshot(form([['name', 'Dune']]));
    expect(formSnapshot(form([['name', 'Dune']]))).toBe(before);
    expect(formSnapshot(form([['name', 'Dune 2']]))).not.toBe(before);
  });

  test('ignores the order of repeated fields', () => {
    const a = formSnapshot(form([['platforms', 'Netflix'], ['platforms', 'NOW']]));
    const b = formSnapshot(form([['platforms', 'NOW'], ['platforms', 'Netflix']]));
    expect(a).toBe(b);
  });

  test('sees a newly chosen file and extra state', () => {
    const empty = formSnapshot(form([['thumbnail', new File([], '')]]));
    expect(formSnapshot(form([['thumbnail', new File(['x'], 'a.png')]]))).not.toBe(empty);
    expect(formSnapshot(form([]), { removed: true })).not.toBe(formSnapshot(form([]), { removed: false }));
  });
});
