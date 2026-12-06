-- Aggiornamento incrementale per database GIÀ ESISTENTI, creati con una
-- versione di db/migrations/srd_tables_migration precedente allo swagger v2.0
-- (internal/middleware/Dnd_swagger_v1.yaml), 2026-10-11.
--
-- Un database nuovo non ne ha bisogno: srd_tables_migration contiene già
-- tutte queste modifiche. Non viene eseguito dall'auto-seed. Idempotente.
--
-- Il server v2.0 legge queste colonne: va applicato prima di avviarlo su un
-- database esistente. Le nuove colonne restano vuote finché il seed non viene
-- rigenerato e ricaricato.

BEGIN;

-- Tratto: scelte del giocatore, innesco, condizione di applicazione
ALTER TABLE public.tratti ADD COLUMN IF NOT EXISTS innesco text;
ALTER TABLE public.tratti ADD COLUMN IF NOT EXISTS condizione_applicazione text;
ALTER TABLE public.tratti ADD COLUMN IF NOT EXISTS scelte jsonb DEFAULT '[]'::jsonb;

-- Attacco: portata esplicita, risorsa consumata, effetti oltre al danno,
-- danno alternativo
ALTER TABLE public.mostri_attacchi ADD COLUMN IF NOT EXISTS portata jsonb;
ALTER TABLE public.mostri_attacchi ADD COLUMN IF NOT EXISTS consumo_risorsa jsonb;
ALTER TABLE public.mostri_attacchi ADD COLUMN IF NOT EXISTS effetti_al_colpo jsonb DEFAULT '[]'::jsonb NOT NULL;
ALTER TABLE public.mostri_attacchi ADD COLUMN IF NOT EXISTS danno_alternativo jsonb;

-- Azione: risorsa consumata, composizione del Multiattacco
ALTER TABLE public.mostri_azioni ADD COLUMN IF NOT EXISTS consumo_risorsa jsonb;
ALTER TABLE public.mostri_azioni ADD COLUMN IF NOT EXISTS multiattacco jsonb;

-- Risorsa: usi limitati e ricariche (stesse colonne nelle tre tabelle)
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS numero_dadi integer;
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS tipo_dado character varying(10);
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS reset_inizio_turno boolean DEFAULT false NOT NULL;
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS proprieta_recupero_riposo_breve jsonb;
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS formula_valore_massimo jsonb;
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS ricarica jsonb;

ALTER TABLE public.classi_risorse ADD COLUMN IF NOT EXISTS reset_inizio_turno boolean DEFAULT false NOT NULL;
ALTER TABLE public.classi_risorse ADD COLUMN IF NOT EXISTS proprieta_recupero_riposo_breve jsonb;
ALTER TABLE public.classi_risorse ADD COLUMN IF NOT EXISTS formula_valore_massimo jsonb;
ALTER TABLE public.classi_risorse ADD COLUMN IF NOT EXISTS ricarica jsonb;

ALTER TABLE public.sottoclassi_risorse ADD COLUMN IF NOT EXISTS reset_inizio_turno boolean DEFAULT false NOT NULL;
ALTER TABLE public.sottoclassi_risorse ADD COLUMN IF NOT EXISTS proprieta_recupero_riposo_breve jsonb;
ALTER TABLE public.sottoclassi_risorse ADD COLUMN IF NOT EXISTS formula_valore_massimo jsonb;
ALTER TABLE public.sottoclassi_risorse ADD COLUMN IF NOT EXISTS ricarica jsonb;

-- Incantesimo: durata strutturata
ALTER TABLE public.incantesimi ADD COLUMN IF NOT EXISTS durata_dettaglio jsonb;

-- Risorsa: massimi situazionali (es. 4/giorno "nella tana")
ALTER TABLE public.mostri_risorse ADD COLUMN IF NOT EXISTS valore_massimo_situazionale jsonb;
ALTER TABLE public.classi_risorse ADD COLUMN IF NOT EXISTS valore_massimo_situazionale jsonb;
ALTER TABLE public.sottoclassi_risorse ADD COLUMN IF NOT EXISTS valore_massimo_situazionale jsonb;

-- tabella degli oggetti nello schema unico TabellaOggetto (magici e non);
-- proprieta_magiche_oggetto.tabella resta ma non è più valorizzata
ALTER TABLE public.oggetti ADD COLUMN IF NOT EXISTS tabella jsonb;

-- budget di PE per personaggio (difficoltà degli incontri), dal seed SRD
CREATE TABLE IF NOT EXISTS public.incontri_budget_pe (
    id character varying(255) PRIMARY KEY,
    livello integer NOT NULL UNIQUE,
    facile integer NOT NULL,
    media integer NOT NULL,
    difficile integer NOT NULL,
    doc_riferimento character varying(500),
    CONSTRAINT chk_ibp_livello CHECK (livello >= 1 AND livello <= 20)
);

-- grado sfida annullabile: le creature evocate non ne hanno uno (prima 0)
ALTER TABLE public.mostri ALTER COLUMN grado_sfida DROP NOT NULL;
ALTER TABLE public.mostri ALTER COLUMN grado_sfida DROP DEFAULT;

-- danno delle armi senza dadi (Cerbottana: 1 danno perforante fisso)
ALTER TABLE public.armi_danno ALTER COLUMN numero_dadi DROP NOT NULL;
ALTER TABLE public.armi_danno ALTER COLUMN numero_dadi DROP DEFAULT;
ALTER TABLE public.armi_danno ALTER COLUMN tipo_dado DROP NOT NULL;
ALTER TABLE public.armi_danno ADD COLUMN IF NOT EXISTS bonus integer;

COMMIT;
