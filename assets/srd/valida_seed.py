#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
valida_seed.py — validazione della pipeline SRD → seed SQL.

Esegue il mapper (`srd_to_db.py`) in memoria sul JSON intermedio prodotto
dall'estrattore e controlla, senza toccare nessun file del seed:

  ERRORI (exit code 1):
    - campi del JSON intermedio mai letti dal mapper e non dichiarati in
      CAMPI_NON_MAPPATI (dati estratti che si perdono in silenzio);
    - valori enum non riconosciuti (oggi `norm_enum` ripiega in silenzio sul
      default: es. "Mastodontico" → "Media");
    - eccezioni dei singoli mapper (oggi `processa()` le scarta in silenzio);
    - tabelle/colonne generate ma assenti dallo schema;
    - tabelle generate ma assenti da ORDINE_TABELLE (mai scritte nel SQL);
    - ORDINE_TABELLE non compatibile con le FK dello schema;
    - FK orfane (vincoli reali dello schema + riferimenti "soft" senza FK);
    - chiavi primarie duplicate;
    - colonne NOT NULL che riceverebbero NULL;
    - valori fuori dai vincoli CHECK dello schema;
    - voci dei mostri (tratti, azioni, azioni bonus, reazioni) il cui testo
      comincia con punteggiatura: il nome della voce è stato tagliato male
      (es. ".Tiro per colpire…") e un attacco finirebbe tra le azioni.

  AVVISI (non bloccanti):
    - chiavi lette dal mapper ma mai presenti nei dati (spesso un nome di
      campo sbagliato, a volte un fallback legittimo);
    - campi dichiarati in CAMPI_NON_MAPPATI che ora vengono letti (la
      dichiarazione va rimossa);
    - id duplicati rinominati in silenzio da `_dedup_id` (-2, -3, ...);
    - parole incollate nel testo delle voci dei mostri ("mischia:+5",
      "creatura.Tiro"): spazi persi in estrazione;
    - differenze nel numero di righe per tabella rispetto a un seed SQL di
      riferimento (di default `db/seed/primary/seed_completo.sql`).

Uso:
    python assets/srd/valida_seed.py -i db/seed/.generated/output_completo.json
    python assets/srd/valida_seed.py -i ... --riferimento-sql db/seed/primary/seed_completo.sql
    python assets/srd/valida_seed.py -i ... --solo-report      # exit code sempre 0
    python assets/srd/valida_seed.py -i ... --report-json report.json
