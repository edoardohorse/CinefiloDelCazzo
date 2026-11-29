export type RGB = [number, number, number];

/** Minimum RGB distance between two picked colours, so the palette is not three shades of one. */
const MIN_DISTANCE = 64;

/**
 * Picks up to `count` dominant colours from RGBA pixel data.
 *
 * Pixels go into 4-bit-per-channel buckets. A bucket scores by its size, boosted by
 * saturation and damped when near black or white (borders, letterboxing, text), so the
 * colours that read as "the poster's colours" win over large neutral areas.
 */
export function dominantColors(data: Uint8ClampedArray, count = 3): RGB[] {
  const buckets = new Map<number, { n: number; r: number; g: number; b: number }>();
  for (let i = 0; i + 3 < data.length; i += 4) {
    if (data[i + 3] < 200) continue;
    const r = data[i];
    const g = data[i + 1];
    const b = data[i + 2];
    const key = ((r >> 4) << 8) | ((g >> 4) << 4) | (b >> 4);
    const bucket = buckets.get(key);
    if (bucket) {
      bucket.n++;
      bucket.r += r;
      bucket.g += g;
      bucket.b += b;
    } else {
      buckets.set(key, { n: 1, r, g, b });
    }
  }

  const scored = [...buckets.values()].map(({ n, r, g, b }) => {
    const color: RGB = [Math.round(r / n), Math.round(g / n), Math.round(b / n)];
    const max = Math.max(...color);
    const min = Math.min(...color);
    const saturation = max === 0 ? 0 : (max - min) / max;
    const light = (max + min) / 2;
    const extreme = light < 24 || light > 232 ? 0.15 : 1;
    return { color, score: n * (0.35 + saturation) * extreme };
  });
  scored.sort((a, b) => b.score - a.score);

  const picked: RGB[] = [];
  for (const { color } of scored) {
    if (picked.every((p) => distance(p, color) >= MIN_DISTANCE)) picked.push(color);
    if (picked.length === count) break;
  }
  return picked;
}

function distance(a: RGB, b: RGB) {
  return Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
}

/** Side of the square the cover is shrunk to before sampling: plenty for a palette. */
const SAMPLE = 40;

/**
 * Loads an image (same origin, so the canvas is not tainted) and returns its dominant
 * colours, or an empty list when it cannot be read.
 */
export async function extractPalette(url: string, count = 3): Promise<RGB[]> {
  const img = new Image();
  img.decoding = 'async';
  img.src = url;
  try {
    await img.decode();
  } catch {
    return [];
  }
  const canvas = document.createElement('canvas');
  canvas.width = SAMPLE;
  canvas.height = SAMPLE;
  const ctx = canvas.getContext('2d', { willReadFrequently: true });
  if (!ctx) return [];
  ctx.drawImage(img, 0, 0, SAMPLE, SAMPLE);
  try {
    return dominantColors(ctx.getImageData(0, 0, SAMPLE, SAMPLE).data, count);
  } catch {
    return [];
  }
}

export const rgb = (c: RGB, alpha = 1) => `rgb(${c[0]} ${c[1]} ${c[2]} / ${alpha})`;
