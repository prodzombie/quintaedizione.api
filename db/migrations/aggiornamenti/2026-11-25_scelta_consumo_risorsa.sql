-- Iniziato alla magia: l'incantesimo di 1º livello scelto si lancia una volta
-- senza slot per riposo lungo. La scelta indica la risorsa del tratto da
-- consumare (Scelta.consumo-risorsa), come fanno i riferimenti a incantesimi
-- fissi dei tratti. Lo stesso dato è nel seed (assets/srd/srd_to_db.py).
-- Si può rieseguire.
UPDATE tratti
SET scelte = jsonb_set(scelte, '{0,consumo-risorsa}',
        '{"nome-risorsa": "Incantesimo di Iniziato alla magia (senza slot)", "quantità": 1}'::jsonb)
WHERE id = 'iniziato-alla-magia-dnd-2024-tratto-incantesimo-di-1o-livello-dnd-2024'
  AND scelte->0->>'categoria' = 'Incantesimo';
