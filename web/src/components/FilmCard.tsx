import { Show } from 'solid-js';
import { Badge } from '~/components/ui/badge';
import { Button } from '~/components/ui/button';
import { type Film, TYPE_LABELS } from '~/lib/api';
import { vtName } from '~/lib/viewTransition';
import { paths } from '~/router';

export function year(date: string | null) {
  return date ? date.slice(0, 4) : null;
}

export default function FilmCard(props: { film: Film; onToggleSeen: (film: Film) => void }) {
  return (
    <article class="group relative flex flex-col overflow-hidden rounded-xl border bg-card text-card-foreground transition-shadow hover:shadow-md">
      <a href={paths.films(props.film.slug)} class="block aspect-[2/3] bg-muted" aria-label={props.film.name}>
        <Show
          when={props.film.thumbnailUrl}
          fallback={
            <div class="flex size-full select-text items-center justify-center p-4 text-center text-lg font-semibold text-muted-foreground">
              {props.film.name}
            </div>
          }
        >
          {(src) => <img src={src()} alt="" loading="lazy" class="size-full object-cover" style={{ 'view-transition-name': vtName.cover(props.film.id) }} />}
        </Show>
      </a>
      <div class="flex flex-1 flex-col gap-2 p-3">
        <a href={paths.films(props.film.slug)} class="line-clamp-2 select-text font-medium leading-snug hover:underline" style={{ 'view-transition-name': vtName.title(props.film.id) }}>
          {props.film.name}
        </a>
        <div class="mt-auto flex flex-wrap items-center gap-1.5">
          <Badge variant="secondary">{TYPE_LABELS[props.film.type]}</Badge>
          <Show when={props.film.inLibrary}>
            <Badge variant="outline" title="In libreria">📚</Badge>
          </Show>
          <Show when={year(props.film.releaseDate)}>
            {(y) => <span class="text-xs text-muted-foreground">{y()}</span>}
          </Show>
        </div>
        {/* Own full-width row: beside the badges it was clipped on narrow cards. */}
        <Button
          class="w-full"
          size="sm"
          variant={props.film.seen ? 'secondary' : 'outline'}
          aria-pressed={props.film.seen ? "true" : "false"}
          onClick={() => props.onToggleSeen(props.film)}
        >
          {props.film.seen ? 'Visto ✓' : 'Da vedere'}
        </Button>
      </div>
    </article>
  );
}
