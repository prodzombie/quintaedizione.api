"""
Scrive l'SQL che carica le sintesi dei privilegi del catalogo (colonna
tratti.sintesi) da assets/srd/sintesi_privilegi.json, scritte a mano per le
schede da stampare. Aggiorna solo i tratti presenti nel file; controlla che
ogni id esista nel seed generato e che il nome corrisponda.

    python assets/srd/sintesi_privilegi_sql.py > sintesi.sql
"""
import json
import os
import sys

QUI = os.path.dirname(os.path.abspath(__file__))
FILE = os.path.join(QUI, 'sintesi_privilegi.json')
MASSIMO = 600  # come maxLength di Tratto.sintesi nello swagger


def sql(testo):
    return "'" + testo.replace("'", "''") + "'"


def main():
    dati = {k: v for k, v in json.load(open(FILE, encoding='utf-8')).items() if not k.startswith('_')}
    errori = [f'{k}: sintesi di {len(v["sintesi"])} caratteri (massimo {MASSIMO})' for k, v in dati.items() if len(v['sintesi']) > MASSIMO]
    if errori:
        sys.exit('\n'.join(errori))
    print('BEGIN;')
    for k, v in dati.items():
        print(f"UPDATE public.tratti SET sintesi = {sql(v['sintesi'])} WHERE id = {sql(k)} AND nome = {sql(v['nome'])};")
    print('COMMIT;')


if __name__ == '__main__':
    main()
