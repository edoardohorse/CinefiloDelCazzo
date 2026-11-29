import { useBeforeLeave, type BeforeLeaveEventArgs } from '@solidjs/router';
import { createSignal, For, onCleanup, onSettled, Show } from 'solid-js';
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
import { Button } from '~/components/ui/button';
import { Input } from '~/components/ui/input';
import { Label } from '~/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '~/components/ui/select';
import { Spinner } from '~/components/ui/spinner';
import { Switch } from '~/components/ui/switch';
import { Textarea } from '~/components/ui/textarea';
import TitleSearch from '~/components/TitleSearch';
import { type Film, type LookupDetails, PLATFORMS } from '~/lib/api';
import { formSnapshot } from '~/lib/dirty';
import { registerLeaveBlocker } from '~/lib/viewTransition';
import { type FilmFormErrors, validateFilmForm } from '~/lib/schema';
import { paths } from '~/router';

const COVER_TYPES = ['image/jpeg', 'image/png', 'image/webp'];

const TYPES = [
  { value: 'film', label: 'Film' },
  { value: 'series', label: 'Serie TV' },
  { value: 'anime', label: 'Anime' },
];

interface Props {
  film?: Film;
  submitLabel: string;
  /** Receives the validated form; throw to show an error. */
  onSubmit: (form: FormData, removeThumbnail: boolean) => Promise<void>;
  /** Ask before leaving the page (in-app or closing the tab) with unsaved changes. */
  confirmLeave?: boolean;
}

function FieldError(props: { message?: string }) {
  return (
    <Show when={props.message}>
      <p class="text-sm text-destructive">{props.message}</p>
    </Show>
  );
}

