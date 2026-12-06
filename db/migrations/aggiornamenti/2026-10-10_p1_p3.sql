-- Aggiornamento incrementale per database GIÀ ESISTENTI, creati con una
-- versione di db/migrations/srd_tables_migration precedente al 2026-10-10.
--
-- Un database nuovo non ne ha bisogno: srd_tables_migration contiene già
-- tutte queste modifiche. Non viene eseguito dall'auto-seed.
--
-- Dopo averlo applicato, ricaricare i dati SRD con il seed rigenerato
-- (db/seed/primary/seed_completo.sql): le nuove colonne restano vuote finché
-- il seed non viene ricaricato.

BEGIN;

-- P1: id testuale deterministico (era bigint con sequence, mai popolata)
ALTER TABLE public.background_equipaggiamento_opzione_a ALTER COLUMN id DROP DEFAULT;
ALTER TABLE public.background_equipaggiamento_opzione_a ALTER COLUMN id TYPE character varying(255) USING id::text;
DROP SEQUENCE IF EXISTS public.background_equipaggiamento_opzione_a_id_seq;

-- P2: grado sfida decimale (1/8, 1/4, 1/2), punti ferita, equipaggiamento
ALTER TABLE public.mostri ALTER COLUMN grado_sfida TYPE double precision;
ALTER TABLE public.mostri ADD COLUMN IF NOT EXISTS punti_ferita integer;
ALTER TABLE public.mostri ADD COLUMN IF NOT EXISTS punti_ferita_formula character varying(255);
ALTER TABLE public.mostri ADD COLUMN IF NOT EXISTS equipaggiamento jsonb;

-- P2: velocità decimali (4,5 m, 10,5 m)
ALTER TABLE public.mostri_velocita ALTER COLUMN valore TYPE double precision;
ALTER TABLE public.specie_velocita ALTER COLUMN valore TYPE double precision;

-- P2: effetti a slot superiore degli incantesimi
ALTER TABLE public.incantesimi ADD COLUMN IF NOT EXISTS effetti_avanzati text;

-- P2: categoria originale, oggetto base e tabella degli oggetti magici
ALTER TABLE public.proprieta_magiche_oggetto ADD COLUMN IF NOT EXISTS categoria character varying(100);
ALTER TABLE public.proprieta_magiche_oggetto ADD COLUMN IF NOT EXISTS oggetto_base text;
ALTER TABLE public.proprieta_magiche_oggetto ADD COLUMN IF NOT EXISTS tabella jsonb;

-- P2: caratteristiche primarie e competenze delle classi
ALTER TABLE public.classi ADD COLUMN IF NOT EXISTS caratteristiche_primarie jsonb;
ALTER TABLE public.classi ADD COLUMN IF NOT EXISTS competenze jsonb;

-- P3: incantesimi dei mostri
ALTER TABLE public.mostri ADD COLUMN IF NOT EXISTS incantesimi jsonb;

-- P4: FK duplicate verso armi(id) (restano le *_id_arma_fkey con CASCADE)
ALTER TABLE public.armi_azioni DROP CONSTRAINT IF EXISTS fk_armi_azioni_arma;
ALTER TABLE public.armi_danno DROP CONSTRAINT IF EXISTS fk_armi_danno_arma;
ALTER TABLE public.armi_proprieta DROP CONSTRAINT IF EXISTS fk_armi_proprieta_arma;

COMMIT;
