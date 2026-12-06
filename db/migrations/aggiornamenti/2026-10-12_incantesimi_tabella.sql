-- Tabelle degli incantesimi (esito 38 di docs/esiti-modello-dati.md).
-- Idempotente: si può applicare più volte. Va applicato ai database creati
-- prima del 2026-10-12, PRIMA di avviare il server (GET /rest/incantesimi
-- legge la colonna). Le tabelle arrivano con la ricarica del seed
-- (assets/srd/prepara_ricarica.py).

BEGIN;

ALTER TABLE public.incantesimi ADD COLUMN IF NOT EXISTS tabella jsonb;

COMMIT;
