import { Title } from '@solidjs/meta';
import { createMemo, createSignal, For, isPending, Show } from 'solid-js';
import { Button } from '~/components/ui/button';
import { toast } from '~/components/ui/toast';
import { errorMessage, type Film, type FilmType, getFilms, reorderQueue, setSeen, TYPE_LABELS } from '~/lib/api';
import { move } from '~/lib/move';
import { paths } from '~/router';

const TYPES: FilmType[] = ['film', 'series', 'anime'];

export default function Queue() {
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

      <div class={['grid gap-8 transition-opacity', { 'opacity-60': isPending(() => films()) }]}>
        <For each={TYPES}>
          {(type) => (
            <section class="grid gap-3">
              <h2 class="text-lg font-medium">
                {TYPE_LABELS[type]} <span class="text-sm text-muted-foreground">({groups()[type].length})</span>
              </h2>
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
                        <a href={paths.films(film.id)} class="me-auto line-clamp-2 select-text font-medium hover:underline">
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
        </For>
      </div>
    </main>
  );
}
