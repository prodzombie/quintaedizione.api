# quintaedizione.api

API REST in Go per l'accesso ai dati del *System Reference Document* di **D&D 5e (edizione 2024)**, in italiano: oggetti, incantesimi, mostri, classi, specie, talenti, condizioni, maestrie, background, linguaggi e regole.

I dati vengono popolati (seeding) a partire dal PDF ufficiale della SRD. Il flusso primario usa due script Python (regex, nessun LLM); se non disponibile, si ricade su una pipeline Go che usa un modello **Claude (Anthropic)** per la strutturazione del testo in JSON — vedi [Seeding dei dati](#seeding-dei-dati-pipeline-srd--db).

## Indice

- [Architettura](#architettura)
- [Stack tecnico](#stack-tecnico)
- [Struttura del progetto](#struttura-del-progetto)
- [Configurazione](#configurazione)
- [Avvio](#avvio)
- [Autenticazione](#autenticazione)
- [Endpoint](#endpoint)
- [API di ricerca](#api-di-ricerca)
- [Seeding dei dati (pipeline SRD → DB)](#seeding-dei-dati-pipeline-srd--db)
- [Migrazioni database](#migrazioni-database)
- [Test](#test)
- [Limiti noti / TODO](#limiti-noti--todo)

## Architettura

Il server (`cmd/server/main.go`) inizializza, in ordine:

1. connessione PostgreSQL (pool di connessioni);
2. cache Redis (opzionale: se non raggiungibile il servizio degrada senza cache, senza bloccare l'avvio);
3. token manager e client store OAuth2;
4. seeding automatico all'avvio se `SEED_PDF_PATH` è impostata e il DB risulta vuoto (flusso Python con fallback Go+Claude, vedi [Seeding dei dati](#seeding-dei-dati-pipeline-srd--db));
5. wiring di 11 domini applicativi (repository → service → handler HTTP) più il modulo di ricerca trasversale;
6. router `gorilla/mux` con le rotte pubbliche (`/health`, `/openapi.json`, `/oauth2/token`) e il sottorouter `/rest` protetto.

Le richieste su `/rest` attraversano questa catena di middleware:

```
richiesta → autenticazione OAuth2 (JWT) → validazione conformità OpenAPI → cache Redis (solo GET) → handler di dominio
```

Ogni dominio in `internal/<dominio>/` segue lo stesso pattern (architettura esagonale semplificata):

| File | Responsabilità |
|---|---|
| `models.go` | struct di dominio corrispondenti agli schemi OpenAPI |
| `interfaces.go` | interfacce `Service` e `Repository` |
| `errors.go` | errori tipizzati del dominio |
| `service.go` | logica applicativa (liste, filtri, lookup per id) |
| `persistence/postgres.go` | query SQL verso PostgreSQL |
| `responses.go` | DTO di risposta |
| `transports/http.go` | handler HTTP e registrazione delle rotte |

Tipi condivisi tra domini vivono in `internal/common/`:

- `common/types.go`: enum ed elementi comuni (caratteristiche, abilità, competenze, tipi di danno, condizioni, dadi, ecc.);
- `common/effetti/`: sistema polimorfico `Effetto` / `Modificatore` (oltre 20 tipi di modificatore, serializzati come JSONB);
- `common/tratto/`: struttura `Tratto`, riusata da specie, background, classi, talenti e mostri.

## Stack tecnico

- **Go 1.25**
- `gorilla/mux` — routing HTTP
- `lib/pq` — driver PostgreSQL
- `redis/go-redis/v9` — cache
- `golang-jwt/jwt/v5` — token OAuth2 (JWT, HS256)
- `getkin/kin-openapi` — validazione delle risposte contro lo swagger
- `anthropics/anthropic-sdk-go` — parsing LLM in fase di seeding
- `ledongthuc/pdf` — estrazione testo dai PDF della SRD
- `pdfcpu/pdfcpu` e `go-pdf/fpdf` — compilazione dei moduli PDF, unione di documenti e pagine disegnate da zero (`internal/pdf`)

## Struttura del progetto

```
cmd/
  server/         entrypoint del server HTTP
  seeder/         CLI standalone per il seeding da PDF
  amministra/     CLI di amministrazione (scope prima-parte, trasferimento dei contenuti, file SQL)
apps/
  studio/         lo Studio: l'interfaccia per gli utenti (porta 8095)
  condiviso/      codice comune dello Studio (accesso, archivio, motore dei moduli)
internal/
  auth/           autenticazione via API key (X-API-Key) — attualmente non montata sul router
  oauth2/         server OAuth2 (client credentials, refresh, password per la prima parte) + middleware JWT
  cache/          middleware di cache HTTP su Redis
  middleware/     validazione di conformità OpenAPI (swagger)
  common/         tipi ed enum condivisi (effetti, tratti, ...)
  ricerca/        API di ricerca trasversale su più domini
  incontri/       budget di PE e difficoltà degli incontri
  contenuti/      contenuti creati dagli utenti (archivio separato dall'SRD, con pubblicazione approvata da un amministratore)
  deck/           mazzi di incantesimi: incantesimi disponibili per classe e livello, PDF delle carte
  pdf/            servizio PDF: moduli compilati, documenti uniti, pagine nuove
  amministrazione/ /rest/io, /rest/registrazioni, /rest/admin/... e POST /auth/registrati
  utenti/         utenti fisici (registrazione, approvazione, password, strumenti dello Studio)
  seeder/         pipeline Go+Claude di estrazione/parsing/normalizzazione/scrittura dati SRD (fallback)
  seeder/pyseed/  orchestrazione del seeding v2 (schema + script Python + caricamento SQL)
  oggetti/ incantesimi/ mostri/ classi/ specie/ talenti/
  condizioni/ maestrie/ background/ linguaggi/ regole/   domini REST (uno per entità)
db/migrations/    migrazioni SQL (000-012, in via di sostituzione — vedi sotto)
db/seed/          seed SQL già generati, caricati direttamente se presenti (vedi db/seed/README.md)
assets/srd/       PDF/JSON/markdown della SRD e script Python di preprocessing
```

## Configurazione

Copiare/creare un file `.env` nella root con le seguenti variabili:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=
DB_NAME=DND_5E_2024
DB_SSLMODE=disable

# Server
SERVER_PORT=8083

# Redis (opzionale)
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

# OAuth2 / JWT
JWT_SECRET=
JWT_ISSUER=quintaedizione.api

# Refresh token degli utenti (sessione dello Studio)
REFRESH_TOKEN_TTL=720h

# Refresh token OAuth2 M2M diretto (/oauth2/token) — volutamente breve
OAUTH2_REFRESH_TOKEN_TTL=1h

# Bootstrap admin (opzionale) — se entrambe impostate e nessun admin esiste
# ancora, il server ne crea uno all'avvio (idempotente, nessun duplicato)
ADMIN_BOOTSTRAP_EMAIL=
ADMIN_BOOTSTRAP_PASSWORD=

# Notifiche email (SMTP diretto — se SMTP_HOST è vuoto, le notifiche sono
# saltate senza bloccare registrazione/approvazione)
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASSWORD=
SMTP_FROM=no-reply@quintaedizione.api
ADMIN_NOTIFY_EMAIL=

# Anthropic (necessaria solo per il fallback LLM del seeding)
ANTHROPIC_API_KEY=
SEED_PDF_PATH=assets/srd/srd-5e-2024.pdf

# Seeding v2 (Python) — facoltative, hanno tutte un default sensato
SEED_DIR=db/seed
SEED_SCRIPTS_DIR=assets/srd
SEED_SOURCE_PDF_PATH=assets/srd/srd-5e-2024-IT.pdf
SEED_SCHEMA_FILE=db/migrations/srd_tables_migration
PYTHON_EXECUTABLE=

# Facoltative
OPENAPI_SPEC_PATH=internal/middleware/Dnd_swagger_v1.yaml
OPENAPI_STRICT_MODE=false
```

> **Nota:** `OPENAPI_SPEC_PATH` ha come valore predefinito il percorso relativo `internal/middleware/Dnd_swagger_v1.yaml`: va impostato solo se il server si avvia da un'altra cartella. Lo stesso contratto è servito in JSON su `GET /openapi.json`.

Non committare mai `.env` con credenziali reali: contiene la password del DB, il segreto JWT e la chiave API Anthropic. Il file `.env.example` elenca tutte le variabili senza valori; i segreti non hanno valori predefiniti nel codice, e senza `JWT_SECRET` il server non parte.

## Avvio

Con `make` (richiede un ambiente con `bash`/WSL o Git Bash su Windows):

```sh
make run              # avvia il server (carica .env)
make build            # compila il binario in bin/server
make test             # esegue tutti i test
make test-coverage    # test con report di coverage HTML
make test-integration # test di integrazione su internal/oggetti (richiede DB attivo)
make migrate          # applica db/migrations/001_create_oggetti.sql
```

Su Windows, in alternativa, tramite PowerShell:

```powershell
powershell -ExecutionPolicy Bypass -File .\run.ps1
```

`run.ps1` carica le variabili da `.env` nell'ambiente del processo e avvia `go run ./cmd/server/main.go`.

## Autenticazione

L'API espone un flusso **OAuth2 client-credentials** per applicazioni M2M, un login email+password per utenti fisici, entrambi con registrazione ad approvazione admin, tier/quota giornaliera e refresh automatico del token. L'interfaccia per gli utenti fisici è lo Studio (`apps/studio`, vedi il suo README): il login passa dal grant `password` riservato ai client di prima parte (vedi [più sotto](#utenti-fisici-grant-password-e-client-di-prima-parte)). Il vecchio frontend di test in htmx (`/app/*`) è stato tolto il 5/12/2026; il suo codice è archiviato in `docs/riferimento/`.

```sh
curl --request POST http://localhost:8083/oauth2/token \
  --header "Content-Type: application/x-www-form-urlencoded" \
  --data "grant_type=client_credentials&client_id=<client_id>&client_secret=<client_secret>"
```

La risposta contiene un JWT (HS256, firmato con `JWT_SECRET`), un `refresh_token` (estensione rispetto alla RFC 6749 — non prevista per client_credentials, aggiunta per evitare di dover conservare il `client_secret` a lungo termine, ma deliberatamente a vita breve — **1h di default**, `OAUTH2_REFRESH_TOKEN_TTL` — perché il client possiede già il `client_secret` a lungo termine e non ha bisogno di un secondo bearer token altrettanto longevo) e va usato come Bearer token sulle rotte protette:

```sh
curl --request GET http://localhost:8083/rest/oggetti \
  --header "Authorization: Bearer <token>"
```

Per rinnovare l'access token senza ripresentare client_id/secret:

```sh
curl --request POST http://localhost:8083/oauth2/token \
  --data "grant_type=refresh_token&refresh_token=<refresh_token>"
```

Il refresh token **ruota** ad ogni uso: la risposta ne contiene uno nuovo, quello presentato viene revocato e non è più riutilizzabile (tabella `oauth2_refresh_tokens`, solo l'hash sha256 è persistito).

È presente anche un middleware di autenticazione via `X-API-Key` (`internal/auth/`), ma non è attualmente collegato al router in `cmd/server/main.go`: l'autenticazione attiva è quella OAuth2.

### Utenti fisici: grant password e client di prima parte

Un utente fisico ottiene un token suo (`owner_type="utente"`, con il suo tier e i suoi scope) solo tramite un'applicazione di fiducia: un client con lo scope `prima-parte` (lo Studio). Il client si autentica con le sue credenziali e presenta email e password dell'utente:

```sh
curl --request POST http://localhost:8083/oauth2/token \
  --user "<client_id>:<client_secret>" \
  --data "grant_type=password&username=<email>&password=<password>"
```

Valgono i controlli del login: utente approvato e attivo, password giusta e non scaduta. La risposta contiene anche un refresh token valido `REFRESH_TOKEN_TTL` (30 giorni); il rinnovo di un token di utente richiede di nuovo le credenziali del client di prima parte. Un client senza `prima-parte` riceve `401`. Lo scope si assegna con `go run ./cmd/amministra prima-parte <client_id>`.

Con il token dell'utente:

| Metodo | Path | Descrizione |
|---|---|---|
| GET | `/rest/io` | chi sono: email, nome, tier, scope, strumenti richiesti e approvati, scadenza della password |
| POST | `/rest/io/password` | cambio della password (`attuale`, `nuova`, almeno 10 caratteri); toglie l'obbligo di cambio |
| POST | `/rest/registrazioni` | (solo client `prima-parte`) registrazione di un utente con gli strumenti richiesti, per la pagina «Registrati» dello Studio |

### Registrazione: client M2M o utente fisico

Un unico endpoint gestisce entrambi i tipi di registrazione, distinti dal campo `tipo`:

```sh
# applicazione M2M (consumo API in sola lettura)
curl --request POST http://localhost:8083/auth/registrati \
  --header "Content-Type: application/json" \
  --data '{"tipo":"client","email":"tu@esempio.it","nome":"Il tuo nome"}'

# utente fisico (email+password, per lo Studio; dallo Studio si usa
# la sua pagina «Registrati», che scrive anche gli strumenti richiesti)
curl --request POST http://localhost:8083/auth/registrati \
  --header "Content-Type: application/json" \
  --data '{"tipo":"utente","email":"tu@esempio.it","nome":"Il tuo nome"}'
```

**Le credenziali (`client_secret` o password) non vengono mai restituite qui**: la richiesta nasce con `stato_registrazione='in_attesa'`, senza alcun secret. Se l'email è già registrata (in qualsiasi stato), risponde `409 Conflict`. Se configurato `ADMIN_NOTIFY_EMAIL` + `SMTP_HOST`, l'admin riceve una email di notifica; il richiedente riceve una conferma di ricezione.

### Approvazione, rifiuto, revoca (admin)

Le azioni admin sono rotte REST (scope `admin`), usate dallo strumento «Amministrazione» dello Studio:

| Metodo | Path | Descrizione |
|---|---|---|
| GET | `/rest/admin/utenti` | utenti, con stato, tier e strumenti richiesti e approvati |
| POST | `/rest/admin/utenti/{id}/approva` | approva; nel corpo facoltativi `strumenti` (senza, quelli chiesti) e `tier`; restituisce la password provvisoria |
| POST | `/rest/admin/utenti/{id}/rifiuta`, `.../revoca`, `.../riattiva` | rifiuto, revoca, riattivazione |
| POST | `/rest/admin/utenti/{id}/credenziali` | nuova password provvisoria |
| PUT | `/rest/admin/utenti/{id}/accesso` | strumenti approvati e tier |
| GET | `/rest/admin/client` | client M2M |
| POST | `/rest/admin/client/{id}/approva`, `.../rifiuta`, `.../revoca`, `.../riattiva` | come per gli utenti; l'approvazione restituisce il `client_secret` |
| GET | `/rest/admin/tier` | le fasce di quota |
| GET | `/rest/admin/registro` | ultime righe di `chiamate_log` |

La coda dei contenuti in attesa di pubblicazione si legge con `GET /rest/contenuti?ambito=in-attesa` e si decide con `POST /rest/contenuti/{id}/decisione` (vedi più sotto). Solo all'approvazione vengono generate le credenziali (`client_secret` o password provvisoria), restituite in chiaro una sola volta e inviate via email al richiedente (mai persistite in chiaro, mai mostrate di nuovo).

Gli strumenti dello Studio richiesti alla registrazione sono una scorciatoia di piano: l'admin approva quelli che vuole, e lo Studio mostra solo quelli approvati (l'admin li vede tutti).

`stato_registrazione` (`in_attesa`/`approvato`/`rifiutato`) e `attivo` (revocabile in qualsiasi momento su un account già approvato) sono **indipendenti**: revocare un account non ne cambia lo stato di registrazione, e un account revocato può essere riattivato senza dover essere riapprovato.

**Bootstrap del primo admin**: non esiste un endpoint per crearlo (evita di esporre pubblicamente la creazione di un account con privilegi). Due strade, entrambe idempotenti — un admin già esistente non viene mai duplicato o sovrascritto:

- **Automatica** (consigliata per lo sviluppo locale): imposta `ADMIN_BOOTSTRAP_EMAIL`/`ADMIN_BOOTSTRAP_PASSWORD` in `.env` — se non esiste ancora nessun utente con scope `admin`, il server ne crea uno all'avvio (utente fisico, password non temporanea, valida 6 mesi come una password scelta normalmente). Nessun segreto finisce in git: le variabili restano solo nel tuo `.env` locale, non versionato.
- **Manuale** (per un deploy reale, dove le credenziali admin non devono transitare da un file `.env`): un `INSERT` a mano una tantum, sia per un client M2M sia per un utente fisico:

```sql
-- client M2M admin
INSERT INTO oauth2_clients (id, client_secret, descrizione, scopes, attivo, email, nome, tier, stato_registrazione)
VALUES ('cli_admin', '<hash-bcrypt-del-secret>', 'Admin', ARRAY['read:all','admin'], true, 'admin@tuodominio.it', 'Admin', 'admin', 'approvato');

-- oppure utente fisico admin (per accedere allo Studio con email+password) —
-- richiede_cambio_password/password_scade_il espliciti: un bootstrap
-- manuale imposta già una password "vera", non va trattata come temporanea
-- (altrimenti scadrebbe dopo 1h, vedi "Ciclo di vita della password" sotto)
INSERT INTO utenti (id, email, password_hash, nome, tier, scopes, stato_registrazione, attivo, richiede_cambio_password, password_scade_il)
VALUES ('utn_admin', 'admin@tuodominio.it', '<hash-bcrypt-della-password>', 'Admin', 'admin', ARRAY['admin'], 'approvato', true, false, now() + interval '6 months');
```

### Tier e quota giornaliera

Tre fasce in tabella `oauth2_tiers` (modificabile senza redeploy, non hardcoded): `base` (100 chiamate/giorno), `premium` (2000/giorno), `admin` (illimitato). Ogni richiesta su `/rest/*` incrementa un contatore giornaliero per consumer (`oauth2_uso_giornaliero`, Postgres — non Redis, vedi nota sotto); oltre soglia risponde `429 Too Many Requests` con header `Retry-After`/`X-RateLimit-Limit`/`X-RateLimit-Remaining`. Client M2M e utenti fisici condividono lo stesso schema di tier/quota, distinti internamente da una coppia `owner_type` (`client`/`utente`) + `owner_id`, non da una FK diretta (una singola colonna non può puntare a due tabelle — stesso trade-off già in uso per la tabella `tratti`).

### Ciclo di vita della password (solo utenti fisici)

I client M2M non hanno alcun concetto di scadenza: il `client_secret` generato all'approvazione resta valido finché il client non viene revocato. Per gli **utenti fisici** invece:

- La password generata da `ApproveUser` (o rigenerata dall'admin, vedi sotto) è **temporanea**: valida solo 1h. Se non usata per completare il cambio password entro quella finestra, il login viene rifiutato (`401`, "Credenziali scadute") e serve l'intervento di un admin.
- Al primo accesso con la password temporanea, lo Studio porta l'utente sulla pagina di cambio password, che chiama `POST /rest/io/password` (richiede la password attuale, minimo 10 caratteri).
- La password scelta dall'utente è valida **6 mesi**; **7 giorni prima della scadenza** riceve un'email di promemoria (job in background, gira una volta al giorno — vedi `SMTP_HOST` sotto per l'invio effettivo).
- Se la password temporanea scade senza essere mai stata usata, l'utente resta bloccato: nello strumento «Amministrazione» dello Studio (o con `POST /rest/admin/utenti/{id}/credenziali`) l'admin genera una nuova password temporanea (stessa validità 1h) e la invia via email.

### Log per-chiamata (admin)

Ogni chiamata autenticata su `/rest/*` (chi, quando, endpoint, metodo, status code) è registrata in `chiamate_log`, consultabile con `GET /rest/admin/registro` e nello strumento «Amministrazione» dello Studio — che mostrano il `client_id` per le chiamate M2M e l'**email** per quelle di utenti fisici (l'id interno `utn_...` non sarebbe leggibile a colpo d'occhio). È un log dettagliato, distinto dal contatore aggregato giornaliero usato per il rate limiting: non incide sulle decisioni di throttling, serve solo a scopo di audit. **Retention: 1 mese** — le righe più vecchie vengono eliminate automaticamente dallo stesso job in background del promemoria password.

### Sessione dello Studio

Lo Studio tiene la sessione sul suo server: il browser riceve solo il cookie `studio_sessione` (`HttpOnly; SameSite=Lax`), mentre token e refresh token dell'utente restano nel processo dello Studio, che li rinnova da solo. Il cookie non è leggibile da JavaScript (`document.cookie` non lo espone), il che blocca il furto via XSS. Dettagli nel README dello Studio (`apps/studio/README.md`, sezione «Accesso»).

La vecchia sessione BFF dell'API (`POST /auth/login`, `POST /auth/logout`, cookie `session_id`) e il frontend htmx `/app/*` sono stati tolti con la fase 7 del piano dello Studio; la tabella `web_sessions` resta nel database ma non si usa più.

### Amministrazione da riga di comando

`go run ./cmd/amministra <comando>` (legge le variabili del database dall'ambiente, come il server):

- `prima-parte <client_id>`: aggiunge lo scope `prima-parte` a un client (lo Studio);
- `admin`: mostra gli admin presenti;
- `trasferisci <client_id> <email> [--prova]`: passa contenuti, documenti e immagini dell'archivio da un client a un utente (con `--prova` conta soltanto);
- `sql <file>`: esegue un file SQL (per le migrazioni, dove `psql` non c'è).

### Variabili d'ambiente aggiuntive

- `REFRESH_TOKEN_TTL` (default `720h`, 30 giorni): validità del refresh token degli **utenti** (grant `password` dei client di prima parte, cioè la sessione dello Studio) — volutamente lunga, sostiene il rinnovo silenzioso senza un nuovo login.
- `OAUTH2_REFRESH_TOKEN_TTL` (default `1h`): validità del refresh token emesso ai client M2M (`client_credentials`/`refresh_token` su `/oauth2/token`) — volutamente breve, un client M2M può sempre riautenticarsi con `client_id`/`client_secret`, che già possiede a lungo termine.
- `ADMIN_BOOTSTRAP_EMAIL`/`ADMIN_BOOTSTRAP_PASSWORD`: se entrambe impostate e nessun admin esiste ancora, il server ne crea uno all'avvio — vedi [Bootstrap del primo admin](#approvazione-rifiuto-revoca-admin).
- `SMTP_HOST`/`SMTP_PORT`/`SMTP_USER`/`SMTP_PASSWORD`/`SMTP_FROM`: notifiche email (SMTP diretto via `net/smtp`, nessuna nuova dipendenza — gestisce già STARTTLS su porta 587). Se `SMTP_HOST` è vuoto, le notifiche sono semplicemente saltate (loggato un WARN all'avvio): registrazione/approvazione restano comunque pienamente funzionanti. Per test locali, un servizio come [Mailtrap](https://mailtrap.io) o [Ethereal](https://ethereal.email) fornisce credenziali SMTP sandbox gratuite senza inviare email reali.
- `ADMIN_NOTIFY_EMAIL`: indirizzo che riceve la notifica di ogni nuova richiesta di registrazione.

## Endpoint

Rotte pubbliche:

| Metodo | Path | Descrizione |
|---|---|---|
| POST | `/oauth2/token` | rilascio token OAuth2 (`client_credentials`, `refresh_token`, `password` per i client di prima parte) |
| POST | `/auth/registrati` | richiesta di registrazione di un client M2M o di un utente |
| GET | `/health` | health check |
| GET | `/openapi.json` | il contratto dell'API: la specifica OpenAPI in JSON, con ETag (esito 79) |

Archivio delle applicazioni (prefisso `/rest`, JWT Bearer richiesto): ciò che un'applicazione salva per conto di chi la usa, visibile solo al proprietario. Lo usa lo Studio per carte, bozze, schede, incontri e immagini (tabelle applicative `archivio_documenti` e `archivio_immagini`, migrazione `db/migrations/aggiornamenti/2026-11-23_archivio.sql`):

| Metodo | Path | Descrizione |
|---|---|---|
| GET | `/rest/archivio/{strumento}` | i documenti di chi chiama in uno strumento |
| GET, PUT, DELETE | `/rest/archivio/{strumento}/{id-documento}` | un documento (un oggetto JSON libero, al più 2 MB) |
| POST | `/rest/immagini` | carica un'immagine (PNG, JPEG, WebP, GIF, al più 15 MB); il nome è l'impronta del contenuto |
| GET | `/rest/immagini/{nome}` | un'immagine caricata da chi chiama |

Rotte protette (prefisso `/rest`, JWT Bearer richiesto), una coppia lista/dettaglio per dominio:

| Dominio | Lista | Dettaglio |
|---|---|---|
| oggetti | `GET /rest/oggetti` | `GET /rest/oggetti/{id-oggetto}` |
| incantesimi | `GET /rest/incantesimi` | `GET /rest/incantesimi/{id}` |
| mostri | `GET /rest/mostri` | `GET /rest/mostri/{id}` |
| classi | `GET /rest/classi` | `GET /rest/classi/{id-classe}` (+ `sotto-classi`) |
| specie | `GET /rest/specie` | `GET /rest/specie/{id}` |
| talenti | `GET /rest/talenti` | `GET /rest/talenti/{id}` |
| condizioni | `GET /rest/condizioni` | `GET /rest/condizioni/{id-condizione}` |
| maestrie | `GET /rest/maestrie` | `GET /rest/maestrie/{id-maestria}` |
| background | `GET /rest/background` | `GET /rest/background/{id-background}` |
| linguaggi | `GET /rest/linguaggi` | `GET /rest/linguaggi/{id-linguaggio}` |
| regole | `GET /rest/regole` | `GET /rest/regole/{id-regola}` |

Difficoltà degli incontri (sezione "Difficoltà dei combattimenti" dell'SRD):

- `GET /rest/incontri/budget-pe`: la tabella "Budget di PE per personaggio", livelli 1–20 per le difficoltà Facile, Media e Difficile;
- `GET /rest/incontri/mostri`: elenco leggero dei mostri (id, nome, taglia, tipo di creatura, grado sfida, `pe`, `pe-nella-tana`) con i filtri `nome`, `tipo-creatura`, `taglia`, `grado-sfida`, `pe-massimo`, più `$limit` (default 20, massimo 100) e `$offset`; ordinato per PE decrescenti. I 5 mostri evocati compaiono senza `pe` e con `grado-sfida` nullo, e sono esclusi quando si usa `pe-massimo`; Con `fonte=utenti` l'elenco è quello dei mostri creati dagli utenti visibili a chi chiama (propri e pubblici), con gli stessi filtri e lo stesso ordine;
- `POST /rest/incontri/calcolo`: riceve `livelli` (il livello di ogni personaggio, es. `[3, 3, 5]`) e, facoltativi, i `mostri` (`id-mostro`, `quantità`, `nella-tana`); restituisce budget del gruppo, PE spesi, residuo per difficoltà e difficoltà risultante. Il budget è la somma dei budget di ogni personaggio al proprio livello (con livelli uguali coincide con la regola dell'SRD); la difficoltà è la più bassa il cui budget copre i PE spesi, `Mortale` se li supera tutti. Un mostro senza punti esperienza (le cinque creature evocate) dà 400, un `id-mostro` inesistente 404. `id-mostro` può essere anche l'id di un contenuto di tipo mostro (`cu-...`) visibile a chi chiama: uno non visibile dà 404 come uno inesistente.

Mazzi di incantesimi:

- `POST /rest/incantesimi/disponibili`: riceve `classi` (`id-classe`, `livello`, facoltativa `id-sotto-classe`; più classi per il multiclasse) e restituisce gli incantesimi che il personaggio può scegliere, in forma leggera e ordinati per livello e nome. Regola: per ogni classe, la sua lista fino al livello massimo degli slot che la classe dà da sola a quel livello, più i trucchetti se li conosce; la sottoclasse aggiunge i suoi incantesimi sempre preparati. Facoltativi: `tutti-i-livelli` (toglie il limite degli slot), `documentazione-di-riferimento` (assente: tutto il catalogo; elenco vuoto: niente catalogo), `contenuti-utente` (`pubblici`, `miei`), `includi` (incantesimi da restituire comunque; quelli inesistenti o non visibili tornano in `non-trovati`);
- `POST /rest/incantesimi/carte`: riceve `incantesimi` (da 1 a 200 id, del catalogo o di contenuti di tipo incantesimo, nell'ordine delle carte) e restituisce il PDF: carte da 63 × 88 mm, 9 per pagina A4 con i segni di taglio, una per incantesimo. Il testo si riduce fino a 6 punti; se non entra, la carta riporta la `sintesi` dell'incantesimo e lo dichiara nel piede; senza sintesi il testo è abbreviato e l'id compare nell'intestazione `X-Carte-Abbreviate`. Un id inesistente o non visibile dà 400 con l'elenco.

Contenuti creati dagli utenti (archivio separato: i GET dei domini restano il solo SRD):

- `GET /rest/contenuti`: i propri contenuti e quelli pubblici; filtri `tipo`, `nome`, `ambito` (`miei`, `pubblici`, `tutti`, e `in-attesa` per i soli amministratori), `$limit` (default 20, massimo 100), `$offset`;
- `POST /rest/contenuti`: crea un contenuto privato (`tipo`, `nome`, `dati`). I `dati` devono rispettare lo schema del tipo nello swagger; i tipi sono `incontro` (schema `IncontroSalvato`: `livelli`, `difficoltà-desiderata`, `mostri`, `descrizione`; controllato con le regole di `/rest/incontri/calcolo`), `incantesimo` (schema `DatiIncantesimo`: un incantesimo senza `id` e `documentazione-di-riferimento`, con le classi indicate per id; proprietà in più rifiutate), `deck` (schema `Deck`: `classi`, `incantesimi` in ordine, `descrizione`; classi, sottoclassi e incantesimi devono esistere), `oggetto` (schema `DatiOggetto`: un oggetto senza `id` e documento; in `proprieta` è ammessa la sola chiave del suo tipo) e `mostro` (schema `DatiMostro`: un mostro senza `id` e documento; al più un valore di punti esperienza base e uno "nella tana");
- `GET`/`PUT`/`DELETE /rest/contenuti/{id-contenuto}`: lettura (proprietario, amministratori, o chiunque se pubblico), modifica (solo il proprietario; riporta il contenuto a privato), cancellazione (proprietario o amministratore);
- `POST /rest/contenuti/{id-contenuto}/richiesta-pubblicazione`: il proprietario mette in attesa un contenuto privato o rifiutato;
- `POST /rest/contenuti/{id-contenuto}/decisione`: un amministratore approva o rifiuta (`esito`, `nota`) un contenuto in attesa.

Stati: `privato` → `in attesa` → `pubblico` oppure `rifiutato`. Un contenuto che chi chiama non può vedere risponde 404; un'operazione non consentita su un contenuto visibile 403; uno stato che non la consente 409. Ogni contenuto ha `documentazione-di-riferimento: "Contenuto utente"` e `mio` (true se è di chi chiama); il proprietario non è mai esposto.

Le sottoclassi sono annidate sotto le classi:

- `GET /rest/classi/{id-classe}/sotto-classi`
- `GET /rest/classi/{id-classe}/sotto-classi/{id-sotto-classe}`

Le liste supportano parametri comuni di filtro/paginazione (`nome`, filtri specifici per dominio, `sort`, `$limit`, `$offset`); i dettagli dei filtri disponibili per ogni dominio sono definiti in `internal/<dominio>/transports/http.go` e nello swagger `internal/middleware/Dnd_swagger_v1.yaml` (versione 2.0 del contratto; `Dnd_swagger_v0.yaml` resta come riferimento della versione 1.0).

Ogni risposta GET sulle rotte `/rest` viene validata contro lo swagger (log di warning, oppure errore 500 se `OPENAPI_STRICT_MODE=true`) e, se andata a buon fine, messa in cache su Redis (header `X-Cache: HIT|MISS`). Fa eccezione `/rest/contenuti`, che dipende da chi chiama e non passa mai dalla cache.

## API di ricerca

`POST /rest/ricerca` permette ricerche testuali/regex trasversali su più domini in un'unica chiamata:

```sh
curl --request POST http://localhost:8083/rest/ricerca \
  --header "Content-Type: application/json" \
  --header "Authorization: Bearer <token>" \
  --data '{
    "tipi": ["INCANTESIMI"],
    "perimetro-ricerca": [
      { "nome-attributo": "nome", "parola-chiave": ".*fuoco.*" }
    ],
    "campi-in-risposta": ["id", "scuola-di-magia", "durata", "gittata", "concentrazione"]
  }'
```

Corpo della richiesta (`ContestoRicerca`):

| Campo | Tipo | Descrizione |
|---|---|---|
| `tipi` | array | domini su cui cercare (es. `INCANTESIMI`, `MOSTRI`, `CLASSI`, `SOTTOCLASSI`, `SPECIE`, `BACKGROUND`, `OGGETTI`, `TALENTI`, `MAESTRIE`, `REGOLE`, `CONDIZIONI`) |
| `condizione` | `"and"` \| `"or"` | come combinare i criteri in `perimetro-ricerca` (default `"and"`) |
| `perimetro-ricerca` | array | coppie `nome-attributo` / `parola-chiave` (regex) |
| `campi-in-risposta` | array | campi da restituire, `"*"` per tutti |
| `ordina-per-campo`, `sort` | string | ordinamento risultati |
| `$limit`, `$offset` | number | paginazione (`$limit: -1` = tutti i record, default) |

### Suggerimenti per nome (`GET /rest/ricerca/suggerimenti`)

Ricerca leggera per nome su tutti i domini, pensata per i suggerimenti mentre si digita:

```sh
curl "http://localhost:8083/rest/ricerca/suggerimenti?q=fuoco&\$limit=10" --header "Authorization: Bearer <token>"
# {"query":"fuoco","suggerimenti":[{"tipo":"MOSTRI","id":"fuoco-fatuo-dnd-2024","nome":"Fuoco fatuo"}, ...]}
```

| Parametro | Descrizione |
|---|---|
| `q` | testo da cercare nel nome, almeno 2 caratteri (obbligatorio); senza distinzione di maiuscole e accenti (`oscurita` trova "Oscurità") |
| `tipi` | domini su cui cercare, ripetibile o separato da virgole (es. `tipi=MOSTRI,INCANTESIMI`); default tutti, `LINGUAGGI` incluso |
| `$limit` | numero massimo di suggerimenti (default 10, massimo 50) |

Ordinamento: prima i nomi che iniziano con `q`, poi quelli con una parola che inizia con `q`, poi quelli che lo contengono; a parità, i nomi più corti. Per le sottoclassi è valorizzato `id-classe-associata`, necessario per il dettaglio annidato. Un'unica query `UNION ALL` sulle colonne nome delle tabelle principali (`internal/ricerca/persistence/suggerimenti.go`).

**Note sul comportamento** (verificato sul codice l'11/10/2026):

- i risultati di `POST /rest/ricerca` sono completi come quelli delle rotte dirette: la ricerca trova gli id sulla tabella principale e poi carica ogni voce con la stessa lettura di `GET /rest/<dominio>/{id}`, sotto-tabelle comprese. Il costo è una lettura completa per risultato: conviene sempre indicare `$limit`;
- `campi-in-risposta` usa i nomi JSON della risposta (gli stessi dello swagger, con i trattini), non i nomi delle colonne;
- i nomi accettati nei filtri e nell'ordinamento sono un elenco fisso per tipo (`ColonneTipo` in `internal/ricerca/models.go`) e due non coincidono con lo swagger: `doc-riferimento` (nello swagger `documentazione-di-riferimento`) e, per gli oggetti, `rarita` (nello swagger `rarità`).

## Seeding dei dati (pipeline SRD → DB)

Quando il server parte con `SEED_PDF_PATH` impostata e rileva un database vuoto (`SELECT COUNT(*) FROM incantesimi = 0`), l'auto-seed (`runAutoSeed` in `cmd/server/main.go`) gira **in modo sincrono prima** del bootstrap dell'admin e dell'avvio del frontend (che leggono tabelle create dallo schema: su un database appena creato partivano prima che esistessero), e prova, in ordine:

```
0. le tabelle target esistono già?          no → crea lo schema da db/migrations/srd_tables_migration
1. db/seed/primary/seed_completo.sql esiste?  sì → caricalo direttamente in Postgres
                                                no → genera con Python (v. sotto), poi caricalo
2. qualunque errore nei passi 0-1 → fallback sulla pipeline Go+Claude (v. sotto)
```

### Flusso primario: script Python (`internal/seeder/pyseed/`)

Nessuna chiamata LLM: `assets/srd/srd_preprocessor.py` converte il PDF della SRD in un JSON normalizzato (via regex, richiede i pacchetti pip in `assets/srd/requirements.txt`: `pdfplumber`, `PyMuPDF`), poi `assets/srd/srd_to_db.py` converte quel JSON in `seed_completo.sql` (un unico `BEGIN; ... COMMIT;` con `INSERT` a id deterministici). Il pacchetto Go `internal/seeder/pyseed` orchestra questi due script come sottoprocessi e carica il risultato in Postgres con una singola `db.ExecContext` (lib/pq supporta più statement `;`-separati in una query senza parametri, senza bisogno del binario `psql`).

**Gli script Python vengono lanciati solo se `db/seed/primary/seed_completo.sql` non esiste ancora su disco.** Dopo questo refactor il file è già presente (spostato da `assets/srd/srd_seed.sql`), quindi al primo avvio Python non viene invocato: si carica direttamente il seed pronto. Per rigenerarlo da zero, vedi `db/seed/README.md`.

### Fallback: pipeline Go+Claude (`internal/seeder/`)

Se il flusso Python fallisce per qualunque motivo (script assenti, Python non installato, errore di parsing, SQL non valido), si ricade sulla pipeline preesistente:

```
PDF → estrazione testo/sezioni (regex) → parsing (regole + Claude) → normalizzazione → validazione incrociata → scrittura su Postgres
```

1. **Estrazione** (`internal/seeder/extractor/pdf.go`): il testo viene estratto pagina per pagina e segmentato in sezioni (mostro / incantesimo / classe / specie / regola) tramite pattern regex su intestazioni e statblock, con un algoritmo a due passate pensato per il layout a doppia colonna del PDF.
2. **Parsing** (`internal/seeder/parser/`):
   - per **mostri** e **incantesimi** viene prima estratta via regex la parte strutturata dello statblock/intestazione (CA, PF, velocità, caratteristiche, GS per i mostri; livello, scuola, tempo di lancio, gittata, componenti, durata per gli incantesimi); il resto (tratti, azioni, descrizione, effetti) viene completato da un modello **Claude**, tramite `anthropic-sdk-go` (modello configurato: costante `anthropic.ModelClaudeOpus4_6`, `max_tokens=8096`);
   - per gli altri domini il parsing è interamente demandato al modello, con un prompt di sistema che impone la restituzione di un array JSON puro (nessun preambolo/markdown).
3. **Normalizzazione** (`internal/seeder/normalizer/`): valida i JSON prodotti, applica default (es. `documentazione-di-riferimento: "DND 2024"`) e genera un id deterministico dallo slug del nome se assente.
4. **Validazione incrociata**: verifica l'integrità dei riferimenti tra domini prima della scrittura.
5. **Scrittura** (`internal/seeder/writer/postgres.go`): insert idempotenti (`ON CONFLICT (id) DO NOTHING`), con stato di avanzamento tracciato per tipo entità nella tabella `seeder_state`.

Questa pipeline resta disponibile anche **manualmente via CLI**, con `cmd/seeder` (non toccato da questo refactor):

```sh
go run ./cmd/seeder -pdf assets/srd/srd-5e-2024-IT.pdf -tipi all
go run ./cmd/seeder -tipi incantesimi -entita "palla di fuoco" -dry-run
go run ./cmd/seeder -reset -tipi mostri
```

Flag disponibili: `-pdf` (percorso PDF), `-tipi` (`all` o lista separata da virgole), `-entita` (filtra una singola entità per nome, richiede un solo tipo), `-dry-run` (non scrive su DB), `-reset` (azzera lo stato di avanzamento e riparte da zero), `-debug-pdf` (stampa il testo grezzo delle prime N pagine).

### Seed secondario (riservato, non ancora implementato)

`db/seed/custom/` è una cartella riservata per un futuro meccanismo di backup/reload di contenuti custom creati dagli utenti (nessuna API di scrittura esiste oggi in questo progetto) — vedi `db/seed/custom/README.md`.

## Migrazioni database

> **In via di sostituzione:** la catena di migration `000`-`012` sotto è considerata obsoleta; è in arrivo un'unica definizione aggiornata delle tabelle. `db/migrations/srd_tables_migration` (dump `pg_dump` completo) è già presente ed è il file che l'auto-seed v2 esegue per creare lo schema quando le tabelle non esistono ancora — vedi [Seeding dei dati](#seeding-dei-dati-pipeline-srd--db).

`db/migrations/` contiene 13 file da applicare in ordine numerico:

| File | Contenuto |
|---|---|
| `000_schema_completo.sql` | tabelle di autenticazione (api_keys, oauth2_clients), regole, condizioni, funzione trigger `update_updated_at_column` |
| `001_create_oggetti.sql` | `oggetti`, `proprieta` |
| `002_create_api_keys.sql` | `api_keys` |
| `003_create_background.sql` | `background`, `background_talenti`, `background_tratti` |
| `004_create_maestrie.sql` | `maestrie`, `maestrie_armi` |
| `005_create_condizioni.sql` | `condizioni` (con `effetto` JSONB) |
| `006_create_talenti.sql` | `talenti`, `talenti_benefici` |
| `007_create_specie.sql` | `specie`, `specie_tratti`, `specie_linguaggi` |
| `008_create_mostri.sql` | `mostri`, `mostri_tratti`, `mostri_azioni`, `mostri_attacchi` |
| `009_create_incantesimi.sql` | `incantesimi`, `incantesimi_classi`, `incantesimi_effetti` |
| `010_create_classi.sql` | `classi`, `sottoclassi`, `classi_tratti`, `classi_incantesimi` |
| `011_create_seeder_state.sql` | `seeder_state` (avanzamento pipeline di seeding) |
| `012_create_oauth2_clients.sql` | `oauth2_clients` |

Convenzioni ricorrenti: chiavi primarie `VARCHAR(255)` (id deterministici, es. `palla-di-fuoco-dnd-2024`), colonne `JSONB` con indici GIN per le strutture annidate (effetti, azioni, tratti), trigger condiviso per `updated_at`.

`query_tabelle_srd_and_swagger.sql` è un'utility separata che crea tabelle di archivio (`srd_documents`, `api_definitions`) per conservare i sorgenti PDF/YAML originali, non fa parte del flusso applicativo.

## Test

```sh
go test ./...                                  # tutti i test
go test ./internal/oggetti/...                 # solo il dominio oggetti (unit + benchmark)
make test-integration                          # test di integrazione (richiede DB attivo)
```

## Limiti noti / TODO

Elenco riscritto da zero l'11/10/2026 (fase 1 di `docs/piano-frontend.md`): ogni voce è stata riverificata sul database, sull'output della pipeline e sulle risposte dell'API. Le voci risolte sono state tolte; la loro storia è nel `CHANGELOG.md`. Le voci marcate *(non riverificata)* sono riportate dall'elenco precedente senza un nuovo controllo.

I numeri si riferiscono al seed in `db/seed/primary/` a quella data: 339 incantesimi, 336 mostri, 527 oggetti (293 magici), 12 classi, 12 sottoclassi, 9 specie, 4 background, 17 talenti, 139 regole, 17 condizioni, 19 linguaggi.

Gli esiti emersi dall'uso del modello dati da parte dei nuovi moduli si registrano in `docs/esiti-modello-dati.md`. Il lavoro ancora da fare sullo Studio e sull'API è in `docs/piano-studio.md`: la fase 8 (guida di integrazione per chi collega un'applicazione all'API) e la tabella «Punti aperti» in fondo (tra gli altri l'esito 84 sui `modificatori-velocita` dei livelli, e le parti strutturate delle specie prese dal catalogo, lasciate per ora su decisione dell'utente).

### 1. Contratto: differenze tra swagger, Go e database

Il validatore delle risposte ignora le chiavi che lo swagger non dichiara: sotto una chiave non dichiarata il contenuto non viene controllato e le violazioni restano a zero. Il confronto automatico tra le chiavi di tutte le risposte di dettaglio e le proprietà dello swagger (`scripts/confronta_chiavi_api.py`) non trova più chiavi non dichiarate (erano 4, chiuse il 12/10/2026 riscrivendo lo swagger degli oggetti sulla forma che l'API restituisce).

| Limite | Quanto pesa | Causa | Per chiuderlo |
|---|---|---|---|
| Violazioni solo registrate | Tutte le risposte | Senza `OPENAPI_STRICT_MODE=true` il validatore scrive un avviso nel log e risponde comunque | Attivare la modalità rigida negli ambienti di prova |
| Enum dell'equipaggiamento senza tipo Go | `TipoAlloggioCiboBevande`, `TipoCavalcaturaVeicolo`, `TipoRecuperoRisorsa`, `NomeProprietaArma` sono stringhe | Mai introdotti; `Taglia`, `Allineamento`, `TipoCreatura` li hanno | Tipi con `Valid()` e test di allineamento allo swagger |
| Pochi vincoli `CHECK` | 12 sulle tabelle dei dati SRD (armi, armature, oggetti, cavalcature, cibo, livelli, `tratti.owner_type`) | Gli altri campi a valori chiusi si affidano a Python, Go e validatore | Aggiungerli per gli enum stabili |
| Nessuna chiave esterna sui tratti | 709 tratti in un'unica tabella con `owner_type`/`owner_id` | Scelta accettata nel consolidamento delle 5 tabelle | Controllo di integrità nel validatore del seed |
| Proprietà che l'SRD non valorizza | 50 proprietà in 29 schemi (tra le altre `Effetto.id`/`link`, `Cura.nome`, `Senso.id`, `Mostro.cure`, `Abilita.bonus`, `Formula.massimo`) | Previste dal contratto, senza casi nel sorgente | Restano per i contenuti degli utenti: ogni schema le elenca in `x-non-valorizzato-da-srd`, e `scripts/confronta_chiavi_api.py` controlla che l'elenco corrisponda ai dati |
| Criterio relazionale o JSONB non scritto | Tabelle ibride (`mostri_attacchi`, `mostri_azioni`) dove si sono concentrati i bug passati | Scelte fatte caso per caso | Scrivere la regola e rivedere le tabelle ibride |

### 2. Copertura dei parser

I parser riconoscono solo forme fisse del testo: ciò che non riconoscono resta nella descrizione, non viene dedotto. I numeri sono stampati a ogni generazione da `srd_to_db.py` ("Copertura dei parser a frase fissa").

| Dominio | Strutturato | Resta solo testo |
|---|---|---|
| Incantesimi: `effetto-incantesimo` | 142 su 339 (87 tiri salvezza, 47 effetti diretti, 18 attacchi, 8 cure; 67 con scalatura) | 197: evocazioni, illusioni, utilità, incantesimi con opzioni alternative (Comando, Simbolo, Telecinesi) o con più tiri salvezza |
| Incantesimi: area | 85, ricavata dalla prima forma con misura nella descrizione | Chi cita più aree registra solo la prima; `bersaglio` non è mai valorizzato |
| Incantesimi: durata | 339 su 339 | — |
| Tratti di classi, sottoclassi, specie, talenti | 158 su 365 (classi 109 su 216, sottoclassi 13 su 58, specie 23 su 59, talenti 13 su 32) | 207: opzioni a scelta complesse, condizioni e spinte inflitte ai bersagli, privilegi descrittivi |
| Tratti dei mostri | 33 su 344 (solo gli usi limitati, come `Risorsa`) | Attacchi, effetti e cure dentro i tratti restano nella descrizione |
| Attacchi dei mostri: effetti al colpo | 115 su 574 | Effetti in forme non fisse |
| Multiattacco | 176 su 181 | 5: formule ("un numero di attacchi pari a…") o testo troncato nel PDF |
| Incantesimi dei mostri | 319 voci, tutte collegate al catalogo | Le voci in formato libero ("lancia palla di fuoco due volte") non sono riconosciute come voci *(non riverificata)* |
| Oggetti magici: effetti | 171 su 293 con almeno un effetto; 118 effetti con modificatori, 153 riferimenti a incantesimi, 6 cure | 122 oggetti senza effetti; 163 effetti con solo nome e testo |
| Oggetti magici: cariche | 46 con il numero di cariche, 40 con il recupero all'alba | 6 descrivono il recupero in altro modo |
| Tabelle degli oggetti | 46 oggetti; 204 celle collegate al catalogo (con 6 alias per i mostri citati con un nome diverso dalla scheda) | Celle senza voce omonima (es. "Custodia") restano con il solo testo |
| Effetti delle condizioni | 17 su 17 (tabella curata): 56 effetti, 47 con modificatori o danni | 9 effetti descrittivi (es. Movibile, Occultamento, Ignaro, la trasformazione del Pietrificato) |

Casi specifici non coperti dagli oggetti magici: scelte a tabella (Anello e Pozione di resistenza), velocità "pari alla propria velocità", proprietà alternative per piano dell'Anello del comando degli elementali, danni subordinati a un tiro salvezza o "per ogni carica".

### 3. Dati che lo schema non sa rappresentare

| Limite | Quanto pesa | Causa | Per chiuderlo |
|---|---|---|---|
| Armi accurate | 6 armi con caratteristica `"Destrezza o Forza"` come testo | Nessun campo per "la maggiore tra due" | Caratteristica come elenco di alternative |
| Tetto al bonus di Destrezza delle armature | Armature medie ("max 2") *(non riverificata)* | Nessuna colonna | Campo dedicato |
| Scudo | `ca_valore` = 2, ma è un bonus e non una CA assoluta | Lo schema non distingue i due casi | Tipo di modifica sulla CA dell'armatura |
| Recupero a riposo breve di un solo utilizzo | Ire, Recuperare energie, Incanalare Divinità, Forma selvatica: `reset-con-riposo-breve` è vero ma si recupera 1 utilizzo, indicato in `proprietà-recupero-riposo-breve` | Un client che legge solo il flag ricaricherebbe tutto | Leggere sempre anche `proprietà-recupero-riposo-breve` (documentato nello swagger) |
| Risorse delle sottoclassi del catalogo | `sottoclassi_risorse` vuota: le sottoclassi SRD non hanno colonne. Il modello e il calcolo le gestiscono (`risorse-di-classe` e `valori-di-classe` nei livelli della sottoclasse, dal 6/12/2026) e le sottoclassi degli utenti le usano | Le sottoclassi non hanno una tabella di avanzamento nel sorgente | Tabella curata, come per le classi |
| CD che dipende dalla creatura | Una prova di un privilegio con CD «grado sfida / 2 + 12» (`ProvaRichiesta`) si scrive solo a parole (`descrizione-cd`) | Una `Formula` non conosce il grado sfida della creatura | Un termine «grado sfida del bersaglio» nella `Formula` |
| Ingredienti nel tempo | Gli ingredienti di un privilegio dicono quanti giorni si conservano, ma né la scheda né il tracciatore contano i giorni di gioco o tengono un inventario degli ingredienti | Scelta dell'utente del 6/12/2026: resta testo | Inventario con scadenza nel tracciatore |
| Incantesimi del Circolo della Terra | 1 sottoclasse senza incantesimi sempre preparati | La sua tabella è per tipo di terreno; lo schema non ha un campo per la scelta *(non riverificata)* | Gruppi alternativi in `sottoclassi_incantesimi` |
| Difese "a tutti i danni" con eccezione | Vampiro ("eccetto la luce del sole"), un privilegio del Monaco ("tranne a quelli da Forza") | Il valore `Tutti` non ha un campo per le eccezioni | Elenco `eccetto` |
| Difese con tipo variabile | 1 mostro: resistenza "al tipo di danno scelto" scartata; i qualificatori tra parentesi delle immunità sono tolti *(non riverificata)* | Nessun campo per la difesa dipendente da una scelta | Riferimento a una `Scelta` |
| Variante del talento di background | "Iniziato alla magia (chierico)" e "(mago)": la lista di incantesimi scelta non ha un campo *(non riverificata)* | Schema `Background` | Campo per la variante |
| Lingue delle specie | `linguaggi_specie` e `specie_lingue` vuote; `Lingua.specie-associate` e `Specie.lingua` mai valorizzati | Nell'SRD 2024 le specie non concedono lingue: il dato non esiste | Campi riservati ai contenuti degli utenti (annotati con `x-non-valorizzato-da-srd`) |
| Campi senza dato nel sorgente | `utensili.competenza` (0 su 25), `attrezzature_avventuriero.consumabile` (0 su 80), `focus_incantesimo_classi` vuota, `regole_sottopunti` vuota, descrizione di classi, specie e mostri | Il sorgente non li riporta | Campi riservati ai contenuti degli utenti (annotati con `x-non-valorizzato-da-srd`) |
| Varianti non espanse | Pergamena magica, Pietra di Ioun, Statuina del potere meraviglioso restano un oggetto unico | Non hanno una tabella di varianti con rarità (la Pergamena ha la tabella per livello, non oggetti distinti) | Generare le varianti dalle tabelle e dagli effetti con nome |
| Equipaggiamento iniziale | "strumento a scelta" omesso; frecce e quadrelli risolti sul generico `Munizioni` anche se il catalogo ha `Frecce` e `Quadrelli` *(non riverificata)* | Elenco curato scritto prima che esistessero le voci | Aggiornare l'elenco curato; modellare la scelta |

### 4. Estrazione dal PDF

| Limite | Quanto pesa | Causa | Per chiuderlo |
|---|---|---|---|
| Equipaggiamento dei mostri | 2 voci su 100 senza `id-oggetto` | Nessun oggetto omonimo nel catalogo | Alias curati |
| Versione di PyMuPDF | Con la 1.28 alcune tabelle si rompono; `requirements.txt` fissa la 1.27.2.3 *(non riverificata)* | Differenze nell'ordine del testo estratto | Test di estrazione sulle tabelle a ogni aggiornamento |
| Chiavi lette dal mapper e mai presenti | 14 (avviso di `valida_seed.py`): tra le altre `incantesimi.bersaglio`, `mostri.modificatore-iniziativa`, `talenti.ripetibile` | Campi previsti che il preprocessore non produce | Estrarli o togliere la lettura |

### 5. Funzionali

| Limite | Quanto pesa | Causa | Per chiuderlo |
|---|---|---|---|
| Colonne senza privilegio nei contenuti già salvati | Dal 6/12/2026 ogni colonna della tabella di una classe o sottoclasse di un utente deve indicare il suo privilegio: quelle salvate prima vengono rifiutate al prossimo salvataggio finché non lo si sceglie (lo Studio le segnala nella scheda Progressione) | Nuovo vincolo del contratto | Completarle dallo Studio |
| Lista di incantesimi propria | «Nuovo incantesimo» nel creatore di classi apre lo strumento Incantesimi, ma l'incantesimo salvato non entra da solo nella lista: va cercato per nome | Gli strumenti dello Studio non si passano i dati | Un messaggio tra gli strumenti al salvataggio |
| Tabella `web_sessions` | Resta nel database ma non si usa più, dopo la rimozione della webui `/app` (fase 7) | Tolta solo dal codice | Una migrazione che la elimina |
| Riferimenti dei contenuti all'SRD | Un incontro o un mazzo salvato cita mostri e incantesimi per id: se una ricarica del seed cambia o toglie un id, il riferimento si rompe (esito 32). I mazzi lo segnalano e tolgono la carta; gli incontri non si aprono | Nessun vincolo tra archivio e catalogo | Id SRD stabili per contratto, e la stessa segnalazione per gli incontri |
| Contenuto limitato all'SRD | 4 background, 12 sottoclassi, 17 talenti | Licenza del sorgente | Contenuti degli utenti (fasi 4 e 6) |
| Migrazioni manuali | Un database esistente richiede gli script in `db/migrations/aggiornamenti/` prima di avviare il server | L'auto-seed crea lo schema solo su un database vuoto | Applicarle all'avvio |
| Ricarica del seed | `prepara_ricarica.py` svuota tutte le tabelle tranne quelle applicative elencate a mano (tra cui `contenuti_utente`) | Elenco statico | Aggiornarlo a ogni nuova tabella applicativa |
| Quota e suggerimenti | Ogni battitura nella ricerca globale (strumento Ricerca dello Studio) è una chiamata `/rest` che consuma quota | Scelta di progetto | Escluderli dalla quota o alzare la soglia di caratteri |
| Seeder di ripiego con LLM | Mancano prompt e normalizzatori per alcuni domini *(non riverificata)* | Percorso secondario poco usato | Completarlo o toglierlo |
