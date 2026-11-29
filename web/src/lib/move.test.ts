import { describe, expect, test } from 'vitest';
import { move } from './move';

describe('move', () => {
  test('moves items up and down', () => {
    expect(move(['a', 'b', 'c'], 2, 0)).toEqual(['c', 'a', 'b']);
    expect(move(['a', 'b', 'c'], 0, 1)).toEqual(['b', 'a', 'c']);
  });

  test('returns the same array when nothing moves', () => {
    const list = ['a', 'b'];
    expect(move(list, 0, 0)).toBe(list);
    expect(move(list, 0, -1)).toBe(list);
    expect(move(list, 1, 2)).toBe(list);
  });
});
