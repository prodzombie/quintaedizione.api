# db/seed

Contiene i dati di seed del database, separati dallo schema (`db/migrations/`).

## Struttura

```
db/seed/
  primary/
    seed_completo.sql   — seed principale generato dalla pipeline Python (SRD PDF → JSON → SQL)
  custom/
    (riservato — vedi custom/README.md)
```

## `primary/seed_completo.sql`

È l'unico file che l'auto-seed del server (`cmd/server/main.go`, tramite `internal/seeder/pyseed`) verifica all'avvio:

- **se esiste già** su disco, viene caricato così com'è nel database — gli script Python (`assets/srd/srd_preprocessor.py`, `assets/srd/srd_to_db.py`) **non vengono invocati**;
- **se non esiste**, l'auto-seed esegue gli script Python per rigenerarlo in questa stessa posizione, poi lo carica.

Nessun controllo di data/versione: la sola presenza del file basta a saltare la rigenerazione.

## Idempotenza

`seed_completo.sql` è un unico blocco `BEGIN; ... COMMIT;` con `INSERT` semplici (nessun `ON CONFLICT`). L'auto-seed lo esegue solo quando rileva un database vuoto (`isDatabaseSeeded()` in `cmd/server/main.go` verifica 5 tabelle di domini diversi); se venisse eseguito per errore su un database già popolato, fallirebbe su una violazione di chiave primaria e la transazione farebbe rollback, senza duplicare dati.

## Regola: il seed si rigenera, non si corregge a mano

`primary/seed_completo.sql` deve essere sempre l'output esatto della pipeline. Ogni correzione va fatta negli script Python (`srd_sezioni.py`/`srd_preprocessor.py` per l'estrazione, `srd_to_db.py` per il mapping) e poi il seed va rigenerato. Le correzioni a mano direttamente nel SQL fanno divergere dati e codice: alla rigenerazione successiva verrebbero perse o, peggio, reintrodotte in modo diverso.

Verificato il 2026-10-10: rigenerando da zero dal PDF si ottiene un seed con le stesse identiche righe di quello precedente, che conteneva correzioni a mano già tutte riportate nel codice. Da quella data il file in `primary/` coincide byte per byte con l'output della pipeline.

## Rigenerazione

Dalla radice del progetto:

```sh
# 1. dipendenze con versioni fissate (vedi il commento in requirements.txt)
python -m pip install -r assets/srd/requirements.txt

# 2. estrazione PDF → JSON intermedio (~1-2 minuti)
python assets/srd/srd_preprocessor.py -i assets/srd/srd-5e-2024-IT.pdf -o db/seed/.generated/output_completo.json -t tutti

# 3. mapping JSON → SQL, in una cartella di lavoro (non direttamente in primary/)
python assets/srd/srd_to_db.py -i db/seed/.generated/output_completo.json -o db/seed/.generated

# 4. validazione: deve terminare senza errori (exit code 0)
python assets/srd/valida_seed.py -i db/seed/.generated/output_completo.json

# 5. solo se la validazione passa e le differenze di conteggio riportate sono attese
cp db/seed/.generated/seed_completo.sql db/seed/primary/seed_completo.sql
```

`db/seed/.generated/` è una cartella di lavoro: non viene letta dall'auto-seed.

## Ricaricare il seed su un database già popolato

L'auto-seed carica il seed solo su un database vuoto. Per aggiornare i dati SRD di un database esistente (es. dopo una rigenerazione) senza toccare utenti, client OAuth2, sessioni e log:

```sh
# applicare prima eventuali script in db/migrations/aggiornamenti/ non ancora eseguiti
python assets/srd/prepara_ricarica.py -o db/seed/.generated/ricarica_srd.sql
psql -h <host> -p <porta> -U <utente> -d <database> -v ON_ERROR_STOP=1 -f db/seed/.generated/ricarica_srd.sql
```

Il file generato svuota le tabelle SRD dello schema e reinserisce il seed in un'unica transazione: un errore qualsiasi annulla tutto. Consigliato un `pg_dump` prima dell'esecuzione.

Prima del COMMIT la ricarica controlla i contenuti degli utenti: se uno cita un id del catalogo che il seed nuovo non ha più (un mostro in un incontro, un incantesimo in un mazzo, una classe in un personaggio...), si annulla ed elenca contenuti e id persi. Per ricaricare comunque, rigenerare il file con `--ignora-riferimenti-persi`: l'elenco diventa un avviso, e gli incontri si riaprono senza i mostri mancanti segnalandoli.

**Versione di PyMuPDF.** L'ordine delle righe estratte dipende dalla versione di PyMuPDF: con la 1.28.x il contenuto di alcune tabelle (oggetti magici con cariche, tabelle di sottoclassi, Antenati draconici) finisce dentro la prosa. `requirements.txt` fissa la 1.27.2.3, che riproduce esattamente il JSON intermedio di riferimento. Prima di aggiornarla, rigenerare il JSON e confrontarlo con l'ultimo `assets/srd/srd-5e-2024-IT-NN.json`.

**Validazione.** `valida_seed.py` esegue il mapper in memoria sul JSON intermedio e segnala, tra le altre cose: campi estratti ma mai letti dal mapper, valori enum non riconosciuti (oggi ripiegati in silenzio su un default), eccezioni dei mapper (oggi scartate in silenzio da `processa()`), FK orfane, NOT NULL e CHECK violati, ordine di scrittura incompatibile con le FK. Il docstring in testa al file elenca tutti i controlli. I campi volutamente non mappati vanno dichiarati, con il motivo, in `CAMPI_NON_MAPPATI`.

Il file `011_alter_regole_tabelle.sql` che `srd_to_db.py` genera come sottoprodotto (pensato per allineare uno schema più vecchio) viene ignorato: lo schema di riferimento è `db/migrations/srd_tables_migration`, già coerente con l'output del mapper.
