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
import { Button } from '~/components/ui/button';
import { toast } from '~/components/ui/toast';
import { deleteFilm, errorMessage, getFilm, setSeen, TYPE_LABELS } from '~/lib/api';
import { vtName } from '~/lib/viewTransition';
import { paths } from '~/router';

export const route = defineFileRoute('/films/:id', {
  preload: ({ params }) => void getFilm(params.id),
});

const dateFmt = new Intl.DateTimeFormat('it-IT', { dateStyle: 'long' });
const formatDate = (d: string) => dateFmt.format(new Date(`${d}T00:00:00`));

export default function FilmDetail(props: RouteProps<typeof route>) {
  const navigate = useNavigate();
  const film = createMemo(() => getFilm(props.params.id));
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
      <div class="mt-4 grid gap-8 md:grid-cols-[16rem_1fr]">
        <div class="aspect-[2/3] overflow-hidden rounded-xl border bg-muted">
          <Show when={film().thumbnailUrl}>
            {(src) => <img
                src={src()}
                alt={`Copertina di ${film().name}`}
                class="size-full object-cover"
                style={{ 'view-transition-name': vtName.cover(film().id) }}
              />}
          </Show>
        </div>
        <div class="flex flex-col gap-4">
          <div class="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">{TYPE_LABELS[film().type]}</Badge>
            <Show when={film().seen}>
              <Badge>Visto</Badge>
            </Show>
            <Show when={film().inLibrary}>
              <Badge variant="outline">In libreria</Badge>
            </Show>
          </div>
          <h1 class="text-3xl font-semibold tracking-tight" style={{ 'view-transition-name': vtName.title(film().id) }}>
            {film().name}
            <Show when={year(film().releaseDate)}>
              {(y) => <span class="ms-2 font-normal text-muted-foreground">({y()})</span>}
            </Show>
          </h1>
          <Show when={film().releaseDate}>
            {(d) => (
              <p class="text-sm text-muted-foreground">
                Uscita: {formatDate(d())}
                <Show when={film().endDate}>{(e) => <> · Fine: {formatDate(e())}</>}</Show>
              </p>
            )}
          </Show>
          <Show when={film().description}>
            {(desc) => <p class="whitespace-pre-line leading-relaxed">{desc()}</p>}
          </Show>
          <Show when={film().platforms.length > 0}>
            <p class="text-sm">
              <span class="text-muted-foreground">Disponibile su: </span>
              {film().platforms.join(', ')}
            </p>
          </Show>
          <Show when={film().links.length > 0}>
            <ul class="flex flex-wrap gap-2">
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
          <div class="mt-auto flex flex-wrap gap-2 pt-4">
            <Button variant={film().seen ? 'secondary' : 'default'} onClick={toggleSeen}>
              {film().seen ? 'Segna da vedere' : 'Segna come visto'}
            </Button>
            <Button as="a" href={paths.films(film().id).edit()} variant="outline">
              Modifica
            </Button>
            <Button variant="destructive" onClick={() => setConfirmOpen(true)}>
              Elimina
            </Button>
          </div>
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
