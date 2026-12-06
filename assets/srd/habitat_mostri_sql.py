"""
Scrive l'SQL che carica gli habitat dei mostri del catalogo (tabella
mostri_habitat) da assets/srd/habitat_mostri.csv, il file curato a mano sul
Manuale dei mostri 2024 (l'SRD non dà l'habitat).

Il CSV ha le colonne id-mostro, tipo, gs, habitat, certezza, nota (separate da
«;» o da «,»); `habitat` è un
elenco di nomi separati da spazi (foresta prateria...), vuoto per le creature
evocate. Il caricamento sostituisce le voci dei mostri presenti nel file, così
si può rilanciare dopo ogni correzione.

    python assets/srd/habitat_mostri_sql.py > habitat_mostri.sql
"""
import csv
import os
import sys

FILE = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'habitat_mostri.csv')
NOMI = {'artico', 'colline', 'costa', 'deserto', 'foresta', 'montagna', 'palude', 'planare', 'prateria',
        'qualsiasi', 'sottomarino', 'sottosuolo', 'urbano'}


def sql(testo):
    return "'" + testo.replace("'", "''") + "'"


def main():
    # il separatore è quello dell'intestazione: «;» o «,» (un foglio di calcolo
    # può salvarlo con l'uno o con l'altro); utf-8-sig toglie l'eventuale BOM
    testo = open(FILE, encoding='utf-8-sig').read()
    separatore = ';' if ';' in testo.split('\n', 1)[0] else ','
    righe = list(csv.DictReader(testo.splitlines(), delimiter=separatore))
    errori = []
    valori = []
    for r in righe:
        for nome in r['habitat'].split():
            if nome not in NOMI:
                errori.append(f"{r['id-mostro']}: habitat sconosciuto {nome!r}")
            valori.append(f"({sql(r['id-mostro'])}, {sql('habitat-' + nome)})")
    if errori:
        sys.exit('\n'.join(errori))
    print('BEGIN;')
    print('DELETE FROM public.mostri_habitat WHERE id_mostro IN (' + ', '.join(sql(r['id-mostro']) for r in righe) + ');')
    if valori:
        print('INSERT INTO public.mostri_habitat (id_mostro, id_habitat) VALUES\n    ' + ',\n    '.join(valori) + ';')
    print('COMMIT;')


if __name__ == '__main__':
    main()
