import { createEffect, createSignal, For } from 'solid-js';
import { extractPalette, type RGB, rgb } from '~/lib/palette';

/** Where each colour blob sits (percent of the viewport) and how large it is. */
const BLOBS = [
  { x: 15, y: 10, size: 70 },
  { x: 85, y: 25, size: 60 },
  { x: 50, y: 85, size: 75 },
];

/**
 * Full-page blurred colour wash built from the cover's dominant colours, behind the content.
 * Fades in once the colours are read; without a cover it renders nothing visible.
 */
export default function CoverBackdrop(props: { src: string | null | undefined }) {
  const [colors, setColors] = createSignal<RGB[]>([]);

  createEffect(
    () => props.src,
    (src) => {
      if (!src) {
        setColors([]);
        return;
      }
      let alive = true;
      void extractPalette(src).then((c) => alive && setColors(c));
      // A newer cover (or unmount) wins over a palette still being read.
      return () => {
        alive = false;
      };
    },
  );

  // Diagonal wash through every colour: covers the whole page, no neutral gaps.
  const wash = () => {
    const c = colors();
    return c.length === 1 ? rgb(c[0]) : `linear-gradient(135deg, ${c.map((x) => rgb(x)).join(', ')})`;
  };

  return (
    <div
      aria-hidden="true"
      class={[
        'pointer-events-none fixed inset-0 -z-10 overflow-hidden transition-opacity duration-700',
        colors().length ? 'opacity-100' : 'opacity-0',
      ]}
    >
      {/* In dark mode the colours are dimmed, so the page stays dark (only tinted). */}
      <div class="absolute inset-0 dark:brightness-50 dark:saturate-75">
        <div class="absolute inset-0" style={{ background: wash() }} />
        <For each={colors()}>
          {(color, i) => {
            const blob = BLOBS[i() % BLOBS.length];
            return (
              <div
                class="absolute rounded-full blur-3xl"
                style={{
                  left: `${blob.x - blob.size / 2}vw`,
                  top: `${blob.y - blob.size / 2}vh`,
                  width: `${blob.size}vw`,
                  height: `${blob.size}vw`,
                  background: `radial-gradient(circle, ${rgb(color)} 0%, ${rgb(color, 0)} 70%)`,
                }}
              />
            );
          }}
        </For>
      </div>
      {/* Veil in the theme's background colour: keeps text readable on any palette. */}
      <div class="absolute inset-0 bg-background/40 dark:bg-background/60" />
    </div>
  );
}
