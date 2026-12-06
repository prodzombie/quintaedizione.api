-- Esito 63: la regola speciale che l'SRD dà a un privilegio nel multiclasse.
-- tratti.regola_multiclasse: "Non cumulativo" (Attacco extra), "Incantatore
-- multiclasse" (Incantesimi, Magia del patto), "Un solo calcolo della classe
-- armatura" (Difesa senza armatura, Resilienza draconica); NULL per gli altri.
-- Idempotente. Dopo questo script va ricaricato il seed, che valorizza la colonna.
ALTER TABLE tratti ADD COLUMN IF NOT EXISTS regola_multiclasse character varying(60);
