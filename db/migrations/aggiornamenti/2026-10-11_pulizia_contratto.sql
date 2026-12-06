-- Pulizia del contratto (esiti 15, 18 e 22 di docs/esiti-modello-dati.md).
-- Idempotente: si può applicare più volte. Va applicato ai database creati
-- prima del 2026-10-11, PRIMA di avviare il server.
--
-- 1. Colonne deprecate e mai valorizzate: uso_limitato (gli usi limitati sono
--    Risorsa collegate con consumo_risorsa) e proprieta_magiche_oggetto.tabella
--    (la tabella è in oggetti.tabella).
-- 2. Il valore "check caratteristica" diventa "prova di caratteristica": non è
--    in questo script, perché sta dentro i dati SRD. Dopo lo script va
--    ricaricato il seed (assets/srd/prepara_ricarica.py).

BEGIN;

ALTER TABLE public.tratti DROP COLUMN IF EXISTS uso_limitato;
ALTER TABLE public.incantesimi DROP COLUMN IF EXISTS uso_limitato;
ALTER TABLE public.mostri_attacchi DROP COLUMN IF EXISTS uso_limitato;
ALTER TABLE public.mostri_azioni DROP COLUMN IF EXISTS uso_limitato;
ALTER TABLE public.proprieta_magiche_oggetto DROP COLUMN IF EXISTS tabella;

COMMIT;
