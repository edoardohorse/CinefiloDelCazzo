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
