import { query, revalidate } from '@solidjs/router';
import ky, { isHTTPError } from 'ky';

export type FilmType = 'film' | 'series' | 'anime';

export const TYPE_LABELS: Record<FilmType, string> = { film: 'Film', series: 'Serie TV', anime: 'Anime' };

/** Best-known streaming services in Italy, offered as choices in the form. */
export const PLATFORMS = [
  'Netflix',
  'Prime Video',
  'Disney+',
  'NOW',
  'Apple TV+',
  'Paramount+',
  'RaiPlay',
  'Mediaset Infinity',
  'Crunchyroll',
  'TIMvision',
  'Sky Go',
];

export interface Film {
  id: number;
  name: string;
  /** URL key from the title (CDC-13); page links use it, mutations use `id`. */
  slug: string;
  description: string | null;
  type: FilmType;
  releaseDate: string | null;
  endDate: string | null;
  links: string[];
  seen: boolean;
  inLibrary: boolean;
  platforms: string[];
  /** TMDB title the film was picked from; its platforms are re-checked when the film is opened. */
  tmdbId: number | null;
  tmdbType: 'movie' | 'tv' | null;
  /** Position in the watch queue of its type; null when not ordered yet. */
  queuePos: number | null;
  thumbnailUrl: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface User {
  username: string;
  email: string;
  name: string;
}

export type SortField = 'name' | 'release_date' | 'created_at' | 'queue';
export type SortOrder = 'asc' | 'desc';

export const api = ky.create({
  // Under the app's base path (e.g. /cinefilodelcazzo/api/ in production).
  prefix: `${import.meta.env.BASE_URL}api/`,
  hooks: {
    afterResponse: [
      ({ response }) => {
        // Authelia session expired: reload so the proxy redirects to the login portal.
        if (response.status === 401) window.location.reload();
      },
    ],
  },
});

/** Turns any ky error into a readable message for toasts and form errors. */
export function errorMessage(err: unknown): string {
  if (isHTTPError(err)) {
    const data = err.data as { error?: string } | undefined;
    return data?.error ?? `Errore ${err.response.status}`;
  }
  return err instanceof Error ? err.message : String(err);
}

export const getMe = query(() => api.get('me').json<User>(), 'me');
export const getApiVersion = query(() => api.get('version').json<{ version: string }>(), 'version');

export const getFilms = query(
  (sort: SortField, order: SortOrder, q = '', upcoming = false) =>
    api
      .get('films', { searchParams: { sort, order, ...(q && { q }), ...(upcoming && { upcoming: 'true' }) } })
      .json<Film[]>(),
  'films',
);

/** `ref` is the slug from the URL (an old slug or a numeric id also resolve). */
export const getFilm = query((ref: string) => api.get(`films/${ref}`).json<Film>(), 'film');

function refreshFilms() {
  return revalidate([getFilms.key, getFilm.key]);
}

export async function createFilm(body: FormData) {
  const film = await api.post('films', { body }).json<Film>();
  await refreshFilms();
  return film;
}

export async function updateFilm(id: number, body: FormData) {
  const film = await api.put(`films/${id}`, { body }).json<Film>();
  await refreshFilms();
  return film;
}

/** Saves the watch order of one type: `ids` first to last. */
export async function reorderQueue(type: FilmType, ids: number[]) {
  await api.put(`queue/${type}`, { json: { ids } });
  await refreshFilms();
}

export async function setSeen(id: number, seen: boolean) {
  const film = await api.patch(`films/${id}/seen`, { json: { seen } }).json<Film>();
  await refreshFilms();
  return film;
}

export async function deleteFilm(id: number) {
  await api.delete(`films/${id}`);
  await refreshFilms();
}

// --- TMDB lookup (title autocomplete) ---

export interface Suggestion {
  tmdbId: number;
  mediaType: 'movie' | 'tv';
  title: string;
  originalTitle: string;
  year: string;
  posterThumb: string | null;
  anime: boolean;
}

export interface LookupDetails {
  name: string;
  description: string;
  type: FilmType;
  releaseDate: string;
  endDate: string;
  links: string[];
  posterUrl: string | null;
  tmdbId: number;
  mediaType: 'movie' | 'tv';
  /** Italian subscription services, from JustWatch via TMDB. */
  platforms: string[];
}

/** True when the API answered 503: TMDB_API_TOKEN is not configured. */
export function isLookupDisabled(err: unknown) {
  return isHTTPError(err) && err.response.status === 503;
}

export function searchTitles(q: string, signal?: AbortSignal) {
  return api.get('lookup', { searchParams: { q }, signal, retry: 0 }).json<Suggestion[]>();
}

export function getLookupDetails(mediaType: Suggestion['mediaType'], id: number) {
  return api.get(`lookup/${mediaType}/${id}`).json<LookupDetails>();
}
