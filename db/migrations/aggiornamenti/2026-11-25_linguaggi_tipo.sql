-- Esito 86: «standard» o «rara» delle lingue (le due tabelle dell'SRD) va in
-- una colonna sua, tipo; prima stava in descrizione, che per il catalogo
-- resta vuota (l'SRD 2024 non descrive le singole lingue). Si può rieseguire.
BEGIN;

ALTER TABLE public.linguaggi ADD COLUMN IF NOT EXISTS tipo character varying(20);

UPDATE public.linguaggi
   SET tipo = descrizione, descrizione = ''
 WHERE descrizione IN ('standard', 'rara');

COMMIT;