"""

import argparse
import json
import os
import re
import sys
import traceback
from collections import Counter, OrderedDict, defaultdict

QUI = os.path.dirname(os.path.abspath(__file__))
RADICE = os.path.normpath(os.path.join(QUI, '..', '..'))
sys.path.insert(0, QUI)

import srd_to_db as M  # noqa: E402

SCHEMA_DEFAULT = os.path.join(RADICE, 'db', 'migrations', 'srd_tables_migration')
SEED_DEFAULT = os.path.join(RADICE, 'db', 'seed', 'primary', 'seed_completo.sql')


# ============================================================================
# DICHIARAZIONI: campi del JSON intermedio volutamente non mappati
# ============================================================================

# Campi di servizio, ignorati per qualsiasi tipo di entità.
CAMPI_SERVIZIO = {
    'pagina': 'metadato di estrazione (numero di pagina del PDF)',
    'documentazione-di-riferimento': 'il mapper usa la costante DOC',
}

# Campi estratti ma non (ancora) mappati verso il DB, con il motivo.
# Ogni voce è un debito dichiarato: quando un campo viene mappato va rimossa
# da qui (lo script lo segnala con un avviso). Un campo NUOVO nel JSON
# intermedio che non compare né qui né tra quelli letti è un ERRORE: è così
# che i dati smettono di perdersi in silenzio.
CAMPI_NON_MAPPATI = {
    'mostri': {
        'grado-sfida-dettagli': 'ridondante: PE e BC sono già campi a sé',
        'da-incantesimo': 'marcatore delle creature evocate da incantesimo',
    },
    'incantesimi': {
        'scheda-statistiche': 'statblock già estratto come mostro a sé',
    },
    'classi': {
        'equipaggiamento-iniziale':
            'sostituito dall\'elenco curato _EQUIPAGGIAMENTO_INIZIALE_CLASSI',
        'opzioni': 'da analizzare',
    },
    'background': {
        'equipaggiamento':
            'sostituito dall\'elenco curato _EQUIPAGGIAMENTO_BACKGROUND',
    },
    'talenti': {},
    'specie': {},
    'oggetti': {},
    'regole': {
        'categoria': 'nessuna colonna DB',
    },
    'linguaggi': {},
    'sottoclassi': {},
    'condizioni': {},
    'maestrie': {},
}

# Campi letti dal mapper ma il cui contenuto non arriva nel seed (per esempio
# usati solo come indicatore). Il tracciamento vede la lettura, non la
# scrittura: senza questa dichiarazione la perdita resterebbe invisibile.
# Solo documentazione, non genera avvisi né errori.
CAMPI_LETTI_NON_SCRITTI = {}


# ============================================================================
# TRACCIAMENTO DEGLI ACCESSI AI CAMPI
# ============================================================================

class DictTracciato(dict):
    """dict che registra quali chiavi vengono lette."""

    def __init__(self, *a, **k):
        super().__init__(*a, **k)
        self.letti = set()
        self.iterato = False

    def __getitem__(self, k):
        self.letti.add(k)
        return super().__getitem__(k)

    def get(self, k, default=None):
        self.letti.add(k)
        return super().get(k, default)

    def __contains__(self, k):
        self.letti.add(k)
        return super().__contains__(k)

    def setdefault(self, k, default=None):
        self.letti.add(k)
        return super().setdefault(k, default)

    def pop(self, k, *default):
        self.letti.add(k)
        return super().pop(k, *default)

    def keys(self):
        self.iterato = True
        return super().keys()

    def items(self):
        self.iterato = True
        return super().items()

    def values(self):
        self.iterato = True
        return super().values()

    def __iter__(self):
        self.iterato = True
        return super().__iter__()


# ============================================================================
# SCHEMA: parsing di db/migrations/srd_tables_migration (dump pg_dump)
# ============================================================================

_RE_CREATE = re.compile(r'CREATE TABLE public\.(\w+) \((.*?)\n\);', re.S)
_RE_FK = re.compile(
    r'ALTER TABLE ONLY public\.(\w+)\s+ADD CONSTRAINT (\w+) FOREIGN KEY '
    r'\(([^)]+)\) REFERENCES public\.(\w+)\(([^)]+)\)')
_RE_PK = re.compile(
    r'ALTER TABLE ONLY public\.(\w+)\s+ADD CONSTRAINT \w+ PRIMARY KEY '
    r'\(([^)]+)\)')
_RE_CHECK_IN = re.compile(
    r'CONSTRAINT (\w+) CHECK \(\(\((\w+)\)::text = ANY \(\(ARRAY\[(.*?)\]\)')
_RE_CHECK_RANGE = re.compile(
    r'CONSTRAINT (\w+) CHECK \(\(\((\w+) >= (-?\d+)\) AND \((\w+) <= (-?\d+)\)')


def carica_schema(path):
    with open(path, encoding='utf-8') as f:
        testo = f.read()
    tabelle = {}
    for m in _RE_CREATE.finditer(testo):
        nome, corpo = m.group(1), m.group(2)
        colonne = OrderedDict()
        checks = []
        for riga in corpo.split('\n'):
            r = riga.strip().rstrip(',')
            if not r:
                continue
            if r.startswith('CONSTRAINT'):
                mi = _RE_CHECK_IN.search(r)
                if mi:
                    valori = re.findall(r"'((?:[^']|'')*)'::", mi.group(3))
                    checks.append(('in', mi.group(1), mi.group(2),
                                   {v.replace("''", "'") for v in valori}))
                mr = _RE_CHECK_RANGE.search(r)
                if mr:
                    checks.append(('range', mr.group(1), mr.group(2),
                                   (int(mr.group(3)), int(mr.group(5)))))
                continue
            parti = r.split()
            col = parti[0].strip('"')
            colonne[col] = {
                'not_null': 'NOT NULL' in r,
                'default': ' DEFAULT ' in f' {r} ',
            }
        tabelle[nome] = {'colonne': colonne, 'checks': checks, 'pk': None}
    fks = []
    for m in _RE_FK.finditer(testo):
        fks.append({
            'tabella': m.group(1), 'nome': m.group(2),
            'colonna': m.group(3).strip(), 'ref_tabella': m.group(4),
            'ref_colonna': m.group(5).strip(),
        })
    for m in _RE_PK.finditer(testo):
        if m.group(1) in tabelle:
            tabelle[m.group(1)]['pk'] = [c.strip() for c in
                                         m.group(2).split(',')]
    return tabelle, fks


# Riferimenti senza FK reale nello schema (la correttezza è affidata al
# mapper): li verifichiamo qui al posto del DB.
RIFERIMENTI_SOFT = [
    # (tabella, colonna, tabella riferita, colonna riferita)
    ('background', 'id_talento', 'talenti', 'id'),
    ('background_competenze_utensili', 'id_utensile', 'oggetti', 'id'),
    ('classi_equipaggiamento_opzioni', 'id_oggetto', 'oggetti', 'id'),
    ('oggetti_dotazioni', 'id_dotazione', 'oggetti', 'id'),
    ('oggetti_dotazioni', 'id_oggetto', 'oggetti', 'id'),
    ('background_equipaggiamento_opzione_a', 'id_oggetto', 'oggetti', 'id'),
]
# tratti.owner_id punta a tabelle diverse a seconda di owner_type
TRATTI_OWNER = {
    'Classe': 'classi', 'Sottoclasse': 'sottoclassi', 'Mostro': 'mostri',
    'Specie': 'specie', 'Talento': 'talenti',
}


# ============================================================================
# RIFERIMENTO: conteggio righe per tabella da un seed SQL esistente
# ============================================================================

def conta_righe_sql(path):
    conteggi = Counter()
    with open(path, encoding='utf-8') as f:
        for riga in f:
            m = re.match(r'INSERT INTO (\w+) ', riga)
            if m:
                conteggi[m.group(1)] += 1
    return conteggi


# ============================================================================
# VALIDAZIONE
# ============================================================================

class Esito:
    def __init__(self):
        self.errori = defaultdict(list)   # categoria → [messaggi]
        self.avvisi = defaultdict(list)
        self.controlli = Counter()        # quanti controlli sono stati fatti

    def errore(self, cat, msg):
        self.errori[cat].append(msg)

    def avviso(self, cat, msg):
        self.avvisi[cat].append(msg)


def _nome_tabella_enum(tabella):
    for nome, val in vars(M).items():
        if val is tabella and nome.isupper():
            return nome
    return '<tabella enum>'


def installa_sonde(esito):
    """Sostituisce alcune funzioni del mapper con versioni che registrano
    i casi oggi gestiti in silenzio. Il comportamento resta identico."""
    enum_sconosciuti = Counter()
    collisioni = {}

    norm_enum_orig = M.norm_enum

    def norm_enum_sonda(valore, tabella, default=None):
        if valore is not None and str(valore).strip().lower() not in tabella:
            enum_sconosciuti[(_nome_tabella_enum(tabella),
                              str(valore).strip() or '<vuoto>',
                              str(default))] += 1
        return norm_enum_orig(valore, tabella, default)

    map_tipo_orig = M.map_tipo_oggetto

    def map_tipo_sonda(valore):
        if valore:
            v = str(valore).strip()
            if (v not in M.TIPO_OGGETTO_AMMESSI
                    and v.lower() not in M.MAP_TIPO_OGGETTO):
                enum_sconosciuti[('MAP_TIPO_OGGETTO', v,
                                  'Attrezzatura da Avventuriero')] += 1
        return map_tipo_orig(valore)

    dedup_orig = M._dedup_id

    def dedup_sonda(accumulato):
        for tab, righe in accumulato.items():
            if not righe or 'id' not in righe[0]:
                continue
            c = Counter(r.get('id') for r in righe if r.get('id') is not None)
            doppi = {k: v for k, v in c.items() if v > 1}
            if doppi:
                collisioni[tab] = doppi
        return dedup_orig(accumulato)

    M.norm_enum = norm_enum_sonda
    M.map_tipo_oggetto = map_tipo_sonda
    M._dedup_id = dedup_sonda
    return enum_sconosciuti, collisioni


def copertura_campi(entita, esito):
    """Fase A: ogni entità passa dal proprio mapper con un dict tracciato.
    Restituisce (letti_per_tipo, presenti_per_tipo, entita_tracciate)."""
    presenti = defaultdict(Counter)
    letti_mapper = defaultdict(set)
    iterati = set()
    eccezioni = defaultdict(list)
    M.prepara_contesto(entita)
    for e in entita:
        tipo = e.get('tipo')
        presenti[tipo].update(k for k, v in e.items()
                              if v not in (None, '', [], {}))
        if tipo == 'multiclasse':
            continue  # non ha un mapper suo: la leggono i mapper delle classi
        fn = M.MAPPERS.get(tipo)
        if not fn:
            esito.errore('tipo senza mapper',
                         f'{tipo}: entità "{e.get("nome")}" ignorata')
            continue
        t = DictTracciato(e)
        try:
            fn(t)
        except Exception as ex:  # noqa: BLE001
            ultima = traceback.extract_tb(ex.__traceback__)[-1]
            eccezioni[tipo].append(
                f'"{e.get("nome")}": {type(ex).__name__}: {ex} '
                f'(srd_to_db.py:{ultima.lineno} in {ultima.name})')
        letti_mapper[tipo] |= t.letti
        if t.iterato:
            iterati.add(tipo)
    for tipo, lst in eccezioni.items():
        for msg in lst:
            esito.errore('eccezione nel mapper', f'{tipo}: {msg}')
    return presenti, letti_mapper, iterati


def valuta_copertura(presenti, letti_totali, letti_mapper, iterati, esito):
    for tipo in sorted(presenti):
        if tipo in iterati:
            esito.avviso('copertura non misurabile',
                         f'{tipo}: il mapper itera su tutti i campi '
                         f'dell\'entità, la copertura non è affidabile')
        dichiarati = CAMPI_NON_MAPPATI.get(tipo, {})
        for campo, n in sorted(presenti[tipo].items()):
            if campo in CAMPI_SERVIZIO or campo == 'tipo':
                continue
            letto = campo in letti_totali[tipo]
            if not letto and campo not in dichiarati:
                esito.errore('campo estratto ma mai letto',
                             f'{tipo}.{campo} (valorizzato in {n} entità)')
            if letto and campo in dichiarati:
                esito.avviso('dichiarazione da rimuovere',
                             f'{tipo}.{campo} ora viene letto: togliere la '
                             f'voce da CAMPI_NON_MAPPATI')
        for campo in sorted(letti_mapper[tipo] - set(presenti[tipo])):
            esito.avviso('chiave letta ma mai presente nei dati',
                         f'{tipo}.{campo}')


def valida_accumulato(acc, schema, fks, esito):
    tabelle_schema, _ = schema, None
    ordine = list(M.ORDINE_TABELLE)
    pos = {t: i for i, t in enumerate(ordine)}

    # tabelle generate ma non scritte / inesistenti
    for tab in sorted(acc):
        if not acc[tab]:
            continue
        if tab not in pos:
            esito.errore('tabella generata ma mai scritta',
                         f'{tab} ({len(acc[tab])} righe): assente da '
                         f'ORDINE_TABELLE')
        if tab not in tabelle_schema:
            esito.errore('tabella assente dallo schema', tab)
    for tab in ordine:
        if tab not in tabelle_schema:
            esito.errore('tabella assente dallo schema',
                         f'{tab} (in ORDINE_TABELLE)')

    # ordine compatibile con le FK
    for fk in fks:
        a, b = fk['tabella'], fk['ref_tabella']
        if a in pos and b in pos and a != b:
            esito.controlli['ordine FK'] += 1
        if a in pos and b in pos and a != b and pos[a] < pos[b]:
            esito.errore('ordine FK violato',
                         f'{a} è scritta prima di {b} ma {fk["nome"]} '
                         f'({a}.{fk["colonna"]} → {b}.{fk["ref_colonna"]})')

    # colonne, NOT NULL, CHECK, PK
    for tab, righe in sorted(acc.items()):
        if not righe or tab not in tabelle_schema:
            continue
        info = tabelle_schema[tab]
        colonne_ins = list(righe[0].keys())   # come fa insert_stmt
        for c in colonne_ins:
            if c not in info['colonne']:
                esito.errore('colonna assente dallo schema', f'{tab}.{c}')
        esito.controlli['tabelle verificate sullo schema'] += 1
        for c, meta in info['colonne'].items():
            if not meta['not_null']:
                continue
            esito.controlli['colonne NOT NULL'] += 1
            if c not in colonne_ins:
                if not meta['default']:
                    esito.errore('NOT NULL senza valore',
                                 f'{tab}.{c}: colonna assente dalle INSERT '
                                 f'e senza DEFAULT ({len(righe)} righe)')
                continue
            nulli = [r.get('id') for r in righe if r.get(c) is None]
            if nulli:
                esito.errore('NOT NULL senza valore',
                             f'{tab}.{c}: {len(nulli)} righe NULL '
                             f'(es. {", ".join(map(str, nulli[:3]))})')
        for tipo_chk, nome, col, regola in info['checks']:
            if col not in colonne_ins:
                continue
            esito.controlli['vincoli CHECK'] += 1
            fuori = []
            for r in righe:
                v = r.get(col)
                if v is None:
                    continue
                if tipo_chk == 'in' and v not in regola:
                    fuori.append(v)
                if tipo_chk == 'range' and not (regola[0] <= v <= regola[1]):
                    fuori.append(v)
            if fuori:
                esempi = ', '.join(f'"{k}"x{n}' for k, n in
                                   Counter(map(str, fuori)).most_common(5))
                esito.errore('vincolo CHECK violato',
                             f'{tab}.{col} ({nome}): {esempi}')
        pk = info['pk'] or (['id'] if 'id' in colonne_ins else None)
        if pk and all(c in colonne_ins for c in pk):
            esito.controlli['chiavi primarie'] += 1
            chiavi = Counter(tuple(r.get(c) for c in pk) for r in righe)
            doppie = [k for k, n in chiavi.items() if n > 1]
            if doppie:
                esito.errore('chiave primaria duplicata',
                             f'{tab}: {len(doppie)} chiavi (es. {doppie[:3]})')

    # FK reali dello schema
    valori = {}

    def insieme(tab, col):
        k = (tab, col)
        if k not in valori:
            valori[k] = {r.get(col) for r in acc.get(tab) or []}
        return valori[k]

    fk_coperte = set()
    for fk in fks:
        a, c = fk['tabella'], fk['colonna']
        fk_coperte.add((a, c))
        if not acc.get(a):
            continue
        esito.controlli['FK dello schema'] += 1
        rif = insieme(fk['ref_tabella'], fk['ref_colonna'])
        orfani = [r.get(c) for r in acc[a]
                  if r.get(c) is not None and r.get(c) not in rif]
        if orfani:
            esito.errore('FK orfana',
                         f'{a}.{c} → {fk["ref_tabella"]}.{fk["ref_colonna"]} '
                         f'({fk["nome"]}): '
                         f'{len(orfani)} righe (es. '
                         f'{", ".join(map(str, sorted(set(orfani))[:3]))})')

    # riferimenti soft (senza FK nello schema)
    for a, c, b, d in RIFERIMENTI_SOFT:
        if (a, c) in fk_coperte or not acc.get(a):
            continue
        esito.controlli['riferimenti senza FK'] += 1
        rif = insieme(b, d)
        orfani = [r.get(c) for r in acc[a]
                  if r.get(c) is not None and r.get(c) not in rif]
        if orfani:
            esito.errore('riferimento orfano (senza FK)',
                         f'{a}.{c} → {b}.{d}: {len(orfani)} righe (es. '
                         f'{", ".join(map(str, sorted(set(orfani))[:3]))})')
    orfani_tratti = Counter()
    esito.controlli['riferimenti senza FK'] += 1   # tratti.owner_id
    for r in acc.get('tratti') or []:
        tab = TRATTI_OWNER.get(r.get('owner_type'))
        if tab is None or r.get('owner_id') not in insieme(tab, 'id'):
            orfani_tratti[r.get('owner_type')] += 1
    for ot, n in orfani_tratti.items():
        esito.errore('riferimento orfano (senza FK)',
                     f'tratti.owner_id con owner_type={ot}: {n} righe')


_SEZIONI_VOCI_MOSTRO = ('tratti', 'azioni', 'azioni-bonus', 'reazioni')
_RE_INCOLLATO = (
    ('due punti attaccati', re.compile(r':(?=[+\-\d]|CD\b)')),
    ('punto attaccato', re.compile(r'[a-zà-ù]\.[A-ZÀ-Ù][a-zà-ù]')),
)


def testi_voci_mostri(entita, esito):
    """Testo delle voci dei mostri: il nome tagliato male lascia la
    punteggiatura in testa al testo (errore: un attacco diventa un'azione),
    gli spazi persi incollano le parole (avviso)."""
    esito.controlli['testi voci mostri'] = esito.controlli.get('testi voci mostri', 0)
    incollati = Counter()
    esempi = {}
    for e in entita:
        if e.get('tipo') != 'mostri':
            continue
        for sezione in _SEZIONI_VOCI_MOSTRO:
            for v in e.get(sezione) or []:
                if not isinstance(v, dict):
                    continue
                testo = v.get('testo') or v.get('descrizione') or ''
                esito.controlli['testi voci mostri'] += 1
                if re.match(r'\s*[.,;:]', testo):
                    esito.errore('voce di mostro con punteggiatura iniziale',
                                 f'{e.get("nome")} → {sezione} "{v.get("nome")}": '
                                 f'"{testo.strip()[:40]}…"')
                for cat, rx in _RE_INCOLLATO:
                    m = rx.search(testo)
                    if m:
                        incollati[cat] += 1
                        esempi.setdefault(cat, f'{e.get("nome")}: …{testo[max(0, m.start() - 20):m.end() + 12]}…')
    for cat, n in incollati.items():
        esito.avviso('parole incollate nelle voci dei mostri', f'{cat}: {n} voci (es. {esempi[cat]})')


def confronta_conteggi(acc, path_sql, esito):
    if not path_sql or not os.path.exists(path_sql):
        esito.avviso('confronto conteggi', f'seed di riferimento non '
                     f'trovato: {path_sql}')
        return None
    rif = conta_righe_sql(path_sql)
    attuali = Counter({t: len(r) for t, r in acc.items()
                       if r and t in M.ORDINE_TABELLE})
    righe = []
    for t in sorted(set(rif) | set(attuali)):
        a, b = rif.get(t, 0), attuali.get(t, 0)
        if a != b:
            righe.append((t, a, b))
            esito.avviso('righe diverse dal seed di riferimento',
                         f'{t}: {a} → {b} ({b - a:+d})')
    return righe


def stampa(esito, enum_sconosciuti, collisioni):
    for (tab_enum, valore, default), n in sorted(enum_sconosciuti.items()):
        esito.errore('valore enum non riconosciuto',
                     f'{tab_enum}: "{valore}" x{n} → diventa "{default}"')
    for tab, doppi in sorted(collisioni.items()):
        tot = sum(v - 1 for v in doppi.values())
        esempi = ', '.join(list(doppi)[:3])
        esito.avviso('id rinominati da _dedup_id',
                     f'{tab}: {tot} righe (es. {esempi})')

    def blocco(titolo, gruppi):
        print(f'\n=== {titolo} ===')
        if not gruppi:
            print('  nessuno')
            return
        for cat in gruppi:
            print(f'\n[{cat}] ({len(gruppi[cat])})')
            for msg in gruppi[cat]:
                print(f'  - {msg}')

    print('\nControlli eseguiti: ' + ', '.join(
        f'{k}={v}' for k, v in sorted(esito.controlli.items())))
    blocco('ERRORI', esito.errori)
    blocco('AVVISI', esito.avvisi)
    n_err = sum(len(v) for v in esito.errori.values())
    n_avv = sum(len(v) for v in esito.avvisi.values())
    print(f'\nTotale: {n_err} errori, {n_avv} avvisi')
    return n_err


def main():
    if hasattr(sys.stdout, 'reconfigure'):
        sys.stdout.reconfigure(encoding='utf-8')
    ap = argparse.ArgumentParser(description=__doc__.split('\n')[1])
    ap.add_argument('-i', '--input', required=True,
                    help='JSON intermedio prodotto da srd_preprocessor.py')
    ap.add_argument('--schema', default=SCHEMA_DEFAULT)
    ap.add_argument('--riferimento-sql', default=SEED_DEFAULT,
                    help='seed SQL con cui confrontare i conteggi')
    ap.add_argument('--report-json', help='scrive il report anche in JSON')
    ap.add_argument('--solo-report', action='store_true',
                    help='exit code 0 anche in presenza di errori')
    args = ap.parse_args()

    with open(args.input, encoding='utf-8') as f:
        data = json.load(f)
    entita = data.get('entita', data if isinstance(data, list) else [])
    schema, fks = carica_schema(args.schema)

    esito = Esito()
    enum_sconosciuti, collisioni = installa_sonde(esito)

    presenti, letti_mapper, iterati = copertura_campi(entita, esito)
    # le sonde enum vanno contate una volta sola: la fase A ha già chiamato
    # tutti i mapper, quindi azzeriamo prima della generazione completa.
    enum_sconosciuti.clear()

    # Fase B: generazione completa (mapper + passi trasversali _costruisci_*)
    tracciate = [DictTracciato(e) for e in entita]
    try:
        acc, saltati = M.processa(tracciate)
    except Exception as ex:  # noqa: BLE001
        # processa() protegge i mapper per-entità ma non i passi
        # trasversali (_costruisci_*): un'eccezione lì blocca anche
        # srd_to_db.py, quindi è un errore bloccante a sé.
        ultima = traceback.extract_tb(ex.__traceback__)[-1]
        esito.errore('eccezione nella generazione completa',
                     f'{type(ex).__name__}: {ex} ({os.path.basename(ultima.filename)}'
                     f':{ultima.lineno} in {ultima.name}): srd_to_db.py '
                     f'non produrrebbe alcun seed')
        stampa(esito, enum_sconosciuti, collisioni)
        sys.exit(0 if args.solo_report else 1)
    letti_totali = defaultdict(set)
    for tipo, s in letti_mapper.items():
        letti_totali[tipo] |= s
    for t in tracciate:
        letti_totali[t.get('tipo')] |= t.letti

    valuta_copertura(presenti, letti_totali, letti_mapper, iterati, esito)
    valida_accumulato(acc, schema, fks, esito)
    testi_voci_mostri(entita, esito)
    confronti = confronta_conteggi(acc, args.riferimento_sql, esito)

    print(f'Entità: {len(entita)}  ' + ', '.join(
        f'{t}={n}' for t, n in sorted(Counter(
            e.get("tipo") for e in entita).items())))
    print('Righe generate: ' + ', '.join(
        f'{t}={len(acc[t])}' for t in M.ORDINE_TABELLE if acc.get(t)))
    n_err = stampa(esito, enum_sconosciuti, collisioni)

    if args.report_json:
        with open(args.report_json, 'w', encoding='utf-8') as f:
            json.dump({
                'errori': esito.errori, 'avvisi': esito.avvisi,
                'righe_per_tabella': {t: len(r) for t, r in acc.items()},
                'differenze_conteggi': confronti,
            }, f, ensure_ascii=False, indent=1)
    sys.exit(0 if (args.solo_report or n_err == 0) else 1)


if __name__ == '__main__':
    main()
