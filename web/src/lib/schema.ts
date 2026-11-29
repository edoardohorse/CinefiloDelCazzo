import * as v from 'valibot';

const MAX_IMAGE = 20 * 1024 * 1024;
const IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'];

const optionalDate = v.optional(v.union([v.literal(''), v.pipe(v.string(), v.isoDate('Data non valida'))]));

export const filmSchema = v.pipe(
  v.object({
    name: v.pipe(
      v.string(),
      v.trim(),
      v.nonEmpty('Il nome è obbligatorio'),
      v.maxLength(250, 'Il nome è troppo lungo'),
    ),
    type: v.picklist(['film', 'series', 'anime'], 'Scegli film, serie TV o anime'),
    description: v.optional(v.pipe(v.string(), v.maxLength(1000, 'La descrizione è troppo lunga'))),
    releaseDate: optionalDate,
    endDate: optionalDate,
    links: v.array(v.pipe(v.string(), v.url('Link non valido'))),
    thumbnail: v.optional(
      v.pipe(
        v.file(),
        v.maxSize(MAX_IMAGE, "L'immagine deve essere sotto i 20MB"),
        v.mimeType(IMAGE_TYPES as `${string}/${string}`[], 'Formati supportati: jpg, png, webp'),
      ),
    ),
  }),
  v.forward(
    v.check(
      (f) => !f.releaseDate || !f.endDate || f.endDate >= f.releaseDate,
      'La fine non può precedere l’uscita',
    ),
    ['endDate'],
  ),
);

export type FilmFormErrors = Partial<Record<keyof v.InferInput<typeof filmSchema>, string>>;

/** Reads the film form, splitting links (one per line) and dropping an empty file input. */
export function readFilmForm(form: FormData) {
  const file = form.get('thumbnail');
  return {
    name: String(form.get('name') ?? ''),
    type: String(form.get('type') ?? ''),
    description: String(form.get('description') ?? ''),
    releaseDate: String(form.get('releaseDate') ?? ''),
    endDate: String(form.get('endDate') ?? ''),
    links: String(form.get('links') ?? '')
      .split('\n')
      .map((l) => l.trim())
      .filter(Boolean),
    thumbnail: file instanceof File && file.size > 0 ? file : undefined,
  };
}

/** Validates the form; returns field errors or null when valid. */
export function validateFilmForm(form: FormData): FilmFormErrors | null {
  const result = v.safeParse(filmSchema, readFilmForm(form));
  if (result.success) return null;
  const errors: FilmFormErrors = {};
  for (const issue of result.issues) {
    const key = v.getDotPath(issue)?.split('.')[0] as keyof FilmFormErrors | undefined;
    if (key && !errors[key]) errors[key] = issue.message;
  }
  return errors;
}

/** Builds the multipart body the Go API expects (repeated `links` fields). */
export function toRequestBody(form: FormData, extra?: Record<string, string>): FormData {
  const data = readFilmForm(form);
  const body = new FormData();
  body.set('name', data.name.trim());
  body.set('type', data.type);
  body.set('description', data.description);
  body.set('releaseDate', data.releaseDate);
  body.set('endDate', data.endDate);
  for (const link of data.links) body.append('links', link);
  if (form.get('seen')) body.set('seen', 'true');
  if (form.get('inLibrary')) body.set('inLibrary', 'true');
  for (const p of form.getAll('platforms')) body.append('platforms', String(p));
  if (form.get('tmdbId')) {
    body.set('tmdbId', String(form.get('tmdbId')));
    body.set('tmdbType', String(form.get('tmdbType') ?? ''));
  }
  if (data.thumbnail) body.set('thumbnail', data.thumbnail);
  else if (form.get('posterUrl')) body.set('posterUrl', String(form.get('posterUrl')));
  for (const [k, val] of Object.entries(extra ?? {})) body.set(k, val);
  return body;
}
