# Secondo processing — SRD → PostgreSQL

`srd_to_db.py` prende l'output pre-normalizzato del preprocessor
(`output_completo.json`) e produce i dati conformi allo **schema reale del DB**
(estratto dal dump `pg_dump`).

## Esecuzione

```bash
python3 srd_to_db.py -i output_completo.json -o ../../db/seed/primary
```

Genera in `db/seed/primary/` (percorso canonico usato dall'orchestrazione Go,
vedi `db/seed/README.md`):
- **`seed_completo.sql`** — gli `INSERT` per tutte le tabelle, in un'unica
  transazione (`BEGIN; ... COMMIT;`), in ordine FK-safe. È il file che
  l'auto-seed del server carica automaticamente.
- **`conforme_swagger.json`** — gli stessi dati nella forma annidata dello
  schema OpenAPI (non usato dall'orchestrazione Go).
- **`011_alter_regole_tabelle.sql`** — sottoprodotto pensato per allineare
  schemi più vecchi (`regole`/`mostri`); **non viene caricato**
  dall'orchestrazione Go, che si affida invece a
  `db/migrations/srd_tables_migration` come schema di riferimento, già
  coerente con l'output di questo script.

## Caricamento

Il caricamento avviene automaticamente all'avvio del server (`cmd/server`,
tramite `internal/seeder/pyseed`) se `db/seed/primary/seed_completo.sql` è
presente e il database risulta vuoto — non serve intervento manuale.

Per un caricamento manuale (es. rigenerazione offline):

```bash
psql -d tuodb -f ../../db/seed/primary/seed_completo.sql
```

Lo schema deve già esistere: usare `db/migrations/srd_tables_migration`. Il
seed **non** crea tabelle, le popola soltanto.

## Allineamento allo schema reale

Il mapper è stato riallineato al dump reale, che differisce dalle 10 migration:

- **`oggetti`** ha lo schema `(id, tipo_oggetto, nome, descrizione, quantita,
  rarita, doc_riferimento)` con CHECK su `tipo_oggetto` (7 valori ammessi) e
  `rarita` (11 valori). Non esiste la tabella `proprieta`: gli oggetti magici
  vanno in `proprieta_magiche_oggetto` + `effetti_magici_oggetto`.
- I miei `tipo-oggetto` (Oggetto meraviglioso, Anello, Pozione, Bacchetta…)
  sono ricondotti ai 7 valori del CHECK (es. Bacchetta/Bastone/Verga → Focus
  Incantesimo; Oggetto meraviglioso/Anello/Pozione → Attrezzatura da
  Avventuriero; le armi magiche → Arma).
- **Tutte le tabelle figlie hanno `id` testuale** (non BIGSERIAL): niente CTE
  `RETURNING`. Gli id sono deterministici (`<padre>-<ruolo>-<dettaglio>-doc`),
  quindi il seed è idempotente e le FK si risolvono senza dipendere da
  sequenze.
- Le sezioni `regole` (139, + `regole_sottopunti`) e `linguaggi` (19) sono ora
  incluse (hanno le rispettive tabelle nel DB reale).

## Trasformazioni applicate

1. **Forma + rinomina** — scarta i campi interni del preprocessor; rinomina
   verso i nomi-colonna reali.
2. **Id + enum** — `id` deterministici `<slug>-dnd-2024`; enum normalizzati ai
   valori esatti del DB. I refusi sono **corretti**: `Necromanzia`,
   `Trasmutazione`, `Ammaliamento`.
3. **Split relazionale** — una entità → riga padre + righe figlie.
4. **oneOf → JSONB** — effetto, azioni-leggendarie, effetto-incantesimo,
   incantesimi-di-classe, tratti complessi → colonne JSONB.
5. **`maestrie_armi` per incrocio, non per campo diretto** — la maestria non
   dichiara mai le proprie armi; è ogni oggetto-arma a dichiarare la propria
   maestria (`maestria` diretto per le armi mondane, `attacchi[].maestria`
   per le armi magiche multi-variante come "Ammazzadraghi"). `_costruisci_maestrie_armi()`
   scansiona tutti gli oggetti `tipo-oggetto: Arma` e genera le righe
   `maestrie_armi` di conseguenza, dopo il ciclo principale dei mapper.
6. **`condizioni` duplicate dal glossario delle regole** — "In fiamme" e
   "Sorpreso" sono condizioni dell'`ElencoCondizioni` dello swagger ma nel PDF
   sono documentate nel glossario delle regole con un descrittore diverso da
   `[condizione]` (`[pericolo]` e nessun descrittore), quindi `_parse_glossario()`
   le classifica come `regole`. `_costruisci_condizioni_extra()` (mappa
   `_REGOLE_COME_CONDIZIONI`) le duplica come condizioni a sé stanti riusando
   il testo già estratto, stesso punto di innesto di `_costruisci_maestrie_armi`
   in `processa()`.

## Garanzie verificate

Controllate a ogni generazione da `valida_seed.py` (vedi `db/seed/README.md`
per il flusso completo e l'elenco dei controlli): id duplicati, FK orfane
(vincoli dello schema e riferimenti senza FK), colonne NOT NULL, vincoli CHECK,
ordine di scrittura compatibile con le FK, valori enum non riconosciuti, campi
del JSON intermedio mai letti dal mapper, eccezioni dei mapper.

`srd_to_db.py` stampa inoltre la copertura dei parser a frase fissa
(incantesimi dei mostri, cariche, area ed effetto degli incantesimi, varianti
degli oggetti).

## Note

- Alcuni campi JSONB di "effetto" (Modificatore con 20+ oneOf) sono popolati in
  forma minimale: il preprocessor estrae testo descrittivo, non l'albero
  Modificatore strutturato. `effetto-incantesimo` è strutturato solo per le
  frasi a forma fissa (tiro salvezza con danno, attacco, cura).
- **`conforme_swagger.json`** è un export secondario, non usato
  dall'orchestrazione Go. I mostri sono completi nella forma dello schema
  `Mostro` (ricostruiti dalle righe del seed, validati contro lo swagger:
  0 errori); gli incantesimi sono in forma swagger parziale; gli altri tipi sono
  la riga principale della tabella DB (nomi snake_case). La rappresentazione
  conforme di riferimento resta la risposta dell'API, validata contro lo
  swagger su tutti gli elementi.