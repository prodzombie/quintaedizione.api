# db/seed/custom (riservato — funzionalità futura)

Questa cartella è riservata a un futuro meccanismo di backup/reload dei
contenuti creati dagli utenti, da applicare come seed secondario **dopo**
`db/seed/primary/`.

Nessuna API di scrittura esiste oggi in questo progetto — questa cartella è
puro scaffolding in attesa di quella funzionalità. Nessun codice Go la
referenzia ancora.

Convenzione prevista (da confermare in fase di design):

- uno o più file SQL, con formato analogo a `primary/seed_completo.sql`;
- caricati solo dopo `primary/`, mai al suo posto;
- generati da un futuro export/backup dei dati custom, non dagli script
  `srd_preprocessor.py`/`srd_to_db.py` (quelli restano dedicati al contenuto
  ufficiale della SRD).
