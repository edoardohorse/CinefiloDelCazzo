import { describe, expect, test } from 'vitest';
import { toRequestBody, validateFilmForm } from './schema';

function form(fields: Record<string, string | File>) {
  const f = new FormData();
  for (const [k, v] of Object.entries(fields)) f.set(k, v);
  return f;
}

describe('validateFilmForm', () => {
  test('accepts a minimal film', () => {
    expect(validateFilmForm(form({ name: 'Lupin', type: 'anime' }))).toBeNull();
    expect(validateFilmForm(form({ name: 'Dark', type: 'series' }))).toBeNull();
  });

  test('reports a missing name and a bad type', () => {
    const errors = validateFilmForm(form({ name: '  ', type: 'tvshow' }));
    expect(errors?.name).toBe('Il nome è obbligatorio');
    expect(errors?.type).toBeDefined();
  });

  test('rejects an end date before the release date', () => {
    const errors = validateFilmForm(
      form({ name: 'x', type: 'film', releaseDate: '2024-05-01', endDate: '2024-01-01' }),
    );
    expect(errors?.endDate).toBeDefined();
  });

  test('rejects invalid links and non-image files', () => {
    const errors = validateFilmForm(
      form({
        name: 'x',
        type: 'film',
        links: 'https://ok.example\nnot a url',
        thumbnail: new File(['hi'], 'a.txt', { type: 'text/plain' }),
      }),
    );
    expect(errors?.links).toBe('Link non valido');
    expect(errors?.thumbnail).toBeDefined();
  });
});

describe('toRequestBody', () => {
  test('splits links into repeated fields and skips an empty file input', () => {
    const body = toRequestBody(
      form({
        name: ' Lupin ',
        type: 'anime',
        links: 'https://a.example\n\n https://b.example ',
        thumbnail: new File([], ''),
      }),
    );
    expect(body.get('name')).toBe('Lupin');
    expect(body.getAll('links')).toEqual(['https://a.example', 'https://b.example']);
    expect(body.has('thumbnail')).toBe(false);
  });

  test('forwards posterUrl only when no file was uploaded', () => {
    const poster = 'https://image.tmdb.org/t/p/w780/a.jpg';
    expect(toRequestBody(form({ name: 'x', type: 'film', posterUrl: poster })).get('posterUrl')).toBe(poster);
    const withFile = toRequestBody(
      form({ name: 'x', type: 'film', posterUrl: poster, thumbnail: new File(['x'], 'a.png', { type: 'image/png' }) }),
    );
    expect(withFile.has('posterUrl')).toBe(false);
    expect(withFile.has('thumbnail')).toBe(true);
  });

  test('forwards inLibrary and every selected platform', () => {
    const f = form({ name: 'x', type: 'film', inLibrary: 'true' });
    f.append('platforms', 'Netflix');
    f.append('platforms', 'NOW');
    const body = toRequestBody(f);
    expect(body.get('inLibrary')).toBe('true');
    expect(body.getAll('platforms')).toEqual(['Netflix', 'NOW']);
    expect(toRequestBody(form({ name: 'x', type: 'film' })).has('inLibrary')).toBe(false);
  });

  test('forwards the TMDB reference only when present', () => {
    const body = toRequestBody(form({ name: 'x', type: 'film', tmdbId: '7', tmdbType: 'movie' }));
    expect([body.get('tmdbId'), body.get('tmdbType')]).toEqual(['7', 'movie']);
    expect(toRequestBody(form({ name: 'x', type: 'film' })).has('tmdbId')).toBe(false);
  });
});
