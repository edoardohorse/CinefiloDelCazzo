import { useBeforeLeave, useIsRouting } from '@solidjs/router';

/** Longest the page stays frozen waiting for the next route to render. */
const MAX_WAIT_MS = 1500;

// Not requestAnimationFrame: the browser suspends rendering (and rAF) while the
// transition's update callback runs, so awaiting a frame there stalls for seconds.
const tick = () => new Promise<void>((r) => setTimeout(r, 16));

/**
 * Wraps in-app navigations to another path in `document.startViewTransition`, so
 * elements sharing a `view-transition-name` (cover, title) morph between pages.
 * Skipped without browser support, with reduced motion, for history steps and for
 * search-param-only changes (the header search writes them while typing).
 * Call once, inside the router.
 */
export function useViewTransitions() {
  const isRouting = useIsRouting();
  let retrying = false;

  useBeforeLeave((e) => {
    if (retrying || e.defaultPrevented || typeof e.to !== 'string') return;
    if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const to = new URL(e.to, location.href);
    if (to.pathname === location.pathname) return;

    e.preventDefault();
    document.startViewTransition(async () => {
      retrying = true;
      try {
        // Not forced: the other leave guards (unsaved changes) still run.
        e.retry();
      } finally {
        retrying = false;
      }
      const start = performance.now();
      await tick();
      while (isRouting() && performance.now() - start < MAX_WAIT_MS) await tick();
    });
  });
}

/** Shared `view-transition-name`s, one per film, so list card and detail page match. */
export const vtName = {
  cover: (id: number) => `film-cover-${id}`,
  title: (id: number) => `film-title-${id}`,
};
