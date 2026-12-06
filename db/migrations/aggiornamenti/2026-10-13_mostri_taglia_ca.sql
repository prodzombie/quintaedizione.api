-- Esiti 69 e 71: taglia a scelta e classe armatura a formula dei mostri.
-- mostri.dettaglio_taglia: la riga della taglia della scheda quando dice più
-- della taglia di riferimento ("Medio o Piccolo", "Enorme o inferiore").
-- mostri.classe_armatura_formula: il testo della CA delle creature evocate
-- ("14 + il livello dell'incantesimo").
-- Idempotente. Dopo questo script va ricaricato il seed, che valorizza le colonne.
ALTER TABLE mostri ADD COLUMN IF NOT EXISTS dettaglio_taglia character varying(255);
ALTER TABLE mostri ADD COLUMN IF NOT EXISTS classe_armatura_formula character varying(255);
