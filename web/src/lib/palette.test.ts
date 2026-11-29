import { describe, expect, test } from 'vitest';
import { dominantColors, type RGB } from './palette';

/** RGBA pixel data: each [colour, how many pixels]. */
function pixels(...parts: [RGB, number, number?][]) {
  const out: number[] = [];
  for (const [[r, g, b], n, a = 255] of parts) for (let i = 0; i < n; i++) out.push(r, g, b, a);
  return new Uint8ClampedArray(out);
}

describe('dominantColors', () => {
  test('orders colours by how much of the image they cover', () => {
    const red: RGB = [200, 30, 30];
    const blue: RGB = [30, 40, 200];
    expect(dominantColors(pixels([blue, 10], [red, 30]), 2)).toEqual([red, blue]);
  });

  test('prefers saturated colours over large black or white areas', () => {
    const orange: RGB = [230, 120, 20];
    const [first] = dominantColors(pixels([[0, 0, 0], 60], [[255, 255, 255], 60], [orange, 20]));
    expect(first).toEqual(orange);
  });

  test('skips shades too close to a colour already picked', () => {
    const colors = dominantColors(pixels([[200, 30, 30], 30], [[210, 40, 30], 20], [[30, 160, 60], 10]), 2);
    expect(colors).toEqual([
      [200, 30, 30],
      [30, 160, 60],
    ]);
  });

  test('ignores transparent pixels and empty input', () => {
    expect(dominantColors(pixels([[200, 30, 30], 10, 0]))).toEqual([]);
    expect(dominantColors(new Uint8ClampedArray())).toEqual([]);
  });
});
