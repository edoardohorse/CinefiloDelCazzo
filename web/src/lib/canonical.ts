import { useNavigate } from '@solidjs/router';
import { createEffect } from 'solid-js';

/**
 * Rewrites the URL to the film's current slug when the page was opened through an
 * old slug or a numeric id (CDC-13), without adding a history entry.
 * `path` builds the canonical URL from the slug.
 */
export function useCanonicalSlug(ref: () => string, slug: () => string, path: (slug: string) => string) {
  const navigate = useNavigate();
  createEffect(
    () => [ref(), slug()] as const,
    ([r, s]) => {
      if (s && r !== s) navigate(path(s), { replace: true });
    },
  );
}
