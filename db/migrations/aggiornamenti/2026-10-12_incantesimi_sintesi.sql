-- Sintesi degli incantesimi per le carte (fase 5 del piano del frontend).
-- Idempotente: si può applicare più volte. Va applicato ai database creati
-- prima del 2026-10-12, PRIMA di avviare il server (GET /rest/incantesimi
-- legge la colonna). Le sintesi arrivano con la ricarica del seed
-- (assets/srd/prepara_ricarica.py).

BEGIN;

ALTER TABLE public.incantesimi ADD COLUMN IF NOT EXISTS sintesi text;

COMMIT;
