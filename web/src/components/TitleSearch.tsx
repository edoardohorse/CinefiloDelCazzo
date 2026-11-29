import { useAsyncOptions } from '@ui-sdk/solid/async-options';
import { createSignal, For, onSettled, Show } from 'solid-js';
import { Badge } from '~/components/ui/badge';
import { Combobox, ComboboxContent, ComboboxEmpty, ComboboxInput, ComboboxItem, ComboboxList } from '~/components/ui/combobox';
import { Input } from '~/components/ui/input';
import { toast } from '~/components/ui/toast';
import { errorMessage, getLookupDetails, isLookupDisabled, type LookupDetails, searchTitles, type Suggestion } from '~/lib/api';

interface Option {
  value: string;
  label: string;
  suggestion: Suggestion;
}

interface Props {
  id: string;
  invalid?: boolean;
  /** Starting title (edit form). */
  initial?: string;
  /** Focus the field once mounted (new film form). */
  autofocus?: boolean;
  /** Called with TMDB details after a suggestion is picked. */
  onDetails: (details: LookupDetails) => void;
}

function kind(s: Suggestion) {
  if (s.anime) return 'Anime';
  return s.mediaType === 'tv' ? 'Serie TV' : 'Film';
}

/**
 * Title field with TMDB autocomplete. Free text is allowed, and the typed or
 * picked title is submitted as `name`. Falls back to a plain input when the API
 * reports that TMDB is not configured.
 */
export default function TitleSearch(props: Props) {
  const [title, setTitle] = createSignal<string>(() => props.initial ?? '');
  const [disabled, setDisabled] = createSignal(false);
  const [loadingDetails, setLoadingDetails] = createSignal(false);

  // The `autofocus` attribute is ignored on client-side navigation, so focus once mounted.
  onSettled(() => {
    if (props.autofocus) document.getElementById(props.id)?.focus();
  });

  const options = useAsyncOptions<Option>(
    async (q, { signal }) => {
      if (q.trim().length < 2) return [];
      try {
        const found = await searchTitles(q.trim(), signal);
        return found.map((s) => ({ value: `${s.mediaType}:${s.tmdbId}`, label: s.title, suggestion: s }));
      } catch (err) {
        if (isLookupDisabled(err)) setDisabled(true);
        throw err;
      }
    },
    { debounce: 300 },
  );

  async function pick(value: string | null) {
    const option = options.items.find((o) => o.value === value);
    if (!option) return;
    setLoadingDetails(true);
    try {
      const details = await getLookupDetails(option.suggestion.mediaType, option.suggestion.tmdbId);
      setTitle(details.name || option.label);
      props.onDetails(details);
    } catch (err) {
      toast.error('Impossibile leggere i dettagli da TMDB', { description: errorMessage(err) });
    } finally {
      setLoadingDetails(false);
    }
  }

  return (
    <Show
      when={!disabled()}
      fallback={
        <>
          <Input
            id={props.id}
            name="name"
            value={title()}
            onInput={(e) => setTitle(e.currentTarget.value)}
            aria-invalid={props.invalid ? 'true' : undefined}
          />
          <p class="text-xs text-muted-foreground">Ricerca TMDB non configurata: inserisci il titolo a mano.</p>
        </>
      }
    >
      <input type="hidden" name="name" value={title()} />
      <Combobox
        allowCustomValue
        filter={false}
        items={options.items}
        status={options.status}
        query={title()}
        onQueryChange={(q: string) => {
          setTitle(q);
          options.setQuery(q);
        }}
        onValueChange={(v: string | null) => void pick(v)}
      >
        <ComboboxInput
          id={props.id}
          class="w-full"
          placeholder="Cerca su TMDB o scrivi il titolo…"
          showTrigger={false}
          aria-invalid={props.invalid ? 'true' : undefined}
          aria-busy={loadingDetails() ? 'true' : undefined}
        />
        <ComboboxContent>
          <ComboboxEmpty>
            {options.status === 'loading'
              ? 'Cerco…'
              : title().trim().length >= 2
                ? `Nessun risultato: “${title()}” verrà usato così com'è.`
                : 'Scrivi almeno 2 lettere'}
          </ComboboxEmpty>
          <ComboboxList>
            <For each={options.items}>
                {(o) => (
                  <ComboboxItem value={o.value} label={o.label} class="gap-3 py-1.5">
                    <div class="h-12 w-8 shrink-0 overflow-hidden rounded bg-muted">
                      <Show when={o.suggestion.posterThumb}>
                        {(src) => <img src={src()} alt="" loading="lazy" class="size-full object-cover" />}
                      </Show>
                    </div>
                    <div class="flex min-w-0 flex-col">
                      <span class="truncate font-medium">{o.label}</span>
                      <span class="truncate text-xs text-muted-foreground">
                        {[o.suggestion.year, o.suggestion.originalTitle !== o.label ? o.suggestion.originalTitle : '']
                          .filter(Boolean)
                          .join(' · ')}
                      </span>
                    </div>
                    <Badge variant="outline" class="ms-auto">
                      {kind(o.suggestion)}
                    </Badge>
                  </ComboboxItem>
                )}
            </For>
          </ComboboxList>
        </ComboboxContent>
      </Combobox>
    </Show>
  );
}
