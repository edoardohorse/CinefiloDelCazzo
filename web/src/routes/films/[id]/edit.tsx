import { Title } from '@solidjs/meta';
import { useNavigate } from '@solidjs/router';
import { defineFileRoute } from '@solidjs/router/fs';
import type { RouteProps } from '@solidjs/router';
import { createMemo } from 'solid-js';
import FilmForm from '~/components/FilmForm';
import { toast } from '~/components/ui/toast';
import { errorMessage, getFilm, updateFilm } from '~/lib/api';
import { toRequestBody } from '~/lib/schema';
import { useCanonicalSlug } from '~/lib/canonical';
import { paths } from '~/router';

export const route = defineFileRoute('/films/:id/edit', {
  preload: ({ params }) => void getFilm(params.id),
});

export default function EditFilm(props: RouteProps<typeof route>) {
  const navigate = useNavigate();
  const film = createMemo(() => getFilm(props.params.id));
  useCanonicalSlug(() => props.params.id, () => film().slug, (s) => `${paths.films(s).edit()}`);

  async function save(form: FormData, removeThumbnail: boolean) {
    try {
      const extra: Record<string, string> = removeThumbnail ? { removeThumbnail: 'true' } : {};
      const updated = await updateFilm(film().id, toRequestBody(form, extra));
      toast.success('Modifiche salvate');
      navigate(paths.films(updated.slug));
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }

  return (
    <main class="mx-auto w-full max-w-4xl px-4 py-8">
      <Title>{`Modifica ${film().name} · CinefiloDelCazzo`}</Title>
      <h1 class="mb-6 text-2xl font-semibold tracking-tight">Modifica film</h1>
      <FilmForm
        film={film()}
        submitLabel="Salva"
        confirmLeave
        onSubmit={save}
      />
    </main>
  );
}
