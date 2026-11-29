// Inline SVG icons from Lucide (https://lucide.dev), ISC License, Copyright (c) Lucide Icons and Contributors.
import { useMatch, useNavigate, useSearchParams } from '@solidjs/router';
import { onSettled } from 'solid-js';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '~/components/ui/input-group';
import { paths } from '~/router';

/**
 * Header search over the user's films: by title (`q`), optionally limited to upcoming
 * releases (`upcoming=true`). State lives in the list page's search params, so from any
 * other page searching jumps to the list.
 */
export default function SearchBox() {
  const [search, setSearch] = useSearchParams();
  const navigate = useNavigate();
  const onList = useMatch(() => paths());
  const q = () => (onList() && typeof search.q === 'string' ? search.q : '');
  const upcoming = () => !!onList() && search.upcoming === 'true';

  function apply(next: { q: string; upcoming: boolean }) {
    const params = { q: next.q || undefined, upcoming: next.upcoming ? 'true' : undefined };
    if (onList()) {
      setSearch(params, { replace: true });
      return;
    }
    const qs = new URLSearchParams();
    if (params.q) qs.set('q', params.q);
    if (params.upcoming) qs.set('upcoming', 'true');
    navigate(`${paths()}${qs.size ? `?${qs}` : ''}`);
  }

  let timer: ReturnType<typeof setTimeout> | undefined;
  onSettled(() => () => clearTimeout(timer));
  function onInput(value: string) {
    clearTimeout(timer);
    timer = setTimeout(() => apply({ q: value, upcoming: upcoming() }), 250);
  }

  return (
    <InputGroup class="w-full">
      <InputGroupAddon>
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="m21 21-4.34-4.34" />
          <circle cx="11" cy="11" r="8" />
        </svg>
      </InputGroupAddon>
      <InputGroupInput
        type="search"
        placeholder={upcoming() ? 'Cerca nelle prossime uscite…' : 'Cerca per titolo…'}
        aria-label="Cerca"
        value={q()}
        onInput={(e) => onInput(e.currentTarget.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            clearTimeout(timer);
            apply({ q: e.currentTarget.value, upcoming: upcoming() });
          }
        }}
      />
      <InputGroupAddon align="inline-end">
        <InputGroupButton
          variant={upcoming() ? 'secondary' : 'ghost'}
          aria-pressed={upcoming() ? 'true' : 'false'}
          title="Solo uscite da oggi in poi"
          onClick={(e) => {
            const input = e.currentTarget.closest('[data-slot=input-group]')?.querySelector('input');
            clearTimeout(timer);
            apply({ q: input?.value ?? q(), upcoming: !upcoming() });
          }}
        >
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M8 2v4" />
            <path d="M16 2v4" />
            <rect width="18" height="18" x="3" y="4" rx="2" />
            <path d="M3 10h18" />
          </svg>
          Prossime uscite
        </InputGroupButton>
      </InputGroupAddon>
    </InputGroup>
  );
}
