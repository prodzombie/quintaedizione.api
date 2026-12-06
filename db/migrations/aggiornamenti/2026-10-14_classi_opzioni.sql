-- Esito 77: le opzioni che una classe fa scegliere al personaggio (le opzioni
-- di Metamagia dello stregone, le Suppliche occulte del warlock), con quante
-- ne spettano per livello e i prerequisiti: [GruppoOpzioniClasse] dello swagger.
-- Idempotente. Dopo questo script va ricaricato il seed, che valorizza la colonna.
ALTER TABLE classi ADD COLUMN IF NOT EXISTS opzioni_di_classe jsonb;
