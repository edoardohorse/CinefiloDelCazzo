# Status

Legenda: `TODO` · `IN CORSO` · `FATTO`

Versioni: ogni ticket appartiene a una release. Quando tutti i ticket di una versione sono `FATTO`, si crea il tag (`git tag vX.Y.Z && git push --tags`) e si fa il deploy: il footer mostra la versione (CDC-15).

| ID | Titolo | Area | Versione | Stato |
|----|--------|------|----------|-------|
| CDC-01 | Rinomina app in CinefiloDelCazzo + rotta infra | web, api, infra | v1.0.0 | FATTO |
| CDC-02 | Searchbox in alto (titolo / prossime uscite) | web, api | v1.0.0 | FATTO |
| CDC-03 | Fix card film: badge "Da vedere" clippato | web | v1.0.0 | FATTO |
| CDC-04 | Animazioni View Transitions | web | v1.0.0 | FATTO |
| CDC-05 | Background sfocato dai colori della copertina | web | v1.0.0 | FATTO |
| CDC-06 | Nuovo layout pagina film + menu azioni (3 dots) | web | v1.0.0 | FATTO |
| CDC-07 | user-select: none tranne titoli, descrizioni, link | web | v1.0.0 | FATTO |
| CDC-08 | Conferma uscita da modifica con cambi non salvati | web | v1.0.0 | FATTO |
| CDC-09 | Nome utente non visibile su mobile | web | v1.0.0 | FATTO |
| CDC-10 | App installabile (PWA) senza barra del browser | web, api | v1.0.0 | FATTO |
| CDC-11 | "Da vedere" divisa in 3 tab: Film, Serie TV, Anime | web | v1.0.0 | FATTO |
| CDC-12 | Icona della webapp | web | v1.0.0 | FATTO |
| CDC-13 | URL dei film con lo slug del titolo invece dell'id | web, api, db | v1.1.0 | FATTO |
| CDC-14 | Notifica push giornaliera: uscite tra 7 giorni | web, api, db | v1.2.0 | IN CORSO |
| CDC-15 | Versione di sito e API in basso a destra | web, api, deploy | v1.0.0 | FATTO |
| CDC-16 | Sblocco dell'account con l'impronta digitale (passkey) | infra, docs | v1.2.0 | IN CORSO |
| CDC-17 | Ricerca TMDB anche nella modifica dei film esistenti | web | v1.1.0 | FATTO |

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

## CDC-14 · Notifica push delle uscite tra 7 giorni
- Dipende da CDC-10 (PWA e service worker).
  - Su iPhone le push arrivano solo con l'app installata nella schermata Home (iOS 16.4+).
  - Su Android e desktop funzionano anche dal browser.
- **Job giornaliero** dentro l'API Go: una goroutine schedulata alle 9:00 Europe/Rome, senza cron esterno, perché la produzione è un solo container.
  - Per ogni owner cerca i film non visti con `release_date = oggi + 7`.
  - Registra cosa ha già notificato, per non mandare doppioni a ogni riavvio e per recuperare un giorno saltato se il container era giù.
- **Web Push** (standard VAPID):
  - chiavi VAPID nel `.env` (`VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_SUBJECT`);
  - invio dal server con una libreria Go Web Push.
- **Iscrizioni**:
  - tabella `push_subscriptions` (owner, endpoint, chiavi p256dh/auth, created_at), con una nuova migration;
  - `POST /api/push/subscribe` e `DELETE /api/push/subscribe`, filtrati per owner;
  - le iscrizioni scadute (risposta 404/410 dal push service) si cancellano.
- **Web**:
  - un pulsante "Attiva notifiche" (nel menu utente) chiede il permesso e registra l'iscrizione;
  - il service worker mostra la notifica col titolo e la copertina del film;
  - toccando la notifica si apre la pagina del film.
- **Testo**: un titolo per notifica se è uno solo, altrimenti un riepilogo ("3 uscite tra una settimana").

## CDC-15 · Versione di sito e API
- In basso a destra mostrare la versione del sito (short commit dell'ultimo commit) e quella delle API.
- Web: short SHA iniettato al build da Vite (es. `VITE_GIT_SHA`).
- API: versione/commit iniettati nel binario Go con `-ldflags`, esposti da un endpoint (es. `GET /api/version`).
- Dockerfile: passare lo SHA come build arg, perché `.git` non è nel contesto di build. `make prod-up` la ricava con `git describe --tags --always --dirty` (tag `vX.Y.Z`, altrimenti lo SHA).
- Se le due versioni differiscono (cache del browser), si vede subito.

## CDC-16 · Sblocco con impronta digitale
- Accesso con impronta (o Face ID / Windows Hello) tramite **passkey WebAuthn**, al posto della password.
- Il login non è nell'app ma in Authelia, quindi il lavoro è quasi tutto nel repo infra (`authelia/configuration.yml`):
  - abilitare `webauthn` con le passkey come login senza password (Authelia ≥ 4.39, `enable_passkey_login`);
  - `display_name` "CinefiloDelCazzo", RP ID uguale al dominio (`edoardohorse.ovh`).
- Ogni utente registra la passkey dalle impostazioni di Authelia (`/auth/settings`): aggiungere in `docs/deploy.md` (o nel README per gli utenti) come farlo.
- Da verificare:
  - funziona anche dall'app installata (CDC-10), visto che il login si apre fuori dallo scope;
  - la durata della sessione Authelia (`remember_me`), per non chiedere l'impronta troppo spesso;
  - la regola di accesso: le passkey contano come un fattore o due (`one_factor` / `two_factor`).
- **Stato (2026-11-29)** — infra `2bda2c1`, `ea830bc`, `4f0fa91`:
  - Authelia 4.39 configurato: `enable_passkey_login`, criteri `preferred`, `attestation_conveyance_preference: none`,
    sessioni 1d/1w/1M, regola segnaposto `two_factor` (senza, le impostazioni non mostrano la registrazione WebAuthn).
  - La registrazione riesce ma la passkey finisce nel gestore Google ("Pixel"); al login risponde Bitdefender con
    una sua passkey vecchia → `Unable to find the credential for the returned credential ID`.
  - Da fare: far salvare la passkey a Bitdefender (servizio preferito su Android, passkey vecchie cancellate),
    oppure usare il gestore Google. Spostato a v1.2.0 per non bloccare v1.1.0.

## CDC-17 · Ricerca TMDB in modifica
- Nella modifica il titolo usa la stessa ricerca TMDB della creazione, partendo dal titolo attuale.
- Scegliere un risultato collega il film (`tmdb_id`/`tmdb_type`) e aggiorna le piattaforme.
- Gli altri campi si riempiono solo se vuoti (descrizione, date, link, copertina); il tipo resta quello del film.
  "Sostituisci tutto con i dati TMDB" sovrascrive tutto.
- "Collegato a TMDB" con "Scollega", che toglie il collegamento al salvataggio.
- Serve per collegare i film importati dal vecchio DB, che non hanno `tmdb_id`.
