-- Migration: aggiunge la colonna JSONB "tabelle" a regole
-- (per le tabelle-dato strutturate: Tipi di danno, Disidratazione, ecc.)
ALTER TABLE regole
    ADD COLUMN IF NOT EXISTS tabelle JSONB;

-- indice GIN per query sul contenuto delle tabelle
CREATE INDEX IF NOT EXISTS idx_regole_tabelle
    ON regole USING GIN(tabelle);

-- Migration: i linguaggi dei mostri diventano una colonna
-- JSONB su mostri (non c'è sempre corrispondenza 1:1 con la
-- tabella linguaggi). Rimuoviamo mostri_linguaggi.
ALTER TABLE mostri
    ADD COLUMN IF NOT EXISTS linguaggi JSONB;

DROP TABLE IF EXISTS mostri_linguaggi;

CREATE INDEX IF NOT EXISTS idx_mostri_linguaggi_gin
    ON mostri USING GIN(linguaggi);

-- Migration: modificatori/bonus con segno esplicito ("+7")
-- diventano stringhe (VARCHAR) per conservare il segno.
ALTER TABLE mostri
    ALTER COLUMN modificatore_iniziativa TYPE VARCHAR(10)
    USING modificatore_iniziativa::text;

ALTER TABLE mostri_abilita
    ALTER COLUMN modificatore TYPE VARCHAR(10)
    USING modificatore::text;

ALTER TABLE mostri_attacchi
    ALTER COLUMN bonus TYPE VARCHAR(10)
    USING bonus::text;

-- Migration: le portate/gittate diventano double per gestire
-- i valori frazionari (es. 4,5 m).
ALTER TABLE mostri_attacchi
    ALTER COLUMN gittata_min TYPE DOUBLE PRECISION
    USING gittata_min::double precision,
    ALTER COLUMN gittata_max TYPE DOUBLE PRECISION
    USING gittata_max::double precision;

ALTER TABLE mostri_sensi
    ALTER COLUMN gittata_min TYPE DOUBLE PRECISION
    USING gittata_min::double precision,
    ALTER COLUMN gittata_max TYPE DOUBLE PRECISION
    USING gittata_max::double precision;
