import { useBeforeLeave, useIsRouting } from '@solidjs/router';
import { flush } from 'solid-js';

/** Longest the page stays frozen waiting for the next route to render. */
const MAX_WAIT_MS = 1500;

// Not requestAnimationFrame: the browser suspends rendering (and rAF) while the
// transition's update callback runs, so awaiting a frame there stalls for seconds.
const tick = () => new Promise<void>((r) => setTimeout(r, 16));

/**
 * Pages that may stop the user from leaving (unsaved changes) register here. While one
 * says it would block, navigations skip the view transition: the confirm dialog must
 * not open inside a frozen frame, and a blocked navigation has nothing to animate.
 */
const leaveBlockers = new Set<() => boolean>();
export function registerLeaveBlocker(blocks: () => boolean) {
  leaveBlockers.add(blocks);
  return () => void leaveBlockers.delete(blocks);
}

/**
 * Wraps in-app navigations to another path in `document.startViewTransition`, so
 * elements sharing a `view-transition-name` (cover, title) morph between pages.
 * Skipped without browser support, with reduced motion, for history steps, for
 * search-param-only changes (the header search writes them while typing) and while
 * a leave blocker is active. Call once, inside the router.
 */
export function useViewTransitions() {
  const isRouting = useIsRouting();
  let retrying = false;

  useBeforeLeave((e) => {
    if (retrying || e.defaultPrevented || typeof e.to !== 'string') return;
    if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    if ([...leaveBlockers].some((blocks) => blocks())) return;
    const target = new URL(e.to, location.href).pathname;
    if (target === location.pathname) return;

    e.preventDefault();
    document.startViewTransition(async () => {
      retrying = true;
      try {
        e.retry(true);
      } finally {
        retrying = false;
      }
      // The new page is in the DOM once the URL points at it and the router has
      // nothing pending. Reads lag writes in Solid 2, so flush before each check.
      const start = performance.now();
      do {
        flush();
        await tick();
        flush();
      } while ((location.pathname !== target || isRouting()) && performance.now() - start < MAX_WAIT_MS);
    });
  });
}

/** Shared `view-transition-name`s, one per film, so list card and detail page match. */
export const vtName = {
  cover: (id: number) => `film-cover-${id}`,
  title: (id: number) => `film-title-${id}`,
};
