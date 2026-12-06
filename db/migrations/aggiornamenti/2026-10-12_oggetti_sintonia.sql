-- Sintonia degli oggetti magici (esito 3 di docs/esiti-modello-dati.md).
-- Idempotente: si può applicare più volte. Va applicato ai database creati
-- prima del 2026-10-12, PRIMA di avviare il server (GET /rest/oggetti legge la
-- colonna). I valori arrivano con la ricarica del seed
-- (assets/srd/prepara_ricarica.py): fino ad allora la colonna è false ovunque.

BEGIN;

ALTER TABLE public.proprieta_magiche_oggetto
    ADD COLUMN IF NOT EXISTS richiede_sintonia boolean DEFAULT false NOT NULL;

COMMIT;
