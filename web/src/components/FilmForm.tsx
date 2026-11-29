import { createSignal, For, onCleanup, Show } from 'solid-js';
import { Button } from '~/components/ui/button';
import { Input } from '~/components/ui/input';
import { Label } from '~/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '~/components/ui/select';
import { Spinner } from '~/components/ui/spinner';
import { Switch } from '~/components/ui/switch';
import { Textarea } from '~/components/ui/textarea';
import TitleSearch from '~/components/TitleSearch';
import { type Film, type LookupDetails, PLATFORMS } from '~/lib/api';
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
  let formEl!: HTMLFormElement;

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

  /** Fills the form with what TMDB knows about the picked title. */
  function applyDetails(d: LookupDetails) {
    const field = (name: string) => formEl.elements.namedItem(name) as HTMLInputElement | HTMLTextAreaElement | null;
    const set = (name: string, value: string) => {
      const el = field(name);
      if (el) el.value = value;
    };
    set('description', d.description);
    set('releaseDate', d.releaseDate);
    set('endDate', d.endDate);
    set('links', d.links.join('\n'));
    setType(d.type);
    setPlatforms(d.platforms ?? []);
    setTmdbRef({ id: d.tmdbId, type: d.mediaType });
    if (d.posterUrl) {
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
    <form ref={formEl} class="grid gap-6 md:grid-cols-[14rem_1fr]" onSubmit={submit} novalidate>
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
          <Show
            when={props.film}
            fallback={<TitleSearch id="name" invalid={!!errors().name} onDetails={applyDetails} />}
          >
            {(film) => (
              <Input id="name" name="name" defaultValue={film().name} aria-invalid={errors().name ? 'true' : undefined} required />
            )}
          </Show>
          <FieldError message={errors().name} />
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
  );
}
