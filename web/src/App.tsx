import { Title } from '@solidjs/meta';
import { createMemo, Errored, Loading, Show } from 'solid-js';
import SearchBox from '~/components/SearchBox';
import { Button, buttonVariants } from '~/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '~/components/ui/dropdown-menu';
import { Spinner } from '~/components/ui/spinner';
import { Toaster } from '~/components/ui/toast';
import { errorMessage, getApiVersion, getMe } from '~/lib/api';
import { useViewTransitions } from '~/lib/viewTransition';
import { paths, Router } from './router';
import './App.css';

/** Shared Authelia portal (VITE_AUTH_URL, default <origin>/auth); in local dev there is none. */
function logoutUrl() {
  const auth = import.meta.env.VITE_AUTH_URL ?? `${location.origin}/auth`;
  return `${auth}/logout?rd=${encodeURIComponent(location.origin + import.meta.env.BASE_URL)}`;
}

/** Web and API versions; a mismatch means the browser runs an old build. */
function Version() {
  const api = createMemo(() => getApiVersion());
  return (
    <span class="shrink-0 font-mono" title="Versione del sito · versione delle API">
      web {__WEB_VERSION__} · api{' '}
      <Errored fallback="?">
        <Loading fallback="…">{api().version}</Loading>
      </Errored>
    </span>
  );
}

function UserMenu() {
  const me = createMemo(() => getMe());
  const name = () => me().name || me().username;
  return (
    <DropdownMenu>
      {/* On small screens only the initial fits; the full name is in the menu. */}
      <DropdownMenuTrigger
        class={buttonVariants({ variant: 'ghost', size: 'sm', class: 'gap-2' })}
        aria-label={`Account di ${name()}`}
      >
        <span class="flex size-6 items-center justify-center rounded-full bg-primary text-xs font-semibold uppercase text-primary-foreground">
          {name().slice(0, 1)}
        </span>
        <span class="hidden max-w-40 truncate text-muted-foreground sm:inline">{name()}</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="min-w-48">
        <DropdownMenuGroup>
          <DropdownMenuLabel>
            <span class="block truncate text-sm text-foreground">{name()}</span>
            <Show when={me().email}>{(email) => <span class="block truncate">{email()}</span>}</Show>
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem render={(p) => <a {...p} href={logoutUrl()} target="_self" />}>Esci</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

/** Renders nothing: installs router-scoped behaviour that needs the router context. */
function RouterEffects() {
  useViewTransitions();
  return null;
}

function PageError(props: { error: unknown; reset: () => void }) {
  return (
    <main class="mx-auto flex max-w-md flex-col items-center gap-4 px-4 py-16 text-center">
      <h1 class="text-xl font-semibold">Qualcosa è andato storto</h1>
      <p class="text-muted-foreground">{errorMessage(props.error)}</p>
      <Button onClick={() => props.reset()}>Riprova</Button>
    </main>
  );
}

export default function App() {
  return (
    <Router>
      {(props) => (
        <>
          <Title>CinefiloDelCazzo</Title>
          <RouterEffects />
          <header id="app-header" class="sticky top-0 z-10 border-b bg-background/80 backdrop-blur">
            <div class="mx-auto flex max-w-6xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
              <a href={paths()} class="text-lg font-semibold tracking-tight">
                🎬 CinefiloDelCazzo
              </a>
              <a href={paths.queue()} class="text-sm text-muted-foreground hover:text-foreground">
                Da vedere
              </a>
              <div class="order-last w-full md:order-none md:ms-auto md:w-96">
                <SearchBox />
              </div>
              <div class="ms-auto md:ms-0">
                <Errored fallback={null}>
                  <Loading fallback={null}>
                    <UserMenu />
                  </Loading>
                </Errored>
              </div>
            </div>
          </header>
          <Errored fallback={(err, reset) => <PageError error={err} reset={reset} />}>
            <Loading
              fallback={
                <div class="flex justify-center py-24">
                  <Spinner class="size-6" />
                </div>
              }
            >
              {props.children}
            </Loading>
          </Errored>
          <footer class="mx-auto flex max-w-6xl flex-wrap items-end justify-between gap-x-6 gap-y-2 px-4 py-8 text-xs text-muted-foreground">
            <p>
            Dati e copertine da{' '}
            <a href="https://www.themoviedb.org" target="_blank" rel="noopener noreferrer" class="underline underline-offset-2">
              TMDB
            </a>
            . Questo prodotto usa l'API di TMDB ma non è approvato né certificato da TMDB. Dati sulle piattaforme
            streaming forniti da{' '}
            <a href="https://www.justwatch.com" target="_blank" rel="noopener noreferrer" class="underline underline-offset-2">
              JustWatch
            </a>
            .
            </p>
            <Version />
          </footer>
          <Toaster />
        </>
      )}
    </Router>
  );
}
