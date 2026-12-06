-- Sintesi dei privilegi per le schede da stampare (richiesta dell'utente del
-- 25/11/2026): una descrizione breve accanto a quella completa, che resta. Per
-- il catalogo le sintesi sono scritte a mano in assets/srd/sintesi_privilegi.json
-- e si caricano con assets/srd/sintesi_privilegi_sql.py (e dalla pipeline del
-- seed, così una ricarica non le perde). Si può rieseguire.
BEGIN;

ALTER TABLE public.tratti ADD COLUMN IF NOT EXISTS sintesi text;

COMMIT;
