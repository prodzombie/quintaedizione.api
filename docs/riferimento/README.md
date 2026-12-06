# Riferimenti

Cose tolte dal progetto ma conservate, perché il progetto non è sotto git.

- `webui-eliminata-2026-12-05.zip`: la webui `/app` (pagine htmx in `internal/webui` e `web/templates`) e la parte di `internal/webauth` per login, logout e sessione. Sono state tolte con la fase 7 del piano dello Studio, il 5/12/2026, perché lo Studio è l'unica interfaccia. Accesso e amministrazione sono passati allo Studio e agli endpoint REST `/rest/io`, `/rest/registrazioni` e `/rest/admin/...`.
- `moduli-dallo-schema/`: il motore della webui che generava i moduli dallo swagger (`modulo_schema.go`) e la sua configurazione (`creazione.go`: etichette, varianti, valori fissi, riferimenti), con i test. I file hanno l'estensione `.txt` per non essere compilati. Lo Studio ha la sua versione in JavaScript (`apps/condiviso/comune/moduloschema.js`), che ne riprende la procedura e le etichette.
