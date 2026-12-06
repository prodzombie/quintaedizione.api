"""
Prepara l'SQL per ricaricare i dati SRD su un database GIÀ POPOLATO.

seed_completo.sql contiene solo INSERT: su un database esistente fallirebbe
sulle chiavi primarie. Questo script produce un unico file che, in una sola
transazione, svuota le tabelle SRD dello schema (TRUNCATE senza CASCADE: se
una tabella non SRD vi facesse riferimento l'operazione fallisce e nulla
cambia) e reinserisce il seed. Le tabelle applicative (utenti, client OAuth2,
sessioni, log, quote) non vengono toccate.

Prima del COMMIT controlla i contenuti degli utenti (incontri, mazzi,
personaggi, classi...): se citano un id del catalogo che c'era prima della
ricarica e non c'è più, annulla tutto ed elenca contenuti e id (esito 32).
Con --ignora-riferimenti-persi l'elenco diventa un avviso e la ricarica va
avanti: gli incontri si riaprono senza i mostri mancanti e li segnalano.

Uso (dalla radice del progetto):
    python assets/srd/prepara_ricarica.py -o ricarica_srd.sql
    psql ... -v ON_ERROR_STOP=1 -f ricarica_srd.sql
"""
import argparse
import os
import re
import sys

RADICE = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))

# tabelle dello schema che non contengono dati SRD
APPLICATIVE = {'utenti', 'oauth2_clients', 'oauth2_tiers', 'oauth2_refresh_tokens',
               'oauth2_uso_giornaliero', 'web_sessions', 'chiamate_log',
               # contenuti creati dagli utenti: non sono dati SRD
               'contenuti_utente',
               # archivio delle applicazioni (lo Studio): documenti e immagini
               'archivio_documenti', 'archivio_immagini',
               # habitat dei mostri: dal Manuale dei mostri 2024, caricati da una migrazione,
               # e gli habitat dei mostri del catalogo, curati a mano (l'SRD non li dà)
               'habitat', 'mostri_habitat'}

# tabelle con gli id che i contenuti degli utenti possono citare
CON_ID = ['background', 'classi', 'condizioni', 'incantesimi', 'linguaggi', 'maestrie', 'mostri',
          'oggetti', 'regole', 'sottoclassi', 'specie', 'specie_lignaggi', 'talenti', 'tratti']


def unione_id(tabelle):
    return ' UNION '.join(f'SELECT id FROM {t}' for t in tabelle)


def controllo_riferimenti(tabelle, solo_avviso):
    """Blocco che cerca, in ogni stringa dei dati dei contenuti degli utenti,
    gli id del catalogo di prima che il seed nuovo non ha più."""
    nuovi = unione_id(tabelle)
    if solo_avviso:
        esito = "RAISE WARNING 'riferimenti dei contenuti degli utenti a id non più nel catalogo:%', persi;"
    else:
        esito = ("RAISE EXCEPTION 'ricarica annullata: contenuti degli utenti che citano id non più nel catalogo:%', persi\n"
                 "      USING HINT = 'controllare i contenuti elencati, oppure rigenerare con --ignora-riferimenti-persi';")
    return f"""
DO $controllo$
DECLARE persi text;
BEGIN
  SELECT string_agg(format(E'\\n  %s (%s "%s"): %s', c.id, c.tipo, c.nome, r.ids), '' ORDER BY c.id) INTO persi
  FROM contenuti_utente c
  JOIN LATERAL (
    SELECT string_agg(DISTINCT s.v, ', ' ORDER BY s.v) AS ids
    FROM jsonb_path_query(c.dati, 'strict $.**') AS j(val),
         LATERAL (SELECT j.val #>> '{{}}' AS v) s
    WHERE jsonb_typeof(j.val) = 'string'
      AND s.v IN (SELECT id FROM _id_prima_della_ricarica)
      AND s.v NOT IN ({nuovi})
  ) r ON r.ids IS NOT NULL;
  IF persi IS NOT NULL THEN
    {esito}
  END IF;
END
$controllo$;
"""


def main():
    ap = argparse.ArgumentParser(description=__doc__.split('\n\n')[0])
    ap.add_argument('--seed', default=os.path.join(RADICE, 'db', 'seed', 'primary', 'seed_completo.sql'))
    ap.add_argument('--schema', default=os.path.join(RADICE, 'db', 'migrations', 'srd_tables_migration'))
    ap.add_argument('-o', '--output', required=True)
    ap.add_argument('--ignora-riferimenti-persi', action='store_true',
                    help='i contenuti degli utenti che citano id tolti dal seed danno un avviso invece di annullare la ricarica')
    args = ap.parse_args()

    seed = open(args.seed, encoding='utf-8').read()
    schema = open(args.schema, encoding='utf-8').read()
    tabelle = [t for t in re.findall(r'^CREATE TABLE public\.(\w+)', schema, re.M)
               if t not in APPLICATIVE]
    fuori_schema = set(re.findall(r'^INSERT INTO (\w+) ', seed, re.M)) - set(tabelle)
    if fuori_schema:
        sys.exit(f'tabelle del seed fuori dallo schema SRD: {sorted(fuori_schema)}')
    assenti = [t for t in CON_ID if t not in tabelle]
    if assenti:
        sys.exit(f'tabelle con id non trovate nello schema: {assenti}')
    corpo = re.sub(r'^\s*(BEGIN|COMMIT);\s*$', '', seed, flags=re.M)
    with open(args.output, 'w', encoding='utf-8', newline='\n') as f:
        f.write('BEGIN;\n')
        f.write('CREATE TEMP TABLE _id_prima_della_ricarica ON COMMIT DROP AS ' + unione_id(CON_ID) + ';\n')
        f.write('TRUNCATE ' + ', '.join(tabelle) + ';\n')
        f.write(corpo)
        f.write(controllo_riferimenti(CON_ID, args.ignora_riferimenti_persi))
        f.write('\nCOMMIT;\n')
    print(f'{len(tabelle)} tabelle SRD da ricaricare → {args.output}')


if __name__ == '__main__':
    main()
