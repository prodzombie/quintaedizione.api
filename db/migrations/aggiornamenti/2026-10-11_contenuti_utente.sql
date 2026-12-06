-- Contenuti creati dagli utenti (fase 4 del piano del frontend).
-- Idempotente: si può applicare più volte. Va applicato ai database creati
-- prima del 2026-10-11, PRIMA di avviare il server (gli endpoint /rest/contenuti
-- leggono questa tabella). La tabella è applicativa: la ricarica del seed SRD
-- (assets/srd/prepara_ricarica.py) non la tocca.

BEGIN;

CREATE TABLE IF NOT EXISTS public.contenuti_utente (
    id character varying(64) PRIMARY KEY,
    tipo character varying(50) NOT NULL,
    owner_type character varying(20) NOT NULL,
    owner_id character varying(255) NOT NULL,
    nome character varying(200) NOT NULL,
    stato character varying(20) NOT NULL DEFAULT 'privato',
    dati jsonb NOT NULL,
    nota_revisione text,
    creato_il timestamp with time zone NOT NULL DEFAULT now(),
    aggiornato_il timestamp with time zone NOT NULL DEFAULT now(),
    richiesto_il timestamp with time zone,
    deciso_il timestamp with time zone,
    deciso_da character varying(255),
    CONSTRAINT chk_contenuti_utente_owner_type CHECK (owner_type IN ('utente', 'client')),
    CONSTRAINT chk_contenuti_utente_stato CHECK (stato IN ('privato', 'in attesa', 'pubblico', 'rifiutato'))
);

CREATE INDEX IF NOT EXISTS idx_contenuti_utente_owner ON public.contenuti_utente (owner_type, owner_id);
CREATE INDEX IF NOT EXISTS idx_contenuti_utente_tipo_stato ON public.contenuti_utente (tipo, stato);

COMMIT;
