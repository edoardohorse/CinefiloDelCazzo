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

```sh
make prod-update    # git pull, nuova immagine, riavvio
```

## Note

- `TRUSTED_PROXY` in `docker-compose.yml` è l'IP fisso del gateway sulla rete
  `infra_cinefilo` (172.31.12.10): se cambia nell'infra, va cambiato anche qui.
- Il percorso pubblico è `PUBLIC_BASE_PATH` (default `/cinefilodelcazzo`): serve sia alla
  build del frontend (base di Vite e del router) sia agli URL delle copertine.
