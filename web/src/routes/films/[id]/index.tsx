import { Title } from '@solidjs/meta';
import { useNavigate } from '@solidjs/router';
import { defineFileRoute } from '@solidjs/router/fs';
import type { RouteProps } from '@solidjs/router';
import { createMemo, createSignal, For, Show } from 'solid-js';
import CoverBackdrop from '~/components/CoverBackdrop';
import { year } from '~/components/FilmCard';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '~/components/ui/alert-dialog';
import { Badge } from '~/components/ui/badge';
import { buttonVariants } from '~/components/ui/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '~/components/ui/dropdown-menu';
import { toast } from '~/components/ui/toast';
import { deleteFilm, errorMessage, getFilm, setSeen, TYPE_LABELS } from '~/lib/api';
import { vtName } from '~/lib/viewTransition';
import { useCanonicalSlug } from '~/lib/canonical';
import { paths } from '~/router';

export const route = defineFileRoute('/films/:id', {
  preload: ({ params }) => void getFilm(params.id),
});

const dateFmt = new Intl.DateTimeFormat('it-IT', { dateStyle: 'long' });
const formatDate = (d: string) => dateFmt.format(new Date(`${d}T00:00:00`));

export default function FilmDetail(props: RouteProps<typeof route>) {
  const navigate = useNavigate();
  const film = createMemo(() => getFilm(props.params.id));
  useCanonicalSlug(() => props.params.id, () => film().slug, (s) => `${paths.films(s)}`);
  const [confirmOpen, setConfirmOpen] = createSignal(false);

  async function remove() {
    const f = film();
    try {
      await deleteFilm(f.id);
      toast.success('Film eliminato', { description: f.name });
      navigate(paths(), { replace: true });
    } catch (err) {
      toast.error('Impossibile eliminare', { description: errorMessage(err) });
    }
  }

  async function toggleSeen() {
    try {
      await setSeen(film().id, !film().seen);
    } catch (err) {
      toast.error('Impossibile aggiornare', { description: errorMessage(err) });
    }
  }

  return (
    <main class="mx-auto w-full max-w-4xl px-4 py-8">
      <Title>{`${film().name} · CinefiloDelCazzo`}</Title>
      <CoverBackdrop src={film().thumbnailUrl} />
      <a href={paths()} class="text-sm text-muted-foreground hover:text-foreground">
        ← Tutti i film
      </a>

      <header class="mt-4 flex items-start gap-3">
        <div class="flex min-w-0 flex-1 flex-col gap-3">
          <h1
            class="select-text text-3xl font-semibold tracking-tight"
            style={{ 'view-transition-name': vtName.title(film().id) }}
          >
            {film().name}
            <Show when={year(film().releaseDate)}>
              {(y) => <span class="ms-2 font-normal text-muted-foreground">({y()})</span>}
            </Show>
          </h1>
          <div class="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">{TYPE_LABELS[film().type]}</Badge>
            <Show when={film().seen}>
              <Badge>Visto</Badge>
            </Show>
            <Show when={film().inLibrary}>
              <Badge variant="outline">In libreria</Badge>
            </Show>
          </div>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger class={buttonVariants({ variant: 'ghost', size: 'icon' })} aria-label="Azioni">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="size-5">
              <circle cx="12" cy="12" r="1" />
              <circle cx="19" cy="12" r="1" />
              <circle cx="5" cy="12" r="1" />
            </svg>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="min-w-44">
            <DropdownMenuItem onSelect={() => toggleSeen()}>
              {film().seen ? 'Segna da vedere' : 'Segna come visto'}
            </DropdownMenuItem>
            <DropdownMenuItem render={(p) => <a {...p} href={paths.films(film().slug).edit()} />}>Modifica</DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onSelect={() => setConfirmOpen(true)}>
              Elimina
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </header>

      <div class="mt-6 grid gap-8 md:grid-cols-[16rem_1fr]">
        <div class="aspect-[2/3] w-full max-w-64 overflow-hidden rounded-xl border bg-muted md:max-w-none">
          <Show when={film().thumbnailUrl}>
            {(src) => (
              <img
                src={src()}
                alt={`Copertina di ${film().name}`}
                class="size-full object-cover"
                style={{ 'view-transition-name': vtName.cover(film().id) }}
              />
            )}
          </Show>
        </div>
        <div class="flex flex-col gap-4">
          <Show when={film().description}>
            {(desc) => <p class="select-text whitespace-pre-line leading-relaxed">{desc()}</p>}
          </Show>
          <Show when={film().releaseDate}>
            {(d) => (
              <p class="text-sm text-muted-foreground">
                Uscita: {formatDate(d())}
                <Show when={film().endDate}>{(e) => <> · Fine: {formatDate(e())}</>}</Show>
              </p>
            )}
          </Show>
          <Show when={film().platforms.length > 0}>
            <p class="text-sm">
              <span class="text-muted-foreground">Disponibile su: </span>
              {film().platforms.join(', ')}
            </p>
          </Show>
          <Show when={film().links.length > 0}>
            <ul class="flex select-text flex-wrap gap-2">
              <For each={film().links}>
                {(link) => (
                  <li>
                    <Badge as="a" href={link} target="_blank" rel="noopener noreferrer" variant="outline">
                      {new URL(link).hostname}
                    </Badge>
                  </li>
                )}
              </For>
            </ul>
          </Show>
        </div>
      </div>

      <AlertDialog open={confirmOpen()} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminare “{film().name}”?</AlertDialogTitle>
            <AlertDialogDescription>Il film e la sua copertina verranno rimossi definitivamente.</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Annulla</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={() => void remove()}>
              Elimina
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </main>
  );
}
