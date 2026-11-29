# Deploy

CinefiloDelCazzo gira su `https://edoardohorse.ovh/cinefilodelcazzo` dietro l'infrastruttura condivisa
del repo **edoardohorse_infra**: gateway Caddy (HTTPS), Authelia + LLDAP (login e
utenti), Postgres 18. Qui c'è solo l'app: un container con l'API Go e il frontend
incorporato.

```
internet ─▶ gateway (infra) ─forward_auth─▶ Authelia
               └─ /cinefilodelcazzo/* ─strip_prefix─▶ cinefilo:8080 (rete infra_cinefilo)
                                                └─▶ postgres (stessa rete, DB e ruolo "cinefilo")
```

## Prima installazione

Con l'infra già avviata (`make up` nel suo repo, che crea il DB `cinefilo` e la rete):

```sh
git clone <repository> CinefiloDelCazzo && cd CinefiloDelCazzo
make env            # crea .env
# in .env: DATABASE_URL = output di `make db-url NOME=cinefilo` nel repo infra + &pool_max_conns=3
#          TMDB_API_TOKEN = token di TMDB (facoltativo)
make prod-up        # immagine + avvio; le migrazioni girano all'avvio
```

Gli utenti si creano nel pannello LLDAP dell'infra (`make lldap-tunnel` là):
per entrare in CinefiloDelCazzo un utente deve stare nel gruppo **cinefilo**.

## Aggiornamento

Dal PC (consigliato: la VM ha poca RAM e la build lì è lentissima):

```sh
make deploy DEPLOY_HOST=utente@vm     # o DEPLOY_HOST nel .env locale
```

`make deploy` costruisce l'immagine `cinefilo:<versione>` in locale (versione da
`git describe`, vedi i tag in `status.md`), la copia sulla VM con
`docker save | ssh docker load`, copia `docker-compose.yml` in `DEPLOY_DIR`
(default `~/CinefiloDelCazzo`) e lì riavvia con `--no-build`.
Sulla VM non serve il repo: solo quella cartella con il `.env` di produzione
(creato a mano una volta, non viene mai copiato). Il nome della cartella deve restare
lo stesso, perché il progetto compose si chiama `cinefilo` e aggiorna il container esistente.
Log e stop sulla VM: `docker compose logs -f` / `docker compose down` in quella cartella. PC e VM sono entrambi x86_64: con una VM
ARM servirebbe `docker build --platform linux/arm64`.

In alternativa, direttamente sulla VM:

```sh
make prod-update    # git pull, nuova immagine, riavvio
```

## Notifiche push (facoltative)

Una volta sola: `make vapid` stampa `VAPID_PUBLIC_KEY` e `VAPID_PRIVATE_KEY`; vanno nel
`.env` **della VM** (`~/CinefiloDelCazzo/.env`) insieme a `VAPID_SUBJECT=mailto:<tuo indirizzo>`,
poi `make deploy`. Non rigenerarle: le iscrizioni dei dispositivi esistenti smetterebbero di funzionare.
Ogni utente attiva le notifiche dal menu utente; su iPhone solo dall'app installata (iOS 16.4+).

## Note

- `TRUSTED_PROXY` in `docker-compose.yml` è l'IP fisso del gateway sulla rete
  `infra_cinefilo` (172.31.12.10): se cambia nell'infra, va cambiato anche qui.
- Il percorso pubblico è `PUBLIC_BASE_PATH` (default `/cinefilodelcazzo`): serve sia alla
  build del frontend (base di Vite e del router) sia agli URL delle copertine.
