import { Title } from '@solidjs/meta';
import { useNavigate } from '@solidjs/router';
import FilmForm from '~/components/FilmForm';
import { toast } from '~/components/ui/toast';
import { createFilm, errorMessage } from '~/lib/api';
import { toRequestBody } from '~/lib/schema';
import { paths } from '~/router';

export default function NewFilm() {
  const navigate = useNavigate();

  async function save(form: FormData) {
    try {
      const film = await createFilm(toRequestBody(form));
      toast.success('Film aggiunto', { description: film.name });
      navigate(paths.films(film.slug));
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }

  return (
    <main class="mx-auto w-full max-w-4xl px-4 py-8">
      <Title>Nuovo film · CinefiloDelCazzo</Title>
      <h1 class="mb-6 text-2xl font-semibold tracking-tight">Nuovo film</h1>
      <FilmForm
        submitLabel="Crea"
        onSubmit={save}
      />
    </main>
  );
}
