import { Title } from '@solidjs/meta';
import { useSearchParams } from '@solidjs/router';
import { createMemo, createSignal, For, isPending, Show } from 'solid-js';
import { Button } from '~/components/ui/button';
import { toast } from '~/components/ui/toast';
import { errorMessage, type Film, type FilmType, getFilms, reorderQueue, setSeen, TYPE_LABELS } from '~/lib/api';
import { move } from '~/lib/move';
import { paths } from '~/router';

const TYPES: FilmType[] = ['film', 'series', 'anime'];

export default function Queue() {
  // The active tab lives in the URL (?type=series) so links and Back keep it; film is the default.
  const [search, setSearch] = useSearchParams();
  const active = (): FilmType => TYPES.find((t) => t === search.type) ?? 'film';
  // Sorted by queue_pos (unordered ones last, oldest first), so grouping keeps the order.
  const films = createMemo(() => getFilms('queue', 'asc'));
  const server = () => {
    const groups: Record<FilmType, Film[]> = { film: [], series: [], anime: [] };
    for (const f of films()) if (!f.seen) groups[f.type].push(f);
    return groups;
  };
  // Local copy for instant feedback; it follows the server again after each save.
  const [groups, setGroups] = createSignal<Record<FilmType, Film[]>>(server);
  const [dragging, setDragging] = createSignal<{ type: FilmType; index: number } | null>(null);

  async function save(type: FilmType, list: Film[]) {
    setGroups((g) => ({ ...g, [type]: list }));
    try {
      await reorderQueue(
        type,
        list.map((f) => f.id),
      );
    } catch (err) {
      setGroups(server());
      toast.error("Impossibile salvare l'ordine", { description: errorMessage(err) });
    }
  }

  function moveTo(type: FilmType, from: number, to: number) {
    const list = groups()[type];
    const next = move(list, from, to);
    if (next !== list) void save(type, next);
  }

  async function markSeen(film: Film) {
    try {
      await setSeen(film.id, true);
    } catch (err) {
      toast.error('Impossibile aggiornare il film', { description: errorMessage(err) });
    }
  }

  return (
    <main class="mx-auto flex w-full max-w-4xl flex-col gap-8 px-4 py-8">
      <Title>Da vedere · CinefiloDelCazzo</Title>
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">Da vedere</h1>
        <p class="text-sm text-muted-foreground">Trascina i titoli o usa le frecce per scegliere cosa vedere prima.</p>
      </div>

      <div role="tablist" aria-label="Tipo" class="flex gap-1 rounded-xl bg-muted p-1">
        <For each={TYPES}>
          {(type) => (
            <button
              type="button"
              role="tab"
              id={`tab-${type}`}
              aria-selected={active() === type ? 'true' : 'false'}
              aria-controls={`panel-${type}`}
              class={[
                'flex-1 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors',
                active() === type ? 'bg-background shadow-sm' : 'text-muted-foreground hover:text-foreground',
              ]}
              onClick={() => setSearch({ type: type === 'film' ? undefined : type })}
            >
              {TYPE_LABELS[type]} <span class="tabular-nums text-muted-foreground">({groups()[type].length})</span>
            </button>
          )}
        </For>
      </div>

      <div class={['transition-opacity', { 'opacity-60': isPending(() => films()) }]}>
        <Show when={active()} keyed>
          {(type) => (
            <section id={`panel-${type}`} role="tabpanel" aria-labelledby={`tab-${type}`} class="grid gap-3">
              <Show
                when={groups()[type].length > 0}
                fallback={<p class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">Niente da vedere.</p>}
              >
                <ol class="grid gap-2">
                  <For each={groups()[type]}>
                    {(film, i) => (
                      <li
                        draggable="true"
                        class={[
                          'flex items-center gap-3 rounded-xl border bg-card p-2 pe-3',
                          { 'opacity-40': dragging()?.type === type && dragging()?.index === i() },
                        ]}
                        onDragStart={(e) => {
                          e.dataTransfer?.setData('text/plain', String(film.id));
                          setDragging({ type, index: i() });
                        }}
                        onDragOver={(e) => {
                          // Only accept drops from the same section.
                          if (dragging()?.type === type) e.preventDefault();
                        }}
                        onDrop={(e) => {
                          e.preventDefault();
                          const from = dragging();
                          setDragging(null);
                          if (from && from.type === type) moveTo(type, from.index, i());
                        }}
                        onDragEnd={() => setDragging(null)}
                      >
                        <span class="cursor-grab select-none px-1 text-muted-foreground" aria-hidden="true">
                          ⋮⋮
                        </span>
                        <span class="w-6 text-end text-sm tabular-nums text-muted-foreground">{i() + 1}</span>
                        <div class="h-14 w-10 shrink-0 overflow-hidden rounded bg-muted">
                          <Show when={film.thumbnailUrl}>
                            {(src) => <img src={src()} alt="" class="size-full object-cover" loading="lazy" />}
                          </Show>
                        </div>
                        <a href={paths.films(film.slug)} class="me-auto line-clamp-2 select-text font-medium hover:underline">
                          {film.name}
                        </a>
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Sposta su ${film.name}`}
                          disabled={i() === 0}
                          onClick={() => moveTo(type, i(), i() - 1)}
                        >
                          ↑
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Sposta giù ${film.name}`}
                          disabled={i() === groups()[type].length - 1}
                          onClick={() => moveTo(type, i(), i() + 1)}
                        >
                          ↓
                        </Button>
                        <Button variant="outline" size="sm" onClick={() => markSeen(film)}>
                          Visto
                        </Button>
                      </li>
                    )}
                  </For>
                </ol>
              </Show>
            </section>
          )}
        </Show>
      </div>
    </main>
  );
}
