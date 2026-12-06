-- Fase 6 dello Studio (decisioni dell'utente del 24/11 e del 5/12/2026):
-- chi si registra sceglie gli strumenti dello Studio a cui accedere; l'admin
-- li approva (anche in parte). Gli strumenti sono gli id dello Studio
-- ("forme", "mostri", "schede"…), che l'API conserva senza interpretarli.
-- Idempotente: si può applicare più volte.

ALTER TABLE public.utenti ADD COLUMN IF NOT EXISTS strumenti_richiesti text[] DEFAULT '{}'::text[] NOT NULL;
ALTER TABLE public.utenti ADD COLUMN IF NOT EXISTS strumenti_approvati text[] DEFAULT '{}'::text[] NOT NULL;
