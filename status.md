# Status

Legenda: `TODO` · `IN CORSO` · `FATTO`

| ID | Titolo | Area | Stato |
|----|--------|------|-------|
| CDC-01 | Rinomina app in CinefiloDelCazzo + rotta infra | web, api, infra | FATTO |
| CDC-02 | Searchbox in alto (titolo / prossime uscite) | web, api | FATTO |
| CDC-03 | Fix card film: badge "Da vedere" clippato | web | FATTO |
| CDC-04 | Animazioni View Transitions | web | FATTO |
| CDC-05 | Background sfocato dai colori della copertina | web | FATTO |
| CDC-06 | Nuovo layout pagina film + menu azioni (3 dots) | web | FATTO |
| CDC-07 | user-select: none tranne titoli, descrizioni, link | web | FATTO |
| CDC-08 | Conferma uscita da modifica con cambi non salvati | web | FATTO |
| CDC-09 | Nome utente non visibile su mobile | web | FATTO |
| CDC-10 | App installabile (PWA) senza barra del browser | web, api | TODO |
| CDC-11 | "Da vedere" divisa in 3 tab: Film, Serie TV, Anime | web | TODO |
| CDC-12 | Icona della webapp | web | TODO |
| CDC-13 | URL dei film con lo slug del titolo invece dell'id | web, api, db | TODO |

## CDC-01 · Rinomina in CinefiloDelCazzo
- Nome visibile (title, header, footer) → "CinefiloDelCazzo".
- Cambiare la rotta anche nel repo infra (`caddy/sites/cinefilo.caddy`, regole Authelia) e allineare `CINEFILO_BASE`, `PUBLIC_BASE_PATH`, Dockerfile, `docs/deploy.md`, CLAUDE.md.
- Nuovo path: `/cinefilodelcazzo`. `/cinefilo` va rimosso del tutto, senza redirect.

## CDC-02 · Searchbox
- Searchbox nell'header, con ricerca per titolo come default.
- Seconda modalità: prossime uscite, cioè i film con data di uscita da oggi in poi.
- Filtro lato API: nuovi parametri su `GET /api/films` (ricerca per titolo e uscite da oggi in poi), scoped per owner in `repo.go`.

## CDC-03 · Fix card film
- Il badge/label "Da vedere" viene clippato nella card. Va corretto overflow/layout.

## CDC-04 · View Transitions
- Usare `document.startViewTransition` nella navigazione lista → dettaglio, con `view-transition-name` su copertina e titolo.
- Fallback se il browser non la supporta.

## CDC-05 · Background dai colori della copertina
- Nel dettaglio film, estrarre i colori dominanti della copertina (canvas, lato client).
- Usarli per uno sfondo sfumato o sfocato.

## CDC-06 · Layout dettaglio film
- Ordine: titolo + pills, poi immagine, descrizione, resto.
- Le azioni vanno in un menu "⋯" in alto a destra.

## CDC-07 · user-select
- `user-select: none` di default.
- Testo selezionabile solo su titoli dei film, descrizioni e link.

## CDC-08 · Conferma uscita da modifica
- Se il form di modifica ha cambi non salvati, chiedere conferma prima di uscire.
- Vale sia per la navigazione in-app (router) sia per `beforeunload`.

## CDC-09 · Nome utente su mobile
- Su viewport piccoli il nome utente nell'header non è visibile. Mostrarlo, ad esempio in un menu utente.

## CDC-10 · App installabile (PWA)
- Web App Manifest con `display: standalone`, così l'app installata non mostra la barra del browser.
  - `name`/`short_name` "CinefiloDelCazzo".
  - `start_url` e `scope` sotto il base path (`/cinefilodelcazzo/`, `/` in dev).
  - Colori di tema e sfondo, icone 192/512 e maskable.
- Link al manifest, `theme-color` e `apple-touch-icon` in `Document.tsx`, con i meta per iOS standalone.
- Service worker minimo (requisito di installabilità su Chrome/Android), senza cache aggressiva dei dati dell'API.
- `api/internal/webui` serve manifest e service worker con i Content-Type giusti, senza cache immutabile per `sw.js`.
- Da verificare: installazione dietro Authelia, perché il login avviene fuori dallo scope dell'app.

## CDC-11 · Tab per tipo in "Da vedere"
- La pagina `/queue` (`web/src/routes/queue.tsx`) mostra 3 tab: Film, Serie TV, Anime.
- Ogni tab ha la sua coda ordinabile.
- Il tab attivo sta nell'URL (es. `?type=series`), così il link e il tasto indietro lo conservano.
- Il riordino resta per tipo (`PUT /api/queue/{type}`), come già fa l'API.

## CDC-12 · Icona della webapp
- Disegnare un'icona originale per CinefiloDelCazzo in SVG come sorgente unica.
- Esportarla in tutti i formati richiesti:
  - favicon (`favicon.ico` + `favicon.svg`);
  - `apple-touch-icon` 180×180;
  - icone PWA 192×192 e 512×512, più la variante maskable con area di sicurezza.
- Leggibile a 16px e in tema chiaro e scuro.
- Le icone PWA servono a CDC-10.

## CDC-13 · Slug del titolo negli URL
- Le pagine dei film passano da `/films/42` a `/films/dune-parte-due` (e `/films/dune-parte-due/edit`).
- Nuova colonna `slug` con migration nuova (non modificare quelle applicate):
  - unica per owner;
  - backfill dai titoli esistenti;
  - generata dal titolo: minuscolo, senza accenti, `-` come separatore.
- Collisioni: i nomi sono unici per owner, ma due titoli possono dare lo stesso slug (es. "Dune" e "Dune!"). In quel caso si aggiunge un suffisso `-2`, `-3`.
- Rinomina: lo slug si aggiorna. Il vecchio URL non deve rompersi: fallback sull'id numerico o redirect.
- API: `GET /api/films/{slug}` (o lookup per slug), sempre filtrato per owner. Resta 404 per i film di altri utenti.
- Web: `paths.films(slug)` in card, coda, ricerca, navigate dopo create/update. View transition e cache `getFilm` vanno chiavate per slug.
