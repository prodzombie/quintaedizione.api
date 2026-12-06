-- Habitat dei mostri del catalogo (decisione dell'utente del 24/11/2026).
--
-- L'SRD non dà l'habitat dei mostri: le associazioni vengono dal Manuale dei
-- mostri 2024, curate a mano (bozza in assets/srd/habitat_mostri.csv, da far
-- rivedere all'utente prima di caricarla). Stanno in una tabella a parte,
-- esclusa dalla ricarica del seed (prepara_ricarica.py, APPLICATIVE), così
-- rigenerando il seed non si perdono. Niente chiave esterna verso mostri: la
-- ricarica svuota e riempie quella tabella; un id che sparisce dal seed resta
-- qui senza effetto finché non si corregge a mano.
BEGIN;

CREATE TABLE IF NOT EXISTS public.mostri_habitat (
    id_mostro character varying(255) NOT NULL,
    id_habitat character varying(64) NOT NULL REFERENCES public.habitat(id) ON DELETE CASCADE,
    CONSTRAINT mostri_habitat_pkey PRIMARY KEY (id_mostro, id_habitat)
);

CREATE INDEX IF NOT EXISTS idx_mostri_habitat_habitat ON public.mostri_habitat (id_habitat);

COMMIT;