export default function FilmForm(props: Props) {
  const [errors, setErrors] = createSignal<FilmFormErrors>({});
  const [submitError, setSubmitError] = createSignal('');
  const [saving, setSaving] = createSignal(false);
  const [preview, setPreview] = createSignal<string | null>(null);
  const [removed, setRemoved] = createSignal(false);
  // Remote cover picked from TMDB; the server downloads it on save.
  const [poster, setPoster] = createSignal<string | null>(null);
  // Writable derived signal: follows props.film, but the TMDB prefill can override it.
  const [type, setType] = createSignal<string>(() => props.film?.type ?? 'film');
  const [platforms, setPlatforms] = createSignal<string[]>(() => props.film?.platforms ?? []);
  // Known services first, then any other saved or TMDB-provided one.
  const platformChoices = () => [...PLATFORMS, ...platforms().filter((p) => !PLATFORMS.includes(p))];
  const togglePlatform = (p: string) =>
    setPlatforms((cur) => (cur.includes(p) ? cur.filter((x) => x !== p) : [...cur, p]));
  // TMDB title behind the film: kept on edit, replaced when a suggestion is picked.
  const [tmdbRef, setTmdbRef] = createSignal<{ id: number; type: 'movie' | 'tv' } | null>(() =>
    props.film?.tmdbId && props.film.tmdbType ? { id: props.film.tmdbId, type: props.film.tmdbType } : null,
  );
  // Last TMDB pick on an existing film, applied only to empty fields: kept to offer a full overwrite.
  const [picked, setPicked] = createSignal<LookupDetails | null>(null);
  let formEl!: HTMLFormElement;

  // Unsaved changes: the baseline is taken on the first interaction with the form, when
  // every field (hidden inputs included) is rendered, and compared on leave.
  let baseline: string | undefined;
  const snapshot = () => formSnapshot(new FormData(formEl), { removed: removed() });
  const takeBaseline = () => {
    baseline ??= snapshot();
  };
  const isDirty = () => baseline !== undefined && !saving() && snapshot() !== baseline;
  const [pendingLeave, setPendingLeave] = createSignal<BeforeLeaveEventArgs | null>(null);

  useBeforeLeave((e) => {
    if (!props.confirmLeave || e.defaultPrevented || !isDirty()) return;
    e.preventDefault();
    setPendingLeave(e);
  });

  onSettled(() => {
    const unregister = registerLeaveBlocker(() => !!props.confirmLeave && isDirty());
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (props.confirmLeave && isDirty()) e.preventDefault();
    };
    window.addEventListener('beforeunload', onBeforeUnload);
    return () => {
      unregister();
      window.removeEventListener('beforeunload', onBeforeUnload);
    };
  });

  function leaveAnyway() {
    const e = pendingLeave();
    setPendingLeave(null);
    baseline = undefined;
    e?.retry(true);
  }

  onCleanup(() => {
    const url = preview();
    if (url) URL.revokeObjectURL(url);
  });

  /** Shows `file` as the new cover (or clears the local one when undefined). */
  function useFile(file: File | undefined) {
    const old = preview();
    if (old) URL.revokeObjectURL(old);
    setPreview(file ? URL.createObjectURL(file) : null);
    if (file) setPoster(null);
    setRemoved(false);
  }

  function onFile(e: Event & { currentTarget: HTMLInputElement }) {
    setErrors((prev) => ({ ...prev, thumbnail: undefined }));
    useFile(e.currentTarget.files?.[0]);
  }

  /** Reads an image from the system clipboard and sets it as the cover. */
  async function pasteCover() {
    const fail = (msg: string) => setErrors((prev) => ({ ...prev, thumbnail: msg }));
    let blob: Blob | undefined;
    try {
      for (const item of await navigator.clipboard.read()) {
        const type = item.types.find((t) => t.startsWith('image/'));
        if (type) {
          blob = await item.getType(type);
          break;
        }
      }
    } catch {
      return fail('Impossibile leggere gli appunti: controlla i permessi del browser');
    }
    if (!blob) return fail('Negli appunti non c\'è un\'immagine');
    if (!COVER_TYPES.includes(blob.type)) return fail('Formato non supportato: usa JPEG, PNG o WebP');
    const file = new File([blob], `clipboard.${blob.type.split('/')[1]}`, { type: blob.type });
    const input = formEl.elements.namedItem('thumbnail') as HTMLInputElement;
    const dt = new DataTransfer();
    dt.items.add(file);
    input.files = dt.files;
    setErrors((prev) => ({ ...prev, thumbnail: undefined }));
    useFile(file);
  }

  /**
   * Fills the form with what TMDB knows about the picked title. On an existing film only
   * empty fields are filled, unless `overwrite` (the "use all TMDB data" button).
   */
  function applyDetails(d: LookupDetails, overwrite = !props.film) {
    const field = (name: string) => formEl.elements.namedItem(name) as HTMLInputElement | HTMLTextAreaElement | null;
    const set = (name: string, value: string) => {
      const el = field(name);
      if (el && (overwrite || !el.value.trim())) el.value = value;
    };
    setPicked(overwrite ? null : d);
    set('description', d.description);
    set('releaseDate', d.releaseDate);
    set('endDate', d.endDate);
    set('links', d.links.join('\n'));
    if (overwrite) setType(d.type);
    // Platforms always follow TMDB: the server re-reads them for linked films anyway.
    setPlatforms(d.platforms ?? []);
    setTmdbRef({ id: d.tmdbId, type: d.mediaType });
    if (d.posterUrl && (overwrite || !currentImage())) {
      const old = preview();
      if (old) URL.revokeObjectURL(old);
      setPreview(null);
      set('thumbnail', '');
      setPoster(d.posterUrl);
    }
    setErrors({});
  }

  async function submit(e: SubmitEvent & { currentTarget: HTMLFormElement }) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const found = validateFilmForm(form);
    setErrors(found ?? {});
    setSubmitError('');
    if (found) return;
    setSaving(true);
    try {
      await props.onSubmit(form, removed());
    } catch (err) {
      setSubmitError(err instanceof Error ? err.message : String(err));
    } finally {
      setSaving(false);
    }
  }

  const currentImage = () => preview() ?? poster() ?? (removed() ? null : (props.film?.thumbnailUrl ?? null));

  return (
    <>
    <form
      ref={(el) => {
        formEl = el;
        // Capture phase: the baseline must be taken before the interaction changes anything.
        for (const type of ['pointerdown', 'focusin', 'keydown']) el.addEventListener(type, takeBaseline, true);
      }}
      class="grid gap-6 md:grid-cols-[14rem_1fr]"
      onSubmit={submit}
      novalidate
    >
      <Show when={poster()}>{(url) => <input type="hidden" name="posterUrl" value={url()} />}</Show>
      <Show when={tmdbRef()}>
        {(ref) => (
          <>
            <input type="hidden" name="tmdbId" value={ref().id} />
            <input type="hidden" name="tmdbType" value={ref().type} />
          </>
        )}
      </Show>
      <div class="flex flex-col gap-3">
        <Label for="thumbnail">Copertina</Label>
        <div class="flex aspect-[2/3] items-center justify-center overflow-hidden rounded-xl border bg-muted">
          <Show
            when={currentImage()}
            fallback={<span class="px-4 text-center text-sm text-muted-foreground">Nessuna immagine</span>}
          >
            {(src) => <img src={src()} alt="Anteprima copertina" class="size-full object-cover" />}
          </Show>
        </div>
        <Input id="thumbnail" name="thumbnail" type="file" accept="image/jpeg,image/png,image/webp" onChange={onFile} />
        <Button type="button" variant="outline" size="sm" onClick={pasteCover}>
          Incolla dagli appunti
        </Button>
        <Show when={props.film?.thumbnailUrl && !removed() && !preview() && !poster()}>
          <Button type="button" variant="ghost" size="sm" onClick={() => setRemoved(true)}>
            Rimuovi copertina
          </Button>
        </Show>
        <FieldError message={errors().thumbnail} />
      </div>

      <div class="flex flex-col gap-5">
        <div class="grid gap-2">
          <Label for="name">Titolo</Label>
          <TitleSearch
            id="name"
            initial={props.film?.name}
            autofocus={!props.film}
            invalid={!!errors().name}
            onDetails={(d) => applyDetails(d)}
          />
          <FieldError message={errors().name} />
          <Show when={tmdbRef()}>
            {(ref) => (
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                <span>Collegato a TMDB ({ref().type === 'tv' ? 'serie' : 'film'} {ref().id})</span>
                <Show when={picked()}>
                  {(d) => (
                    <Button type="button" variant="link" size="sm" class="h-auto p-0 text-xs" onClick={() => applyDetails(d(), true)}>
                      Sostituisci tutto con i dati TMDB
                    </Button>
                  )}
                </Show>
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  class="h-auto p-0 text-xs"
                  onClick={() => {
                    setTmdbRef(null);
                    setPicked(null);
                  }}
                >
                  Scollega
                </Button>
              </div>
            )}
          </Show>
        </div>

        <div class="grid gap-5 sm:grid-cols-3">
          <div class="grid gap-2">
            <Label>Tipo</Label>
            <Select name="type" items={TYPES} value={type()} onValueChange={(v: string | null) => v && setType(v)}>
              <SelectTrigger class="w-full" aria-label="Tipo">
                <SelectValue placeholder="Scegli" />
              </SelectTrigger>
              <SelectContent>
                <For each={TYPES}>{(t) => <SelectItem value={t.value}>{t.label}</SelectItem>}</For>
              </SelectContent>
            </Select>
            <FieldError message={errors().type} />
          </div>
          <div class="grid gap-2">
            <Label for="releaseDate">Uscita</Label>
            <Input id="releaseDate" name="releaseDate" type="date" defaultValue={props.film?.releaseDate ?? ''} />
            <FieldError message={errors().releaseDate} />
          </div>
          <div class="grid gap-2">
            <Label for="endDate">Fine</Label>
            <Input id="endDate" name="endDate" type="date" defaultValue={props.film?.endDate ?? ''} aria-invalid={errors().endDate ? "true" : undefined} />
            <FieldError message={errors().endDate} />
          </div>
        </div>

        <div class="grid gap-2">
          <Label for="description">Descrizione</Label>
          <Textarea id="description" name="description" rows={4} defaultValue={props.film?.description ?? ''} />
          <FieldError message={errors().description} />
        </div>

        <div class="grid gap-2">
          <Label for="links">Link</Label>
          <Textarea
            id="links"
            name="links"
            rows={3}
            placeholder="Un link per riga"
            defaultValue={props.film?.links.join('\n') ?? ''}
            aria-invalid={errors().links ? "true" : undefined}
          />
          <FieldError message={errors().links} />
        </div>

        <div class="grid gap-2">
          <Label>Dove vederlo</Label>
          <div class="flex flex-wrap gap-2">
            <For each={platformChoices()}>
              {(p) => (
                <Button
                  type="button"
                  size="sm"
                  variant={platforms().includes(p) ? 'default' : 'outline'}
                  aria-pressed={platforms().includes(p) ? 'true' : 'false'}
                  onClick={() => togglePlatform(p)}
                >
                  {p}
                </Button>
              )}
            </For>
          </div>
          <For each={platforms()}>{(p) => <input type="hidden" name="platforms" value={p} />}</For>
        </div>

        <div class="flex flex-wrap gap-6">
          <label class="flex items-center gap-3 text-sm">
            <Switch name="seen" value="true" defaultChecked={props.film?.seen ?? false} />
            Già visto
          </label>
          <label class="flex items-center gap-3 text-sm">
            <Switch name="inLibrary" value="true" defaultChecked={props.film?.inLibrary ?? false} />
            In libreria
          </label>
        </div>

        <FieldError message={submitError()} />

        <div class="flex justify-end gap-2">
          <Button as="a" href={paths()} variant="ghost">
            Annulla
          </Button>
          <Button type="submit" disabled={saving()}>
            <Show when={saving()}>
              <Spinner />
            </Show>
            {props.submitLabel}
          </Button>
        </div>
      </div>
    </form>

    <AlertDialog open={pendingLeave() !== null} onOpenChange={(open: boolean) => !open && setPendingLeave(null)}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Uscire senza salvare?</AlertDialogTitle>
          <AlertDialogDescription>Le modifiche non salvate andranno perse.</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Resta</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={leaveAnyway}>
            Esci senza salvare
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
    </>
  );
}
