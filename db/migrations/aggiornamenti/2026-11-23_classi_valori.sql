-- Esito 78: i valori della tabella delle classi che crescono con il livello e
-- non si spendono (Danni dell'Ira, Padronanza d'Armi, Dado bardico, Attacco
-- Furtivo, Dado di Arti Marziali, Suppliche Occulte) restano in classi_risorse,
-- segnati da valore_di_classe: l'API li espone in valori-di-classe invece che
-- in risorse-di-classe. Idempotente. Dopo questo script va ricaricato il seed,
-- che valorizza la colonna (e dà a quelle righe gli id "-valore-").
ALTER TABLE classi_risorse ADD COLUMN IF NOT EXISTS valore_di_classe boolean NOT NULL DEFAULT false;
