-- Archivio delle applicazioni: ciò che un'applicazione salva per conto di chi
-- la usa (lo Studio: carte con il loro stile, bozze, schede, incontri del
-- tracciatore) e le immagini caricate. Prima lo Studio li teneva in file sul
-- suo disco. Idempotente; va applicato PRIMA di avviare il server (gli
-- endpoint /rest/archivio e /rest/immagini leggono queste tabelle). Le tabelle
-- sono applicative: la ricarica del seed SRD (assets/srd/prepara_ricarica.py)
-- non le tocca.

BEGIN;

CREATE TABLE IF NOT EXISTS public.archivio_documenti (
    owner_type character varying(20) NOT NULL,
    owner_id character varying(255) NOT NULL,
    strumento character varying(32) NOT NULL,
    id character varying(64) NOT NULL,
    nome character varying(200) NOT NULL DEFAULT '',
    livello integer NOT NULL DEFAULT 0,
    dati jsonb NOT NULL,
    creato_il timestamp with time zone NOT NULL DEFAULT now(),
    aggiornato_il timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT archivio_documenti_pkey PRIMARY KEY (owner_type, owner_id, strumento, id),
    CONSTRAINT chk_archivio_documenti_owner_type CHECK (owner_type IN ('utente', 'client'))
);

CREATE INDEX IF NOT EXISTS idx_archivio_documenti_elenco
    ON public.archivio_documenti (owner_type, owner_id, strumento, aggiornato_il DESC);

-- il nome è l'impronta del contenuto (32 cifre esadecimali dello SHA-256) con
-- l'estensione: la stessa immagine caricata due volte è una riga sola
CREATE TABLE IF NOT EXISTS public.archivio_immagini (
    owner_type character varying(20) NOT NULL,
    owner_id character varying(255) NOT NULL,
    nome character varying(40) NOT NULL,
    tipo character varying(40) NOT NULL,
    dimensione integer NOT NULL,
    contenuto bytea NOT NULL,
    creato_il timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT archivio_immagini_pkey PRIMARY KEY (owner_type, owner_id, nome),
    CONSTRAINT chk_archivio_immagini_owner_type CHECK (owner_type IN ('utente', 'client'))
);

COMMIT;
