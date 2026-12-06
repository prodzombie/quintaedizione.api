-- Multiclasse: tre colonne nuove in classi.
-- caratteristica_incantatore: la caratteristica con cui la classe lancia incantesimi (esito 57).
-- progressione_incantesimi: come i livelli della classe contano per gli slot di un multiclasse (completa, metà, patto).
-- multiclasse: ciò che si ottiene prendendo la classe come seconda classe (JSON).
-- Idempotente. Dopo questo script va ricaricato il seed, che valorizza le colonne e aggiunge la regola
-- "Incantatore multiclasse" con la tabella degli slot.
ALTER TABLE classi ADD COLUMN IF NOT EXISTS caratteristica_incantatore character varying(50);
ALTER TABLE classi ADD COLUMN IF NOT EXISTS progressione_incantesimi character varying(20);
ALTER TABLE classi ADD COLUMN IF NOT EXISTS multiclasse jsonb;
