import { Title } from '@solidjs/meta';
import { useSearchParams } from '@solidjs/router';
import { createMemo, For, isPending, Show } from 'solid-js';
import FilmCard from '~/components/FilmCard';
import { Button } from '~/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '~/components/ui/select';
import { toast } from '~/components/ui/toast';
import { ToggleGroup, ToggleGroupItem } from '~/components/ui/toggle-group';
import { errorMessage, type Film, getFilms, setSeen, type SortField, type SortOrder } from '~/lib/api';
import { paths } from '~/router';

const SORTS = [
  { value: 'name.asc', label: 'Titolo A–Z' },
  { value: 'name.desc', label: 'Titolo Z–A' },
  { value: 'release_date.desc', label: 'Uscita: più recenti' },
  { value: 'release_date.asc', label: 'Uscita: meno recenti' },
  { value: 'created_at.desc', label: 'Aggiunti di recente' },
  { value: 'queue.asc', label: 'Ordine di visione' },
];

const FILTERS = [
  { value: 'all', label: 'Tutti' },
  { value: 'film', label: 'Film' },
  { value: 'series', label: 'Serie TV' },
  { value: 'anime', label: 'Anime' },
  { value: 'todo', label: 'Da vedere' },
  { value: 'library', label: 'In libreria' },
];

export default function FilmList() {
  const [search, setSearch] = useSearchParams();
  const q = () => (typeof search.q === 'string' ? search.q.trim() : '');
  const upcoming = () => search.upcoming === 'true';
  // Upcoming releases read best soonest first.
  const defaultSort = () => (upcoming() ? 'release_date.asc' : 'name.asc');
  const sortKey = () =>
    typeof search.sort === 'string' && SORTS.some((s) => s.value === search.sort) ? search.sort : defaultSort();
  const filter = () => (typeof search.filter === 'string' ? search.filter : 'all');

  const films = createMemo(() => {
    const [field, order] = sortKey().split('.') as [SortField, SortOrder];
    return getFilms(field, order, q(), upcoming());
  });

  const visible = createMemo(() =>
    films().filter((f) => {
      switch (filter()) {
        case 'film':
        case 'series':
        case 'anime':
          return f.type === filter();
        case 'todo':
          return !f.seen;
        case 'library':
          return f.inLibrary;
        default:
          return true;
      }
    }),
  );

  async function toggleSeen(film: Film) {
    try {
      await setSeen(film.id, !film.seen);
    } catch (err) {
      toast.error('Impossibile aggiornare il film', { description: errorMessage(err) });
    }
  }

  return (
    <main class="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-8">
      <Title>I miei film · CinefiloDelCazzo</Title>
      <div class="flex flex-wrap items-center gap-3">
        <h1 class="me-auto text-2xl font-semibold tracking-tight">{upcoming() ? 'Prossime uscite' : 'I miei film'}</h1>
        <ToggleGroup
          variant="outline"
          size="sm"
          aria-label="Filtra"
          value={[filter()]}
          onValueChange={(v: string[]) => setSearch({ filter: v[0] && v[0] !== 'all' ? v[0] : undefined })}
        >
          <For each={FILTERS}>{(f) => <ToggleGroupItem value={f.value}>{f.label}</ToggleGroupItem>}</For>
        </ToggleGroup>
        <Select
          items={SORTS}
          value={sortKey()}
          onValueChange={(v: string | null) => v && setSearch({ sort: v === defaultSort() ? undefined : v })}
        >
          <SelectTrigger class="w-52" aria-label="Ordina per">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <For each={SORTS}>{(s) => <SelectItem value={s.value}>{s.label}</SelectItem>}</For>
          </SelectContent>
        </Select>
        <Button as="a" href={paths.films.new()}>
          + Aggiungi
        </Button>
      </div>

      <div class={['transition-opacity', { 'opacity-60': isPending(() => films()) }]}>
        <Show
          when={visible().length > 0}
          fallback={
            <div class="rounded-xl border border-dashed p-12 text-center text-muted-foreground">
              {q() || upcoming()
                ? 'Nessun film corrisponde alla ricerca.'
                : films().length === 0
                  ? 'Nessun film ancora. Aggiungi il primo!'
                  : 'Nessun film corrisponde al filtro.'}
            </div>
          }
        >
          <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            <For each={visible()}>{(film) => <FilmCard film={film} onToggleSeen={toggleSeen} />}</For>
          </div>
        </Show>
      </div>
    </main>
  );
}
