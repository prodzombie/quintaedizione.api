-- Esito 43: oggetti base delle armi e armature magiche.
-- proprieta_magiche_oggetto.oggetti_base: gli id degli oggetti del catalogo su
-- cui l'oggetto magico può essere costruito (il testo resta in oggetto_base).
-- Idempotente. Dopo questo script va ricaricato il seed, che valorizza la colonna.
ALTER TABLE proprieta_magiche_oggetto ADD COLUMN IF NOT EXISTS oggetti_base jsonb;
