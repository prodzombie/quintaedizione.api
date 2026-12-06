#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
srd_to_db.py — SECONDO PROCESSING (mapper).

Prende l'output pre-normalizzato del preprocessor (output_completo.json) e lo
trasforma nei dati conformi allo schema target (swagger + 10 migration SQL
PostgreSQL), producendo:

  1. seed_<tabella>.sql   — INSERT (con CTE WITH...RETURNING per le FK seriali)
  2. conforme_swagger.json — JSON conforme allo schema OpenAPI (validabile / API)

Lo stadio è INDIPENDENTE dall'estrattore: l'estrattore cambia per i bug del
PDF, il mapper cambia per lo schema target.

Uso:
    python3 srd_to_db.py -i output_completo.json -o ./db_seed
"""

import argparse
import json
import os
import re
import unicodedata
from collections import OrderedDict

DOC = 'DND 2024'
DOC_SLUG = 'dnd-2024'


# ============================================================================
# HELPER COMUNI
# ============================================================================

def slugify(testo):
    """
    Genera uno slug: minuscolo, accenti rimossi, non-alfanumerici → '-'.
    Es. "Palla di fuoco" → "palla-di-fuoco".
    """
    if not testo:
        return ''
    # rimuovi accenti
    nfkd = unicodedata.normalize('NFKD', str(testo))
    senza_acc = ''.join(c for c in nfkd if not unicodedata.combining(c))
    s = senza_acc.lower().strip()
    s = re.sub(r"[''\"]", '', s)          # apostrofi via
    s = re.sub(r'[^a-z0-9]+', '-', s)     # resto → trattino
    s = re.sub(r'-{2,}', '-', s).strip('-')
    return s


def make_id(nome, suffisso=DOC_SLUG):
    """Id deterministico: "<slug-nome>-<doc>". Es. "palla-di-fuoco-dnd-2024"."""
    base = slugify(nome)
    return f'{base}-{suffisso}' if base else suffisso


# ---- Normalizzazione ENUM -------------------------------------------------

# Scuola di magia: lo swagger ha refusi; l'utente vuole la forma CORRETTA.
ENUM_SCUOLA = {
    'abiurazione': 'Abiurazione',
    'divinazione': 'Divinazione',
    'evocazione': 'Evocazione',
    'invocazione': 'Invocazione',
    'necromanzia': 'Necromanzia',     # swagger: "Necromamzia" (corretto)
    'necromamzia': 'Necromanzia',
    'illusionismo': 'Illusionismo',
    'illusione': 'Illusionismo',
    'trasmutazione': 'Trasmutazione',  # swagger: "Transmutazione" (corretto)
    'transmutazione': 'Trasmutazione',
    'ammaliamento': 'Ammaliamento',    # swagger: "Incantamento" (corretto)
    'incantamento': 'Ammaliamento',
}

ENUM_TAGLIA = {
    'minuscola': 'Minuscola', 'minuscolo': 'Minuscola',
    'piccola': 'Piccola', 'piccolo': 'Piccola',
    'media': 'Media', 'medio': 'Media',
    'grande': 'Grande',
    'enorme': 'Enorme',
    'gargantuesca': 'Gargantuesca', 'gargantuesco': 'Gargantuesca',
    # termine dell'SRD italiano per Gargantuan: lo swagger usa
    # "Gargantuesca" (valore condiviso anche dal seeder Go di riserva).
    'mastodontica': 'Gargantuesca', 'mastodontico': 'Gargantuesca',
}

ENUM_TIPO_CREATURA = {
    'aberrazione': 'Aberrazione', 'bestia': 'Bestia',
    'celestiale': 'Celestiale', 'costrutto': 'Costrutto',
    'drago': 'Drago', 'elementale': 'Elementale',
    'folletto': 'Folletto', 'gigante': 'Gigante',
    'umanoide': 'Umanoide', 'mostruosità': 'Mostruosità',
    'mostruosita': 'Mostruosità', 'demone': 'Demone',
    'pianta': 'Pianta', 'non morto': 'Non Morto',
    'melma': 'Melma',
    # termini dell'SRD italiano senza un valore omonimo nello swagger:
    # ricondotti al valore esistente più vicino (Fiend → "Demone", Plant →
    # "Pianta"), come già fa il seeder Go di riserva.
    'immondo': 'Demone', 'vegetale': 'Pianta',
}

# Tipo dei componenti di uno sciame ("Sciame Medio di bestie Minuscole"):
# nell'SRD 2024 lo sciame è un descrittore, il tipo di creatura è quello dei
# componenti (forma plurale).
ENUM_TIPO_COMPONENTI_SCIAME = {
    'bestie': 'Bestia', 'non morti': 'Non Morto', 'costrutti': 'Costrutto',
    'immondi': 'Demone', 'mostruosità': 'Mostruosità', 'melme': 'Melma',
    'vegetali': 'Pianta', 'aberrazioni': 'Aberrazione',
    'elementali': 'Elementale',
}

ENUM_ALLINEAMENTO = {
    'legale buono': 'Legale Buono', 'neutrale buono': 'Neutrale Buono',
    'caotico buono': 'Caotico Buono', 'neutrale': 'Neutrale',
    'caotico neutrale': 'Caotico Neutrale',
    'legale malvagio': 'Legale Malvagio',
    'neutrale malvagio': 'Neutrale Malvagio',
    'caotico malvagio': 'Caotico Malvagio',
    'legale neutrale': 'Legale Neutrale',
    'senza allineamento': 'Senza Allineamento',
}

ENUM_RARITA = {
    'nessuna': 'Nessuna', 'comune': 'Comune',
    'non comune': 'Non Comune', 'raro': 'Raro', 'rara': 'Raro',
    'molto raro': 'Molto Raro', 'molto rara': 'Molto Raro',
    'leggendario': 'Leggendario', 'leggendaria': 'Leggendario',
    'artefatto': 'Artefatto', 'manufatto': 'Artefatto',
    'vario': 'Vario', 'rarità variabile': 'Vario',
    'sconosciuto': 'Sconosciuto', 'altro': 'Altro',
}

# tipo_oggetto: il DB reale ha un CHECK con SOLO questi 7 valori. I miei
# tipi-oggetto (Oggetto meraviglioso, Anello, Pozione, ...) vanno ricondotti
# a una di queste categorie di equipaggiamento.
TIPO_OGGETTO_AMMESSI = {
    'Arma', 'Armatura', 'Utensile', 'Attrezzatura da Avventuriero',
    'Focus Incantesimo', 'Cibo Bevanda o Alloggio', 'Cavalcature o Veicoli',
}

MAP_TIPO_OGGETTO = {
    'arma': 'Arma',
    'munizioni': 'Arma',
    'armatura': 'Armatura',
    'armatura (non magica)': 'Armatura',
    'strumento': 'Utensile',
    'utensile': 'Utensile',
    "equipaggiamento d'avventura": 'Attrezzatura da Avventuriero',
    'oggetto meraviglioso': 'Attrezzatura da Avventuriero',
    'anello': 'Attrezzatura da Avventuriero',
    'pozione': 'Attrezzatura da Avventuriero',
    'bacchetta': 'Focus Incantesimo',
    'bastone': 'Focus Incantesimo',
    'verga': 'Focus Incantesimo',
    'pergamena': 'Attrezzatura da Avventuriero',
    'vitto e alloggio': 'Cibo Bevanda o Alloggio',
    'servizio': 'Cibo Bevanda o Alloggio',
    'cavalcatura': 'Cavalcature o Veicoli',
    'veicolo': 'Cavalcature o Veicoli',
    'veicolo aereo o imbarcazione': 'Cavalcature o Veicoli',
}


def map_tipo_oggetto(valore):
    """Riconduce il tipo-oggetto del JSON ai 7 valori del CHECK del DB."""
    if not valore:
        return 'Attrezzatura da Avventuriero'
    v = str(valore).strip()
    if v in TIPO_OGGETTO_AMMESSI:
        return v
    return MAP_TIPO_OGGETTO.get(v.lower(), 'Attrezzatura da Avventuriero')

ENUM_VELOCITA = {
    'corsa': 'Corsa', 'volo': 'Volo', 'nuoto': 'Nuoto',
    'scavo': 'Scavo', 'arrampicata': 'Arrampicata',
}

ENUM_CATEGORIA_TALENTO = {
    'origine': 'Origine', 'origini': 'Origine',
    'generale': 'Generale', 'generali': 'Generale',
    'dono epico': 'Dono Epico',
    # lo swagger non ha una categoria propria per gli stili di
    # combattimento: vanno in "Generale" con sotto-categoria valorizzata
    # (vedi map_talento).
    'stile di combattimento': 'Generale',
}

# mappa la caratteristica abbreviata/estesa → enum Caratteristica swagger
ENUM_CARATTERISTICA = {
    'forza': 'Forza', 'for': 'Forza',
    'destrezza': 'Destrezza', 'des': 'Destrezza',
    'costituzione': 'Costituzione', 'cos': 'Costituzione',
    'intelligenza': 'Intelligenza', 'int': 'Intelligenza',
    'saggezza': 'Saggezza', 'sag': 'Saggezza',
    'carisma': 'Carisma', 'car': 'Carisma',
}


def norm_enum(valore, tabella, default=None):
    """Normalizza un valore contro una tabella enum (case-insensitive)."""
    if valore is None:
        return default
    chiave = str(valore).strip().lower()
    return tabella.get(chiave, default)


def norm_allineamento(testo):
    """
    Allineamento di un mostro → enum swagger.
    Alcune righe-tipo hanno testo aggiuntivo prima dell'allineamento vero,
    che è sempre l'ultimo segmento dopo la virgola:
      "o inferiore, senza allineamento" (Oggetto animato, "Costrutto Enorme
      o inferiore, ...") → "Senza Allineamento";
      "folletto o immondo (a scelta dell'incantatore), neutrale"
      (Cavalcatura ultraterrena) → "Neutrale".
    """
    if testo is None:
        return None
    s = str(testo).strip()
    if s.lower() not in ENUM_ALLINEAMENTO and ',' in s:
        s = s.rsplit(',', 1)[1].strip()
    return norm_enum(s, ENUM_ALLINEAMENTO)


def tipo_creatura_mostro(e):
    """
    (tipo_creatura, sotto_tipo) di un mostro. Per gli sciami ("Sciame Medio
    di bestie Minuscole") il tipo è quello dei componenti e "Sciame" diventa
    parte del sotto-tipo, invece di ripiegare in silenzio su "Bestia".
    """
    tipo = e.get('tipo-creatura')
    sotto_tipo = e.get('sotto-tipo') or None
    if str(tipo).strip().lower() == 'sciame':
        comp = (e.get('componenti-sciame') or '').lower()
        # "non morti Minuscoli" → "non morti" (via l'aggettivo di taglia)
        comp = re.sub(r'\s+(minuscol|piccol|medi)\w*$', '', comp).strip()
        tipo_comp = ENUM_TIPO_COMPONENTI_SCIAME.get(comp)
        sotto_tipo = f'Sciame, {sotto_tipo}' if sotto_tipo else 'Sciame'
        return (tipo_comp or norm_enum(comp, ENUM_TIPO_CREATURA, 'Bestia'),
                sotto_tipo)
    return norm_enum(tipo, ENUM_TIPO_CREATURA, 'Bestia'), sotto_tipo


def taglia_e_dettaglio(testo):
    """
    "Media (altezza di circa 150-180 centimetri)" → ("Media", "altezza di
    circa 150-180 centimetri"). Prima il testo intero non veniva
    riconosciuto e ripiegava sempre su "Media", anche per Gnomo e Halfling
    (taglia Piccola).
    """
    if not testo:
        return None, None
    s = str(testo).strip()
    m = re.match(r'^([^\s(]+(?:\s+o\s+[^\s(]+)?)\s*(?:\((.*)\))?\s*$', s)
    if not m:
        # "Media (altezza di circa 120-210 centimetri) o Piccola (altezza di
        # circa 60-120 centimetri), a tua scelta quando scegli la specie"
        # (Umano, Tiefling): la prima è la taglia di riferimento, l'intera
        # frase resta nel dettaglio.
        scelta = re.match(r'^([^\s(]+)\s*\([^)]*\)\s+o\s+[^\s(]+\s*\([^)]*\)', s)
        if scelta and norm_enum(scelta.group(1), ENUM_TAGLIA):
            return norm_enum(scelta.group(1), ENUM_TAGLIA), s
        return norm_enum(s, ENUM_TAGLIA), None
    base, dettaglio = m.group(1), m.group(2)
    # "Media o Piccola": la prima è la taglia di riferimento, la scelta
    # resta nel dettaglio.
    prima = re.split(r'\s+o\s+', base)[0]
    if prima != base:
        dettaglio = f'{base}; {dettaglio}' if dettaglio else base
    return norm_enum(prima, ENUM_TAGLIA), (dettaglio.strip() if dettaglio
                                           else None)


# ---- Parser di campi testuali → strutture --------------------------------

def parse_velocita(testo):
    """
    "9 m" → [{tipo:Corsa, valore:9, unità:m}]
    "18 m, volo 18 m (fluttuare)" → [Corsa 18, Volo 18]
    "9 metri" → [Corsa 9].  Restituisce lista di Velocita.
    """
    if not testo:
        return []
    t = str(testo)
    out = []
    # cattura coppie "<tipo?> <numero> m/metri"
    # prima i tipi espliciti
    pattern = re.compile(
        r'(?:(volo|nuoto|scavo|scalata|arrampicata|nuotare|volare|scavare))?\s*'
        r'(\d+(?:[.,]\d+)?)\s*(m|metri|piedi|ft)',
        re.IGNORECASE)
    primo = True
    for m in pattern.finditer(t):
        tipo_raw = (m.group(1) or '').lower()
        if 'vol' in tipo_raw:
            tipo = 'Volo'
        elif 'nuot' in tipo_raw:
            tipo = 'Nuoto'
        elif 'scav' in tipo_raw:
            tipo = 'Scavo'
        elif 'scal' in tipo_raw or 'arramp' in tipo_raw:
            tipo = 'Arrampicata'
        else:
            tipo = 'Corsa' if primo else 'Corsa'
        # valore decimale conservato ("4,5 m" → 4.5): prima int() lo
        # troncava a 4 (27 mostri). Intero quando lo è davvero.
        valore = float(m.group(2).replace(',', '.'))
        if valore.is_integer():
            valore = int(valore)
        unita = 'm'
        out.append({'tipo': tipo, 'valore': valore, 'unità-di-misura': unita})
        primo = False
    return out


def parse_modificatore(valore):
    """ "+3" → 3, "-4" → -4, 3 → 3, None → None. """
    if valore is None:
        return None
    if isinstance(valore, int):
        return valore
    s = str(valore).strip().replace('+', '')
    try:
        return int(s)
    except ValueError:
        return None


# separatore di elenco: ';' oppure ',' non compresa tra due cifre
_RE_SEP_ELENCO = re.compile(r';|(?<!\d),|,(?!\d)')


def parse_lista_virgole(testo):
    """ "a, b; c" → ['a','b','c'] (separatori , e ;).
    La virgola tra due cifre è un separatore decimale, non di elenco
    ("telepatia 1,5 km" restava spezzato in "telepatia 1" + "5 km")."""
    if not testo:
        return []
    parti = re.split(_RE_SEP_ELENCO, str(testo))
    return [p.strip() for p in parti if p.strip()]


def parse_sensi(testo):
    """
    "Percezione passiva 20; scurovisione 36 m" →
      [{nome:'Percezione passiva', descrizione:'20'},
       {nome:'scurovisione', gittata-max:36, unità:'m'}]
    Il nome non include mai il numero finale.
    """
    if not testo:
        return []
    out = []
    for pezzo in re.split(_RE_SEP_ELENCO, str(testo)):
        pezzo = pezzo.strip()
        if not pezzo:
            continue
        mg = re.search(r'(\d+)\s*m\b', pezzo)
        if mg:
            # gittata in metri
            nome = re.sub(r'\d+\s*m\b.*$', '', pezzo).strip()
            senso = {'nome': nome or pezzo, 'gittata-max': int(mg.group(1)),
                     'unità-di-misura': 'm'}
        else:
            # numero senza "m" (es. Percezione passiva 20) → descrizione
            mnum = re.search(r'(\d+)\s*$', pezzo)
            if mnum:
                nome = re.sub(r'\s*\d+\s*$', '', pezzo).strip()
                senso = {'nome': nome or pezzo, 'descrizione': mnum.group(1)}
            else:
                senso = {'nome': pezzo}
        out.append(senso)
    return out


_RE_TELEPATIA = re.compile(
    r'telepatia\s+([\d.,]+)\s*(km|chilometri|m|metri)', re.IGNORECASE)


def _parse_linguaggi_mostro(testo):
    """
    "Comune, Draconico" -> [{'lingua': 'Comune'}, {'lingua': 'Draconico'}]
    "Gergo delle Profondità; telepatia 36 m" ->
      [{'lingua': 'Gergo delle Profondità'},
       {'lingua': 'Telepatia', 'range': {'valore': 36.0, 'unità-di-misura': 'm'}}]
    Ogni segmento separato da virgola/punto e virgola diventa una voce
    LinguaMostri (forma swagger {lingua, range}): solo "telepatia <valore>
    <unità>" ha una gittata propria, le lingue normali non ne hanno una
    (range assente, non un valore inventato).
    """
    if not testo:
        return None
    righe = []
    for pezzo in re.split(_RE_SEP_ELENCO, str(testo)):
        pezzo = pezzo.strip()
        if not pezzo:
            continue
        m = _RE_TELEPATIA.search(pezzo)
        if not m:
            righe.append(OrderedDict([('lingua', pezzo)]))
            continue
        try:
            valore = float(m.group(1).replace(',', '.'))
        except ValueError:
            righe.append(OrderedDict([('lingua', pezzo)]))
            continue
        unita = 'km' if m.group(2).lower().startswith(('km', 'chilo')) else 'm'
        righe.append(OrderedDict([
            ('lingua', 'Telepatia'),
            ('range', OrderedDict([
                ('valore', valore), ('unità-di-misura', unita)])),
        ]))
    return righe or None


# ---- Emettitore SQL -------------------------------------------------------

def sql_val(x):
    """Converte un valore Python in literal SQL sicuro."""
    if x is None:
        return 'NULL'
    if isinstance(x, bool):
        return 'TRUE' if x else 'FALSE'
    if isinstance(x, (int, float)):
        return str(x)
    if isinstance(x, (dict, list)):
        # JSONB: con standard_conforming_strings=on (default PostgreSQL),
        # i backslash in una stringa SQL sono LETTERALI: NON vanno raddoppiati.
        # json.dumps produce già l'escaping JSON corretto (\" \\ \n ...).
        # Basta raddoppiare gli apostrofi per il literal SQL.
        j = json.dumps(x, ensure_ascii=False)
        return "'" + j.replace("'", "''") + "'::jsonb"
    # stringa
    return "'" + str(x).replace("'", "''") + "'"


def insert_stmt(tabella, righe):
    """
    Genera gli INSERT per una tabella con id testuale (PRIMARY KEY VARCHAR).
    `righe` è una lista di OrderedDict {colonna: valore}.
    """
    if not righe:
        return ''
    colonne = list(righe[0].keys())
    out = []
    for r in righe:
        valori = ', '.join(sql_val(r.get(c)) for c in colonne)
        cols = ', '.join(colonne)
        out.append(f'INSERT INTO {tabella} ({cols}) VALUES ({valori});')
    return '\n'.join(out)


# ============================================================================
# MAPPER PER TIPO-ENTITÀ
# Ogni mapper restituisce un dict {nome_tabella: [righe...]}.
# ============================================================================

def _id_figlia(prefisso, *parti):
    """Genera un id testuale deterministico per una riga figlia."""
    coda = '-'.join(slugify(str(p)) for p in parti if p is not None)
    return f'{slugify(prefisso)}-{coda}-{DOC_SLUG}' if coda else \
        f'{slugify(prefisso)}-{DOC_SLUG}'


def map_maestria(e):
    """maestrie + maestrie_armi (id testuale). Le righe maestrie_armi vengono
    per lo più costruite a parte, incrociando gli oggetti-arma con le
    maestrie (vedi _costruisci_maestrie_armi), non da questo mapper: qui
    resta solo un fallback nel caso raro in cui la maestria stessa dichiari
    già un campo 'armi' diretto."""
    mid = make_id(e['nome'])
    riga = OrderedDict([
        ('id', mid),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione') or ''),
        ('doc_riferimento', DOC),
        ('effetto', OrderedDict([
            ('nome', e['nome']),
            ('tipo-elemento', 'effetto'),
            ('descrizione', e.get('descrizione') or ''),
        ])),
    ])
    out = {'maestrie': [riga]}
    armi = e.get('armi') or []
    if armi:
        out['maestrie_armi'] = [
            {'id': f'{mid}-{make_id(a)}', 'id_maestria': mid,
             'id_arma': make_id(a)} for a in armi
        ]
    return out


# ---- swagger v2.0: effetti delle condizioni
#
# Tabella curata e verificata sul testo delle 17 condizioni (sono poche e
# brevi: un parser non conviene). Ogni voce è la sequenza degli effetti con
# nome della condizione, nell'ordine del testo: (etichetta, modificatori,
# campi aggiuntivi dell'Effetto). La descrizione di ogni effetto è il pezzo
# di testo sorgente che segue l'etichetta, non viene riscritta.
#   - tiri effettuati dalle altre creature contro chi ha la condizione:
#     vantaggio/svantaggio con soggetto "contro";
#   - esiti senza tiro (fallimento automatico, colpo critico automatico):
#     ModificatoreEsitoAutomatico;
#   - divieti: ModificatoreRestrizione;
#   - condizioni incluse ("ha la condizione incapacitato"): ModificatoreCondizione;
#   - Indebolimento: un effetto per livello (livello-condizione) con i
#     valori già calcolati.

_DET_COLPIRE = OrderedDict([('si-applica-a', 'tiro per colpire'), ('tiro-per-colpire-bersaglio', 'Tutti')])
_DET_INIZIATIVA = OrderedDict([('si-applica-a', 'tiro iniziativa')])
_DISTANZA_ADIACENTE = OrderedDict([('valore', 1.5), ('unità-di-misura', 'm')])


def _det_ts(caratteristica):
    return OrderedDict([('si-applica-a', 'tiro salvezza'), ('caratteristica-bersaglio', caratteristica)])


def _det_prova(caratteristica='Tutte'):
    return OrderedDict([('si-applica-a', 'prova di caratteristica'), ('caratteristica-bersaglio', caratteristica)])


def _mod_vs(tipo, dettaglio, soggetto=None, distanza=None, situazione=None):
    vs = OrderedDict([('tipo', tipo), ('dettaglio', dettaglio)])
    if situazione:
        vs['situazione'] = situazione
    if soggetto:
        vs['soggetto'] = soggetto
    if distanza:
        vs['distanza-massima'] = distanza
    return OrderedDict([('tipo-modificatore', 'TipoModVantaggioSvantaggio'), ('vantaggio-svantaggio', vs)])


def _mod_esito(esito, dettaglio, soggetto=None, distanza=None, situazione=None):
    m = OrderedDict([('tipo-modificatore', 'TipoModEsitoAutomatico'), ('esito', esito), ('dettaglio', dettaglio)])
    if soggetto:
        m['soggetto'] = soggetto
    if distanza:
        m['distanza-massima'] = distanza
    if situazione:
        m['situazione'] = situazione
    return m


def _mod_restrizione(restrizioni, descrizione=None):
    m = OrderedDict([('tipo-modificatore', 'TipoModRestrizione'), ('restrizioni', list(restrizioni))])
    if descrizione:
        m['descrizione'] = descrizione
    return m


def _mod_condizione_inclusa(nome):
    return OrderedDict([('tipo-modificatore', 'TipoModCondizione'), ('tipo-modifica', 'Aggiunta'),
                        ('condizione', _ENUM_CONDIZIONE[nome.lower()])])


def _mod_condizione_rimossa(condizione):
    """condizione: un valore di ElencoCondizioni (es. "In fiamme")."""
    if condizione not in _ELENCO_CONDIZIONI:
        raise ValueError(f'condizione non in ElencoCondizioni: {condizione}')
    return OrderedDict([('tipo-modificatore', 'TipoModCondizione'), ('tipo-modifica', 'Rimozione'),
                        ('condizione', condizione)])


def _condizioni_curate():
    """{nome condizione: [(etichetta o None, modificatori, extra)]}."""
    velocita_zero = [
        OrderedDict([('tipo-modificatore', 'TipoModVelocita'), ('tipo', 'Tutte'),
                     ('tipo-modifica', 'sovrascrittura'), ('valore', 0)]),
        _mod_restrizione(['Aumento della velocità'])]
    contro_vantaggio = [_mod_vs('Vantaggio', _DET_COLPIRE, soggetto='contro')]
    ts_falliti = [_mod_esito('Fallimento', _det_ts('Forza')), _mod_esito('Fallimento', _det_ts('Destrezza'))]
    critico = [_mod_esito('Colpo critico', _DET_COLPIRE, soggetto='contro', distanza=_DISTANZA_ADIACENTE)]
    incapacitato = [_mod_condizione_inclusa('incapacitato')]
    resistenza_totale = [
        OrderedDict([('tipo-modificatore', 'TipoModDifesa'), ('tipo', 'Resistenza'),
                     ('difesa', OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', 'Tutti')]))])]
    return {
        'Accecato': [
            ('Non è in grado di vedere',
             [_mod_esito('Fallimento', _det_prova(), situazione="che richieda l'uso della vista")], {}),
            ('Influenza sugli attacchi',
             contro_vantaggio + [_mod_vs('Svantaggio', _DET_COLPIRE)], {}),
        ],
        'Affascinato': [
            ('Non può attaccare chi lo ha affascinato',
             [_mod_restrizione(['Attaccare'], 'chi lo ha affascinato, né bersagliarlo con abilità o effetti '
                                              'magici dannosi')], {}),
            ('Vantaggio sociale',
             [_mod_vs('Vantaggio', _det_prova(), soggetto='contro',
                      situazione='prove effettuate da chi lo ha affascinato per interagire socialmente '
                                 'con il personaggio')], {}),
        ],
        'Afferrato': [
            ('Velocità 0', velocita_zero, {}),
            ('Influenza sugli attacchi',
             [_mod_vs('Svantaggio', _DET_COLPIRE,
                      situazione='contro qualsiasi bersaglio che non sia chi lo ha afferrato')], {}),
            ('Movibile', [], {}),
        ],
        'Assordato': [
            ('Non è in grado di sentire',
             [_mod_esito('Fallimento', _det_prova(), situazione="che richieda l'uso dell'udito")], {}),
        ],
        'Avvelenato': [
            ('Influenza sulle prove di caratteristica e sugli attacchi',
             [_mod_vs('Svantaggio', _DET_COLPIRE), _mod_vs('Svantaggio', _det_prova())], {}),
        ],
        'Incapacitato': [
            ('Inattività', [_mod_restrizione(['Azioni', 'Azioni bonus', 'Reazioni'])], {}),
            ('Nessuna concentrazione', [_mod_restrizione(['Concentrazione'])], {}),
            ('Senza parole', [_mod_restrizione(['Parlare'])], {}),
            ('Sorpresa', [_mod_vs('Svantaggio', _DET_INIZIATIVA)], {}),
        ],
        'Indebolimento': [
            ('Livelli di indebolimento', [], {}),
            ('Influenza sulle prove con d20', [], {}),
            ('Velocità ridotta', [], {}),
            ('Rimozione dei livelli di indebolimento', [], {}),
        ],
        'Invisibile': [
            ('Sorpresa', [_mod_vs('Vantaggio', _DET_INIZIATIVA)], {}),
            ('Occultamento', [], {}),
            ('Influenza sugli attacchi',
             [_mod_vs('Svantaggio', _DET_COLPIRE, soggetto='contro'), _mod_vs('Vantaggio', _DET_COLPIRE)],
             {'condizione-applicazione': 'tranne che in relazione a una creatura in grado di vederlo'}),
        ],
        'Paralizzato': [
            ('Incapacitato', incapacitato, {}),
            ('Velocità 0', velocita_zero, {}),
            ('Influenza sui tiri salvezza', ts_falliti, {}),
            ('Influenza sugli attacchi', contro_vantaggio, {}),
            ('Colpi critici automatici', critico, {}),
        ],
        'Pietrificato': [
            ('Trasformazione in sostanza inanimata', [], {}),
            ('Incapacitato', incapacitato, {}),
            ('Velocità 0', velocita_zero, {}),
            ('Influenza sugli attacchi', contro_vantaggio, {}),
            ('Influenza sui tiri salvezza', ts_falliti, {}),
            ('Resistenza ai danni', resistenza_totale, {}),
            ('Immunità ai veleni',
             [OrderedDict([('tipo-modificatore', 'TipoModDifesa'), ('tipo', 'Immunità'),
                           ('difesa', OrderedDict([('categoria', 'Condizione'),
                                                   ('tipo-di-condizione', _ENUM_CONDIZIONE['avvelenato'])]))])],
             {}),
        ],
        'Privo di sensi': [
            ('Inerte', incapacitato + [_mod_condizione_inclusa('prono')], {}),
            ('Velocità 0', velocita_zero, {}),
            ('Influenza sugli attacchi', contro_vantaggio, {}),
            ('Influenza sui tiri salvezza', ts_falliti, {}),
            ('Colpi critici automatici', critico, {}),
            ('Ignaro', [], {}),
        ],
        'Prono': [
            ('Movimento limitato',
             [_mod_restrizione(['Movimento'], 'può solo strisciare o spendere una quantità di movimento pari '
                                              'alla metà della sua velocità per rialzarsi')], {}),
            ('Influenza sugli attacchi',
             [_mod_vs('Svantaggio', _DET_COLPIRE),
              _mod_vs('Vantaggio', _DET_COLPIRE, soggetto='contro', distanza=_DISTANZA_ADIACENTE),
              _mod_vs('Svantaggio', _DET_COLPIRE, soggetto='contro',
                      situazione="se l'attaccante si trova a più di 1,5 metri dal personaggio")], {}),
        ],
        'Spaventato': [
            ('Influenza sulle prove di caratteristica e sugli attacchi',
             [_mod_vs('Svantaggio', _det_prova()), _mod_vs('Svantaggio', _DET_COLPIRE)],
             {'condizione-applicazione': 'finché la fonte della sua paura è nel suo campo visivo'}),
            ('Non è in grado di avvicinarsi',
             [_mod_restrizione(['Avvicinarsi'], 'alla fonte della sua paura')], {}),
        ],
        'Stordito': [
            ('Incapacitato', incapacitato, {}),
            ('Influenza sui tiri salvezza', ts_falliti, {}),
            ('Influenza sugli attacchi', contro_vantaggio, {}),
        ],
        'Trattenuto': [
            ('Velocità 0', velocita_zero, {}),
            ('Influenza sugli attacchi', contro_vantaggio + [_mod_vs('Svantaggio', _DET_COLPIRE)], {}),
            ('Influenza sui tiri salvezza', [_mod_vs('Svantaggio', _det_ts('Destrezza'))], {}),
        ],
        # condizioni descritte nel glossario delle regole, senza etichette nel
        # testo: ogni effetto prende la sua frase ('frase', che deve esserci).
        # Confrontate con l'inglese (Burning, Surprise): esito 24
        'Sorpreso': [
            ("Svantaggio all'iniziativa", [_mod_vs('Svantaggio', _DET_INIZIATIVA)],
             {'frase': "Se una creatura viene colta alla sprovvista all'inizio del combattimento, è sorpresa: "
                       "subisce quindi svantaggio al tiro per l'iniziativa."}),
        ],
        'In fiamme': [
            ('Danni da fuoco', [],
             {'frase': "Una creatura o un oggetto in fiamme subisce 1d4 danni da fuoco all'inizio di ogni suo turno.",
              'danni-da': '1d4 danni da fuoco', 'momento': 'Inizio turno bersaglio'}),
            ('Spegnere le fiamme', [_mod_condizione_inclusa('prono'), _mod_condizione_rimossa('In fiamme')],
             {'frase': "Con un'azione, un personaggio può estinguere le fiamme che lo avvolgono assumendo la "
                       "condizione prono e rotolandosi sul terreno.",
              'tipo-elemento': 'azione'}),
            ('Fiamme spente', [_mod_condizione_rimossa('In fiamme')],
             {'frase': 'Le fiamme si estinguono anche se vengono spente, sommerse o soffocate.',
              'condizione-applicazione': 'se le fiamme vengono spente, sommerse o soffocate'}),
        ],
    }


def _effetti_condizione(nome, descrizione):
    """Effetto[] (swagger) di una condizione, dalla tabella curata. La
    descrizione di ogni effetto è tagliata dal testo sorgente sulle
    etichette; se un'etichetta non si trova la condizione resta senza
    effetti (e il contatore lo segnala) invece di attribuire testo sbagliato."""
    voci = _condizioni_curate().get(nome)
    testo = descrizione or ''
    if not voci:
        _conta('condizioni: senza struttura curata')
        return []
    # posizione di ogni etichetta ("Etichetta. Testo ..."), in ordine; con
    # 'frase' la descrizione è quella frase, che il testo deve contenere
    tagli, pos = [], 0
    for etichetta, _, extra in voci:
        if 'frase' in extra:
            i = testo.find(extra['frase'])
            if i == -1:
                _conta('condizioni: frase non trovata nel testo')
                return []
            tagli.append((i, i))
            continue
        if etichetta is None:
            tagli.append((0, 0))
            continue
        i = testo.find(etichetta + '. ', pos)
        if i == -1:
            _conta('condizioni: etichetta non trovata nel testo')
            return []
        tagli.append((i, i + len(etichetta) + 2))
        pos = i + len(etichetta)
    effetti = []
    for k, (etichetta, modificatori, extra) in enumerate(voci):
        fine = tagli[k + 1][0] if k + 1 < len(voci) else len(testo)
        ef = OrderedDict([('tipo-elemento', extra.get('tipo-elemento', 'effetto'))])
        if etichetta:
            ef['nome'] = etichetta
        ef['descrizione'] = extra['frase'] if 'frase' in extra else testo[tagli[k][1]:fine].strip()
        extra = dict(extra)
        danni_da = extra.pop('danni-da', None)
        for chiave in ('condizione-applicazione', 'momento'):
            if chiave in extra:
                ef[chiave] = extra[chiave]
        if danni_da:
            ef['danni'] = _danni_inc(danni_da)
        if modificatori:
            ef['modificatori'] = modificatori
        effetti.append(ef)
    if nome == 'Indebolimento':
        # un effetto per livello, con i valori già calcolati: le prove con
        # d20 calano del doppio del livello, la velocità di 1,5 m × livello;
        # al livello 6 il personaggio muore
        for livello in range(1, 6):
            effetti.append(OrderedDict([
                ('tipo-elemento', 'effetto'), ('livello-condizione', livello),
                ('modificatori', [
                    OrderedDict([('tipo-modificatore', 'TipoModTiro'),
                                 ('si-applica-a', ['prova con d20']),
                                 ('valore', OrderedDict([('valore-fisso', 2 * livello)])), ('sottrazione', True)]),
                    OrderedDict([('tipo-modificatore', 'TipoModVelocita'), ('tipo', 'Tutte'),
                                 ('tipo-modifica', 'somma'), ('valore', -1.5 * livello)])])]))
        m = re.search(r'Il personaggio muore se il suo livello di indebolimento è pari a 6\.', testo)
        if m:
            effetti.append(OrderedDict([('tipo-elemento', 'effetto'), ('livello-condizione', 6),
                                        ('descrizione', m.group(0))]))
    _conta('condizioni: con effetti strutturati')
    _conta('condizioni: effetti', len(effetti))
    _conta('condizioni: effetti con modificatori o danni',
           sum(1 for e in effetti if e.get('modificatori') or e.get('danni')))
    return effetti


def map_budget_pe(e):
    """incontri_budget_pe: budget di PE di un personaggio per livello e
    difficoltà (tabella "Budget di PE per personaggio")."""
    return {'incontri_budget_pe': [OrderedDict([
        ('id', make_id(f"budget-pe-livello-{e['livello']}")),
        ('livello', e['livello']),
        ('facile', e['facile']), ('media', e['media']), ('difficile', e['difficile']),
        ('doc_riferimento', DOC),
    ])]}


def map_condizione(e):
    """condizioni (nome → categoria + tipo_di_condizione)."""
    cid = make_id(e['nome'])
    riga = OrderedDict([
        ('id', cid),
        ('categoria', 'Condizione'),
        ('tipo_di_condizione', e['nome']),
        ('descrizione', e.get('descrizione') or ''),
        ('doc_riferimento', DOC),
        ('effetto', _effetti_condizione(e['nome'], e.get('descrizione'))),
    ])
    return {'condizioni': [riga]}


_RE_UL_RICARICA = re.compile(r'^ricarica\s*(\d+(?:\s*[–\-]\s*\d+)?)$', re.I)
_RE_UL_VOLTE = re.compile(r'^(\d+)\s*(?:/\s*giorno|al giorno)$', re.I)
_RE_UL_VOLTE_TANA = re.compile(r'^(\d+)\s*/\s*giorno\s+o\s+(\d+)\s*/\s*giorno\s+nella tana$', re.I)
_RE_UL_RIPOSO = re.compile(
    r'^(?:(\d+)\s*/\s*riposo\s+(lungo|breve)|ricarica dopo un riposo (breve o lungo|lungo|breve))$',
    re.I)


def _uso_limitato_da_parte(parte):
    """Interpreta un singolo segmento tra parentesi. Restituisce
    (uso_limitato, togli_dal_nome) oppure (None, False) se il segmento non
    descrive un uso limitato (es. "solo in forma ibrida")."""
    p = parte.strip()
    m = _RE_UL_RICARICA.match(p)
    if m:
        return OrderedDict([('ricarica', re.sub(r'\s*[–\-]\s*', '-', m.group(1)))]), True
    m = _RE_UL_VOLTE.match(p)
    if m:
        return OrderedDict([('volte-al-giorno', int(m.group(1)))]), True
    m = _RE_UL_VOLTE_TANA.match(p)
    if m:
        # la variante "nella tana" diventa un valore massimo situazionale
        # della Risorsa (_risorsa_da_uso): non serve più lasciarla nel nome
        return OrderedDict([('volte-al-giorno', int(m.group(1))),
                            ('tana', int(m.group(2)))]), True
    m = _RE_UL_RIPOSO.match(p)
    if m:
        if m.group(1):
            riposo = m.group(2).lower()
            volte = int(m.group(1))
        else:
            riposo = m.group(3).lower()
            volte = 1
        return OrderedDict([
            ('volte-al-giorno', volte),
            ('recupero-riposo-lungo', 'lungo' in riposo),
            ('recupero-riposo-breve', 'breve' in riposo),
        ]), True
    return None, False


def _estrai_uso_limitato_da_nome(nome):
    """
    Estrae uso-limitato dai segmenti tra parentesi del nome di un tratto o di
    un'azione. Forme reali del sorgente: "(Ricarica 5–6)", "(ricarica 6)",
    "(3/giorno)", "(1 al giorno)", "(3/giorno o 4/giorno nella tana)",
    "(ricarica dopo un riposo breve o lungo)", anche combinate con una
    condizione: "(solo folletto; ricarica dopo un riposo lungo)",
    "(1/giorno; richiede borsa dell'anima)". Toglie dal nome solo la parte
    sull'uso limitato e conserva le condizioni ("Passo fatato (solo
    folletto)"). Restituisce (nome_pulito, uso_limitato o None). Prima
    venivano riconosciute solo le forme "(Ricarica 5-6)" e "(3/giorno)" esatte
    e solo sui tratti: le azioni e gli attacchi avevano sempre uso_limitato
    nullo, con la ricarica rimasta nel nome (82 voci).
    """
    if not nome:
        return nome, None
    uso = None
    pezzi_nome = []
    pos = 0
    for m in re.finditer(r'\(([^)]*)\)', nome):
        pezzi_nome.append(nome[pos:m.start()])
        pos = m.end()
        resto = []
        for parte in m.group(1).split(';'):
            ul, togli = _uso_limitato_da_parte(parte)
            if ul and uso is None:
                uso = ul
            if not togli:
                resto.append(parte.strip())
        if resto:
            pezzi_nome.append('(' + '; '.join(resto) + ')')
    pezzi_nome.append(nome[pos:])
    pulito = re.sub(r'\s{2,}', ' ', ''.join(pezzi_nome)).strip()
    return pulito, uso


def _risorsa_da_uso(uso, rid, nome):
    """
    Risorsa (forma swagger) dall'uso limitato estratto dal nome di un tratto,
    di un'azione o di un attacco (swagger v2.0: uso-limitato è deprecato, gli
    usi limitati sono Risorsa del proprietario):
      - "Ricarica 5–6" → 1 utilizzo, ricarica {d6, valore-minimo 5};
      - "3/giorno" → 3 utilizzi recuperati con un riposo lungo (regola 2024:
        gli usi "al giorno" si recuperano completando un riposo lungo);
      - "ricarica dopo un riposo breve o lungo" → 1 utilizzo, reset ai riposi
        indicati;
      - "3/giorno o 4/giorno nella tana" → valore massimo 3, situazionale 4.
    """
    r = OrderedDict([('id', rid), ('nome', nome)])
    if uso.get('ricarica'):
        minimo = int(re.split(r'-', uso['ricarica'])[0])
        r.update([
            ('valore-attuale', 1), ('valore-massimo', 1),
            ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', False),
            ('reset-alba', False),
            ('ricarica', OrderedDict([('tipo-di-dado', 'd6'), ('valore-minimo', minimo)])),
        ])
    else:
        volte = uso.get('volte-al-giorno') or 1
        con_riposo = 'recupero-riposo-lungo' in uso or 'recupero-riposo-breve' in uso
        r.update([
            ('valore-attuale', volte), ('valore-massimo', volte),
            ('reset-con-riposo-breve', bool(uso.get('recupero-riposo-breve'))),
            ('reset-con-riposo-lungo', bool(uso.get('recupero-riposo-lungo')) if con_riposo else True),
            ('reset-alba', False),
        ])
    r['proprietà-recupero'] = OrderedDict([('tipo-recupero', 'Pieno')])
    if uso.get('tana'):
        r['valore-massimo-situazionale'] = [OrderedDict([
            ('valore', uso['tana']), ('situazione', 'nella tana')])]
    _conta('risorse: usi limitati convertiti in Risorsa')
    return r


def _risorsa_riga_mostro(r, mid):
    """Riga mostri_risorse dalla Risorsa in forma swagger."""
    return OrderedDict([
        ('id', r['id']), ('id_mostro', mid), ('nome', r['nome']),
        ('valore_attuale', r['valore-attuale']), ('valore_massimo', r['valore-massimo']),
        ('numero_dadi', None), ('tipo_dado', None),
        ('reset_con_riposo_breve', r['reset-con-riposo-breve']),
        ('reset_con_riposo_lungo', r['reset-con-riposo-lungo']),
        ('reset_alba', r['reset-alba']), ('reset_inizio_turno', False),
        ('proprieta_recupero', r.get('proprietà-recupero')),
        ('proprieta_recupero_riposo_breve', None),
        ('formula_valore_massimo', None),
        ('ricarica', r.get('ricarica')),
        ('valore_massimo_situazionale', r.get('valore-massimo-situazionale')),
    ])


def _consumo_risorsa(r):
    """ConsumoRisorsa che collega un attacco/azione alla sua Risorsa."""
    return OrderedDict([('id-risorsa', r['id']), ('nome-risorsa', r['nome']), ('quantità', 1)])


def _tratto_jsonb(t, sorgente='Custom', id_sorgente=None):
    """Oggetto Tratto conforme allo swagger (per JSONB/figlie)."""
    return OrderedDict([
        ('id', make_id(t.get('nome', 'tratto'))),
        ('nome', t.get('nome')),
        ('descrizione', t.get('descrizione') or t.get('testo')),
        ('tipo-azione', t.get('tipo-azione') or 'Nessuna'),
        ('tipo-di-sorgente', sorgente),
        ('id-dettaglio-sorgente', id_sorgente),
        ('innesco', t.get('innesco')),
        ('condizione-applicazione', t.get('condizione-applicazione')),
        ('scelte', t.get('scelte') or []),
        ('incantesimi', t.get('incantesimi') or []),
        ('attacchi', t.get('attacchi') or []),
        ('effetti', t.get('effetti') or []),
        ('cure', t.get('cure') or []),
        ('azioni', t.get('azioni') or []),
        ('risorse', t.get('risorse') or []),
    ])


def _scelte_con_id(id_tratto, nome_tratto, scelte):
    """
    Le scelte di un tratto con un id stabile (il personaggio risponde con
    quello: Personaggio.scelte) e, se sono di talento, la categoria che il
    tratto chiede. Il testo la dice a parole ("talento Stile di combattimento a
    scelta", "talento Origini a sua scelta") o con il nome del privilegio
    ("Dono epico"); i valori sono quelli di talenti.categoria e
    talenti.sotto_categoria.
    """
    out = []
    for n, s in enumerate(scelte or [], 1):
        s = OrderedDict([('id', _id_figlia(id_tratto, 'scelta', n))] + [(k, v) for k, v in s.items() if k != 'id'])
        if s.get('categoria') == 'Talento':
            parole = f"{nome_tratto} {s.get('descrizione') or ''}".lower()
            categoria = ('Stile di combattimento' if 'stile di combattimento' in parole else
                         'Dono Epico' if 'dono epico' in parole else
                         'Origine' if 'origini' in parole else None)
            if categoria:
                s['categoria-talento'] = categoria
        out.append(s)
    return out


def _rif_incantesimo(id_inc, nome, nota=None, gratis=None, dal=None):
    """Un RiferimentoIncantesimoTratto; gratis = nome della risorsa del tratto
    che si consuma per lanciarlo senza slot (consumo-risorsa)."""
    r = OrderedDict([('nome', nome), ('id-incantesimo', id_inc)])
    if nota:
        r['nota'] = nota
    if gratis:
        r['consumo-risorsa'] = OrderedDict([('nome-risorsa', gratis), ('quantità', 1)])
    if dal:
        r['dal-livello'] = dal
    return r


def _risorsa_gratis(nome, competenza=False):
    """Un lancio senza slot che torna con un riposo lungo (schema Risorsa)."""
    r = OrderedDict([('nome', nome), ('valore-attuale', 1), ('valore-massimo', 1),
                     ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', True), ('reset-alba', False),
                     ('proprietà-recupero', {'tipo-recupero': 'Pieno'})])
    if competenza:
        r['formula-valore-massimo'] = {'bonus-competenza': True}
    return r


_SCELTA_CARATTERISTICA_INCANTATORE = OrderedDict([
    ('descrizione', 'caratteristica da incantatore per gli incantesimi di questo tratto'),
    ('numero-scelte', 1), ('categoria', 'Caratteristica da incantatore'),
    ('opzioni', [{'nome': 'Intelligenza'}, {'nome': 'Saggezza'}, {'nome': 'Carisma'}]),
])


def _incantesimi_di_lignaggio(base, inc3, nome3, inc5, nome5):
    """I due incantesimi dei lignaggi al 3º e al 5º livello: sempre preparati,
    un lancio senza slot per riposo lungo (tratto «Lignaggio elfico» e
    «Presenza ultraterrena» dell'SRD)."""
    return {
        f'{base}-tratto-3-dnd-2024': {
            'incantesimi': [_rif_incantesimo(inc3, nome3, 'sempre preparato; una volta senza slot per riposo lungo', f'{nome3} (senza slot)')],
            'risorse': [_risorsa_gratis(f'{nome3} (senza slot)')]},
        f'{base}-tratto-5-dnd-2024': {
            'incantesimi': [_rif_incantesimo(inc5, nome5, 'sempre preparato; una volta senza slot per riposo lungo', f'{nome5} (senza slot)')],
            'risorse': [_risorsa_gratis(f'{nome5} (senza slot)')]},
    }


def _terra(nome, incantesimi):
    """Un'opzione del Circolo della Terra: gli incantesimi sempre preparati per livello da druido."""
    return OrderedDict([('nome', nome), ('incantesimi', [_rif_incantesimo(i, n, dal=l) for l, i, n in incantesimi])])


def _opzione(nome, descrizione, modificatori=None):
    o = OrderedDict([('nome', nome), ('descrizione', descrizione)])
    if modificatori:
        o['modificatori'] = modificatori
    return o


def _scelta(descrizione, opzioni=None, categoria='Personalizzata', numero=1, **altro):
    s = OrderedDict([('descrizione', descrizione), ('numero-scelte', numero), ('categoria', categoria)])
    if opzioni:
        s['opzioni'] = opzioni
    s.update(altro)
    return s


def _scelte_privilegi():
    """Le scelte dei privilegi di classe e sottoclasse che il personaggio fa
    quando li ottiene (per id del tratto: si aggiungono a quelle che ha)."""
    # «competenza» è obbligatorio di fatto: l'API lo restituisce sempre (vuoto non è un valore ammesso)
    arma_guerra = OrderedDict([('tipo-modificatore', 'TipoModCompetenzaArma'), ('id-arma', 'Marziale'), ('competenza', 'Competenza')])
    armatura = lambda cat: OrderedDict([('tipo-modificatore', 'TipoModCompetenzaArmatura'), ('id-armatura', cat), ('competenza', 'Competenza')])
    resistenza = lambda d: OrderedDict([('tipo-modificatore', 'TipoModDifesa'), ('tipo', 'Resistenza'),
                                        ('difesa', OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', d)]))])
    mago = ['mago-dnd-2024']
    return {
        'chierico-dnd-2024-tratto-ordine-divino-1-dnd-2024': {'scelte+': [_scelta('ruolo sacro', [
            _opzione('Protettore', 'competenza con le armi da guerra e le armature pesanti', [arma_guerra, armatura('Pesante')]),
            _opzione('Taumaturgo', 'un trucchetto da chierico in più; + Saggezza (minimo +1) alle prove di Intelligenza (Arcano o Religione)')])]},
        'druido-dnd-2024-tratto-ordine-primordiale-1-dnd-2024': {'scelte+': [_scelta('ruolo sacro', [
            _opzione('Mago', 'un trucchetto da druido in più; + Saggezza (minimo +1) alle prove di Intelligenza (Arcano o Natura)'),
            _opzione('Custode', 'competenza con le armi da guerra e le armature medie', [arma_guerra, armatura('Media')])])]},
        'chierico-dnd-2024-tratto-colpi-benedetti-7-dnd-2024': {'scelte+': [_scelta('opzione dei Colpi benedetti', [
            _opzione('Colpo divino', 'una volta per turno, colpendo con un\'arma, 1d8 danni necrotici o radiosi in più'),
            _opzione('Incantesimi potenti', 'la Saggezza ai danni dei trucchetti da chierico')])]},
        'druido-dnd-2024-tratto-furia-elementale-7-dnd-2024': {'scelte+': [_scelta('opzione della Furia elementale', [
            _opzione('Incantesimi potenti', 'la Saggezza ai danni dei trucchetti da druido'),
            _opzione('Colpo primordiale', 'una volta per turno, colpendo con un\'arma o un attacco della forma bestiale, 1d8 danni da freddo, fuoco, fulmine o tuono in più')])]},
        'cacciatore-dnd-2024-tratto-preda-del-cacciatore-3-dnd-2024': {'scelte+': [_scelta('opzione (si cambia dopo un riposo breve o lungo)', [
            _opzione('Devastatore dell\'orda', 'un attacco in più contro una creatura vicina al bersaglio'),
            _opzione('Sterminatore di colossi', '1d8 danni in più a una creatura ferita, una volta per turno')])]},
        'cacciatore-dnd-2024-tratto-tattiche-difensive-7-dnd-2024': {'scelte+': [_scelta('opzione (si cambia dopo un riposo breve o lungo)', [
            _opzione('Difesa dal multiattacco', 'chi ti colpisce ha svantaggio agli altri attacchi contro di te nel turno'),
            _opzione('Sfuggire all\'orda', 'gli attacchi di opportunità contro di te hanno svantaggio')])]},
        'stregoneria-draconica-dnd-2024-tratto-affinita-elementale-6-dnd-2024': {'scelte+': [_scelta('tipo di danno', [
            _opzione(d, f'resistenza ai danni da {d.lower()}; + Carisma ai danni degli incantesimi da {d.lower()}', [resistenza(d)])
            for d in ('Acido', 'Freddo', 'Fulmine', 'Fuoco', 'Veleno')])]},
        'campione-dnd-2024-tratto-stile-di-combattimento-aggiuntivo-7-dnd-2024': {'scelte+': [
            _scelta('un altro talento Stile di combattimento', categoria='Talento', **{'categoria-talento': 'Stile di combattimento'})]},
        'ranger-dnd-2024-tratto-esploratore-esperto-2-dnd-2024': {'scelte+': [
            _scelta('Maestria (competenza raddoppiata) in un\'abilità in cui ha già competenza', categoria='Abilità')]},
        'ranger-dnd-2024-tratto-maestria-9-dnd-2024': {'scelte+': [
            _scelta('Maestria (competenza raddoppiata) in abilità in cui ha già competenza', categoria='Abilità', numero=2)]},
        'collegio-della-sapienza-dnd-2024-tratto-scoperte-magiche-6-dnd-2024': {'scelte+': [
            _scelta('due incantesimi dalle liste del chierico, del druido o del mago (trucchetti o di livelli di cui hai slot), sempre preparati',
                    categoria='Incantesimo', numero=2, **{'filtro-incantesimi': {'classi': ['chierico-dnd-2024', 'druido-dnd-2024', 'mago-dnd-2024']}})]},
        'mago-dnd-2024-tratto-maestria-negli-incantesimi-18-dnd-2024': {'scelte+': [
            _scelta('un incantesimo di 1º livello del libro (con tempo di lancio di un\'azione), a volontà al suo livello', categoria='Incantesimo',
                    **{'filtro-incantesimi': {'livello': 1, 'classi': mago}}),
            _scelta('un incantesimo di 2º livello del libro (con tempo di lancio di un\'azione), a volontà al suo livello', categoria='Incantesimo',
                    **{'filtro-incantesimi': {'livello': 2, 'classi': mago}})]},
        'mago-dnd-2024-tratto-incantesimi-personali-20-dnd-2024': {'scelte+': [
            _scelta('due incantesimi di 3º livello del libro: sempre preparati, una volta ciascuno senza slot per riposo breve o lungo', categoria='Incantesimo',
                    numero=2, **{'filtro-incantesimi': {'livello': 3, 'classi': mago}})]},
    }


# Incantesimi dei tratti che l'SRD dà solo a parole (richiesta dell'utente del
# 25/11/2026): trucchetti dei lignaggi, caratteristica da incantatore a scelta,
# lanci senza slot come risorse, scelte di Iniziato alla magia, tabelle del
# Circolo della Terra (perse dal preprocessore). Per id del tratto: le chiavi
# sostituiscono quelle del tratto («scelte» si aggiunge).
_INCANTESIMI_TRATTI = {
    'elfo-dnd-2024-tratto-lignaggio-elfico-dnd-2024': {'scelte+': [_SCELTA_CARATTERISTICA_INCANTATORE]},
    'gnomo-dnd-2024-tratto-lignaggio-gnomesco-dnd-2024': {'scelte+': [_SCELTA_CARATTERISTICA_INCANTATORE]},
    'tiefling-dnd-2024-tratto-presenza-ultraterrena-dnd-2024': {
        'incantesimi': [_rif_incantesimo('taumaturgia-dnd-2024', 'Taumaturgia')],
        'scelte+': [_SCELTA_CARATTERISTICA_INCANTATORE]},
    'elfo-dnd-2024-lignaggio-elfo-alto-dnd-2024-tratto-1-dnd-2024': {
        'incantesimi': [_rif_incantesimo('prestidigitazione-dnd-2024', 'Prestidigitazione')],
        'scelte+': [OrderedDict([('descrizione', "un altro trucchetto del mago al posto di prestidigitazione (si cambia dopo un riposo lungo)"),
                                 ('numero-scelte', 1), ('categoria', 'Incantesimo'),
                                 ('filtro-incantesimi', {'livello': 0, 'classi': ['mago-dnd-2024']}), ('sostituisce-incantesimi', True)])]},
    'elfo-dnd-2024-lignaggio-drow-dnd-2024-tratto-1-dnd-2024': {'incantesimi': [_rif_incantesimo('luci-danzanti-dnd-2024', 'Luci danzanti')]},
    'elfo-dnd-2024-lignaggio-elfo-dei-boschi-dnd-2024-tratto-1-dnd-2024': {'incantesimi': [_rif_incantesimo('artificio-druidico-dnd-2024', 'Artificio druidico')]},
    'gnomo-dnd-2024-lignaggio-gnomo-delle-foreste-dnd-2024-tratto-1-dnd-2024': {
        'incantesimi': [_rif_incantesimo('illusione-minore-dnd-2024', 'Illusione minore'),
                        _rif_incantesimo('parlare-con-gli-animali-dnd-2024', 'Parlare con gli animali',
                                         'sempre preparato; senza slot tante volte quanto il bonus di competenza per riposo lungo', 'Parlare con gli animali (senza slot)')],
        'risorse': [_risorsa_gratis('Parlare con gli animali (senza slot)', competenza=True)]},
    'gnomo-dnd-2024-lignaggio-gnomo-delle-rocce-dnd-2024-tratto-1-dnd-2024': {
        'incantesimi': [_rif_incantesimo('riparare-dnd-2024', 'Riparare'), _rif_incantesimo('prestidigitazione-dnd-2024', 'Prestidigitazione')]},
    'tiefling-dnd-2024-lignaggio-abissale-dnd-2024-tratto-1-dnd-2024': {'incantesimi': [_rif_incantesimo('spruzzo-velenoso-dnd-2024', 'Spruzzo velenoso')]},
    'tiefling-dnd-2024-lignaggio-ctonio-dnd-2024-tratto-1-dnd-2024': {'incantesimi': [_rif_incantesimo('tocco-gelido-dnd-2024', 'Tocco gelido')]},
    'tiefling-dnd-2024-lignaggio-infernale-dnd-2024-tratto-1-dnd-2024': {'incantesimi': [_rif_incantesimo('dardo-di-fuoco-dnd-2024', 'Dardo di fuoco')]},
    **_incantesimi_di_lignaggio('elfo-dnd-2024-lignaggio-drow-dnd-2024', 'luminescenza-dnd-2024', 'Luminescenza', 'oscurita-dnd-2024', 'Oscurità'),
    **_incantesimi_di_lignaggio('elfo-dnd-2024-lignaggio-elfo-alto-dnd-2024', 'individuazione-del-magico-dnd-2024', 'Individuazione del magico', 'passo-velato-dnd-2024', 'Passo velato'),
    **_incantesimi_di_lignaggio('elfo-dnd-2024-lignaggio-elfo-dei-boschi-dnd-2024', 'passo-veloce-dnd-2024', 'Passo veloce', 'passare-senza-tracce-dnd-2024', 'Passare senza tracce'),
    **_incantesimi_di_lignaggio('tiefling-dnd-2024-lignaggio-abissale-dnd-2024', 'raggio-di-infermita-dnd-2024', 'Raggio di infermità', 'blocca-persone-dnd-2024', 'Blocca persone'),
    **_incantesimi_di_lignaggio('tiefling-dnd-2024-lignaggio-ctonio-dnd-2024', 'vita-falsata-dnd-2024', 'Vita falsata', 'raggio-di-affaticamento-dnd-2024', 'Raggio di affaticamento'),
    **_incantesimi_di_lignaggio('tiefling-dnd-2024-lignaggio-infernale-dnd-2024', 'intimorire-infernale-dnd-2024', 'Intimorire infernale', 'oscurita-dnd-2024', 'Oscurità'),
    'iniziato-alla-magia-dnd-2024-tratto-due-trucchetti-dnd-2024': {'scelte+': [
        OrderedDict([('descrizione', 'due trucchetti dalla lista del chierico, del druido o del mago (la stessa per tutto il talento)'),
                     ('numero-scelte', 2), ('categoria', 'Incantesimo'),
                     ('filtro-incantesimi', {'livello': 0, 'classi': ['chierico-dnd-2024', 'druido-dnd-2024', 'mago-dnd-2024']})]),
        _SCELTA_CARATTERISTICA_INCANTATORE]},
    'iniziato-alla-magia-dnd-2024-tratto-incantesimo-di-1o-livello-dnd-2024': {
        'scelte+': [OrderedDict([('descrizione', 'un incantesimo di 1º livello dalla stessa lista dei trucchetti: sempre preparato, una volta senza slot per riposo lungo'),
                                 ('numero-scelte', 1), ('categoria', 'Incantesimo'),
                                 ('filtro-incantesimi', {'livello': 1, 'classi': ['chierico-dnd-2024', 'druido-dnd-2024', 'mago-dnd-2024']}),
                                 ('consumo-risorsa', OrderedDict([('nome-risorsa', 'Incantesimo di Iniziato alla magia (senza slot)'), ('quantità', 1)]))])],
        'risorse': [_risorsa_gratis('Incantesimo di Iniziato alla magia (senza slot)')]},
    # paladino: Punizione divina (2º) e Trova cavalcatura (5º) sempre preparati,
    # una volta senza slot per riposo lungo (scheda del paladino, 26/11/2026)
    'paladino-dnd-2024-tratto-punizione-del-paladino-2-dnd-2024': {
        'incantesimi': [_rif_incantesimo('punizione-divina-dnd-2024', 'Punizione divina',
                                         'sempre preparato; una volta senza slot per riposo lungo', 'Punizione divina (senza slot)')],
        'risorse': [_risorsa_gratis('Punizione divina (senza slot)')]},
    # Colpi radiosi (11º): 1d8 radiosi in più con le armi da mischia e i colpi
    # senz'armi, come modificatori di danno a dadi (Melee = armi da mischia)
    'paladino-dnd-2024-tratto-colpi-radiosi-11-dnd-2024': {
        'effetti': [OrderedDict([
            ('tipo-elemento', 'effetto'),
            ('descrizione', 'Quando colpisce con un\'arma da mischia o un colpo senz\'armi, il bersaglio subisce 1d8 danni radiosi aggiuntivi.'),
            ('modificatori', [
                OrderedDict([('tipo-modificatore', 'TipoModDanno'), ('valore', OrderedDict([('numero-di-dadi', 1), ('tipo-di-dado', 'd8')])),
                             ('tipo-di-danno', [OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', 'Radioso')])]), ('si-applica-a', 'Melee')]),
                OrderedDict([('tipo-modificatore', 'TipoModDanno'), ('valore', OrderedDict([('numero-di-dadi', 1), ('tipo-di-dado', 'd8')])),
                             ('tipo-di-danno', [OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', 'Radioso')])]), ('si-applica-a', "Colpo senz'armi")]),
            ])])]},
    # warlock: Contatta patrono (9º), Contattare altri piani sempre preparato,
    # una volta senza slot per riposo lungo (TS superato in automatico)
    'warlock-dnd-2024-tratto-contatta-patrono-9-dnd-2024': {
        'incantesimi': [_rif_incantesimo('contattare-altri-piani-dnd-2024', 'Contattare altri piani',
                                         'sempre preparato; una volta senza slot per riposo lungo per contattare il patrono, superando il TS',
                                         'Contattare altri piani (senza slot)')],
        'risorse': [_risorsa_gratis('Contattare altri piani (senza slot)')]},
    # sintesi delle altre classi (27/11/2026): incantesimi che i privilegi
    # danno solo a parole
    'druido-dnd-2024-tratto-druidico-1-dnd-2024': {
        'incantesimi': [_rif_incantesimo('parlare-con-gli-animali-dnd-2024', 'Parlare con gli animali', 'sempre preparato')]},
    'druido-dnd-2024-tratto-compagno-selvatico-2-dnd-2024': {
        'incantesimi': [_rif_incantesimo('trova-famiglio-dnd-2024', 'Trova famiglio',
                                         'spendendo uno slot o un uso di Forma selvatica, senza componenti materiali; il famiglio è un folletto e sparisce col riposo lungo')]},
    # ranger: i lanci senza slot sono la colonna Nemico prescelto della
    # tabella (risorsa di classe «Nemico Prescelto»)
    'ranger-dnd-2024-tratto-nemico-prescelto-1-dnd-2024': {
        'incantesimi': [_rif_incantesimo('marchio-del-cacciatore-dnd-2024', 'Marchio del cacciatore',
                                         'sempre preparato; senza slot tante volte quante la colonna Nemico prescelto, per riposo lungo', 'Nemico Prescelto')]},
    'bardo-dnd-2024-tratto-parole-della-creazione-20-dnd-2024': {
        'incantesimi': [_rif_incantesimo('parola-del-potere-guarire-dnd-2024', 'Parola del potere guarire', 'sempre preparato; può bersagliare una seconda creatura entro 3 m dalla prima'),
                        _rif_incantesimo('parola-del-potere-uccidere-dnd-2024', 'Parola del potere uccidere', 'sempre preparato; può bersagliare una seconda creatura entro 3 m dalla prima')]},
    'stregoneria-draconica-dnd-2024-tratto-seguace-draconico-18-dnd-2024': {
        'incantesimi': [_rif_incantesimo('richiama-drago-dnd-2024', 'Richiama drago',
                                         'senza componente materiale; una volta senza slot per riposo lungo; può non richiedere concentrazione (durata 1 minuto)',
                                         'Richiama drago (senza slot)')],
        'risorse': [_risorsa_gratis('Richiama drago (senza slot)')]},
    # scelte dei privilegi che l'SRD dà solo a parole (segnalazione dell'utente
    # del 30/11/2026: l'Ordine divino del chierico non era tra le scelte del
    # personaggio). Le opzioni portano gli effetti che la scheda applica.
    **_scelte_privilegi(),
    'paladino-dnd-2024-tratto-fido-destriero-5-dnd-2024': {
        'incantesimi': [_rif_incantesimo('trova-cavalcatura-dnd-2024', 'Trova cavalcatura',
                                         'sempre preparato; una volta senza slot per riposo lungo', 'Trova cavalcatura (senza slot)')],
        'risorse': [_risorsa_gratis('Trova cavalcatura (senza slot)')]},
    'circolo-della-terra-dnd-2024-tratto-incantesimi-del-circolo-della-terra-3-dnd-2024': {'scelte+': [OrderedDict([
        ('descrizione', 'tipo di terra (si cambia dopo un riposo lungo): i suoi incantesimi fino al livello da druido sono sempre preparati'),
        ('numero-scelte', 1), ('categoria', 'Personalizzata'),
        ('opzioni', [
            _terra('Terra arida', [(3, 'dardo-di-fuoco-dnd-2024', 'Dardo di fuoco'), (3, 'mani-brucianti-dnd-2024', 'Mani brucianti'), (3, 'sfocatura-dnd-2024', 'Sfocatura'),
                                   (5, 'palla-di-fuoco-dnd-2024', 'Palla di fuoco'), (7, 'inaridire-dnd-2024', 'Inaridire'), (9, 'muro-di-pietra-dnd-2024', 'Muro di pietra')]),
            _terra('Terra polare', [(3, 'blocca-persone-dnd-2024', 'Blocca persone'), (3, 'nube-di-nebbia-dnd-2024', 'Nube di nebbia'), (3, 'raggio-di-gelo-dnd-2024', 'Raggio di gelo'),
                                    (5, 'tempesta-di-nevischio-dnd-2024', 'Tempesta di nevischio'), (7, 'tempesta-di-ghiaccio-dnd-2024', 'Tempesta di ghiaccio'), (9, 'cono-di-freddo-dnd-2024', 'Cono di freddo')]),
            _terra('Terra temperata', [(3, 'passo-velato-dnd-2024', 'Passo velato'), (3, 'sonno-dnd-2024', 'Sonno'), (3, 'stretta-folgorante-dnd-2024', 'Stretta folgorante'),
                                       (5, 'fulmine-dnd-2024', 'Fulmine'), (7, 'liberta-di-movimento-dnd-2024', 'Libertà di movimento'), (9, 'traslazione-arborea-dnd-2024', 'Traslazione arborea')]),
            _terra('Terra tropicale', [(3, 'fiotto-acido-dnd-2024', 'Fiotto acido'), (3, 'raggio-di-infermita-dnd-2024', 'Raggio di infermità'), (3, 'ragnatela-dnd-2024', 'Ragnatela'),
                                       (5, 'nube-maleodorante-dnd-2024', 'Nube maleodorante'), (7, 'metamorfosi-dnd-2024', 'Metamorfosi'), (9, 'piaga-degli-insetti-dnd-2024', 'Piaga degli insetti')]),
        ])])]},
}


def _applica_incantesimi_tratto(tr):
    patch = _INCANTESIMI_TRATTI.get(tr['id'])
    if not patch:
        return tr
    tr = OrderedDict(tr)
    for k, v in patch.items():
        if k == 'scelte+':
            tr['scelte'] = list(tr.get('scelte') or []) + [OrderedDict(x) for x in v]
        else:
            tr[k] = v
    return tr


def _tratto_riga_figlia(tr, owner_type, owner_id, sorgente,
                         id_proprieta=None, livello=None, id_lignaggio=None):
    """Converte un tratto JSONB in riga della tabella unica 'tratti'
    (owner_type/owner_id sostituiscono le vecchie FK dirette per-dominio,
    id_proprieta/livello/id_lignaggio sono usate solo da alcuni owner_type
    — vedi db/migrations/srd_tables_migration per la mappatura completa)."""
    tr = _applica_incantesimi_tratto(tr)
    tr = OrderedDict(tr, scelte=_scelte_con_id(tr['id'], tr['nome'], tr['scelte']))
    return OrderedDict([
        ('id', tr['id']),
        ('owner_type', owner_type),
        ('owner_id', owner_id),
        ('id_proprieta', id_proprieta),
        ('livello', livello),
        ('id_lignaggio', id_lignaggio),
        ('nome', tr['nome']),
        ('descrizione', tr['descrizione']),
        ('tipo_azione', tr['tipo-azione']),
        ('tipo_di_sorgente', sorgente),
        ('id_dettaglio_sorgente', tr['id-dettaglio-sorgente']),
        ('innesco', tr['innesco']),
        ('condizione_applicazione', tr['condizione-applicazione']),
        ('scelte', tr['scelte']),
        ('incantesimi', tr['incantesimi']),
        ('attacchi', tr['attacchi']),
        ('effetti', tr['effetti']),
        ('cure', tr['cure']),
        ('azioni', tr['azioni']),
        ('risorse', tr['risorse']),
        ('regola_multiclasse', None),
        ('sintesi', _sintesi_privilegi().get(tr['id'])),
    ])


_SINTESI_PRIVILEGI = None


def _sintesi_privilegi():
    """Le sintesi dei privilegi per le schede da stampare, scritte a mano in
    assets/srd/sintesi_privilegi.json ({id del tratto: {nome, sintesi}}): non
    vengono dall'SRD e non sostituiscono la descrizione."""
    global _SINTESI_PRIVILEGI
    if _SINTESI_PRIVILEGI is None:
        f = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'sintesi_privilegi.json')
        dati = json.load(open(f, encoding='utf-8')) if os.path.exists(f) else {}
        _SINTESI_PRIVILEGI = {k: (v['sintesi'] if isinstance(v, dict) else v) for k, v in dati.items() if not k.startswith('_')}
    return _SINTESI_PRIVILEGI


def map_talento(e):
    """talenti + talenti_benefici."""
    tid = make_id(e['nome'])
    categoria_raw = (e.get('categoria') or '').strip()
    sotto_categoria = e.get('sotto-categoria')
    if categoria_raw.lower() == 'stile di combattimento' and not sotto_categoria:
        # categoria senza un valore proprio nello swagger: "Generale" +
        # sotto-categoria, così l'informazione non si perde.
        sotto_categoria = 'Stile di combattimento'
    descrizione = e.get('descrizione') or ''
    riga = OrderedDict([
        ('id', tid),
        ('nome', e['nome']),
        ('descrizione', descrizione),
        ('doc_riferimento', DOC),
        ('categoria', norm_enum(categoria_raw or None, ENUM_CATEGORIA_TALENTO,
                                'Generale')),
        ('sotto_categoria', sotto_categoria),
        # il sorgente non ha un campo dedicato: la ripetibilità è dichiarata
        # nel testo con la formula fissa "Ripetibile. Questo talento è
        # ottenibile più di una volta" (Abile, Iniziato alla magia, Aumento
        # dei punteggi di caratteristica).
        ('ripetibile', bool(e.get('ripetibile')) or
         bool(re.search(r'\bRipetibile\.', descrizione))),
        ('prerequisiti', _prerequisiti_talento(e)),
    ])
    out = {'talenti': [riga]}
    benefici = e.get('benefici') or []
    if not benefici and descrizione:
        # talento con un solo effetto (es. Aggressore selvaggio, Difesa): il
        # beneficio è l'intera descrizione, senza la nota "Ripetibile."
        corpo = descrizione.split('Ripetibile.')[0].strip()
        if corpo:
            benefici = [{'nome': e['nome'], 'testo': corpo}]
    if benefici:
        righe = []
        for b in benefici:
            tr = _tratto_jsonb(b, 'Talento', tid)
            tr['id'] = _id_figlia(tid, 'tratto', b.get('nome', 'x'))
            righe.append(_tratto_riga_figlia(tr, 'Talento', tid, 'Talento'))
        out['tratti'] = righe
    return out


def _prerequisiti_talento(e):
    """
    Il sorgente ha 'prerequisito' (singolare, stringa con elementi separati
    da virgola: "4º livello o superiore, Forza o Destrezza 13 o superiore");
    il mapper leggeva 'prerequisiti', chiave mai presente, quindi l'elenco
    era sempre vuoto. Lo swagger vuole un array di stringhe.
    """
    testo = e.get('prerequisito')
    if not testo:
        return []
    return [p.strip() for p in str(testo).split(',') if p.strip()]


def map_specie(e):
    """specie + specie_velocita + specie_tratti."""
    sid = make_id(e['nome'])
    taglia, dettaglio_taglia = taglia_e_dettaglio(e.get('taglia'))
    riga = OrderedDict([
        ('id', sid),
        ('nome', e['nome']),
        # il sorgente scrive il tipo in minuscolo ("umanoide"): normalizzato
        # all'enum TipoCreatura come per i mostri.
        ('tipo', norm_enum(e.get('tipo-creatura') or 'Umanoide',
                           ENUM_TIPO_CREATURA, 'Umanoide')),
        ('taglia', taglia or 'Media'),
        ('dettaglio_taglia', e.get('dettaglio-taglia') or dettaglio_taglia),
        ('descrizione', e.get('descrizione')),
        ('doc_riferimento', DOC),
    ])
    out = {'specie': [riga]}
    vel = parse_velocita(e.get('velocità'))
    if vel:
        out['specie_velocita'] = [
            {'id': _id_figlia(sid, 'vel', v['tipo']), 'id_specie': sid,
             'tipo': v['tipo'], 'valore': v['valore'],
             'unita_di_misura': v['unità-di-misura']} for v in vel
        ]
    tratti = e.get('tratti') or []
    if tratti:
        righe = []
        for t in tratti:
            tr = _tratto_jsonb(t, 'Specie', sid)
            # id per-specie (es. "Scurovisione" è un tratto di più specie)
            tr['id'] = _id_figlia(sid, 'tratto', t.get('nome', 'x'))
            righe.append(_tratto_riga_figlia(tr, 'Specie', sid, 'Specie',
                                             id_lignaggio=None))
        out['tratti'] = righe
    righe_lign, righe_tratti_lign = _lignaggi_specie(e, sid)
    if righe_lign:
        out['specie_lignaggi'] = righe_lign
    if righe_tratti_lign:
        out.setdefault('tratti', []).extend(righe_tratti_lign)
    return out


# Lignaggi descritti solo nel testo del tratto, senza tabella: nomi fissi
# delle opzioni, verificati sul testo sorgente.
_LIGNAGGI_DA_TESTO = {
    'Gnomo': ['Gnomo delle foreste', 'Gnomo delle rocce'],
    # i 6 doni della Discendenza gigantica (testo completo dal 2026-10-10:
    # prima l'estrazione si fermava a 2 doni su 6)
    'Goliath': [
        'Brivido gelante (gigante del gelo)',
        'Forza della collina (gigante delle colline)',
        'Fuoco bruciante (gigante del fuoco)',
        'Resistenza della pietra (gigante delle pietre)',
        'Salta-nuvole (gigante delle nuvole)',
        'Tuono tempestoso (gigante delle tempeste)',
    ],
}


def _incantesimo_ref(nome_incantesimo, livello_personaggio):
    """IncantesimoRef di un tratto di lignaggio; id-incantesimo solo con
    corrispondenza esatta sul nome (nessun fuzzy-match)."""
    ref = OrderedDict([('nome', nome_incantesimo)])
    trovato = _NOMI_INCANTESIMI.get(nome_incantesimo.strip().lower())
    if trovato:
        ref['id-incantesimo'] = make_id(trovato)
    ref['nota'] = f'appreso al {livello_personaggio}º livello del personaggio'
    return ref


def _riga_tratto_lignaggio(sid, lid, nome, descrizione, livello,
                           incantesimi=None, effetti=None):
    tr = OrderedDict([
        ('id', _id_figlia(lid, 'tratto', livello)),
        ('nome', nome),
        ('descrizione', descrizione),
        ('tipo-azione', 'Nessuna'),
        ('tipo-di-sorgente', 'Specie'),
        ('id-dettaglio-sorgente', sid),
        ('innesco', None),
        ('condizione-applicazione', None),
        ('scelte', []),
        ('incantesimi', incantesimi or []),
        ('attacchi', []), ('effetti', effetti or []), ('cure', []), ('azioni', []),
        ('risorse', []),
    ])
    return _tratto_riga_figlia(tr, 'Specie', sid, 'Specie', livello=livello,
                               id_lignaggio=lid)


def _lignaggi_specie(e, sid):
    """
    (righe specie_lignaggi, righe tratti dei lignaggi). Prima specie_lignaggi
    restava vuota e le opzioni erano solo prosa o una tabella dentro un
    tratto. Tre forme reali nel sorgente:
      - tabella {lignaggio, livello-1, livello-3, livello-5} (Elfo, Tiefling):
        un tratto per livello; ai livelli 3 e 5 l'incantesimo appreso;
      - tabella {drago, tipo-di-danni} (Dragonide, Antenati draconici): un
        lignaggio per antenato, con il tipo di danno nella descrizione;
      - opzioni nel testo del tratto (Gnomo e i doni della Discendenza
        gigantica del Goliath, nomi in _LIGNAGGI_DA_TESTO).
    """
    righe_l, righe_t = [], []
    for t in e.get('tratti') or []:
        tab = t.get('tabella') if isinstance(t.get('tabella'), dict) else None
        righe_tab = (tab or {}).get('righe') or []
        if righe_tab and 'lignaggio' in righe_tab[0]:
            for r in righe_tab:
                nome = (r.get('lignaggio') or '').strip()
                if not nome:
                    continue
                lid = _id_figlia(sid, 'lignaggio', nome)
                righe_l.append(OrderedDict([
                    ('id', lid), ('id_specie', sid), ('nome', nome),
                    ('descrizione', f"{t.get('nome')}: {nome}"),
                ]))
                if r.get('livello-1'):
                    righe_t.append(_riga_tratto_lignaggio(
                        sid, lid, nome, r['livello-1'], 1))
                for liv in (3, 5):
                    inc = (r.get(f'livello-{liv}') or '').strip()
                    if inc:
                        righe_t.append(_riga_tratto_lignaggio(
                            sid, lid, nome,
                            f'Il personaggio apprende l\'incantesimo {inc}.',
                            liv, [_incantesimo_ref(inc, liv)]))
        elif righe_tab and 'drago' in righe_tab[0]:
            for r in righe_tab:
                drago = (r.get('drago') or '').strip()
                if not drago:
                    continue
                nome = f'Drago {drago.lower()}'
                lid = _id_figlia(sid, 'lignaggio', nome)
                tipo = (r.get('tipo-di-danni') or '').strip()
                righe_l.append(OrderedDict([
                    ('id', lid), ('id_specie', sid), ('nome', nome),
                    ('descrizione',
                     f"{t.get('nome')}: tipo di danno {tipo}"),
                ]))
                # il lignaggio è l'antenato draconico (esito 83): porta la
                # resistenza al suo tipo di danno, che prima stava in una
                # scelta del tratto Discendenza draconica, doppia del lignaggio
                if tipo:
                    righe_t.append(_riga_tratto_lignaggio(
                        sid, lid, 'Antenato draconico',
                        f'Antenato {nome.lower()}: il tipo di danno del Soffio e della '
                        f'resistenza ai danni è {tipo.lower()}.', 1,
                        effetti=[_effetto_curato(f'Resistenza ai danni da {tipo.lower()}.',
                                                 [_difesa('Resistenza', tipo)])]))
        nomi_testo = _LIGNAGGI_DA_TESTO.get(e.get('nome'), [])
        testo = t.get('testo') or t.get('descrizione') or ''
        posizioni = [(testo.find(n + '.'), n) for n in nomi_testo
                     if testo.find(n + '.') != -1]
        posizioni.sort()
        for i, (pos, nome) in enumerate(posizioni):
            fine = posizioni[i + 1][0] if i + 1 < len(posizioni) else len(testo)
            corpo = testo[pos + len(nome) + 1:fine].strip()
            lid = _id_figlia(sid, 'lignaggio', nome)
            righe_l.append(OrderedDict([
                ('id', lid), ('id_specie', sid), ('nome', nome),
                ('descrizione', f"{t.get('nome')}: {nome}"),
            ]))
            righe_t.append(_riga_tratto_lignaggio(
                sid, lid, nome, corpo, 1))
    return righe_l, righe_t


# valori ammessi dal ramo GittataIncantesimiRavvicinati dello swagger
_GITTATE_RAVVICINATE = ('Tocco', 'Sé Stessi')


def _gittata_incantesimo(g):
    """Mia gittata → (colonne SQL, oggetto GittataIncantesimo JSON)."""
    if not g:
        return ({'gittata_tipo': 'ravvicinata', 'gittata_distanza': 'Sé Stessi',
                 'gittata_min': None, 'gittata_max': None,
                 'gittata_unita': None}, {'distanza': 'Sé Stessi'})
    dmin = g.get('distanza-minima')
    dmax = g.get('distanza-massima')
    unita = g.get('unità-di-misura') or 'm'
    if (dmax in (0, None)) and (dmin in (0, None)):
        # ravvicinata/speciale: usa il valore testuale reale di 'distanza' se
        # presente (es. 'Sé Stessi', ma anche gittate descrittive come
        # 'Illimitata'/'vista' che non rientrano nell'enum Tocco|Sé Stessi
        # dello swagger — preservare il dato reale è comunque meglio che
        # etichettarlo sempre 'Tocco'), altrimenti fallback su 'Tocco'.
        distanza = g.get('distanza') or 'Tocco'
        if distanza not in _GITTATE_RAVVICINATE:
            # gittata descrittiva ("Illimitata", "vista", "1,5 chilometri",
            # "speciale"): terzo ramo del oneOf GittataIncantesimo, non più
            # un valore fuori enum dentro il ramo ravvicinato
            return ({'gittata_tipo': 'descrittiva',
                     'gittata_distanza': distanza, 'gittata_min': None,
                     'gittata_max': None, 'gittata_unita': None},
                    {'descrizione': distanza})
        return ({'gittata_tipo': 'ravvicinata', 'gittata_distanza': distanza,
                 'gittata_min': None, 'gittata_max': None,
                 'gittata_unita': None}, {'distanza': distanza})
    return ({'gittata_tipo': 'normale', 'gittata_distanza': None,
             'gittata_min': dmin, 'gittata_max': dmax, 'gittata_unita': unita},
            {'distanza-minima': dmin, 'distanza-massima': dmax,
             'unità-di-misura': unita})


# ---- effetto-incantesimo strutturato (solo frasi a forma fissa) -----------
#
# swagger v2.0: oltre a tiro salvezza con danni, attacco con incantesimo e
# cura, riconosce condizioni (con durata), tiri salvezza ripetuti, punti
# ferita temporanei, bonus ai tiri (Benedizione, Anatema, Guida), CA,
# resistenze, vantaggi, velocità, sensi; scalatura per slot anche dei
# bersagli/proiettili e dei valori fissi. I parser delle frasi sono quelli
# condivisi con i mostri (_effetto_da_frase); qui solo le forme proprie della
# prosa degli incantesimi ("deve superare un tiro salvezza su X, altrimenti
# ...", "subendo 8d6 danni ... in caso di fallimento, o la metà ...").

_CARATT = r'(Forza|Destrezza|Costituzione|Intelligenza|Saggezza|Carisma)'
_RE_INC_TS = re.compile(r'tiro salvezza su ' + _CARATT, re.IGNORECASE)
_RE_INC_DANNO = re.compile(
    r'(\d+)d(\d+)(?:\s*\+\s*(\d+))?\s+danni\s+(?:da\s+)?([a-zàèéìòù]+)',
    re.IGNORECASE)
_RE_INC_ATTACCO = re.compile(
    r'attacco (?:con incantesimo )?(a distanza|in mischia)(?: con incantesimo)?',
    re.IGNORECASE)
_RE_INC_COLPITO = re.compile(r'se il colpo va a segno|colpito:', re.IGNORECASE)
_RE_INC_CURA = re.compile(
    r'(?:recupera|ripristina|riacquista)[^.]{0,80}?punti ferita[^.]{0,60}?'
    r'(\d+)d(\d+)(?:\s*\+\s*(\d+))?', re.IGNORECASE)
_RE_INC_CURA_FISSA = re.compile(
    r'(?:recupera|recuperare|ripristina|riacquista)\s+(\d+)\s+punti ferita\b', re.IGNORECASE)
_RE_INC_PFT_DADI = re.compile(
    r'(?:ottiene|guadagna)\s+(\d+)d(\d+)(?:\s*\+\s*(\d+))?\s+punti ferita temporanei', re.IGNORECASE)
_RE_INC_PFT_MOD = re.compile(
    r'punti ferita temporanei pari al modificatore di caratteristica da incantatore', re.IGNORECASE)
_RE_SCALA_SLOT = re.compile(
    r'(?:danni|cura|guarigione)[^.]*?aumenta(?:no)? di (\d+)d(\d+) per ogni '
    r'(?:livello di )?slot (?:incantesimo )?(?:di livello )?superiore al (\d)º', re.IGNORECASE)
_RE_SCALA_TRUCCHETTO = re.compile(
    r'(?:danni|cura|guarigione)[^.]*?aumenta(?:no)? di (\d+)d(\d+) quando '
    r"(?:l'incantatore |il personaggio )?raggiunge il 5º livello", re.IGNORECASE)
# "I punti ferita di ciascun bersaglio aumentano di 5 per ogni slot ...",
# "La guarigione aumenta di 10 per ogni slot ...", "5 punti ferita
# temporanei aggiuntivi per ogni slot ..."
_RE_SCALA_FISSA = re.compile(
    r'(?:aumenta(?:no)? di (\d+)\b(?!d)|(\d+) punti ferita temporanei aggiuntivi)[^.]*?per ogni '
    r'(?:livello di )?slot (?:incantesimo )?(?:di livello )?superiore al (\d)º', re.IGNORECASE)
# "L'incantatore può bersagliare una creatura aggiuntiva per ogni slot ...",
# "crea un dardo aggiuntivo", "Un fulmine aggiuntivo ..."
_RE_SCALA_BERSAGLI = re.compile(
    r'\b(?:una|un|uno)\s+(?:creatura|bestia|umanoide|dardo|raggio|fulmine)\s+aggiuntiv[oa]\s+per ogni '
    r'(?:livello di )?slot (?:incantesimo )?(?:di livello )?superiore al (\d)º', re.IGNORECASE)
_RE_BASE_BERSAGLI = re.compile(
    r'\b(?:fino a|crea|lancia|scaglia)\s+(due|tre|quattro|cinque|sei|dieci)\s+(?:creature|dardi|raggi|bersagli)',
    re.IGNORECASE)
# testo che introduce opzioni alternative (Comando, Sguardo penetrante,
# Santificare, Antipatia/simpatia, Simbolo, ...): da lì in poi le frasi
# descrivono alternative, non effetti cumulativi, e non vengono estratte
_RE_INC_OPZIONI = re.compile(
    r'•|seguenti opzioni|uno dei seguenti effetti|seguenti effetti|lista sottostante|tra gli effetti di|'
    r'(?:spiegat|descritt)[oaie] di seguito',
    re.IGNORECASE)
# frasi d'esito o di ripetizione del tiro salvezza non agganciate a un tiro
# salvezza: non sono effetti sempre attivi
_RE_INC_ESITO_SPARSO = re.compile(
    r'^(?:Mentre\s+)?(?:In caso di (?:fallimento|successo)|[Ss]e (?:lo |il |un |una )?(?:bersaglio |creatura )?'
    r'(?:fallisce|supera))|ripete il tiro salvezza|altro tiro salvezza|ripetere la prova|'
    r'tiro salvezza su \w+ (?:alla fine|al termine) di ogni suo turno', re.IGNORECASE)
# danni differiti: "e 2d4 danni da acido alla fine del suo turno successivo"
_RE_INC_DIFFERITO = re.compile(
    r"^\s*(?:\([^)]*\)\s*)?(alla fine|al termine|all'inizio) del (?:suo|proprio) turno successivo",
    re.IGNORECASE)
_RE_RAGGI_TRUCCHETTO = re.compile(
    r'(due|tre|quattro) raggi al 5º livello, (due|tre|quattro) raggi all.11º livello e '
    r'(due|tre|quattro|cinque) raggi al 17º livello', re.IGNORECASE)
_NUMERI_INC = {'uno': 1, 'una': 1, 'un': 1, 'due': 2, 'tre': 3, 'quattro': 4, 'cinque': 5,
               'sei': 6, 'dieci': 10}
# frasi che non descrivono un effetto da applicare: prove contro la CD,
# effetti al termine dell'incantesimo
_RE_INC_FRASE_ESCLUSA = re.compile(
    r"contro la CD|prova di |^Al termine dell'incantesimo|^Quando l'incantesimo termina", re.IGNORECASE)
_RE_INC_DURATA_INCANTESIMO = re.compile(
    r"per (?:tutta )?la (?:sua )?durata(?: dell'incantesimo)?|fino al termine dell'incantesimo",
    re.IGNORECASE)


def _durata_incantesimo(testo):
    """durata-dettaglio (schema Durata) dalla durata testuale: "istantanea",
    "concentrazione, fino a 1 minuto", "8 ore", "finché non viene
    dissolto", "speciale"; None se non riconosciuta."""
    t = (testo or '').strip()
    b = t.lower()
    if not b:
        return None
    d = OrderedDict()
    if b == 'istantanea':
        d['tipo'] = 'Istantanea'
    elif b.startswith('finché non viene dissolto'):
        d['tipo'] = 'Fino a dissolto'
    elif b == 'speciale':
        d['tipo'] = 'Speciale'
    else:
        m = re.match(r'^(concentrazione,\s*)?(?:fino a\s+)?(\d+)\s+(round|minut[oi]|or[ae]|giorn[oi])$', b)
        if not m:
            return None
        unita = m.group(3)
        d['tipo'] = ('Round' if unita.startswith('round') else 'Minuti' if unita.startswith('minut')
                     else 'Ore' if unita.startswith('or') else 'Giorni')
        d['valore'] = int(m.group(2))
        if m.group(1):
            d['concentrazione'] = True
    d['descrizione'] = t
    return d


def _danni_inc_separati(testo):
    """(danni immediati, danni differiti) della prosa degli incantesimi:
    "8d6 danni da fuoco", "1d8 danni da forza + il modificatore di
    caratteristica da incantatore" (caratteristica-associata Incantatore);
    "3d8 danni radiosi (...) o 3d8 danni necrotici (...)" è un'unica
    componente con due tipi alternativi; i danni seguiti da "alla fine del
    suo turno successivo" sono differiti."""
    immediati, differiti = [], []
    precedente, fine_prec = None, 0
    for m in _RE_INC_DANNO.finditer(testo):
        tipo = ENUM_TIPO_DANNO.get(m.group(4).lower())
        if not tipo:
            continue
        tra = testo[fine_prec:m.start()]
        if (precedente is not None and re.match(r'^\s*(?:\([^)]*\)\s*)?o\s+$', tra)
                and precedente['numero-di-dadi'] == int(m.group(1))
                and precedente['tipo-di-dado'] == 'd' + m.group(2)):
            precedente['tipo-di-danno'] += _tipi_di_danno(tipo)
            fine_prec = m.end()
            continue
        coda = testo[m.end():m.end() + 70]
        incantatore = re.match(r"\s*(?:\+|più)\s+il modificatore di caratteristica da incantatore", coda)
        d = OrderedDict([('tipo-di-danno', _tipi_di_danno(tipo)),
                         ('numero-di-dadi', int(m.group(1))),
                         ('tipo-di-dado', 'd' + m.group(2)),
                         ('caratteristica-associata', 'Incantatore' if incantatore else 'Nessuna')])
        if m.group(3):
            d['bonus'] = int(m.group(3))
        (differiti if _RE_INC_DIFFERITO.match(coda) else immediati).append(d)
        precedente, fine_prec = d, m.end()
    return immediati, differiti


def _danni_inc(testo):
    """Tutte le componenti di danno della prosa degli incantesimi."""
    immediati, differiti = _danni_inc_separati(testo)
    return immediati + differiti


def _effetto_danni_differiti(testo, differiti):
    """Effetto per i danni differiti ("alla fine del suo turno successivo")."""
    m = re.search(r"(alla fine|al termine|all'inizio) del (?:suo|proprio) turno successivo", testo, re.I)
    inizio = m and m.group(1).lower() == "all'inizio"
    return OrderedDict([
        ('tipo-elemento', 'effetto'), ('descrizione', testo.strip()),
        ('durata', OrderedDict([('tipo', "Fino all'inizio del turno successivo" if inizio
                                 else 'Fino alla fine del turno successivo'), ('turno-di', 'bersaglio')])),
        ('momento', 'Inizio turno bersaglio' if inizio else 'Fine turno bersaglio'),
        ('danni', differiti)])


def _cure_frase_inc(frase):
    """Cure (swagger) di una frase: guarigione a dadi o fissa, punti ferita
    temporanei a dadi o pari al modificatore da incantatore."""
    out = []
    m = _RE_INC_PFT_DADI.search(frase)
    if m:
        c = OrderedDict([('tipo-effetto-spell', 'cura'), ('tipo-elemento', 'cura'),
                         ('numero-di-dadi', int(m.group(1))), ('tipo-di-dado', 'd' + m.group(2))])
        if m.group(3):
            c['bonus'] = int(m.group(3))
        c['caratteristica-associata'] = 'Nessuna'
        c['punti-ferita-temporanei'] = True
        out.append(c)
    elif _RE_INC_PFT_MOD.search(frase):
        out.append(OrderedDict([('tipo-effetto-spell', 'cura'), ('tipo-elemento', 'cura'),
                                ('valore', OrderedDict([('caratteristica', 'Incantatore')])),
                                ('punti-ferita-temporanei', True)]))
    m = _RE_INC_CURA.search(frase)
    if m and 'temporanei' not in frase[m.start():m.end()]:
        c = OrderedDict([('tipo-effetto-spell', 'cura'), ('tipo-elemento', 'cura'),
                         ('numero-di-dadi', int(m.group(1))), ('tipo-di-dado', 'd' + m.group(2))])
        if m.group(3):
            c['bonus'] = int(m.group(3))
        c['caratteristica-associata'] = (
            'Incantatore' if 'modificatore di caratteristica da incantatore' in frase else 'Nessuna')
        out.append(c)
    else:
        m = _RE_INC_CURA_FISSA.search(frase)
        if m:
            out.append(OrderedDict([('tipo-effetto-spell', 'cura'), ('tipo-elemento', 'cura'),
                                    ('bonus', int(m.group(1))), ('caratteristica-associata', 'Nessuna')]))
    return out


def _esito_incantesimo(testo, durata_inc):
    """effetto[] di un esito nella prosa degli incantesimi: danni immediati
    (ElementoDanno) + Effetto con le forme fisse (condizioni, velocità,
    spinta)."""
    effetti = []
    if not testo:
        return effetti
    if not _RE_MOMENTO.search(testo):
        immediati, differiti = _danni_inc_separati(testo)
        effetti += immediati
        if differiti:
            effetti.append(_effetto_danni_differiti(testo, differiti))
    ef = _effetto_da_frase(testo, includi_danni=bool(_RE_MOMENTO.search(testo)),
                           parser_danni=_danni_inc, durata_default=durata_inc)
    if ef:
        effetti.append(ef)
    return effetti


def _tiro_salvezza_incantesimo(frasi, i, durata_inc):
    """
    TiroSalvezzaEffetto dalla frase i (che cita il tiro salvezza) e dalle
    frasi d'esito successive. Forme riconosciute: "subendo X in caso di
    fallimento, o la metà dei danni in caso di successo"; "; se lo fallisce,
    X, mentre se lo supera Y"; ", altrimenti X"; "e, se lo fallisce, X";
    frasi successive "In caso di fallimento, ..."/"Se lo fallisce, ..."/
    "In caso di successo, ...". Restituisce (tse o None, indice della prima
    frase non consumata).
    """
    f = frasi[i]
    m = _RE_INC_TS.search(f)
    car = m.group(1).capitalize()
    dopo = f[m.end():]
    fall = succ = None
    implicito_nessuno = False
    ma = re.search(r'subendo (.+?) in caso di fallimento,?\s*o (.+?) in caso di successo', dopo, re.I)
    mb = re.search(r'se lo fallisce,?\s*(.+?)[,;]?\s*mentre se lo supera,?\s*(.+)$', dopo, re.I)
    if ma:
        fall, succ = 'subisce ' + ma.group(1), ma.group(2)
    elif mb:
        fall, succ = mb.group(1), mb.group(2)
    else:
        mc = (re.search(r'\baltrimenti\b,?\s*(.+)$', dopo, re.I)
              or re.search(r'\bse lo fallisce,?\s*(.+)$', dopo, re.I))
        if mc:
            fall = mc.group(1)
            implicito_nessuno = True
    j = i + 1
    while j < len(frasi) and j <= i + 3:
        g = frasi[j]
        mf = re.match(r'(?:In caso di fallimento|Se lo fallisce|Se (?:il |un |una )?(?:bersaglio |creatura )?'
                      r'fallisce(?: il tiro(?: salvezza)?)?)\s*,\s*(.+)$', g, re.I)
        ms = re.match(r'(?:In caso di successo|Se lo supera|Se supera(?: il tiro)?)\s*,\s*(.+)$', g, re.I)
        if mf and fall is None:
            fall = mf.group(1)
        elif ms and succ is None:
            succ = ms.group(1)
        elif not re.search(r'(?:vantaggio|svantaggio) al tiro salvezza', g, re.I):
            # "Se l'incantatore sta combattendo contro la creatura, essa
            # dispone di vantaggio al tiro salvezza." tra il tiro e l'esito
            break
        j += 1
    if fall is None:
        return None, i + 1
    effetto_fall = _esito_incantesimo(fall, durata_inc)
    if not effetto_fall:
        return None, j
    tse = OrderedDict([
        ('tipo-effetto-spell', 'tiro-salvezza'),
        ('tiro-salvezza', car),
        # la CD è quella degli incantesimi di chi lancia
        ('cd-formula', OrderedDict([('valore-fisso', 8), ('caratteristica', 'Incantatore'),
                                    ('bonus-competenza', True)])),
    ])
    ha_danni = any('tipo-elemento' not in x for x in effetto_fall)
    if succ and re.search(r'\bmetà\b|dimezzat', succ, re.I):
        tse['danni-al-successo'] = 'Metà'
    elif ha_danni and (implicito_nessuno or (succ and not _danni_inc(succ))):
        tse['danni-al-successo'] = 'Nessuno'
    ripetizione = _ripetizione_tiro_salvezza(' '.join(frasi[i:]))
    if ripetizione:
        tse['ripetizione'] = ripetizione
    tse['fallimento'] = OrderedDict([('descrizione', fall.strip()), ('effetto', effetto_fall)])
    effetto_succ = [] if (succ is None or re.search(r'\bmetà\b', succ, re.I)) else \
        [x for x in _esito_incantesimo(succ, durata_inc) if 'tipo-elemento' in x]
    tse['successo'] = OrderedDict([('descrizione', succ.strip() if succ else None),
                                   ('effetto', effetto_succ)])
    _conta('incantesimi: tiro salvezza strutturato')
    return tse, j


def _condizioni_di(effetti):
    """Nomi delle condizioni applicate da un elenco di effetti."""
    nomi = set()
    for ef in effetti:
        for mod in ef.get('modificatori') or []:
            if mod.get('tipo-modificatore') == 'TipoModCondizione':
                nomi.add(mod['condizione'].lower()[:6])
    return nomi


def _effetti_base_incantesimo(e, durata_inc=None):
    """
    Effetti dell'incantesimo al livello base (forme fisse): attacco con
    incantesimo, tiri salvezza con esiti, cure e punti ferita temporanei,
    effetti diretti (bonus, CA, resistenze, vantaggi, condizioni, velocità,
    sensi). Le frasi introdotte da "Finché è <condizione>" dopo un tiro
    salvezza descrivono la condizione inflitta e vanno nel suo fallimento.
    Tutto il resto resta solo nella descrizione: nessun effetto inventato.
    """
    d = e.get('descrizione') or ''
    # opzioni alternative (elenco puntato, "seguenti opzioni", ...): non
    # effetti cumulativi
    d = _RE_INC_OPZIONI.split(d)[0]
    frasi = _frasi_testo(d)
    effetti = []
    # attacco con incantesimo; "colpiscono simultaneamente" (Dardo
    # incantato) è un attacco che colpisce automaticamente
    m_atk = _RE_INC_ATTACCO.search(d)
    automatico = re.search(r'colpisc\w* (?:automaticamente|simultaneamente)', d, re.I)
    usate = set()
    if m_atk or automatico:
        for k, f in enumerate(frasi):
            m_col = _RE_INC_COLPITO.search(f) if m_atk else re.search(r'infligge', f)
            if m_col and (automatico or d.find(f) >= m_atk.start()):
                danni, differiti = _danni_inc_separati(f)
                if danni:
                    atk = OrderedDict([
                        ('tipo-effetto-spell', 'attacco'),
                        ('tipo-elemento', 'attacco'),
                        ('tipo', 'Incantesimo'),
                        ('ha-portata', bool(m_atk) and 'mischia' in m_atk.group(1).lower()),
                        ('colpisce-automaticamente', not m_atk),
                        ('caratteristica-associata', 'Automatica'),
                        ('descrizione', f.strip()),
                        ('effetto-attacco', danni),
                    ])
                    # effetti oltre al danno nella stessa frase ("e la sua
                    # velocità è ridotta di 3 metri fino all'inizio ...") e
                    # danni differiti ("e 2d4 danni da acido alla fine del
                    # suo turno successivo")
                    al_colpo = []
                    if differiti:
                        al_colpo.append(_effetto_danni_differiti(f, differiti))
                    spans = list(_RE_INC_DANNO.finditer(f))
                    coda = f[spans[-1].end():] if spans else ''
                    if not differiti:
                        ef = _effetto_da_frase(coda, includi_danni=False, durata_default=durata_inc,
                                               solo_bersaglio=True)
                        if ef:
                            al_colpo.append(ef)
                    if al_colpo:
                        atk['effetti-al-colpo'] = al_colpo
                    effetti.append(atk)
                    usate.add(k)
                    _conta('incantesimi: attacco strutturato')
                break
    # tiri salvezza
    k = 0
    while k < len(frasi):
        f = frasi[k]
        if k in usate or not _RE_INC_TS.search(f) or _RE_INC_FRASE_ESCLUSA.search(f) \
                or re.search(r'ripete il tiro salvezza|altro tiro salvezza|(?:alla fine|al termine) di ogni suo turno', f, re.I):
            k += 1
            continue
        tse, prossima = _tiro_salvezza_incantesimo(frasi, k, durata_inc)
        if tse:
            usate.update(range(k, prossima))
            # "Finché è affascinata, la creatura è incapacitata ...": dettaglio
            # della condizione inflitta, parte del fallimento
            cond = _condizioni_di(x for x in tse['fallimento']['effetto'] if 'tipo-elemento' in x)
            while prossima < len(frasi):
                g = frasi[prossima]
                mcl = _RE_CLAUSOLA.match(g)
                if not (mcl and any(c in mcl.group(2).lower() for c in cond)):
                    break
                ef = _effetto_da_frase(g, parser_danni=_danni_inc, durata_default=durata_inc)
                if ef:
                    tse['fallimento']['effetto'].append(ef)
                usate.add(prossima)
                prossima += 1
            effetti.append(tse)
        k = max(prossima, k + 1)
    # cure, punti ferita temporanei ed effetti diretti delle altre frasi
    for k, f in enumerate(frasi):
        if k in usate or _RE_INC_FRASE_ESCLUSA.search(f) or _RE_INC_ESITO_SPARSO.search(f):
            continue
        # "Il muro è un oggetto ... Inoltre, è immune ai danni da freddo":
        # soggetto sottinteso della frase precedente, un oggetto
        if k > 0 and re.match(r'(?:Inoltre,\s*)?(?:è|ha)\b', f) and _RE_SOGGETTO_OGGETTO.search(frasi[k - 1]):
            continue
        cure = _cure_frase_inc(f)
        if cure:
            effetti += cure
            _conta('incantesimi: cure/punti ferita temporanei')
        ef = _effetto_da_frase(f, includi_danni=not cure, parser_danni=_danni_inc,
                               durata_default=durata_inc, durata_se_assente=durata_inc)
        if ef:
            ef = OrderedDict([('tipo-effetto-spell', 'effetto')] + list(ef.items()))
            effetti.append(ef)
            _conta('incantesimi: effetto diretto')
    return effetti


def _candidati_scala(effetti, dado=None):
    """Componenti scalabili: a dadi (stesso dado) o fisse (senza dadi)."""
    out = []

    def danni_di(lista):
        for x in lista or []:
            if 'tipo-elemento' in x:
                for dn in x.get('danni') or []:
                    yield dn
            else:
                yield x
    for ef in effetti:
        t = ef.get('tipo-effetto-spell')
        if t == 'cura':
            out.append(ef)
        for elenco in (ef.get('effetto-attacco') or [],
                       danni_di((ef.get('fallimento') or {}).get('effetto')),
                       ef.get('danni') or []):
            out += list(elenco)
        for mod in ef.get('modificatori') or []:
            if mod.get('tipo-modificatore') == 'TipoModPuntiVitaMassimi':
                out.append(mod)
    if dado:
        return [c for c in out if c.get('tipo-di-dado') == dado]
    return [c for c in out if not c.get('tipo-di-dado')]


def _scala_effetti(effetti, n_dadi=0, dado=None, fisso=0):
    """Copia degli effetti con n_dadi aggiunti alla componente con quel dado,
    o fisso aggiunto alla componente senza dadi; None se l'aumento non è
    applicabile in modo univoco (zero o più componenti candidate)."""
    copia = json.loads(json.dumps(effetti))
    if dado:
        candidati = _candidati_scala(copia, dado)
        if len(candidati) != 1:
            return None
        candidati[0]['numero-di-dadi'] += n_dadi
    if fisso:
        candidati = _candidati_scala(copia)
        if len(candidati) != 1:
            return None
        c = candidati[0]
        chiave = 'punti-vita' if c.get('tipo-modificatore') == 'TipoModPuntiVitaMassimi' else 'bonus'
        c[chiave] = (c.get(chiave) or 0) + fisso
    return copia


def _effetto_incantesimo(e):
    """
    effetto-incantesimo nella forma dello swagger: una voce per livello di
    slot (o di personaggio per i trucchetti), a partire dal livello base,
    con la scalatura dalle frasi fisse degli effetti avanzati: dadi ("I danni
    aumentano di 1d6 per ogni slot di livello superiore al 3º"), valori
    fissi ("aumentano di 5 per ogni slot"), bersagli/proiettili ("una
    creatura aggiuntiva per ogni slot", ripetizione-effetto) e trucchetti
    ("aumentano di 1d10 quando l'incantatore raggiunge il 5º livello", "due
    raggi al 5º livello, tre raggi all'11º ..."). [] se la descrizione non
    ha nessun effetto in forma fissa.
    """
    durata_inc = _durata_incantesimo(e.get('durata'))
    base = _effetti_base_incantesimo(e, durata_inc)
    if not base:
        return []
    livello = int(e.get('livello') or 0)
    trucchetto = livello == 0
    av = e.get('effetti-avanzati') or ''
    m_base = _RE_BASE_BERSAGLI.search(e.get('descrizione') or '')
    m_bers = _RE_SCALA_BERSAGLI.search(av)
    m_raggi = _RE_RAGGI_TRUCCHETTO.search(av)
    ripetizione_base = (_NUMERI_INC[m_base.group(1).lower()] if m_base
                        else 1 if (m_bers or m_raggi) else None)

    def voce(indicatore, valore, effetti, ripetizione=None):
        v = OrderedDict([('slot-o-livello-incantesimo', OrderedDict([
            ('indicatore', indicatore), ('valore', valore)]))])
        if ripetizione:
            v['ripetizione-effetto'] = ripetizione
        v['effetti'] = effetti
        return v

    indicatore = 'livello personaggio' if trucchetto else 'slot incantesimo'
    voci = [voce(indicatore, 1 if trucchetto else livello, base, ripetizione_base)]
    m_slot = _RE_SCALA_SLOT.search(av)
    m_fisso = _RE_SCALA_FISSA.search(av)
    m_trucch = _RE_SCALA_TRUCCHETTO.search(av)
    if not trucchetto and (m_slot or m_fisso or m_bers):
        da = int((m_slot or m_fisso or m_bers).groups()[-1])
        for slot in range(max(da, livello) + 1, 10):
            k = slot - da
            scalati = _scala_effetti(
                base,
                n_dadi=int(m_slot.group(1)) * k if m_slot else 0,
                dado='d' + m_slot.group(2) if m_slot else None,
                fisso=int(m_fisso.group(1) or m_fisso.group(2)) * k if m_fisso else 0)
            if scalati is None:
                break
            voci.append(voce(indicatore, slot, scalati,
                             ripetizione_base + k if m_bers else ripetizione_base))
    elif trucchetto and (m_trucch or m_raggi):
        for k, valore in enumerate((5, 11, 17), start=1):
            scalati = (_scala_effetti(base, int(m_trucch.group(1)) * k, 'd' + m_trucch.group(2))
                       if m_trucch else json.loads(json.dumps(base)))
            if scalati is None:
                break
            rip = _NUMERI_INC[m_raggi.group(k).lower()] if m_raggi else ripetizione_base
            voci.append(voce(indicatore, valore, scalati, rip))
    _conta('effetto-incantesimo: incantesimi con effetto strutturato')
    if len(voci) > 1:
        _conta('effetto-incantesimo: con scalatura per slot/livello')
    return voci


# Sintesi degli incantesimi per le carte (POST /rest/incantesimi/carte): testo
# scritto a mano, per i soli incantesimi la cui descrizione non entra in una
# carta. Chiave: il nome dell'incantesimo. Che ogni chiave corrisponda a un
# incantesimo, e che ogni sintesi entri nella carta, lo controlla
# internal/deck/carte_test.go.
_FILE_SINTESI = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'sintesi_incantesimi.json')
_SINTESI_INCANTESIMI = None
_SINTESI_USATE = set()


def _sintesi_incantesimo(nome):
    global _SINTESI_INCANTESIMI
    if _SINTESI_INCANTESIMI is None:
        _SINTESI_INCANTESIMI = {}
        if os.path.exists(_FILE_SINTESI):
            with open(_FILE_SINTESI, encoding='utf-8') as f:
                _SINTESI_INCANTESIMI = json.load(f)
    testo = (_SINTESI_INCANTESIMI.get(nome) or '').strip()
    if testo:
        _SINTESI_USATE.add(nome)
    return testo or None


def map_incantesimo(e):
    """incantesimi + incantesimi_componenti + incantesimi_classi."""
    iid = make_id(e['nome'])
    g_sql, _ = _gittata_incantesimo(e.get('gittata'))
    area = e.get('area') if isinstance(e.get('area'), dict) else {}
    tipo_area = e.get('tipo-area')
    if not area:
        # area dalla descrizione ("una sfera dal raggio di 6 metri", "un cono
        # di 18 metri"): prima tipo_area/area_valore erano sempre NULL
        trovata = _area_da_testo(e.get('descrizione'))
        if trovata:
            tipo_area = trovata[0]
            area = {'valore': trovata[1], 'unità-di-misura': 'm'}
            _conta('area incantesimi: ricavata dalla descrizione')
    riga = OrderedDict([
        ('id', iid),
        ('nome', e['nome']),
        ('tipo_elemento', 'incantesimo'),
        ('livello', e.get('livello', 0)),
        ('scuola_di_magia', norm_enum(e.get('scuola-di-magia'), ENUM_SCUOLA,
                                      'Evocazione')),
        ('tempo_di_lancio', e.get('tempo-di-lancio') or ''),
        ('bersaglio', e.get('bersaglio')),
        ('tipo_area', tipo_area),
        ('concentrazione', bool(e.get('concentrazione', False))),
        ('sempre_preparato', bool(e.get('sempre-preparato',
                                        e.get('livello', 1) == 0))),
        ('rituale', bool(e.get('rituale', False))),
        ('durata', e.get('durata') or ''),
        ('descrizione', e.get('descrizione') or ''),
        ('componenti_materiali', e.get('componenti-materiali')),
        ('doc_riferimento', DOC),
        ('gittata_tipo', g_sql['gittata_tipo']),
        ('gittata_distanza', g_sql['gittata_distanza']),
        ('gittata_min', g_sql['gittata_min']),
        ('gittata_max', g_sql['gittata_max']),
        ('gittata_unita', g_sql['gittata_unita']),
        ('area_valore', area.get('valore')),
        ('area_unita', area.get('unità-di-misura')),
        ('effetto_incantesimo', e.get('effetto-incantesimo') or
         _effetto_incantesimo(e)),
        # estratto per 124 incantesimi ma prima scartato: nessuna colonna
        ('effetti_avanzati', e.get('effetti-avanzati') or None),
        ('durata_dettaglio', _durata_incantesimo(e.get('durata'))),
        # sintesi per le carte: testo curato, solo dove serve
        ('sintesi', _sintesi_incantesimo(e['nome'])),
        # la tabella la mette _struttura_tabelle_incantesimi
        ('tabella', None),
    ])
    if riga['sintesi']:
        _conta('incantesimi: sintesi per le carte')
    if riga['durata_dettaglio']:
        _conta('incantesimi: durata strutturata')
    out = {'incantesimi': [riga]}
    comp = e.get('componenti') or []
    if comp:
        out['incantesimi_componenti'] = [
            {'id': _id_figlia(iid, 'comp', c), 'id_incantesimo': iid,
             'componente': c} for c in comp if c in ('V', 'S', 'M')
        ]
    classi = e.get('classi') or []
    if classi:
        out['incantesimi_classi'] = [
            {'id': _id_figlia(iid, 'classe', c), 'id_incantesimo': iid,
             'id_classe': make_id(c)} for c in classi
        ]
    return out


def _parse_difese(testo, tipo_difesa):
    """
    "necrotico, veleno; affascinato, spaventato" →
      righe mostri_difese con categoria Danno/Condizione.
    Euristica: i tipi-danno noti vanno in 'Danno', il resto in 'Condizione'.
    I valori sono normalizzati agli enum dello swagger (ElencoTipoDanno,
    ElencoCondizioni): prima un Title Case grezzo produceva valori fuori enum
    ("Privo di Sensi", "Taglienti") che il Go scartava in lettura,
    lasciando una difesa vuota con la sola categoria. Qualificatori tra
    parentesi ("affascinato (tranne che dal suo padrone vampiro)") vengono
    tolti; le difese con un tipo variabile ("il tipo di danno scelto per il
    tratto Origine draconica") sono scartate, perché non hanno un valore fisso
    da registrare.
    """
    if not testo:
        return []
    condizioni = {c.lower(): c for c in _ELENCO_CONDIZIONI}
    out = []
    for pezzo in re.split(r'[;,]', str(testo)):
        p = re.sub(r'\s*\([^)]*\)', '', pezzo).strip()
        if not p:
            continue
        chiave = p.lower()
        danno = ENUM_TIPO_DANNO.get(chiave)
        if not danno:
            # "danni perforanti inflitti da armi ..." → tipo del danno
            m = re.match(r'danni\s+(?:da\s+)?([a-zàèéìòù]+)', chiave)
            danno = ENUM_TIPO_DANNO.get(m.group(1)) if m else None
        if danno:
            out.append({'tipo_difesa': tipo_difesa, 'categoria': 'Danno',
                        'tipo_danno': danno, 'tipo_condizione': None})
        elif chiave in condizioni:
            out.append({'tipo_difesa': tipo_difesa, 'categoria': 'Condizione',
                        'tipo_danno': None,
                        'tipo_condizione': condizioni[chiave]})
    return out


# enum ElencoCondizioni dello swagger
_ELENCO_CONDIZIONI = [
    'Accecato', 'Affascinato', 'Afferrato', 'Assordato', 'Avvelenato',
    'In fiamme', 'Incapacitato', 'Indebolimento', 'Invisibile', 'Paralizzato',
    'Pietrificato', 'Privo di sensi', 'Prono', 'Sorpreso', 'Spaventato',
    'Stordito', 'Trattenuto',
]


def map_mostro(e):
    """mostri + 10 tabelle figlie."""
    mid = make_id(e['nome'])
    tipo_creatura, sotto_tipo = tipo_creatura_mostro(e)
    punti_ferita, punti_ferita_formula = _punti_ferita(e)
    # punti-ferita può essere int o testo
    riga = OrderedDict([
        ('id', mid),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione')),
        ('doc_riferimento', DOC),
        ('taglia', taglia_e_dettaglio(e.get('taglia'))[0] or 'Media'),
        # "Medio o Piccolo", "Enorme o inferiore": la scelta resta qui
        ('dettaglio_taglia', taglia_e_dettaglio(e.get('taglia'))[1]),
        ('allineamento', norm_allineamento(e.get('allineamento'))),
        ('tipo_creatura', tipo_creatura),
        ('sotto_tipo', sotto_tipo),
        ('classe_armatura', e.get('classe-armatura') or 10),
        ('classe_armatura_formula', e.get('classe-armatura-formula')),
        ('modificatore_iniziativa',
         fmt_segno(e.get('iniziativa')) or
         fmt_segno(e.get('modificatore-iniziativa')) or '+0'),
        ('grado_sfida', _grado_sfida(e.get('grado-sfida'))),
        ('bonus_competenza', parse_modificatore(e.get('bonus-competenza'))
         if e.get('bonus-competenza') is not None else 2),
        ('azioni_leggendarie', _parse_azioni_leggendarie(
            e.get('azioni-leggendarie'))),
        # linguaggi come JSONB su mostri (niente più mostri_linguaggi)
        ('linguaggi', _parse_linguaggi_mostro(e.get('lingue'))),
        ('punti_ferita', punti_ferita),
        ('punti_ferita_formula', punti_ferita_formula),
        ('equipaggiamento', _equipaggiamento_mostro(e.get('equipaggiamento'),
                                                    _NOMI_OGGETTI)),
    ])
    out = {'mostri': [riga]}
    # punti-esperienza (testo "5.900, o 7.200 nella tana" → righe strutturate)
    pe_righe = _parse_punti_esperienza(e.get('punti-esperienza'))
    if pe_righe:
        out['mostri_punti_esperienza'] = [
            OrderedDict([
                ('id', _id_figlia(mid, 'pe', i)),
                ('id_mostro', mid),
                ('valore', pe['valore']),
                ('situazione', pe['situazione']),
            ]) for i, pe in enumerate(pe_righe)
        ]
    # velocità
    vel = parse_velocita(e.get('velocità'))
    if vel:
        out['mostri_velocita'] = [
            {'id': _id_figlia(mid, 'vel', v['tipo']), 'id_mostro': mid,
             'tipo': v['tipo'], 'valore': v['valore'],
             'unita_di_misura': v['unità-di-misura']} for v in vel
        ]
    # caratteristiche (dict → righe)
    car = e.get('caratteristiche') or {}
    if isinstance(car, dict) and car:
        righe_c = []
        for nome_car, dati in car.items():
            cap = ENUM_CARATTERISTICA.get(nome_car.lower(),
                                          nome_car.capitalize())
            righe_c.append({
                'id': _id_figlia(mid, 'car', cap),
                'id_mostro': mid, 'caratteristica': cap,
                'valore': dati.get('punteggio', 10),
                'modificatore': parse_modificatore(dati.get('modificatore'))
                or 0,
                'tiro_salvezza': parse_modificatore(dati.get('tiro-salvezza')),
            })
        out['mostri_caratteristiche'] = righe_c
    # abilità: "Percezione +10, Storia +12" → righe
    abilita = _parse_abilita(e.get('abilità'))
    if abilita:
        out['mostri_abilita'] = [
            {'id': _id_figlia(mid, 'abil', a['abilita']), 'id_mostro': mid,
             'abilita': a['abilita'], 'modificatore': a['modificatore']}
            for a in abilita
        ]
    # difese (immunità/resistenze/vulnerabilità testuali), già normalizzate
    # agli enum da _parse_difese
    difese = []
    difese += _parse_difese(e.get('immunità'), 'Immunità')
    difese += _parse_difese(e.get('resistenze'), 'Resistenza')
    difese += _parse_difese(e.get('vulnerabilità'), 'Vulnerabilità')
    if difese:
        righe_dif = []
        for i, d in enumerate(difese):
            d2 = dict(d)
            d2['id'] = _id_figlia(mid, 'dif', i,
                                  d2.get('tipo_danno') or
                                  d2.get('tipo_condizione'))
            d2['id_mostro'] = mid
            righe_dif.append(d2)
        out['mostri_difese'] = righe_dif
    # sensi, nome in Title Case ("scurovisione" → "Scurovisione")
    sensi = parse_sensi(e.get('sensi'))
    if sensi:
        out['mostri_sensi'] = [
            {'id': _id_figlia(mid, 'senso', i), 'id_mostro': mid,
             'nome': _title_case_it(s['nome']),
             'descrizione': s.get('descrizione'),
             'gittata_min': s.get('gittata-min'),
             'gittata_max': s.get('gittata-max'),
             'unita_misura': s.get('unità-di-misura', 'm')}
            for i, s in enumerate(sensi)
        ]
    # (linguaggi ora sono la colonna JSONB su mostri: niente mostri_linguaggi)
    # tratti
    tratti = e.get('tratti') or []
    if tratti:
        righe_tratti = []
        for t in tratti:
            nome_pulito, uso_lim = _estrai_uso_limitato_da_nome(t.get('nome'))
            t2 = dict(t)
            t2['nome'] = nome_pulito
            # usi limitati del tratto (es. Resistenza leggendaria 3/giorno):
            # Risorsa posseduta dal tratto stesso (Tratto.risorse)
            if uso_lim:
                t2['risorse'] = [_risorsa_da_uso(
                    uso_lim, _id_figlia(mid, 'risorsa', nome_pulito), nome_pulito)]
            tr = _tratto_jsonb(t2, 'Custom', mid)
            # id per-mostro: make_id(nome) da solo collide tra mostri diversi
            # con lo stesso tratto (es. "Anfibio") e _dedup_id li rinominava
            # -2, -3... in base all'ordine di elaborazione (id instabili).
            tr['id'] = _id_figlia(mid, 'tratto', nome_pulito)
            righe_tratti.append(
                _tratto_riga_figlia(tr, 'Mostro', mid, 'Custom'))
        out['tratti'] = righe_tratti
    # azioni, azioni bonus e reazioni: separa gli ATTACCHI (Tiro per colpire
    # / Tiro salvezza) dalle azioni normali. Gli attacchi → mostri_attacchi
    # (modello swagger), le altre → mostri_azioni. Il tipo di azione viene
    # dalla sezione dello statblock in cui compare la voce.
    # (campo sorgente, tipo azione swagger, prefisso id azione, prefisso id
    # attacco) — i prefissi delle azioni normali restano quelli storici, per
    # non cambiare gli id già esistenti.
    sezioni_azioni = [
        ('azioni', 'Azione', 'azione', 'atk'),
        ('azioni-bonus', 'Azione Bonus', 'azione-bonus', 'atk-bonus'),
        ('reazioni', 'Reazione', 'reazione', 'atk-reazione'),
    ]
    righe_azioni = []
    righe_attacchi = []
    righe_risorse = []
    for campo, tipo_az, pref_az, pref_atk in sezioni_azioni:
        for i, a in enumerate(e.get(campo) or []):
            testo = a.get('testo') or a.get('descrizione') or ''
            # "Soffio di fuoco (Ricarica 5–6)" → nome pulito + uso limitato,
            # che diventa una Risorsa del mostro collegata con consumo-risorsa
            # (swagger v2.0: uso-limitato è deprecato e non più valorizzato)
            nome, uso_lim = _estrai_uso_limitato_da_nome(a.get('nome'))
            consumo = None
            if uso_lim:
                risorsa = _risorsa_da_uso(uso_lim, _id_figlia(mid, 'risorsa', nome or i), nome)
                righe_risorse.append(_risorsa_riga_mostro(risorsa, mid))
                consumo = _consumo_risorsa(risorsa)
            if _e_attacco(testo):
                for atk in _attacchi_da_voce(nome, testo, mid, i, pref_atk):
                    atk['tipo_di_azione'] = tipo_az
                    atk['consumo_risorsa'] = consumo
                    righe_attacchi.append(atk)
            else:
                righe_azioni.append(OrderedDict([
                    ('id', _id_figlia(mid, pref_az, nome or i)),
                    ('id_mostro', mid),
                    ('nome', nome),
                    ('tipo_elemento', 'azione'),
                    ('descrizione', testo),
                    ('tipo_azione', a.get('tipo-azione') or tipo_az),
                    ('tiro', a.get('tiro')),
                    ('consumo_risorsa', consumo),
                    ('multiattacco', None),
                ]))
    # Multiattacco: composizione strutturata, riferita agli attacchi e alle
    # azioni del mostro per nome e id
    nomi_id = OrderedDict()
    for r in righe_attacchi + righe_azioni:
        if r['nome'] and r['nome'] not in nomi_id:
            nomi_id[r['nome']] = r['id']
    for r in righe_azioni:
        if (r['nome'] or '').startswith('Multiattacco'):
            r['multiattacco'] = _parse_multiattacco(r['descrizione'], nomi_id)
            if r['multiattacco'] is None:
                _conta('mostri: multiattacco non strutturato (solo testo)')
    if righe_azioni:
        out['mostri_azioni'] = righe_azioni
    if righe_attacchi:
        out['mostri_attacchi'] = righe_attacchi
    if righe_risorse:
        out['mostri_risorse'] = righe_risorse
    # incantesimi dello statblock (azione "Incantesimi", tratto "Magia della
    # congrega", ...): prima solo prosa nella descrizione della voce
    incantesimi = []
    for t in e.get('tratti') or []:
        nome_t, _ = _estrai_uso_limitato_da_nome(t.get('nome'))
        incantesimi += _incantesimi_mostro(
            nome_t, t.get('testo') or t.get('descrizione') or '',
            _id_figlia(mid, 'tratto', nome_t))
    for campo, _tipo, pref_az, _pref in sezioni_azioni:
        for i, a in enumerate(e.get(campo) or []):
            nome_a, _ = _estrai_uso_limitato_da_nome(a.get('nome'))
            incantesimi += _incantesimi_mostro(
                nome_a, a.get('testo') or a.get('descrizione') or '',
                _id_figlia(mid, pref_az, nome_a or i))
    riga['incantesimi'] = incantesimi or None
    return out


def fmt_segno(valore):
    """
    Formatta un modificatore come stringa con segno esplicito:
    7 → "+7", -1 → "-1", "+7 (17)" → "+7", None → None.
    """
    if valore is None:
        return None
    if isinstance(valore, str):
        m = re.search(r'([+\-]?\d+)', valore)
        if not m:
            return None
        n = int(m.group(1))
    else:
        n = int(valore)
    return f'+{n}' if n >= 0 else str(n)


def _parse_iniziativa(testo):
    """"+7 (17)" → 7 ; "+0" → 0. Estrae il primo intero con segno."""
    if testo is None:
        return None
    m = re.search(r'([+\-]?\d+)', str(testo))
    return int(m.group(1)) if m else None


def _parse_abilita(testo):
    """
    "Percezione +10, Storia +12" → [{abilita:'Percezione', modificatore:'+10'},
                                    {abilita:'Storia', modificatore:'+12'}]
    Il modificatore mantiene il segno esplicito (stringa).
    """
    if not testo:
        return []
    out = []
    for pezzo in str(testo).split(','):
        pezzo = pezzo.strip()
        if not pezzo:
            continue
        m = re.match(r'(.+?)\s*([+\-]\d+)$', pezzo)
        if m:
            nome = m.group(1).strip()
            # nome canonico dell'enum NomeAbilita ("Rapidità di Mano" →
            # "Rapidità di mano"); se non riconosciuto resta com'è
            nome = _ABILITA_PER_CHIAVE.get(re.sub(r'\s+', '', nome.lower()),
                                           nome)
            out.append({'abilita': nome,
                        'modificatore': fmt_segno(m.group(2))})
    return out


def _title_case_it(testo):
    """Title case rispettoso: 'vista cieca' → 'Vista Cieca', preposizioni
    brevi minuscole ('del','di','della'...) tranne se iniziali."""
    if not testo:
        return testo
    minuscole = {'di', 'del', 'della', 'delle', 'dei', 'da', 'e', 'o', 'in',
                 'a', 'al', 'con', 'per', 'su', 'delle', 'degli'}
    parole = testo.split()
    out = []
    for i, w in enumerate(parole):
        if i > 0 and w.lower() in minuscole:
            out.append(w.lower())
        else:
            out.append(w[:1].upper() + w[1:] if w else w)
    return ' '.join(out)


# tipi di danno e condizioni noti (per riconoscere gli attacchi)
_TIPI_DANNO_NOTI = {
    'acido', 'contundenti', 'contundente', 'da freddo', 'freddo', 'da fuoco',
    'fuoco', 'da forza', 'forza', 'da fulmine', 'fulmine', 'necrotici',
    'necrotico', 'perforanti', 'perforante', 'psichici', 'psichico',
    'radiosi', 'radioso', 'taglienti', 'tagliente', 'da tuono', 'tuono',
    'da veleno', 'veleno',
}


def _e_attacco(testo):
    """Un'azione è un ATTACCO se il testo inizia con 'Tiro per colpire' (Melee/
    Distanza) o 'Tiro salvezza' (attacco con TS)."""
    if not testo:
        return None
    t = testo.strip()
    if re.match(r'Tiro per colpire', t, re.IGNORECASE):
        return 'colpire'
    if re.match(r'Tiro salvezza', t, re.IGNORECASE):
        return 'salvezza'
    return None


_CAR_ABBR = {'forza': 'Forza', 'destrezza': 'Destrezza',
             'costituzione': 'Costituzione', 'intelligenza': 'Intelligenza',
             'saggezza': 'Saggezza', 'carisma': 'Carisma'}


def _tipi_di_danno(*nomi):
    """
    ['Fuoco'] -> [{'categoria': 'Danno', 'tipo-di-danno': 'Fuoco'}].
    Lo swagger vuole ogni tipo-di-danno come oggetto TipiDiDanno
    {categoria, tipo-di-danno} (stessa forma di TipiDiCondizione,
    discriminante 'categoria': 'Danno'|'Condizione'), non una stringa
    nuda — un array di stringhe non deserializza lato Go (common.Danno.
    TipoDiDanno è []TipiDiDanno).
    """
    return [OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', n)])
            for n in nomi]


def _parse_danno_da_testo(testo):
    """
    Estrae le componenti di danno "12 (2d6 + 5) danni contundenti" →
    [{tipo-di-danno:[{categoria:'Danno', tipo-di-danno:'Contundente'}],
      numero-di-dadi:2, tipo-di-dado:'d6', caratteristica-associata:
      'Nessuna'}]. Restituisce array Danno (swagger).
    Il tipo viene normalizzato con ENUM_TIPO_DANNO (plurale → singolare,
    "freddo" → "Freddo", ecc.): un Title Case grezzo non basta, i nomi
    reali sono quasi sempre plurali ("danni taglienti") e non
    corrispondono a nessun valore dell'enum ElencoTipoDanno da soli.
    """
    danni = []
    # pattern: "<media> (<n>d<f>[ + <bonus>]) danni [da ]<tipo>[ extra]"
    # "da" è opzionale: compare in "danni da fuoco/freddo/forza/veleno/
    # ecc." ma non in "danni taglienti/contundenti/perforanti/ecc." — se
    # non gestito, il tipo catturato è erroneamente la parola "da".
    for m in re.finditer(
            r'\((\d+)d(\d+)(?:\s*([+\-])\s*(\d+))?\)\s*danni\s+(?:da\s+)?([a-zàèéìòù]+)',
            testo, re.IGNORECASE):
        n_dadi = int(m.group(1))
        dado = 'd' + m.group(2)
        tipo_cap = ENUM_TIPO_DANNO.get(m.group(5).lower())
        if not tipo_cap:
            # tipo non riconosciuto (es. "danni del tipo scelto per il
            # tratto Origine draconica" — variabile, non un tipo fisso):
            # non fabbrichiamo un valore fuori enum, saltiamo la riga.
            continue
        danno = OrderedDict([
            ('tipo-di-danno', _tipi_di_danno(tipo_cap)),
            ('numero-di-dadi', n_dadi),
            ('tipo-di-dado', dado),
            ('caratteristica-associata', 'Nessuna'),
        ])
        # bonus fisso della formula ("2d6 + 5"): prima veniva scartato
        if m.group(4):
            danno['bonus'] = int(m.group(4)) * (-1 if m.group(3) == '-' else 1)
        danni.append(danno)
    return danni


# forme d'area dell'enum TipoAreaEffetto/tipo-area dello swagger
_RE_AREA = re.compile(
    r'\b(sfera|cono|cubo|cilindro|linea|emanazione|emisfera|quadrato|muro)\b'
    r'[^.]{0,50}?(\d+(?:,\d+)?)\s*(metri|m)\b', re.IGNORECASE)


def _area_da_testo(testo):
    """ "ogni creatura in un cono di 18 m" → ('cono', 18). Per la linea il
    primo numero è la lunghezza ("linea lunga 27 m e larga 3 m"). Solo la
    prima area citata; None se il testo non ne cita una con una misura."""
    if not testo:
        return None
    for m in _RE_AREA.finditer(testo):
        # "non più grande di un cubo con spigolo di 3 metri" è un limite di
        # dimensione, non l'area dell'effetto
        prima = testo[max(0, m.start() - 25):m.start()].lower()
        if re.search(r'(grande|piccol\w*|grosso)\s+(di|del|della)\s+(un|una|uno)?\s*$', prima):
            continue
        valore = float(m.group(2).replace(',', '.'))
        return m.group(1).lower(), (int(valore) if valore.is_integer() else valore)
    return None


_RE_GRUPPO_INCANTESIMI = re.compile(
    r'(A volontà|\d+\s*/\s*giorno(?: ciascuno)?|\d+ al giorno(?: ciascuno)?)\s*:',
    re.IGNORECASE)
_STATISTICHE = {}   # copertura dei parser "a frase fissa", stampata da main()


def _conta(chiave, n=1):
    _STATISTICHE[chiave] = _STATISTICHE.get(chiave, 0) + n


def _dividi_fuori_parentesi(testo, sep=','):
    """Divide sul separatore ignorando quelli dentro parentesi."""
    parti, prof, corrente = [], 0, []
    for ch in testo:
        if ch == '(':
            prof += 1
        elif ch == ')':
            prof = max(0, prof - 1)
        if ch == sep and prof == 0:
            parti.append(''.join(corrente))
            corrente = []
        else:
            corrente.append(ch)
    parti.append(''.join(corrente))
    return [p.strip() for p in parti if p.strip()]


def _voce_incantesimo_mostro(grezzo):
    """ "Cono di freddo (di 9º livello)" → {nome, id-incantesimo, livello-lancio}.
    Le altre parentesi diventano 'nota'. Se il nome non è nel catalogo e
    contiene " o " (ultimo elemento di un elenco: "servitore inosservato o
    trova famiglio") viene diviso; "Creare o distruggere acqua" resta intero
    perché è già un nome di catalogo."""
    note = re.findall(r'\(([^)]*)\)', grezzo)
    nome = re.sub(r'\s*\([^)]*\)', '', grezzo).strip().strip('.').strip()
    if not nome:
        return []
    if nome.lower() not in _NOMI_INCANTESIMI and ' o ' in nome:
        parti = [p.strip() for p in nome.split(' o ')]
        if all(p.lower() in _NOMI_INCANTESIMI for p in parti):
            return [v for p in parti for v in _voce_incantesimo_mostro(p)]
    voce = OrderedDict()
    trovato = _NOMI_INCANTESIMI.get(nome.lower())
    if trovato:
        voce['id-incantesimo'] = make_id(trovato)
    voce['nome'] = trovato or nome
    altre = []
    for n in note:
        m = re.match(r'di (\d+)º livello$', n.strip())
        if m:
            voce['livello-lancio'] = int(m.group(1))
        else:
            altre.append(n.strip())
    if altre:
        voce['nota'] = '; '.join(altre)
    return [voce]


def _incantesimi_mostro(voce_nome, testo, id_fonte):
    """
    Incantesimi di una voce dello statblock (azione "Incantesimi", tratto
    "Magia della congrega", ...). Forma fissa del sorgente: "lancia uno dei
    seguenti incantesimi, ... utilizzando <Car> come caratteristica da
    incantatore (CD del tiro salvezza sull'incantesimo N[, +B al tiro per
    colpire ...]): 1/giorno ciascuno: a, b A volontà: c, d". Senza marcatori
    di frequenza l'elenco segue direttamente i due punti. Le voci in formato
    libero (es. "lancia palla di fuoco due volte") non sono gestite.
    """
    if 'seguenti incantesimi' not in (testo or ''):
        return []
    m_car = re.search(r'(?:utilizzando|e)\s+(Forza|Destrezza|Costituzione|Intelligenza|Saggezza|Carisma)\s+come caratteristica da incantatore', testo)
    m_cd = re.search(r"CD del tiro salvezza sull'incantesimo (\d+)", testo)
    m_bonus = re.search(r'\+(\d+) al tiro per colpire', testo)
    inizio = testo.find('):')
    if inizio == -1:
        inizio = testo.find(':')
        if inizio == -1:
            return []
        corpo = testo[inizio + 1:]
    else:
        corpo = testo[inizio + 2:]
    gruppi = []
    marcatori = list(_RE_GRUPPO_INCANTESIMI.finditer(corpo))
    if marcatori:
        for i, mk in enumerate(marcatori):
            fine = marcatori[i + 1].start() if i + 1 < len(marcatori) else len(corpo)
            gruppi.append((mk.group(1), corpo[mk.end():fine]))
    else:
        gruppi.append((None, corpo))
    voci = []
    for frequenza, lista in gruppi:
        # l'ultimo gruppo finisce alla prima frase successiva fuori parentesi
        m_fine = re.search(r'\.\s+[A-ZÈ]', lista)
        if m_fine and lista[:m_fine.start()].count('(') == lista[:m_fine.start()].count(')'):
            lista = lista[:m_fine.start()]
        for grezzo in _dividi_fuori_parentesi(lista):
            for v in _voce_incantesimo_mostro(grezzo):
                if frequenza:
                    f = frequenza.lower()
                    v['frequenza'] = 'a volontà' if 'volont' in f else re.sub(r'\s+', '', f.split(' ciascuno')[0]).replace('algiorno', '/giorno')
                    m_n = re.match(r'(\d+)', f)
                    if m_n:
                        v['volte-al-giorno'] = int(m_n.group(1))
                if m_car:
                    v['caratteristica'] = m_car.group(1)
                if m_cd:
                    v['classe-difficoltà'] = int(m_cd.group(1))
                if m_bonus:
                    v['bonus-attacco'] = int(m_bonus.group(1))
                v['fonte'] = voce_nome
                v['id-fonte'] = id_fonte
                voci.append(v)
    _conta('incantesimi mostri: voci', len(voci))
    _conta('incantesimi mostri: collegate al catalogo',
           sum(1 for v in voci if v.get('id-incantesimo')))
    return voci


def _attacchi_da_voce(nome, testo, mid, idx, pref_atk):
    """
    Una o due righe mostri_attacchi per una voce d'attacco. "Tiro per colpire
    in mischia o a distanza: +9, portata 1,5 m o gittata 45 m" descrive due
    profili d'attacco: lo schema Attacco ha un solo tipo e una sola gittata,
    quindi vengono emessi due attacchi (Melee con la portata, Distanza con la
    gittata) invece di perdere la gittata come prima.
    """
    base = _parse_attacco_mostro(nome, testo, mid, idx)
    base['id'] = _id_figlia(mid, pref_atk, nome or idx)
    if not re.search(r'Tiro per colpire in mischia o a distanza', testo, re.I):
        return [base]
    m_gitt = re.search(r'gittata\s+([\d,\.]+)(?:\s*/\s*([\d,\.]+))?\s*m', testo, re.I)
    if not m_gitt:
        return [base]
    distanza = OrderedDict(base)
    distanza['id'] = _id_figlia(mid, pref_atk, nome or idx, 'distanza')
    distanza['tipo'] = 'Distanza'
    distanza['ha_portata'] = False
    distanza['gittata_min'] = float(m_gitt.group(1).replace(',', '.'))
    distanza['gittata_max'] = float((m_gitt.group(2) or m_gitt.group(1)).replace(',', '.'))
    return [base, distanza]


def _parse_attacco_mostro(nome, testo, mid, idx):
    """
    Costruisce una riga mostri_attacchi conforme allo swagger a partire dal
    testo dell'azione-attacco. Gestisce i due tipi: 'Tiro per colpire' (Melee/
    Distanza) e 'Tiro salvezza' (Tiro Salvezza). effetto_attacco è JSONB
    (Danno o TiroSalvezzaEffetto).
    """
    kind = _e_attacco(testo)
    riga = OrderedDict([
        ('id', _id_figlia(mid, 'atk', nome or idx)),
        ('id_mostro', mid),
        ('nome', nome),
        ('tipo_elemento', 'attacco'),
        ('descrizione', testo),
        ('tipo', 'Melee'),
        ('tipo_di_azione', 'Azione'),
        ('colpisce_automaticamente', False),
        ('ha_portata', False),
        ('tipo_competenza', 'Competenza'),
        ('bonus', None),
        ('gittata_min', None),
        ('gittata_max', None),
        ('unita_misura', 'm'),
        ('forma_area_effetto', None),
        ('dimensione_area_effetto', None),
        ('caratteristica_associata', None),
        ('effetto_attacco', []),
        ('portata', None),
        ('consumo_risorsa', None),
        ('effetti_al_colpo', []),
        ('danno_alternativo', None),
    ])
    if kind == 'colpire':
        # "Tiro per colpire in mischia|a distanza: +9, portata 4,5 m. Colpito:.."
        m_tipo = re.search(r'Tiro per colpire (in mischia|a distanza)',
                           testo, re.IGNORECASE)
        riga['tipo'] = 'Distanza' if (m_tipo and 'distanza' in
                                      m_tipo.group(1).lower()) else 'Melee'
        m_bonus = re.search(r'colpire[^:]*:\s*([+\-]\d+)', testo, re.IGNORECASE)
        if m_bonus:
            riga['bonus'] = fmt_segno(m_bonus.group(1))
        m_port = re.search(r'portata\s+(?:di\s+)?([\d,\.]+)\s*m', testo, re.IGNORECASE)
        # gittata "24/96 m" (normale/lunga) oppure singola "45 m": prima era
        # riconosciuta solo la forma con la barra
        m_gitt = re.search(r'gittata\s+([\d,\.]+)(?:\s*/\s*([\d,\.]+))?\s*m',
                           testo, re.IGNORECASE)
        if m_port:
            riga['ha_portata'] = True
            portata = float(m_port.group(1).replace(',', '.'))
            # swagger v2.0: portata esplicita; la gittata continua a
            # replicarla (minima 0, massima = portata) per compatibilità
            riga['portata'] = OrderedDict([
                ('valore', int(portata) if portata.is_integer() else portata),
                ('unità-di-misura', 'm')])
            riga['gittata_min'] = 0.0
            riga['gittata_max'] = portata
        elif m_gitt:
            riga['gittata_min'] = float(m_gitt.group(1).replace(',', '.'))
            riga['gittata_max'] = float(
                (m_gitt.group(2) or m_gitt.group(1)).replace(',', '.'))
        # effetto = Danno della prima frase dopo "Colpito:"; prima venivano
        # sommate anche le componenti delle frasi successive (danni extra
        # condizionali, danni continui, danno alternativo "o 11 (2d8 + 2)
        # ... se ..."), che ora sono effetti-al-colpo / danno-alternativo
        m_colpito = re.search(r'Colpito:\s*(.+)$', testo, re.IGNORECASE |
                              re.DOTALL)
        if m_colpito:
            danni, alternativo, testo_effetti = _dividi_colpito(m_colpito.group(1))
            if danni:
                riga['effetto_attacco'] = danni
            riga['danno_alternativo'] = alternativo
            riga['effetti_al_colpo'] = _effetti_al_colpo(testo_effetti)
    elif kind == 'salvezza':
        # "Tiro salvezza su <Car>: CD <n>, ... Fallimento: <danno>. Successo:.."
        riga['tipo'] = 'Tiro Salvezza'
        riga['tipo_competenza'] = 'Automatica'
        m_car = re.search(r'Tiro salvezza su (\w+)', testo, re.IGNORECASE)
        m_cd = re.search(r'CD\s+(\d+)', testo)
        car = _CAR_ABBR.get(m_car.group(1).lower(), m_car.group(1)) \
            if m_car else 'Costituzione'
        riga['caratteristica_associata'] = car
        # area dell'effetto ("ogni creatura in un cono di 18 m"): prima
        # sempre vuota per tutti i 110 attacchi a tiro salvezza
        area = _area_da_testo(testo)
        if area:
            riga['forma_area_effetto'] = area[0]
            riga['dimensione_area_effetto'] = OrderedDict([
                ('valore', area[1]), ('unità-di-misura', 'm')])
        # TiroSalvezzaEffetto: danni immediati + effetti dell'esito, danni
        # dimezzati al successo, tiro salvezza ripetuto (prima solo le
        # componenti di danno dell'intero testo, compresi i danni continui)
        riga['effetto_attacco'] = _tiro_salvezza_effetto(
            testo, car, int(m_cd.group(1)) if m_cd else None)
    return riga


# ---- swagger v2.0: effetti al colpo, esiti dei tiri salvezza, multiattacco
#
# Solo forme fisse del testo, verificate sui blocchi reali dei mostri: ciò
# che non corrisponde resta nella descrizione dell'attacco (sempre completa),
# nessun effetto viene dedotto.

_ENUM_CONDIZIONE = {
    'prono': 'Prono', 'prona': 'Prono',
    'afferrato': 'Afferrato', 'afferrata': 'Afferrato',
    'accecato': 'Accecato', 'accecata': 'Accecato',
    'affascinato': 'Affascinato', 'affascinata': 'Affascinato',
    'assordato': 'Assordato', 'assordata': 'Assordato',
    'avvelenato': 'Avvelenato', 'avvelenata': 'Avvelenato',
    'incapacitato': 'Incapacitato', 'incapacitata': 'Incapacitato',
    'invisibile': 'Invisibile',
    'paralizzato': 'Paralizzato', 'paralizzata': 'Paralizzato',
    'pietrificato': 'Pietrificato', 'pietrificata': 'Pietrificato',
    'privo di sensi': 'Privo di sensi', 'priva di sensi': 'Privo di sensi',
    'spaventato': 'Spaventato', 'spaventata': 'Spaventato',
    'stordito': 'Stordito', 'stordita': 'Stordito',
    'trattenuto': 'Trattenuto', 'trattenuta': 'Trattenuto',
}
_ALT_CONDIZIONI = '|'.join(sorted((re.escape(k) for k in _ENUM_CONDIZIONE),
                                  key=len, reverse=True))
# "è afferrato", "viene avvelenato", "cade a terra prono", "cade privo di
# sensi", "resta trattenuto", "è anche trattenuto"
_RE_COND_APPLICATA = re.compile(
    r'\b(?:è|viene|verrà|resta|rimane|sarà|diventa|cade(?:\s+a\s+terra)?|cadrà(?:\s+a\s+terra)?)\s+'
    r'(?:anche\s+)?(' + _ALT_CONDIZIONI + r')\b', re.IGNORECASE)
# condizioni in catena: "è accecato e trattenuto", "spaventato e incapacitato"
_RE_COND_CATENA = re.compile(
    r'^\s*(?:,\s*|\s+e\s+|\s+ed\s+)(?:è\s+)?(' + _ALT_CONDIZIONI + r')\b', re.IGNORECASE)
# condizioni alternative a scelta: "viene accecata o assordata (a scelta
# dell'incantatore)" — non si applicano entrambe, non vengono estratte
_RE_COND_ALTERNATIVA = re.compile(r'^\s+o\s+(?:è\s+)?(' + _ALT_CONDIZIONI + r')\b', re.IGNORECASE)
# bonus/penalità e dadi aggiunti ai tiri, CA, difese, vantaggi, velocità,
# sensi: forme dei buff (incantesimi, tratti, oggetti magici)
_RE_DADO_TIRI = re.compile(r'\b(aggiung\w*|sottra\w*)\b[^.]{0,30}?\b(\d*)d(\d+)\b', re.IGNORECASE)
_RE_BONUS_FISSO = re.compile(
    r'\b(bonus di|penalità di|ottiene un)\s+([+\-−]\s*\d+)\s+(a[il]?|alla|alle)\s+([^.;]{0,80})', re.IGNORECASE)
# "Il suo punteggio di Forza e Costituzione aumenta di 4, fino a un massimo
# di 25" (le alternative "Forza o Destrezza" sono una Scelta)
_RE_ASI_FISSO = re.compile(
    r'punteggi[oa]? di ([A-Z]\w+)(?: e ([A-Z]\w+))? aument\w+ di (\d+)(?:, fino a un massimo di (\d+))?')
_RE_ATTACCHI_EXTRA = re.compile(r'attaccare (due|tre|quattro) volte anziché una', re.IGNORECASE)
_RE_CRITICO = re.compile(r'colpo critico con un risultato di (\d+)(?: o 20|\s*[–-]\s*20)', re.IGNORECASE)
_RE_PV_PER_LIVELLO = re.compile(r'aumentano di nuovo di (\d+) ogni volta che acquisisce un livello', re.IGNORECASE)
_RE_CA_BASE_CALCOLATA = re.compile(
    r'(?:CA|Classe Armatura) base[^.]{0,30}?(?:diventa|corrisponde a|è pari a) (\d+) più '
    r'(?:il suo |i suoi |i )?modificator[ei] di ([A-Z]\w+(?:(?:, | e )[A-Z]\w+)*)')
_RE_CA_MINIMA = re.compile(r'Classe Armatura di (\d+) se la sua CA è inferiore', re.IGNORECASE)
_RE_DIFESA_DANNI = re.compile(
    r'\b(ottien\w*|dispon\w* di|avrà|ha|conferisc\w*|conferendo\w*|guadagn\w*|è|sono|e)\s+'
    r'(resistenza|immunità|vulnerabilità|resistent[ei]|immun[ei])\s+(?:a|ai|al|alle)\s+danni\s+'
    r'((?:da |di )?[a-zàèéìòù]+(?:(?:, | e | o )(?:da |di )?[a-zàèéìòù]+)*)', re.IGNORECASE)
# "ottiene resistenza a tutti i danni", "è resistente a tutti i danni", con
# l'eventuale eccezione: "tranne a quelli da Forza", "eccetto quelli subiti
# dalla luce del sole"
_RE_DIFESA_TUTTI = re.compile(
    r'\b(?:(?:ottien\w*|dispon\w* di)\s+(resistenza|immunità)|(?:è|sono)\s+(resistent[ei]|immun[ei]))\s+a tutti i danni\b'
    r'(?:\s*,?\s*(?:tranne|eccetto|ad eccezione di)\s+(?:a |ai |di )?([^.;]+))?', re.IGNORECASE)
_RE_ECCEZIONE_TIPO_DANNO = re.compile(r'^(?:quelli |danni )?(?:da|di)\s+([a-zàèéìòù]+)$', re.IGNORECASE)
_RE_IMMUNE_CONDIZIONE = re.compile(
    r'\bimmun[ei] all[ae] condizion[ei]\s+([a-zà-ù]+(?:(?:, | e )[a-zà-ù]+)*)', re.IGNORECASE)
# "tiri salvezza" al plurale: "vantaggio al tiro salvezza" (singolare) è il
# tiro salvezza contro l'effetto stesso, non un beneficio generale
_RE_OGGETTO_VANTAGGIO = (
    r'(tiri salvezza(?: su ([A-Z]\w+(?:(?:, | e )[A-Z]\w+)*))?|tir[oi] per colpire|'
    r'prov[ae] di caratteristica|prov[ae] di ([A-Z]\w+)\b(?! \()|tiri? per l.iniziativa)')
_RE_VANTAGGIO = re.compile(
    r'\b(?:dispon\w* di|ha|avrà|subisc\w*|ottien\w*|fornirgli)\s+(?:anche\s+)?(vantaggio|svantaggio)\s+'
    r'(?:a\s+i|ai|a|al|alle|sulle|sui|nei|in)\s+(?:qualsiasi\s+|tutti i\s+|tutte le\s+)?' + _RE_OGGETTO_VANTAGGIO,
    re.IGNORECASE)
# catena: "svantaggio alle prove di caratteristica e ai tiri per colpire"
_RE_VANTAGGIO_CATENA = re.compile(
    r'^\s*(?:,\s*|\s+e\s+)(?:ai|a|al|alle|sulle|sui|nei)\s+' + _RE_OGGETTO_VANTAGGIO, re.IGNORECASE)
# "vantaggio ai tiri salvezza eseguiti per evitare o terminare la condizione avvelenato"
# "... prova di caratteristica effettuata per non essere afferrato"
_RE_VANTAGGIO_SITUAZIONE = re.compile(
    r'^\s*(?:eseguit\w+\s+|effettuat\w+\s+)?(per (?:evitare|terminare|non)\b[^.;,]*)', re.IGNORECASE)
_RE_TERMINA_CONDIZIONI = re.compile(
    r'\btermina (?:le|la) condizion[ei]\s+([a-zà-ù]+(?:(?:, | e )[a-zà-ù]+)*)', re.IGNORECASE)
_RE_PV_MASSIMI = re.compile(r'punti ferita massimi[^.]{0,60}?(?:aumentano|salgono) di (\d+)\b(?!d)',
                            re.IGNORECASE)
# soggetti non creatura: le difese e la CA di un muro o di un oggetto non
# sono modificatori di chi subisce l'effetto
_RE_SOGGETTO_OGGETTO = re.compile(r"\b(muro|pannell\w*|oggett\w*|struttur\w*|barriera|globo)\b|\bl'armatura\b",
                                  re.IGNORECASE)
_RE_VEL_AUMENTA = re.compile(r'velocità[^.]{0,25}?aumenta di (\d+(?:,\d+)?)\s*metri', re.IGNORECASE)
_RE_VEL_RADDOPPIA = re.compile(r'velocità[^.]{0,10}?raddoppia', re.IGNORECASE)
_RE_VEL_SPECIALE = re.compile(
    r'velocità di (volo|nuoto|scalata|scavo) (?:di|(?:è )?pari a) (\d+(?:,\d+)?)\s*metri', re.IGNORECASE)
# "Il punteggio di Costituzione del possessore di questo amuleto è pari a 19"
_RE_PUNTEGGIO_FISSO = re.compile(r'punteggio di ([A-Z]\w+)[^.]{0,60}?\b(?:è pari a|diventa) (\d+)\b')
_RE_SENSO = re.compile(
    r'\b(?:ottien\w*|ha|dispon\w* di|guadagn\w*)\s+(scurovisione|vista cieca|vista pura|percezione tellurica)'
    r'[^.]{0,40}?(\d+(?:,\d+)?)\s*metri', re.IGNORECASE)
_TIPO_VELOCITA = {'volo': 'Volo', 'nuoto': 'Nuoto', 'scalata': 'Arrampicata', 'scavo': 'Scavo'}


def _caratteristiche_elenco(testo):
    """"Forza, Destrezza e Costituzione" → ['Forza', 'Destrezza', 'Costituzione']
    (solo nomi di caratteristica riconosciuti)."""
    return [_CAR_ABBR[p.lower()] for p in re.split(r',\s*|\s+e\s+', testo or '') if p.lower() in _CAR_ABBR]


def _si_applica_tiri(testo):
    """Tipi di tiro citati in un testo, per ModificatoreTiro.si-applica-a."""
    out = []
    if re.search(r'tir[oi] per colpire', testo, re.I):
        out.append('tiro per colpire')
    if re.search(r'tir[oi] salvezza contro (?:la )?morte', testo, re.I):
        out.append('tiro salvezza contro morte')
    elif re.search(r'tir[oi] salvezza', testo, re.I):
        out.append('tiro salvezza')
    if re.search(r'prov[ae] di caratteristica', testo, re.I):
        out.append('prova di caratteristica')
    return out


def _modificatori_buff(resto, solo_bersaglio=False):
    """Modificatori dei buff in una frase: dadi o bonus ai tiri, bonus ai
    danni, CA (bonus, base calcolata, minima), resistenze/immunità,
    vantaggio/svantaggio, velocità (aumento, raddoppio, volo/nuoto/...),
    sensi. Le forme con "a scelta" non vengono estratte.

    solo_bersaglio: per gli effetti al colpo, che si applicano al bersaglio;
    una frase con un altro soggetto ("il pirata dispone di vantaggio al
    tiro per colpire successivo") non è un modificatore del bersaglio."""
    if re.search(r'\ba (?:sua |tua )?scelta\b|\bscelt[ao]\b', resto, re.I):
        return []
    if solo_bersaglio and not re.search(r'\bbersaglio\b', resto, re.I):
        return []
    mods = []
    oggetto = bool(_RE_SOGGETTO_OGGETTO.search(resto))
    m = _RE_DADO_TIRI.search(resto)
    if m:
        si = _si_applica_tiri(resto)
        if si:
            mods.append(OrderedDict([
                ('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', si),
                ('valore', OrderedDict([('numero-di-dadi', int(m.group(2) or 1)),
                                        ('tipo-di-dado', 'd' + m.group(3))]))]
                + ([('sottrazione', True)] if m.group(1).lower().startswith('sottra') else [])))
    for m in _RE_BONUS_FISSO.finditer(resto):
        if oggetto:
            break
        valore = int(re.sub(r'\s', '', m.group(2)).replace('−', '-'))
        # bersaglio del bonus fino alla prima virgola: "un bonus di +2 alla
        # Classe Armatura, dispone di vantaggio ai tiri salvezza su ..."
        # (l'elenco "alla Classe Armatura, ai tiri salvezza e ai tiri per
        # colpire con incantesimo" resta intero)
        bersaglio = re.split(r'[,;](?!\s*(?:ai|al|alla|alle)\s)', m.group(4))[0]
        segno = [('sottrazione', True)] if valore < 0 else []
        if re.match(r'(?:la )?(?:CA|Classe Armatura)\b', bersaglio):
            mods.append(OrderedDict([('tipo-modificatore', 'TipoModClasseArmatura'),
                                     ('tipo-modifica', 'somma'), ('valore', valore)]))
        mts = re.search(r'tiri salvezza(?: su ([A-Z]\w+))?', bersaglio)
        if mts:
            mods.append(OrderedDict([
                ('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['tiro salvezza']),
                ('caratteristica', _CAR_ABBR.get((mts.group(1) or '').lower(), 'Tutte')),
                ('valore', OrderedDict([('valore-fisso', abs(valore))]))] + segno))
        if re.search(r'prove di caratteristica', bersaglio):
            mods.append(OrderedDict([
                ('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['prova di caratteristica']),
                ('caratteristica', 'Tutte'),
                ('valore', OrderedDict([('valore-fisso', abs(valore))]))] + segno))
        # "+1 ai tiri per colpire e a quelli per i danni dei colpi senz'armi":
        # il tiro per colpire non ha una restrizione per i colpi senz'armi
        senzarmi = bool(re.search(r"colpi senz.armi", bersaglio))
        # "ai tiri per colpire e ai tiri per i danni effettuati con quest'arma magica"
        con_arma = bool(re.search(r"effettuati con (?:quest.arma|ess[oa])\b", bersaglio))
        if re.search(r'tiri per colpire', bersaglio) and not senzarmi:
            tipo_attacco = ([('tipo-attacco', 'Distanza')] if re.search(r'a distanza', bersaglio) else
                            [('tipo-attacco', 'Melee')] if re.search(r'da mischia', bersaglio) else
                            [('tipo-attacco', 'Incantesimo')] if re.search(r'con incantesim', bersaglio) else
                            [('tipo-attacco', 'Arma')] if con_arma else [])
            mods.append(OrderedDict([
                ('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['tiro per colpire'])] + tipo_attacco
                + [('valore', OrderedDict([('valore-fisso', abs(valore))]))] + segno))
        if re.search(r'tiri per i danni|quelli per i danni|ai danni', bersaglio) and valore > 0:
            mods.append(OrderedDict(
                [('tipo-modificatore', 'TipoModDanno'), ('valore', OrderedDict([('valore-fisso', valore)]))]
                + ([('si-applica-a', "Colpo senz'armi")] if senzarmi else
                   [('si-applica-a', 'Arma')] if con_arma else [])))
    m = None if oggetto else _RE_CA_BASE_CALCOLATA.search(resto)
    if m:
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModClasseArmaturaBase'),
                                 ('valore-base', int(m.group(1))),
                                 ('caratteristiche', _caratteristiche_elenco(m.group(2)))]))
    m = _RE_CA_MINIMA.search(resto)
    if m:
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModClasseArmatura'),
                                 ('tipo-modifica', 'minimo'), ('valore', int(m.group(1)))]))
    for m in ([] if oggetto else _RE_DIFESA_DANNI.finditer(resto)):
        tipo_difesa =('Resistenza' if m.group(2).lower().startswith('resisten') else
                       'Immunità' if m.group(2).lower().startswith('immun') else 'Vulnerabilità')
        for parola in re.split(r',\s*|\s+e\s+|\s+o\s+', m.group(3)):
            tipo = ENUM_TIPO_DANNO.get(re.sub(r'^(?:da|di)\s+', '', parola.strip()).lower())
            if tipo:
                mods.append(OrderedDict([('tipo-modificatore', 'TipoModDifesa'), ('tipo', tipo_difesa),
                                         ('difesa', OrderedDict([('categoria', 'Danno'),
                                                                 ('tipo-di-danno', tipo)]))]))
    # "ottiene resistenza a tutti i danni" (Pozione di invulnerabilità,
    # Vincolo di interdizione), anche con un'eccezione ("tranne a quelli da
    # Forza", "eccetto quelli subiti dalla luce del sole"); non le forme con
    # un oggetto come soggetto ("il muro è immune")
    m = None if oggetto else _RE_DIFESA_TUTTI.search(resto)
    if m:
        difesa = OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', 'Tutti')])
        eccezione = (m.group(3) or '').strip()
        if eccezione:
            tipo = _RE_ECCEZIONE_TIPO_DANNO.match(eccezione)
            tipo = ENUM_TIPO_DANNO.get(tipo.group(1).lower()) if tipo else None
            if tipo:
                difesa['eccetto'] = [tipo]
            else:
                difesa['eccetto-descrizione'] = eccezione
            _conta('difese: a tutti i danni con eccezione')
        mods.append(OrderedDict([
            ('tipo-modificatore', 'TipoModDifesa'),
            ('tipo', 'Resistenza' if (m.group(1) or m.group(2)).lower().startswith('resisten') else 'Immunità'),
            ('difesa', difesa)]))
    for m in _RE_IMMUNE_CONDIZIONE.finditer(resto):
        for parola in re.split(r',\s*|\s+e\s+', m.group(1)):
            cond = _ENUM_CONDIZIONE.get(parola.strip().lower())
            if cond:
                mods.append(OrderedDict([('tipo-modificatore', 'TipoModDifesa'), ('tipo', 'Immunità'),
                                         ('difesa', OrderedDict([('categoria', 'Condizione'),
                                                                 ('tipo-di-condizione', cond)]))]))
    def dettagli_vantaggio(oggetto_vs, cars_ts, car_prova):
        o = oggetto_vs.lower()
        if 'salvezza' in o:
            return [OrderedDict([('si-applica-a', 'tiro salvezza'), ('caratteristica-bersaglio', c)])
                    for c in (_caratteristiche_elenco(cars_ts) or ['Tutte'])]
        if 'per colpire' in o:
            return [OrderedDict([('si-applica-a', 'tiro per colpire'), ('tiro-per-colpire-bersaglio', 'Tutti')])]
        if 'iniziativa' in o:
            return [OrderedDict([('si-applica-a', 'tiro iniziativa')])]
        if car_prova:
            car = _CAR_ABBR.get(car_prova.lower())
            return [OrderedDict([('si-applica-a', 'prova di caratteristica'), ('caratteristica-bersaglio', car)])] \
                if car else []
        return [OrderedDict([('si-applica-a', 'prova di caratteristica'), ('caratteristica-bersaglio', 'Tutte')])]

    for m in _RE_VANTAGGIO.finditer(resto):
        # "le altre creature dispongono di vantaggio ai tiri per colpire contro
        # di esso" riguarda chi attacca, non il soggetto: escluso
        # i tiri salvezza sono sempre del soggetto: "vantaggio ai tiri
        # salvezza contro gli incantesimi" resta, con la situazione
        contro = re.match(r'\s*(contro (?!di )[^.;,]+)', resto[m.end():]) \
            if 'salvezza' in m.group(2).lower() else None
        if not contro and re.match(r'[^.;,]{0,25}\bcontro\b', resto[m.end():]):
            continue
        tipo = 'Vantaggio' if m.group(1).lower() == 'vantaggio' else 'Svantaggio'
        dettagli = dettagli_vantaggio(m.group(2), m.group(3), m.group(4))
        coda = resto[m.end():]
        mk = _RE_VANTAGGIO_CATENA.match(coda)
        while mk:
            dettagli += dettagli_vantaggio(mk.group(1), mk.group(2), mk.group(3))
            coda = coda[mk.end():]
            mk = _RE_VANTAGGIO_CATENA.match(coda)
        msit = _RE_VANTAGGIO_SITUAZIONE.match(coda)
        for det in dettagli:
            vs = OrderedDict([('tipo', tipo), ('dettaglio', det)])
            if contro or msit:
                vs['situazione'] = (contro or msit).group(1).strip()
            mods.append(OrderedDict([('tipo-modificatore', 'TipoModVantaggioSvantaggio'),
                                     ('vantaggio-svantaggio', vs)]))
    for m in _RE_ASI_FISSO.finditer(resto):
        for car in (m.group(1), m.group(2)):
            if car and car.lower() in _CAR_ABBR:
                mod = OrderedDict([('tipo-modificatore', 'TipoModBonusCaratteristica'),
                                   ('caratteristica', _CAR_ABBR[car.lower()]), ('valore', int(m.group(3)))])
                if m.group(4):
                    mod['massimo'] = int(m.group(4))
                mods.append(mod)
    m = _RE_PUNTEGGIO_FISSO.search(resto)
    if m and m.group(1).lower() in _CAR_ABBR and not re.match(r'\s*(?:Se|Finché non)\b', resto):
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModValoreTotaleCaratteristica'),
                                 ('caratteristica', _CAR_ABBR[m.group(1).lower()]),
                                 ('tipo-modifica', 'sovrascrittura'), ('valore', int(m.group(2)))]))
    m = _RE_ATTACCHI_EXTRA.search(resto)
    if m:
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModAttacchiExtra'),
                                 ('numero-attacchi', _NUMERI_INC[m.group(1).lower()])]))
    m = _RE_CRITICO.search(resto)
    if m:
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModCritico'), ('valore-minimo', int(m.group(1)))]))
    for m in _RE_TERMINA_CONDIZIONI.finditer(resto):
        for parola in re.split(r',\s*|\s+e\s+', m.group(1)):
            cond = _ENUM_CONDIZIONE.get(parola.strip().lower())
            if cond:
                mods.append(OrderedDict([('tipo-modificatore', 'TipoModCondizione'),
                                         ('tipo-modifica', 'Rimozione'), ('condizione', cond)]))
    m = _RE_PV_MASSIMI.search(resto)
    if m:
        mod = OrderedDict([('tipo-modificatore', 'TipoModPuntiVitaMassimi'), ('punti-vita', int(m.group(1)))])
        mpl = _RE_PV_PER_LIVELLO.search(resto)
        if mpl:
            mod['per-livello'] = int(mpl.group(1))
        mods.append(mod)

    def velocita(tipo, tipo_modifica, valore):
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModVelocita'), ('tipo', tipo),
                                 ('tipo-modifica', tipo_modifica), ('valore', valore)]))
    m = _RE_VEL_AUMENTA.search(resto)
    if m:
        v = float(m.group(1).replace(',', '.'))
        velocita('Corsa', 'somma', int(v) if v.is_integer() else v)
    elif _RE_VEL_RADDOPPIA.search(resto):
        velocita('Corsa', 'moltiplicatore', 2)
    for m in _RE_VEL_SPECIALE.finditer(resto):
        v = float(m.group(2).replace(',', '.'))
        velocita(_TIPO_VELOCITA[m.group(1).lower()], 'sovrascrittura', int(v) if v.is_integer() else v)
    for m in _RE_SENSO.finditer(resto):
        v = float(m.group(2).replace(',', '.'))
        mods.append(OrderedDict([('tipo-modificatore', 'TipoModSenso'), ('senso', OrderedDict([
            ('nome', _title_case_it(m.group(1).lower())),
            ('gittata', OrderedDict([('distanza-minima', 0), ('distanza-massima', int(v) if v.is_integer() else v),
                                     ('unità-di-misura', 'm')]))]))]))
    return mods
# "il tappeto lo afferra"; non "la presa di una creatura che lo afferra"
_RE_AFFERRA = re.compile(r'(?<!che )\b(?:lo|la|li|le)\s+afferra\b', re.IGNORECASE)
_RE_CD_FUGA = re.compile(r'\(CD\s*(\d+)\s+per\s+sfuggire\)', re.IGNORECASE)
_RE_IN_FIAMME = re.compile(r'inizia a bruciare|prende fuoco', re.IGNORECASE)
# clausola iniziale che condiziona la frase: "Se il bersaglio è una creatura
# di taglia Grande o inferiore, ...", "Finché la presa perdura, ..."
_RE_CLAUSOLA = re.compile(r'^(Se|Finché|Mentre|Quando|Fino a quando)\b([^,]{3,200}),\s*', re.IGNORECASE)
# frasi da non interpretare: controlli secondari e conseguenze complesse
_RE_FRASE_COMPLESSA = re.compile(r'altrimenti|deve superare|\bmuore\b|uscendo', re.IGNORECASE)
_RE_DURATA_TURNO = re.compile(
    r"fino (all'inizio|al termine|alla fine) del(?: (proprio|suo))? turno successivo"
    r"(?: (?:del|della|dello|dell'|di)\s*[^\s,.;]+)?", re.IGNORECASE)
_RE_DURATA_TEMPO = re.compile(r'\bper (1|un|una|\d+) (round|minut[oi]|or[ae]|giorn[oi])\b',
                              re.IGNORECASE)
_RE_DURATA_PRESA = re.compile(r'finché la presa perdura', re.IGNORECASE)
_RE_MOMENTO = re.compile(
    r"(all'inizio|alla fine|al termine) di ogni(?: (suo|proprio))? turno"
    r"(?: (?:del|della|dello|dell')\s*\S+)?", re.IGNORECASE)
_RE_VEL_RIDOTTA = re.compile(r'velocità[^.]{0,25}?ridotta di (\d+(?:,\d+)?)\s*metri', re.IGNORECASE)
_RE_VEL_ZERO = re.compile(r'velocità[^.]{0,25}?(?:ridotta a|diventa|è pari a|è) 0\b', re.IGNORECASE)
_RE_VEL_DIMEZZATA = re.compile(r'velocità[^.]{0,25}?dimezzata', re.IGNORECASE)
_RE_SPINTA = re.compile(r'\b(?:spinge|spint[oa])\b[^.]{0,60}?(\d+(?:,\d+)?)\s*metri', re.IGNORECASE)
_RE_TRASCINA = re.compile(r'\b(?:trascina|tira|attira|attirat[oa])\b([^.]{0,90})', re.IGNORECASE)
_RE_DANNO_FISSO = re.compile(r'(?<![\d(])\b(\d+)\s+dann[oi]\s+(?:da\s+)?([a-zàèéìòù]+)', re.IGNORECASE)
# fine di una componente di danno, per separare il danno dagli effetti
# successivi nella stessa frase ("7 (1d8 + 3) danni perforanti, e il
# bersaglio è avvelenato ...")
_RE_SPAN_DANNO = re.compile(
    r'(?:\d+\s*\(\d+d\d+(?:\s*[+\-−]\s*\d+)?\)|\b\d+)\s+dann[oi]\s+(?:da\s+)?[a-zàèéìòù]+(?:\s+extra)?',
    re.IGNORECASE)
# la condizione finisce prima di un'eventuale ", più 4 (1d8) danni da acido",
# componente che vale sia per il danno principale sia per l'alternativo
_RE_DANNO_ALTERNATIVO = re.compile(
    r',\s*o\s+(\d+\s*\(\d+d\d+[^)]*\)\s*danni\s+(?:da\s+)?[a-zàèéìòù]+)\s+se\s+([^.]+?)(?=,\s*più\s|\.|$)',
    re.IGNORECASE)
_RE_PIU_DANNO = re.compile(
    r'^\s*,?\s*più\s+(\d+\s*\(\d+d\d+[^)]*\)\s*danni\s+(?:da\s+)?[a-zàèéìòù]+)', re.IGNORECASE)
_RE_TS_INTERNO = re.compile(r'Tiro salvezza su\s+(\w+)\s*:\s*CD\s*(\d+)\.?', re.IGNORECASE)
_RE_MARCATORE_ESITO = re.compile(
    r'(Primo fallimento|Fallimento di 5 o più|Fallimenti successivi|Secondo fallimento|'
    r'Fallimento o successo|Fallimento|Successo)\s*:', re.IGNORECASE)


def _frasi_testo(testo):
    """Frasi di un testo (punto seguito da maiuscola)."""
    return [f.strip() for f in re.split(r'(?<=\.)\s+(?=[A-ZÀ-Ú])', testo or '') if f.strip()]


def _danni_frase(testo):
    """Componenti di danno di una frase: a dadi ("12 (2d6 + 5) danni
    contundenti") e fisse ("1 danno perforante", ElementoDanno senza dadi)."""
    danni = _parse_danno_da_testo(testo)
    for m in _RE_DANNO_FISSO.finditer(testo):
        tipo = ENUM_TIPO_DANNO.get(m.group(2).lower())
        if tipo:
            danni.append(OrderedDict([
                ('tipo-di-danno', _tipi_di_danno(tipo)),
                ('caratteristica-associata', 'Nessuna'),
                ('bonus', int(m.group(1))),
            ]))
    return danni


def _durata_da_testo(testo):
    """Durata (swagger) dalle forme "fino all'inizio del turno successivo
    del drago", "fino al termine del proprio turno successivo", "per 1
    minuto", "finché la presa perdura"; None se assente."""
    m = _RE_DURATA_TURNO.search(testo)
    if m:
        tipo = ("Fino all'inizio del turno successivo" if m.group(1).lower() == "all'inizio"
                else 'Fino alla fine del turno successivo')
        d = OrderedDict([('tipo', tipo)])
        if m.group(2):
            d['turno-di'] = 'bersaglio'
        elif re.search(r'\s(?:del|della|dello|dell\'|di)\s*\S+$', m.group(0)):
            d['turno-di'] = 'sorgente'
        d['descrizione'] = m.group(0)
        return d
    m = _RE_DURATA_TEMPO.search(testo)
    if m:
        n = 1 if m.group(1).lower() in ('un', 'una') else int(m.group(1))
        unita = m.group(2).lower()
        tipo = ('Round' if unita.startswith('round') else 'Minuti' if unita.startswith('minut')
                else 'Ore' if unita.startswith('or') else 'Giorni')
        return OrderedDict([('tipo', tipo), ('valore', n), ('descrizione', m.group(0))])
    m = _RE_DURATA_PRESA.search(testo)
    if m:
        return OrderedDict([('tipo', 'Speciale'), ('descrizione', m.group(0))])
    return None


def _momento_da_testo(testo):
    """Momento (swagger) dei danni continui; None se la frase non ne cita uno."""
    m = _RE_MOMENTO.search(testo)
    if not m:
        return None
    inizio = m.group(1).lower() == "all'inizio"
    sorgente = not m.group(2) and re.search(r"\s(?:del|della|dello|dell')\s*\S+$", m.group(0))
    return ('Inizio' if inizio else 'Fine') + ' turno ' + ('sorgente' if sorgente else 'bersaglio')


def _modificatore_condizione(cond, contesto):
    mod = OrderedDict([('tipo-modificatore', 'TipoModCondizione'),
                       ('tipo-modifica', 'Aggiunta'), ('condizione', cond)])
    if cond == 'Afferrato':
        m = _RE_CD_FUGA.search(contesto)
        if m:
            mod['cd-fuga'] = int(m.group(1))
            _conta('effetti: afferrato con CD per sfuggire')
    return mod


def _effetto_da_frase(frase, includi_danni=True, parser_danni=None, durata_default=None,
                      durata_se_assente=None, solo_bersaglio=False, solo_buff=False):
    """
    Effetto (swagger) dalle forme fisse di una frase: condizioni applicate
    (con CD per sfuggire e durata), velocità, spinta/trascinamento, danni
    continui ("all'inizio di ogni suo turno") ed extra ("danni ... extra"),
    modificatori dei buff (_modificatori_buff), con la clausola iniziale
    "Se .../Finché ..." come condizione di applicazione. None se la frase non
    contiene nessuna di queste forme.

    parser_danni: estrattore dei danni (default: forma dei blocchi dei mostri
    "12 (2d6 + 5) danni"; per gli incantesimi _danni_inc, "8d6 danni").
    durata_default: durata da usare per "per la durata dell'incantesimo" /
    "fino al termine dell'incantesimo"; durata_se_assente: durata da usare
    se la frase non ne indica una (effetti diretti di un incantesimo).
    solo_buff: tratti e privilegi, solo i benefici del proprietario
    (modificatori dei buff, velocità, danni extra come bonus ai danni); le
    condizioni inflitte e le spinte riguardano i bersagli delle sue azioni.
    """
    parser_danni = parser_danni or _danni_frase
    frase = re.sub(r'^[,;]?\s*(?:(?:e|ed)\s+)?', '', frase.strip())
    if not frase or _RE_FRASE_COMPLESSA.search(frase):
        return None
    resto, cond_app = frase, None
    m = _RE_CLAUSOLA.match(frase)
    if m:
        corpo = m.group(2)
        # "Finché la presa perdura il bersaglio è accecato e trattenuto, ...":
        # senza virgola dopo la clausola, il soggetto e le condizioni
        # applicate finiscono dentro la clausola; la si chiude al soggetto
        ms = re.search(r'\s(il bersaglio|la creatura)\s', corpo)
        if ms and ms.start() > 3 and _RE_COND_APPLICATA.search(corpo[ms.start():]):
            cond_app = (m.group(1) + corpo[:ms.start()]).strip()
            resto = frase[len(m.group(1)) + ms.start():].strip()
        else:
            cond_app = (m.group(1) + corpo).strip()
            resto = frase[m.end():]
        cond_app = cond_app[0].lower() + cond_app[1:]

    modificatori, viste = [], set()

    def aggiungi(cond):
        if cond not in viste:
            viste.add(cond)
            modificatori.append(_modificatore_condizione(cond, resto))

    for mc in ([] if solo_buff else _RE_COND_APPLICATA.finditer(resto)):
        coda = resto[mc.end():]
        if _RE_COND_ALTERNATIVA.match(coda):
            continue
        # stato, non applicazione: "e, se è invisibile, non ottiene ...",
        # "se l'attaccante è accecato", "a meno che non sia ...", "1 minuto,
        # durante il quale il bersaglio è stordito"
        prima = resto[max(0, mc.start() - 30):mc.start()].lower()
        if re.search(r'\bse\s+[^,.;]{0,25}$|\b(?:non|più)\s+$|a meno che|durante il quale', prima):
            continue
        aggiungi(_ENUM_CONDIZIONE[mc.group(1).lower()])
        while True:
            mk = _RE_COND_CATENA.match(coda)
            if not mk:
                break
            aggiungi(_ENUM_CONDIZIONE[mk.group(1).lower()])
            coda = coda[mk.end():]
    if _RE_AFFERRA.search(resto) and not solo_buff:
        aggiungi('Afferrato')
    if _RE_IN_FIAMME.search(resto) and not solo_buff:
        aggiungi('In fiamme')

    def velocita(tipo_modifica, valore):
        modificatori.append(OrderedDict([
            ('tipo-modificatore', 'TipoModVelocita'), ('tipo', 'Corsa'),
            ('tipo-modifica', tipo_modifica), ('valore', valore)]))
    # nei tratti le riduzioni di velocità riguardano il bersaglio o sono il
    # costo di un privilegio (Mira ferma), non un beneficio del proprietario
    mv = None if solo_buff else _RE_VEL_RIDOTTA.search(resto)
    if mv:
        valore = float(mv.group(1).replace(',', '.'))
        velocita('somma', -(int(valore) if valore.is_integer() else valore))
    elif not solo_buff and _RE_VEL_ZERO.search(resto):
        velocita('sovrascrittura', 0)
    elif not solo_buff and _RE_VEL_DIMEZZATA.search(resto):
        velocita('moltiplicatore', 0.5)

    movimento = None
    ms = None if solo_buff else _RE_SPINTA.search(resto)
    if ms:
        valore = float(ms.group(1).replace(',', '.'))
        movimento = OrderedDict([
            ('tipo', 'Spinta'),
            ('distanza', OrderedDict([('valore', int(valore) if valore.is_integer() else valore),
                                      ('unità-di-misura', 'm')])),
            ('verso', 'Lontano dalla sorgente')])
    elif not solo_buff:
        mt = _RE_TRASCINA.search(resto)
        if mt and 'verso di sé' in mt.group(1):
            md = re.search(r'(\d+(?:,\d+)?)\s*metri', mt.group(1))
            if md:
                valore = float(md.group(1).replace(',', '.'))
                movimento = OrderedDict([
                    ('tipo', 'Trascinamento'),
                    ('distanza', OrderedDict([('valore', int(valore) if valore.is_integer() else valore),
                                              ('unità-di-misura', 'm')])),
                    ('verso', 'Verso la sorgente')])
    if movimento:
        _conta('effetti: movimento forzato')

    buff = _modificatori_buff(resto, solo_bersaglio)
    if buff:
        modificatori += buff
        _conta('effetti: modificatori di buff')

    danni, momento = [], None
    if includi_danni:
        d = parser_danni(resto)
        if d:
            momento = None if solo_buff else _momento_da_testo(resto)
            extra = re.search(r'\b(?:extra|aggiuntiv[oi])\b', resto)
            if momento:
                danni = d
                _conta('effetti: danni continui')
            elif extra and durata_se_assente is not None and not re.search(r'\ba (?:sua )?scelta\b', resto):
                # effetto diretto di un incantesimo ("i suoi attacchi con le
                # armi infliggono 1d4 danni radiosi extra"): bonus ai danni
                for dn in d:
                    mod = OrderedDict([('tipo-modificatore', 'TipoModDanno'),
                                       ('valore', OrderedDict([('numero-di-dadi', dn['numero-di-dadi']),
                                                               ('tipo-di-dado', dn['tipo-di-dado'])])),
                                       ('tipo-di-danno', dn['tipo-di-danno'])])
                    if re.search(r'\barm[ai]\b', resto, re.I):
                        mod['si-applica-a'] = 'Arma'
                    modificatori.append(mod)
                _conta('effetti: danni extra come bonus ai danni')
            elif extra and not solo_buff:
                danni = d
                _conta('effetti: danni extra condizionali')

    if not (modificatori or danni or movimento):
        return None
    ef = OrderedDict([('tipo-elemento', 'effetto'), ('descrizione', frase)])
    if cond_app:
        ef['condizione-applicazione'] = cond_app
    durata = None
    if modificatori:
        durata = _durata_da_testo(resto)
        if not durata and durata_default and _RE_INC_DURATA_INCANTESIMO.search(resto):
            durata = durata_default
        if not durata and durata_se_assente and durata_se_assente.get('tipo') != 'Istantanea':
            durata = durata_se_assente
    if durata:
        ef['durata'] = durata
    if momento:
        ef['momento'] = momento
    if danni:
        ef['danni'] = danni
    if movimento:
        ef['movimento-forzato'] = movimento
    if modificatori:
        ef['modificatori'] = modificatori
    return ef


def _esito_tiro_salvezza(testo):
    """effetto[] di un esito di tiro salvezza: danni immediati della prima
    frase (ElementoDanno) + un Effetto per ogni frase con forme fisse."""
    frasi = _frasi_testo(testo)
    effetti = []
    for i, f in enumerate(frasi):
        immediati = i == 0 and not _RE_MOMENTO.search(f)
        if immediati:
            effetti += _danni_frase(f)
        ef = _effetto_da_frase(f, includi_danni=not immediati)
        if ef:
            effetti.append(ef)
    return effetti


def _ripetizione_tiro_salvezza(testo):
    """RipetizioneTiroSalvezza (swagger) se l'esito dice che il bersaglio
    ripete il tiro salvezza; None altrimenti."""
    # anche la forma degli incantesimi: "effettua un altro tiro salvezza su
    # Costituzione al termine di ogni suo turno", "effettua un tiro salvezza
    # su Saggezza alla fine di ogni suo turno"
    frase = next((f for f in _frasi_testo(testo) if re.search(
        r'ripete il tiro salvezza|altro tiro salvezza|'
        r'tiro salvezza su \w+ (?:alla fine|al termine) di ogni suo turno', f, re.I)), None)
    if not frase:
        return None
    if re.search(r"(alla fine|al termine) di ogni (suo|proprio) turno|"
                 r"(alla fine|al termine) del (suo|proprio) turno successivo", frase, re.I):
        momento = 'Fine turno bersaglio'
    elif re.search(r'ogni volta che subisce danni', frase, re.I):
        momento = 'Quando subisce danni'
    else:
        momento = 'Altro'
    _conta('effetti: tiro salvezza ripetuto')
    return OrderedDict([('momento', momento), ('descrizione', frase)])


def _tiro_salvezza_effetto(testo, caratteristica, cd):
    """TiroSalvezzaEffetto dal testo con gli esiti "Fallimento: ...
    Successo: ..." (anche "Primo fallimento:", "Fallimento di 5 o più:")."""
    marcatori = list(_RE_MARCATORE_ESITO.finditer(testo))
    segmenti = OrderedDict()
    for i, m in enumerate(marcatori):
        fine = marcatori[i + 1].start() if i + 1 < len(marcatori) else len(testo)
        segmenti.setdefault(m.group(1).lower(), testo[m.end():fine].strip())
    # descrizione del fallimento: dal primo esito di fallimento fino a
    # "Successo:" (comprende "Secondo fallimento:" ecc.); successo fino in fondo
    inizio_fall = next((m for m in marcatori if 'fallim' in m.group(1).lower()
                        and m.group(1).lower() != 'fallimento o successo'), None)
    m_succ = next((m for m in marcatori if m.group(1).lower() == 'successo'), None)
    fall_descr = (testo[inizio_fall.end():m_succ.start() if m_succ and m_succ.start() > inizio_fall.end()
                        else len(testo)].strip() if inizio_fall else None)
    succ_descr = testo[m_succ.end():].strip() if m_succ else None
    fall_primo = segmenti.get('fallimento') or segmenti.get('primo fallimento') or ''
    succ_primo = segmenti.get('successo') or ''

    tse = OrderedDict([('tiro-salvezza', caratteristica), ('classe-difficoltà', cd)])
    if m_succ:
        if re.search(r'dimezzat|\bmetà\b', succ_primo, re.I):
            tse['danni-al-successo'] = 'Metà'
            _conta('mostri: danni dimezzati al successo')
        elif not _danni_frase(succ_primo):
            tse['danni-al-successo'] = 'Nessuno'
    ripetizione = _ripetizione_tiro_salvezza(fall_descr or '')
    if ripetizione:
        tse['ripetizione'] = ripetizione
    tse['fallimento'] = OrderedDict([('descrizione', fall_descr),
                                     ('effetto', _esito_tiro_salvezza(fall_primo))])
    tse['successo'] = OrderedDict([('descrizione', succ_descr),
                                   ('effetto', _esito_tiro_salvezza(succ_primo))])
    return tse


def _dividi_colpito(corpo):
    """
    Divide il testo dopo "Colpito:" in (danni principali, danno alternativo,
    testo degli effetti). Il danno principale è nella prima frase; il danno
    alternativo è la forma ", o 11 (2d8 + 2) danni necrotici se l'orda è
    sanguinante"; tutto ciò che segue l'ultima componente di danno della
    prima frase, più le frasi successive, sono gli effetti al colpo.
    """
    corpo = re.split(r'Colpito o mancato:', corpo)[0].strip()
    frasi = _frasi_testo(corpo)
    if not frasi:
        return [], None, ''
    prima, altre = frasi[0], frasi[1:]
    alternativo = None
    m_alt = _RE_DANNO_ALTERNATIVO.search(prima)
    if m_alt:
        danni_alt = _danni_frase(m_alt.group(1))
        if danni_alt:
            # componenti "più N (XdY) danni ..." dopo la condizione: valgono
            # anche per l'alternativo, che sostituisce l'intero effetto-attacco
            coda_alt = prima[m_alt.end():]
            m_piu = _RE_PIU_DANNO.match(coda_alt)
            while m_piu:
                danni_alt += _danni_frase(m_piu.group(1))
                coda_alt = coda_alt[m_piu.end():]
                m_piu = _RE_PIU_DANNO.match(coda_alt)
            alternativo = OrderedDict([('danno', danni_alt),
                                       ('condizione', 'se ' + m_alt.group(2).strip().rstrip('.'))])
            _conta('mostri: danno alternativo')
            prima = prima[:m_alt.start()] + prima[m_alt.end():]
    spans = list(_RE_SPAN_DANNO.finditer(prima))
    if spans:
        fine = spans[-1].end()
        principale, coda = prima[:fine], prima[fine:]
    else:
        principale, coda = '', prima
    coda = coda.strip().rstrip('.').strip()
    effetti = ' '.join(([coda + '.'] if coda else []) + altre)
    return _danni_frase(principale), alternativo, effetti


def _effetti_al_colpo(testo):
    """effetti-al-colpo (swagger): Effetto per le frasi con forme fisse e
    TiroSalvezzaEffetto per il tiro salvezza interno ("Se il bersaglio è una
    creatura, subisce il seguente effetto. Tiro salvezza su Costituzione:
    CD 12. Fallimento: ...")."""
    out = []
    m_ts = _RE_TS_INTERNO.search(testo)
    prima_ts = testo[:m_ts.start()] if m_ts else testo
    for f in _frasi_testo(prima_ts):
        if re.search(r'il seguente (effetto|tiro salvezza)', f):
            continue
        ef = _effetto_da_frase(f, solo_bersaglio=True)
        if ef:
            out.append(ef)
    if m_ts:
        car = _CAR_ABBR.get(m_ts.group(1).lower())
        if car:
            out.append(_tiro_salvezza_effetto(testo[m_ts.end():], car, int(m_ts.group(2))))
            _conta('mostri: tiro salvezza al colpo')
    if out:
        _conta('mostri: attacchi con effetti al colpo')
    return out


_NUMERI_MULTIATTACCO = {'un': 1, 'uno': 1, 'una': 1, 'due': 2, 'tre': 3, 'quattro': 4,
                  'cinque': 5, 'sei': 6}
_RE_SLOT_QUALSIASI = re.compile(
    r'(\w+)\s+(?:altri\s+)?attacc(?:hi|o),?\s+(?:usando|utilizzando)\s+(.+?)\s+in qualsiasi combinazione',
    re.IGNORECASE)
_RE_SLOT_ATTACCHI = re.compile(
    r'(\w+)\s+(?:altri\s+)?attacc(?:hi|o)\s+(?:con\s+)?([A-ZÀ-Ú].*?)'
    r'(?=,|\s+e\s+(?:un|uno|una|due|tre|quattro|cinque|sei|usa|utilizza|può|altri)\b|\s+ed\s+|$)')
# "usa Scagliare, Colpo del fulmine o Inghiottire": l'elenco può contenere
# virgole, lo slot finisce solo a " e "/" ed " o a fine testo
_RE_SLOT_USA = re.compile(
    r'(?:(può)\s+)?(?:usa|utilizza|usare|utilizzare)\s+([A-ZÀ-Ú].*?)(?:\s+(due|tre)\s+volte)?'
    r'(?=\s+e\s+|\s+ed\s+|$)')


def _nome_in_elenco(nome, nomi_id):
    """Nome di un attacco/azione del mostro (anche senza il qualificatore tra
    parentesi, es. "Morso (solo in forma di lupo o ibrida)" → "Morso")."""
    chiave = nome.strip().lower()
    for n in nomi_id:
        if n.lower() == chiave or re.sub(r'\s*\(.*\)\s*$', '', n).lower() == chiave:
            return n
    return None


def _opzioni_slot(testo, nomi_id):
    """Nomi alternativi di uno slot ("Spada corta o Balestra leggera",
    "Morso, Artiglio o Arpione"); None se uno non è un attacco/azione noto."""
    testo = re.sub(r'\s+per lanciare .*$', '', testo.strip())
    nomi = []
    for pezzo in re.split(r',\s*|\s+o\s+|\s+e\s+', testo):
        if not pezzo.strip():
            continue
        n = _nome_in_elenco(pezzo, nomi_id)
        if not n:
            return None
        nomi.append(n)
    return nomi or None


def _combinazioni_slot(numero, opzioni, facoltativo=False):
    """Multiinsiemi possibili di uno slot: numero attacchi tra le opzioni."""
    from itertools import combinations_with_replacement
    out = []
    for scelta in combinations_with_replacement(opzioni, numero):
        c = OrderedDict()
        for n in scelta:
            c[n] = c.get(n, 0) + 1
        out.append(c)
    if facoltativo:
        out.insert(0, OrderedDict())
    return out


def _parse_multiattacco(testo, nomi_id):
    """
    Multiattacco (swagger) dal testo dell'azione: combinazioni alternative di
    attacchi/azioni e sostituzioni ("Può sostituire un attacco con un
    utilizzo di Soffio"). "N attacchi, usando A o B in qualsiasi
    combinazione" è espanso in tutte le combinazioni possibili. None se una
    parte del testo non è riconosciuta (es. "un numero di attacchi pari
    a..."): nessuna composizione inventata.
    """
    t = re.sub(r'\s+', ' ', testo or '').strip()
    m = re.search(r'\beffettua\b\s*(.*)$', t)
    if not m:
        return None
    corpo = m.group(1)
    principale, _, sost_testo = corpo.partition('Può sostituire')
    principale = re.sub(r',?\s*se disponibil[ei]', '', principale).strip().rstrip('.').strip()
    if re.search(r'numero di|pari a|uguale', principale):
        return None
    alternative = re.split(r',\s*o\s+(?:effettua\s+)?|\s+oppure\s+', principale)
    combinazioni = []
    for alt in alternative:
        alt = re.sub(r'\s+se ha usato .*$', '', alt).strip()
        slot, consumato = [], []
        for rx, tipo in ((_RE_SLOT_QUALSIASI, 'qualsiasi'), (_RE_SLOT_ATTACCHI, 'attacchi'),
                         (_RE_SLOT_USA, 'usa')):
            for ms in rx.finditer(alt):
                if any(a <= ms.start() < b for a, b in consumato):
                    continue
                if tipo == 'usa':
                    opz = _opzioni_slot(ms.group(2), nomi_id)
                    numero = _NUMERI_MULTIATTACCO.get((ms.group(3) or 'un').lower(), 1)
                    facoltativo = bool(ms.group(1))
                else:
                    numero = _NUMERI_MULTIATTACCO.get(ms.group(1).lower())
                    opz = _opzioni_slot(ms.group(2), nomi_id)
                    facoltativo = False
                if not numero or not opz:
                    return None
                slot.append((ms.start(), _combinazioni_slot(numero, opz, facoltativo)))
                consumato.append((ms.start(), ms.end()))
        # tutto il testo dell'alternativa deve essere coperto dagli slot
        coperto = alt
        for a, b in sorted(consumato, reverse=True):
            coperto = coperto[:a] + coperto[b:]
        if not slot or re.sub(r'[\s,]|\b(e|ed|effettua|altri)\b', '', coperto):
            return None
        parziali = [OrderedDict()]
        for _, scelte in sorted(slot, key=lambda s: s[0]):
            nuovi = []
            for p in parziali:
                for s in scelte:
                    c = OrderedDict(p)
                    for n, k in s.items():
                        c[n] = c.get(n, 0) + k
                    nuovi.append(c)
            parziali = nuovi
        for c in parziali:
            if c and c not in combinazioni:
                combinazioni.append(c)
    if not combinazioni or len(combinazioni) > 12:
        return None

    def elemento(nome, numero):
        return OrderedDict([('nome', nome), ('id-attacco', nomi_id[nome]), ('numero', numero)])

    out = OrderedDict([('combinazioni', [OrderedDict([('attacchi', [elemento(n, k) for n, k in c.items()])])
                                         for c in combinazioni])])
    if sost_testo:
        ms = re.match(r"\s*(?:un|due|qualsiasi) attacc[oh]i?|\s*l'attacco ([^,]+?)\s+(?=con\b)",
                      sost_testo)
        mc = re.search(r'\bcon (?:un utilizzo di|un attacco)\s+(.+?)(?:,\s*se disponibile)?\.?\s*$',
                       sost_testo)
        if ms and mc:
            sostituito = ms.group(1)
            sostituti = []
            for pezzo in re.split(r'\s+o\s+(?=\(B\))', mc.group(1)):
                pezzo = re.sub(r'^\([AB]\)\s*', '', pezzo.strip())
                pezzo = re.sub(r'\s+per lanciare .*$', '', pezzo)
                n = _nome_in_elenco(pezzo, nomi_id)
                if not n:
                    sostituti = None
                    break
                sostituti.append(n)
            if sostituti:
                out['sostituzioni'] = []
                for n in sostituti:
                    s = OrderedDict()
                    if sostituito:
                        nome_sost = _nome_in_elenco(sostituito, nomi_id)
                        s['sostituito'] = nome_sost or sostituito
                    s['sostituto'] = elemento(n, 1)
                    out['sostituzioni'].append(s)
            else:
                _conta('mostri: multiattacco, sostituzione non riconosciuta')
        else:
            _conta('mostri: multiattacco, sostituzione non riconosciuta')
    _conta('mostri: multiattacco strutturato')
    return out


def _attacco_riga_a_swagger(riga):
    """Converte una riga mostri_attacchi (snake_case, colonne SQL, come
    prodotta da _parse_attacco_mostro) nella forma Attacco dello swagger
    (kebab-case, gittata annidata), per l'uso embedded in azione-leggendaria.
    """
    out = OrderedDict([
        ('tipo-elemento', 'attacco'),
        ('nome', riga.get('nome')),
        ('descrizione', riga.get('descrizione')),
        ('tipo', riga.get('tipo')),
        ('tipo-di-azione', riga.get('tipo_di_azione')),
        ('colpisce-automaticamente', riga.get('colpisce_automaticamente')),
        ('ha-portata', riga.get('ha_portata')),
        ('tipo-competenza', riga.get('tipo_competenza')),
        ('bonus', riga.get('bonus')),
    ])
    if riga.get('gittata_min') is not None or riga.get('gittata_max') is not None:
        out['gittata'] = OrderedDict([
            ('distanza-minima', riga.get('gittata_min')),
            ('distanza-massima', riga.get('gittata_max')),
            ('unità-di-misura', riga.get('unita_misura') or 'm'),
        ])
    out['forma-area-effetto'] = riga.get('forma_area_effetto')
    out['dimensione-area-effetto'] = riga.get('dimensione_area_effetto')
    out['caratteristica-associata'] = riga.get('caratteristica_associata')
    out['effetto-attacco'] = riga.get('effetto_attacco')
    out['portata'] = riga.get('portata')
    out['consumo-risorsa'] = riga.get('consumo_risorsa')
    out['effetti-al-colpo'] = riga.get('effetti_al_colpo') or None
    out['danno-alternativo'] = riga.get('danno_alternativo')
    return out


def _parse_azioni_leggendarie(al):
    """
    Rende le azioni leggendarie conformi allo swagger aggiornato:
    {utilizzo:[{numero-utilizzi, situazione}, ...], descrizione, elenco-azioni}.
    "Utilizzi ...: 3 (4 nella tana)" → [{3, null}, {4, "nella tana"}].
    """
    if not al or not isinstance(al, dict):
        return None
    descr = al.get('descrizione') or ''
    # utilizzo: valore base + eventuale variante tra parentesi
    utilizzo = []
    m = re.search(r':\s*(\d+)\s*(?:\((\d+)\s*([^)]+)\))?', descr)
    if m:
        utilizzo.append(OrderedDict([
            ('numero-utilizzi', int(m.group(1))),
            ('situazione', None),
        ]))
        if m.group(2):
            utilizzo.append(OrderedDict([
                ('numero-utilizzi', int(m.group(2))),
                ('situazione', m.group(3).strip()),
            ]))
    elenco = []
    azioni_src = al.get('azioni') or al.get('elenco-azioni') or []
    for i, a in enumerate(azioni_src):
        if isinstance(a, dict):
            testo = a.get('testo') or a.get('descrizione')
            nome = a.get('nome')
            # classifica come ATTACCO (riuso della stessa logica delle azioni
            # normali) o AZIONE generica, per popolare correttamente il
            # discriminatore 'tipo-elemento' del oneOf dello swagger — evita
            # l'ambiguità "matches more than one oneOf schemas".
            if _e_attacco(testo):
                payload = _attacco_riga_a_swagger(
                    _parse_attacco_mostro(nome, testo, 'al', i))
            else:
                payload = OrderedDict([
                    ('tipo-elemento', 'azione'),
                    ('nome', nome),
                    ('descrizione', testo),
                    ('tipo-azione', a.get('tipo-azione') or 'Azione'),
                ])
            elenco.append(OrderedDict([
                ('id', slugify(a.get('nome', f'al{i}'))),
                ('azione-leggendaria', [payload]),
            ]))
    return OrderedDict([
        ('utilizzo', utilizzo),
        ('descrizione', descr),
        ('elenco-azioni', elenco),
    ])


def _parse_punti_esperienza(testo):
    """
    "5.900, o 7.200 nella tana" → [{valore:5900, situazione:None},
                                    {valore:7200, situazione:'nella tana'}]
    "1.100" → [{valore:1100, situazione:None}]
    Restituisce lista di righe per mostri_punti_esperienza.
    """
    if not testo:
        return []
    righe = []
    # separa le varianti su ", o "
    for parte in re.split(r',\s*o\s+', str(testo)):
        parte = parte.strip()
        if not parte:
            continue
        m = re.match(r'([\d.]+)\s*(.*)$', parte)
        if m:
            try:
                valore = int(m.group(1).replace('.', ''))
            except ValueError:
                continue
            situazione = m.group(2).strip() or None
            righe.append({'valore': valore, 'situazione': situazione})
    return righe


def _grado_sfida(gs):
    """
    Grado sfida → numero: '1/8' → 0.125, '1/4' → 0.25, '1/2' → 0.5, '17' →
    17. Prima le frazioni diventavano tutte 0, indistinguibili dal grado
    sfida 0 (108 mostri). Assente o non numerico (schede delle creature
    evocate, es. "nessuno") → None: non è un grado sfida 0.
    """
    if gs is None:
        return None
    if isinstance(gs, (int, float)):
        return gs
    s = str(gs).strip()
    m = re.match(r'(\d+)\s*/\s*(\d+)', s)
    if m and int(m.group(2)):
        return int(m.group(1)) / int(m.group(2))
    m = re.match(r'\d+', s)
    return int(m.group()) if m else None


def _punti_ferita(e):
    """
    (punti_ferita, punti_ferita_formula). Il sorgente ha 'punti-ferita'
    (intero, oppure testo per le schede-modello: "metà dei PF massimi del suo
    invocatore") e 'punti-ferita-formula' ("7d10 + 14"). Il testo
    descrittivo finisce nella formula, il valore resta NULL: nessun numero
    inventato.
    """
    pf = e.get('punti-ferita')
    formula = e.get('punti-ferita-formula') or None
    if isinstance(pf, int):
        return pf, formula
    if isinstance(pf, str):
        s = pf.strip()
        if re.fullmatch(r'\d+', s):
            return int(s), formula
        return None, formula or (s or None)
    return None, formula


# plurali dell'equipaggiamento dei mostri ("giavellotti (6)") → nome di
# catalogo al singolare. Solo i casi reali del sorgente.
_SINGOLARI_EQUIPAGGIAMENTO = {
    'giavellotti': 'Giavellotto', 'pugnali': 'Pugnale', 'lance': 'Lancia',
    'asce': 'Ascia', 'martelli leggeri': 'Martello leggero',
}


def _equipaggiamento_mostro(testo, nomi_oggetti):
    """
    "armatura di cuoio borchiato, balestra leggera, giavellotti (6)" →
    [{id-oggetto, nome, quantità}]. id-oggetto è valorizzato solo se il nome
    (al singolare) corrisponde esattamente a una voce del catalogo; altrimenti
    resta assente e il nome originale viene conservato.
    """
    if not testo:
        return None
    voci = []
    for pezzo in re.split(r',\s*|\s+e\s+', str(testo)):
        nome = pezzo.strip().rstrip('.')
        if not nome:
            continue
        quantita = 1
        m = re.match(r'^(.*?)\s*\((\d+)\)$', nome)
        if m:
            nome, quantita = m.group(1).strip(), int(m.group(2))
        m = re.match(r'^(\d+)\s+(.*)$', nome)
        if m:
            quantita, nome = int(m.group(1)), m.group(2).strip()
        base = _SINGOLARI_EQUIPAGGIAMENTO.get(nome.lower(), nome)
        voce = OrderedDict()
        if base.lower() in nomi_oggetti:
            voce['id-oggetto'] = make_id(nomi_oggetti[base.lower()])
        voce['nome'] = nome
        voce['quantità'] = quantita
        voci.append(voce)
    return voci or None


# nomi dei cataloghi oggetti/incantesimi (minuscolo → nome), impostati da
# prepara_contesto() prima dei mapper: servono a risolvere gli id per nome
# (equipaggiamento dei mostri, incantesimi dei lignaggi).
_NOMI_OGGETTI = {}
_NOMI_INCANTESIMI = {}


# ---- Armi/Armature mondane (tabelle specializzate) ------------------------
#
# Popolano armi/armi_danno/armi_proprieta/armi_azioni e armature SOLO per le
# istanze mondane (non magiche): sono le uniche con dati meccanici
# strutturati (categoria-arma/danni/proprietà/peso/costo, classe-armatura).
# Le armi/armature magiche restano rappresentate solo in oggetti +
# proprieta_magiche_oggetto/effetti_magici_oggetto, come già avveniva.

ENUM_CATEGORIA_ARMA = {
    'armi da mischia semplici': ('Semplice', 'Melee'),
    'armi da mischia da guerra': ('Marziale', 'Melee'),
    'armi a distanza semplici': ('Semplice', 'Distanza'),
    'armi a distanza da guerra': ('Marziale', 'Distanza'),
}

ENUM_CATEGORIA_ARMATURA = {
    'leggera': 'Leggera', 'media': 'Media', 'pesante': 'Pesante',
    'scudo': 'Scudo',
}

# tipo-di-danno: testo libero (spesso plurale, es. "taglienti") → enum
# swagger ElencoTipoDanno (singolare, Title Case). Condiviso da
# _parse_danno_arma (armi) e _parse_danno_da_testo (attacchi dei mostri).
ENUM_TIPO_DANNO = {
    'acido': 'Acido',
    'contundente': 'Contundente', 'contundenti': 'Contundente',
    # termini della tabella "Tipi di danno" dell'SRD ("Freddo", "Tagliente");
    # l'enum usava "Ghiaccio"/"Tagliante", corretto in swagger e Go
    'freddo': 'Freddo', 'ghiaccio': 'Freddo',
    'fuoco': 'Fuoco',
    'forza': 'Forza',
    'fulmine': 'Fulmine',
    'necrotico': 'Necrotico', 'necrotici': 'Necrotico',
    'perforante': 'Perforante', 'perforanti': 'Perforante',
    'psichico': 'Psichico', 'psichici': 'Psichico',
    'radioso': 'Radioso', 'radiosi': 'Radioso',
    'tagliente': 'Tagliente', 'taglienti': 'Tagliente',
    'tuono': 'Tuono',
    'veleno': 'Veleno',
}

_RE_DANNO_ARMA = re.compile(r'^(\d+)d(\d+)\s+([a-zàèéìòù]+)$', re.IGNORECASE)


def _parse_danno_arma(testo):
    """
    "1d6 taglienti" → (1, 'd6', 'Tagliente').
    Restituisce None se il danno non è a dadi (es. "1 perforante" della
    Cerbottana: danno fisso, gestito da _map_arma_mondana come solo bonus).
    """
    if not testo:
        return None
    m = _RE_DANNO_ARMA.match(str(testo).strip())
    if not m:
        return None
    tipo = ENUM_TIPO_DANNO.get(m.group(3).lower())
    if not tipo:
        return None
    return int(m.group(1)), f'd{m.group(2)}', tipo


def _norm_caratteristica_associata(testo):
    """"Forza" → "Forza". "Destrezza o Forza" (armi Accurata) resta testo
    libero: lo schema Danno non prevede una scelta tra due caratteristiche,
    e forzarne una sola falserebbe la regola (vedi README)."""
    if not testo:
        return None
    car = ENUM_CARATTERISTICA.get(str(testo).strip().lower())
    return car if car else str(testo).strip()


_RE_PESO = re.compile(r'([\d.,]+)\s*(\S+)')


def _parse_peso(testo):
    """ "1,5 kg" → (1.5, 'kg'). None se assente/illeggibile (es. '�')."""
    if not testo:
        return None
    m = _RE_PESO.match(str(testo).strip())
    if not m:
        return None
    try:
        valore = float(m.group(1).replace(',', '.'))
    except ValueError:
        return None
    return valore, m.group(2)


# conversione in monete d'oro equivalenti (standard SRD)
_CONV_MONETA_ORO = {'mo': 1.0, 'ma': 0.1, 'mr': 0.01, 'mp': 10.0}
_RE_COSTO = re.compile(r'([\d.,]+)\s*(mo|ma|mr|mp)\b', re.IGNORECASE)


def _parse_costo(testo):
    """
    "5 mo" → (5, 'mo', 5.0). "1 ma" → (1, 'ma', 0.1).
    "1.500 mo" → (1500, 'mo', 1500.0) — notazione italiana, '.' separatore
    delle migliaia, ',' separatore decimale (l'opposto di _parse_peso).
    None se assente.
    """
    if not testo:
        return None
    m = _RE_COSTO.match(str(testo).strip())
    if not m:
        return None
    try:
        quantita = int(float(m.group(1).replace('.', '').replace(',', '.')))
    except ValueError:
        return None
    moneta = m.group(2).lower()
    return quantita, moneta, quantita * _CONV_MONETA_ORO.get(moneta, 1.0)


def _parse_proprieta_arma(testo):
    """
    "Lancio (gittata 6/18), leggera" →
      [{'nome': 'Da Lancio', 'descrizione': 'Lancio (gittata 6/18)'},
       {'nome': 'Leggera', 'descrizione': None}]
    Ogni frammento separato da virgola è ricondotto al NomeProprietaArma
    corrispondente (case-insensitive); frammenti non riconosciuti (es. '�',
    testo illeggibile del PDF) sono scartati. Le virgole dentro le parentesi
    sono decimali ("gittata 7,5/30"), non separano.
    """
    if not testo:
        return []
    out = []
    for pezzo in re.split(r',(?![^()]*\))', str(testo)):
        p = pezzo.strip()
        if not p:
            continue
        pl = p.lower()
        if pl.startswith('lancio'):
            out.append({'nome': 'Da Lancio', 'descrizione': p})
        elif pl.startswith('munizioni'):
            out.append({'nome': 'Munizioni', 'descrizione': p})
        elif pl.startswith('versatile'):
            out.append({'nome': 'Versatile', 'descrizione': p})
        elif pl.startswith('due mani'):
            out.append({'nome': 'Due Mani',
                        'descrizione': p if '(' in p else None})
        elif pl.startswith('portata'):
            out.append({'nome': 'Portata Superiore', 'descrizione': None})
        elif pl.startswith('accurata'):
            out.append({'nome': 'Accurata', 'descrizione': None})
        elif pl.startswith('leggera'):
            out.append({'nome': 'Leggera', 'descrizione': None})
        elif pl.startswith('pesante'):
            out.append({'nome': 'Pesante', 'descrizione': None})
        elif pl.startswith('ricarica'):
            out.append({'nome': 'Ricarica', 'descrizione': None})
        # altrimenti: frammento non riconosciuto (es. testo garbled) -> scartato
    return out


def _map_arma_mondana(e, oid):
    """Costruisce armi + armi_danno + armi_proprieta + armi_azioni per
    un'arma mondana (non magica, riconosciuta da 'categoria-arma' presente).
    """
    categoria, tipo = ENUM_CATEGORIA_ARMA.get(
        (e.get('categoria-arma') or '').strip().lower(), ('Semplice', 'Melee'))
    attacchi = e.get('attacchi') or []
    mani_occupate = (attacchi[0].get('mani') if attacchi else None) or 1
    peso = _parse_peso(e.get('peso'))
    costo = _parse_costo(e.get('costo'))

    riga = OrderedDict([
        ('id', oid),
        ('categoria', categoria),
        ('tipo', tipo),
        ('mani_occupate', mani_occupate),
        ('peso_valore', peso[0] if peso else None),
        ('peso_unita', peso[1] if peso else None),
        ('id_maestria', make_id(e['maestria']) if e.get('maestria') else None),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
    ])
    out = {'armi': [riga]}

    danno = _parse_danno_arma(e.get('danni'))
    # danno fisso senza dadi ("1 perforante" della Cerbottana): solo bonus
    bonus_fisso = None
    m_fisso = re.fullmatch(r'(\d+)\s+([a-zà-ù]+)', str(e.get('danni') or '').strip())
    if not danno and m_fisso and ENUM_TIPO_DANNO.get(m_fisso.group(2).lower()):
        danno = (None, None, ENUM_TIPO_DANNO[m_fisso.group(2).lower()])
        bonus_fisso = int(m_fisso.group(1))
    if danno:
        n_dadi, dado, tipo_danno = danno
        caratteristica = _norm_caratteristica_associata(
            attacchi[0].get('caratteristica')) if attacchi else None
        out['armi_danno'] = [OrderedDict([
            ('id', _id_figlia(oid, 'danno', 0)),
            ('id_arma', oid),
            ('tipo_danno', tipo_danno),
            ('numero_dadi', n_dadi),
            ('tipo_dado', dado),
            ('caratteristica_associata', caratteristica),
            ('bonus', bonus_fisso),
        ])]

    proprieta = _parse_proprieta_arma(e.get('proprietà'))
    if proprieta:
        out['armi_proprieta'] = [
            OrderedDict([
                ('id', _id_figlia(oid, 'prop', i)),
                ('id_arma', oid),
                ('nome_proprieta', p['nome']),
                ('descrizione', p['descrizione']),
            ]) for i, p in enumerate(proprieta)
        ]

    # profili d'attacco alternativi (es. Versatile impugnata a due mani):
    # attacchi[0] è già confluito in armi_danno, attacchi[1:] diventano
    # righe armi_azioni con l'Attacco alternativo incorporato.
    righe_azioni = []
    for i, a in enumerate(attacchi[1:], start=1):
        d = _parse_danno_arma(a.get('danno'))
        if not d:
            continue
        n_dadi, dado, tipo_danno = d
        attacco_json = OrderedDict([
            ('tipo-elemento', 'attacco'),
            ('nome', e['nome']),
            ('tipo', tipo),
            ('effetto-attacco', [OrderedDict([
                ('tipo-di-danno', _tipi_di_danno(tipo_danno)),
                ('numero-di-dadi', n_dadi),
                ('tipo-di-dado', dado),
                ('caratteristica-associata',
                 _norm_caratteristica_associata(a.get('caratteristica'))
                 or 'Nessuna'),
            ])]),
        ])
        righe_azioni.append(OrderedDict([
            ('id', _id_figlia(oid, 'az', i)),
            ('id_arma', oid),
            ('proprieta_arma', 'Versatile'),
            ('attacco_json', attacco_json),
        ]))
    if righe_azioni:
        out['armi_azioni'] = righe_azioni

    return out


_RE_CA_BASE = re.compile(r'^(\d+)')
_RE_CA_CARATTERISTICA = re.compile(r'modificatore di (\w+)', re.IGNORECASE)


def _parse_classe_armatura(testo):
    """
    "11 + modificatore di Des" → (11, 'Destrezza')
    "12 + modificatore di Des (max 2)" → (12, 'Destrezza') — il tetto
      "(max 2)" non è rappresentabile nello schema attuale (nessuna colonna
      dedicata): resta un limite noto, vedi README.
    "14" → (14, None)
    "+2" (Scudo) → (2, None) — per lo Scudo il valore è un bonus additivo
      alla CA, non una CA assoluta come per le altre categorie: lo schema
      non distingue i due casi, resta un limite noto, vedi README.
    """
    if not testo:
        return None
    t = str(testo).strip()
    m = _RE_CA_BASE.match(t.lstrip('+'))
    if not m:
        return None
    m_car = _RE_CA_CARATTERISTICA.search(t)
    bonus_car = (_norm_caratteristica_associata(m_car.group(1))
                 if m_car else None)
    return int(m.group(1)), bonus_car


def _parse_forza_richiesta(testo):
    """"For 13" → 13. None se assente."""
    if not testo:
        return None
    m = re.search(r'(\d+)', str(testo))
    return int(m.group(1)) if m else None


def _map_armatura_mondana(e, oid):
    """Costruisce armature per un'armatura mondana ('tipo-oggetto':
    'Armatura (non magica)', categoria intrinsecamente non magica)."""
    categoria = norm_enum(e.get('categoria'), ENUM_CATEGORIA_ARMATURA,
                          'Leggera')
    ca = _parse_classe_armatura(e.get('classe-armatura'))
    peso = _parse_peso(e.get('peso'))
    costo = _parse_costo(e.get('costo'))
    riga = OrderedDict([
        ('id', oid),
        ('categoria', categoria),
        ('mani_occupate', 1 if categoria == 'Scudo' else 0),
        ('ca_valore', ca[0] if ca else 10),
        ('ca_bonus_caratteristica', ca[1] if ca else None),
        ('ca_forza_richiesta', _parse_forza_richiesta(e.get('forza-richiesta'))),
        ('ca_svantaggio_stealth', bool(e.get('furtività'))),
        ('peso_valore', peso[0] if peso else None),
        ('peso_unita', peso[1] if peso else None),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
    ])
    return {'armature': [riga]}


# ---- Utensili mondani ------------------------------------------------------

_RE_UTILIZZO_CD = re.compile(r'([^()]+?)\(CD\s*(\d+)\)')


def _parse_utilizzi_utensile(testo):
    """
    "identificare una sostanza (CD 15) o appiccare il fuoco (CD 15)" ->
    [{'descrizione': 'identificare una sostanza', 'classe_difficolta': 15},
     {'descrizione': 'appiccare il fuoco', 'classe_difficolta': 15}]
    Il pattern "(CD n)" ignora automaticamente il testo residuo di
    interruzione di pagina del PDF (es. "System Reference Document...")
    che non lo rispetta, presente su "Strumenti da navigatore".
    """
    if not testo:
        return []
    out = []
    for m in _RE_UTILIZZO_CD.finditer(testo):
        desc = re.sub(r'^\s*o\s+', '', m.group(1).strip()).strip()
        if desc:
            out.append({'descrizione': desc, 'classe_difficolta': int(m.group(2))})
    return out


def _map_utensile(e, oid):
    """Costruisce utensili + utensili_utilizzo + utensili_tipo_creazione per
    uno Strumento mondano. 'competenza' (swagger: booleano, ma il modello
    Go/DB reali sono stringa) resta sempre NULL: nessun campo del sorgente
    vi corrisponde chiaramente. Le varianti ('tabella-varianti': Gioco,
    Strumento musicale) sono oggetti a sé, vedi _costruisci_varianti_utensili."""
    peso = _parse_peso(e.get('peso'))
    costo = _parse_costo(e.get('costo'))
    riga = OrderedDict([
        ('id', oid),
        ('competenza', None),
        ('caratteristica_associata',
         norm_enum(e.get('caratteristica'), ENUM_CARATTERISTICA)),
        ('peso_valore', peso[0] if peso else None),
        ('peso_unita', peso[1] if peso else None),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
    ])
    out = {'utensili': [riga]}

    utilizzi = _parse_utilizzi_utensile(e.get('utilizzo'))
    if utilizzi:
        out['utensili_utilizzo'] = [
            OrderedDict([
                ('id', _id_figlia(oid, 'uso', i)),
                ('id_utensile', oid),
                ('descrizione', u['descrizione']),
                ('classe_difficolta', u['classe_difficolta']),
            ]) for i, u in enumerate(utilizzi)
        ]

    creazioni = _lista_virgole_fuori_parentesi(e.get('creazione'))
    if creazioni:
        out['utensili_tipo_creazione'] = [
            OrderedDict([
                ('id', _id_figlia(oid, 'crea', c)),
                ('id_utensile', oid),
                ('tipo_creazione', c),
            ]) for c in creazioni
        ]
    return out


# ---- Attrezzatura da avventuriero mondana ----------------------------------

def _map_attrezzatura_avventuriero(e, oid):
    """Costruisce attrezzature_avventuriero + attrezzature_variazioni (da
    'tabella-varianti', quando presente — es. Torcia con più formati).
    'consumabile' resta sempre FALSE (default di schema): nessun campo del
    sorgente indica esplicitamente se l'oggetto si consuma con l'uso."""
    peso = _parse_peso(e.get('peso'))
    costo = _parse_costo(e.get('costo'))
    riga = OrderedDict([
        ('id', oid),
        ('consumabile', False),
        ('peso_valore', peso[0] if peso else None),
        ('peso_unita', peso[1] if peso else None),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
    ])
    out = {'attrezzature_avventuriero': [riga]}

    varianti = ((e.get('tabella-varianti') or {}).get('righe')) or []
    righe_var = []
    for i, v in enumerate(varianti):
        nome_v = v.get('nome')
        if not nome_v:
            continue
        peso_v = _parse_peso(v.get('peso'))
        costo_v = _parse_costo(v.get('costo'))
        righe_var.append(OrderedDict([
            ('id', _id_figlia(oid, 'var', nome_v)),
            ('id_attrezzatura', oid),
            ('nome', nome_v),
            ('peso_valore', peso_v[0] if peso_v else None),
            ('peso_unita', peso_v[1] if peso_v else None),
            ('costo_quantita', costo_v[0] if costo_v else None),
            ('costo_tipo_moneta', costo_v[1] if costo_v else None),
            ('costo_valore_oro', costo_v[2] if costo_v else None),
            ('quantita', 1),
        ]))
    if righe_var:
        out['attrezzature_variazioni'] = righe_var
    return out


# ---- Cavalcature / Veicoli / Veicoli aerei e imbarcazioni -----------------
#
# Il sorgente distingue tre sotto-categorie sotto tipo-oggetto: 'Cavalcatura'
# (cavalli, cammelli, mastini... con capacità-di-trasporto in kg), 'veicolo'
# (carri/slitte/selle/nutrimento/stallaggio — il sorgente raggruppa tack e
# veicoli trainati sotto la stessa etichetta, con solo un peso proprio, non
# una capacità di carico) e 'Veicolo aereo o imbarcazione' (navi/dirigibili,
# con equipaggio/passeggeri/CA/PF/soglia-danno/carico in tonnellate). Le tre
# sotto-categorie popolano la stessa tabella cavalcature_veicoli con 'tipo'
# valorizzato a 'Cavalcatura' o 'Veicolo' (il CHECK di schema non distingue
# veicoli terrestri da imbarcazioni).
_RE_INTERO_O_DASH = re.compile(r'^\s*(\d+)\s*$')


def _parse_intero_o_dash(raw):
    """Interi per campi nave (equipaggio/passeggeri/CA/PF/soglia-danno).
    None se assente o '—' (em-dash: nessun valore per quella nave)."""
    if raw is None:
        return None
    testo = str(raw).strip()
    if not testo or testo == '—':
        return None
    m = _RE_INTERO_O_DASH.match(testo)
    return int(m.group(1)) if m else None


def _parse_carico_tonnellate_kg(raw):
    """'150' → 150000.0 kg. '1/2' → 500.0 kg. '—'/assente → None.
    Converte in kg per coerenza con capacita_carico (già in kg per le
    Cavalcature, via capacità-di-trasporto)."""
    if raw is None:
        return None
    testo = str(raw).strip()
    if not testo or testo == '—':
        return None
    if '/' in testo:
        num, _, den = testo.partition('/')
        try:
            tonnellate = float(num) / float(den)
        except (ValueError, ZeroDivisionError):
            return None
    else:
        try:
            tonnellate = float(testo.replace(',', '.'))
        except ValueError:
            return None
    return tonnellate * 1000.0


def _map_cavalcatura_veicolo(e, oid):
    """Costruisce la riga cavalcature_veicoli per le tre sotto-categorie."""
    tipo_raw = (e.get('tipo-oggetto') or '').strip().lower()
    costo = _parse_costo(e.get('costo'))
    riga = OrderedDict([
        ('id', oid),
        ('tipo', 'Cavalcatura' if tipo_raw == 'cavalcatura' else 'Veicolo'),
        ('velocita', None),
        ('capacita_carico', None),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
        ('peso_valore', None),
        ('peso_unita', None),
        ('equipaggio', None),
        ('passeggeri', None),
        ('classe_armatura', None),
        ('punti_ferita', None),
        ('soglia_danno', None),
    ])
    if tipo_raw == 'cavalcatura':
        cap = _parse_peso(e.get('capacità-di-trasporto'))
        riga['capacita_carico'] = cap[0] if cap else None
    elif tipo_raw == 'veicolo':
        peso = _parse_peso(e.get('peso'))
        riga['peso_valore'] = peso[0] if peso else None
        riga['peso_unita'] = peso[1] if peso else None
    else:  # 'veicolo aereo o imbarcazione'
        riga['velocita'] = e.get('velocità')
        riga['capacita_carico'] = _parse_carico_tonnellate_kg(
            e.get('carico-tonnellate'))
        riga['equipaggio'] = _parse_intero_o_dash(e.get('equipaggio'))
        riga['passeggeri'] = _parse_intero_o_dash(e.get('passeggeri'))
        riga['classe_armatura'] = _parse_intero_o_dash(e.get('classe-armatura'))
        riga['punti_ferita'] = _parse_intero_o_dash(e.get('punti-ferita'))
        riga['soglia_danno'] = _parse_intero_o_dash(e.get('soglia-di-danno'))
    return {'cavalcature_veicoli': [riga]}


# ---- Focus incantesimo: forme generiche (oggetti sintetici) ---------------
#
# 'Focus arcano'/'Focus druidico'/'Simbolo sacro' sono voci generiche
# (tipo-oggetto "Equipaggiamento d'avventura" nel sorgente, senza peso/costo
# propri) con una 'tabella-varianti' che elenca le forme fisiche concrete
# (Bacchetta, Bastone, Cristallo, Globo, Verga per il focus arcano...),
# ciascuna con peso/costo propri — ma queste forme non esistono come
# oggetti a sé stanti nel sorgente (a differenza delle Bacchette/Bastoni/
# Verghe magiche, entità completamente diverse, sempre con rarità). Ogni
# variante diventa un oggetto sintetico proprio (tipo-oggetto Focus
# Incantesimo), legato al genitore via focus_incantesimo_variazioni.
# focus_incantesimo_classi non viene popolata: quali classi possano usare
# quale focus non è nel sorgente (sarebbe conoscenza D&D non verificabile
# dai dati, non un'estrazione).
_NOMI_FOCUS_INCANTESIMO_GENERICI = {'Focus arcano', 'Focus druidico', 'Simbolo sacro'}


# Oggetti magici a gradi "+1, +2 o +3": rarità di ciascun grado dalla riga
# di rarità del testo SRD (es. "Armatura (leggera, media o pesante), rara
# (+1), molto rara (+2) o leggendaria (+3)"), verificata a mano. Nel JSON
# intermedio la rarità è solo quella del primo grado e la riga di rarità è
# finita in testa alla descrizione (con la sintonia richiesta, per la
# Bacchetta del mago da guerra).
_OGGETTI_A_GRADI = {
    'Arma +1, +2 o +3': ('Arma', ('Non Comune', 'Raro', 'Molto Raro'), None),
    'Armatura +1, +2 o +3': ('Armatura', ('Raro', 'Molto Raro', 'Leggendario'), None),
    'Scudo +1, +2 o +3': ('Scudo', ('Non Comune', 'Raro', 'Molto Raro'), None),
    'Munizione +1, +2 o +3': ('Munizione', ('Non Comune', 'Raro', 'Molto Raro'), None),
    'Bacchetta del mago da guerra +1, +2 o +3': (
        'Bacchetta del mago da guerra', ('Non Comune', 'Raro', 'Molto Raro'),
        'con un incantatore'),
}
# intestazioni di tabella finite nel testo della descrizione (da tagliare
# nelle varianti, la tabella è già in proprieta_magiche_oggetto.tabella)
_RE_TABELLA_NEL_TESTO = re.compile(
    r'\s(?:Pozione|Cintura) (?:For|PF recuperati) Rarità\b.*$', re.S)


class _ConCorrezioni:
    """Vista di un'entità con alcuni campi sostituiti: le letture degli altri
    campi passano all'entità originale (senza copiarla, così valida_seed
    continua a vedere quali campi il mapper legge davvero)."""

    def __init__(self, base, correzioni):
        self._base, self._corr = base, correzioni

    def get(self, k, default=None):
        return self._corr[k] if k in self._corr else self._base.get(k, default)

    def __getitem__(self, k):
        return self._corr[k] if k in self._corr else self._base[k]

    def __contains__(self, k):
        return k in self._corr or k in self._base


def _correggi_oggetto_a_gradi(e):
    """Oggetto "+1, +2 o +3": rarità "Vario" (dipende dal grado),
    descrizione senza la riga di rarità residua ("(+1), rara (+2) o molto
    rara (+3) Il personaggio ottiene..."), sintonia recuperata se era nella
    riga persa."""
    spec = _OGGETTI_A_GRADI.get(e.get('nome'))
    if not spec:
        return e
    descr = e.get('descrizione') or ''
    m = re.match(r'^[^A-ZÈ]*?\(\+\d\)[^A-ZÈ]*', descr)
    if m:
        descr = descr[m.end():]
    correzioni = {'rarità': 'rarità variabile', 'descrizione': descr.strip()}
    if spec[2]:
        correzioni['richiede-sintonia'] = True
        correzioni['sintonia-dettagli'] = spec[2]
    return _ConCorrezioni(e, correzioni)


def _riga_oggetto_variante(oid, tipo_oggetto, nome, descrizione, rarita):
    return OrderedDict([
        ('id', oid), ('tipo_oggetto', tipo_oggetto), ('nome', nome),
        ('descrizione', descrizione), ('quantita', 1), ('rarita', rarita),
        ('doc_riferimento', DOC),
    ])


def _costruisci_varianti_oggetti(entita):
    """
    Varianti degli oggetti a rarità variabile come oggetti a sé, ciascuno
    con la propria rarità e riga di proprietà magiche:
      - oggetti "+1, +2 o +3" (5): tre gradi da _OGGETTI_A_GRADI;
      - oggetti con tabella {variante, rarità} (Cintura/Pozione della forza
        dei giganti) o {Piuma, Rarità} (Piuma di Quaal);
      - Pozioni di guarigione: tabella {Pozione, PF recuperati, Rarità}.
    La Pozione di guarigione comune è già nel catalogo come equipaggiamento
    (ha costo e peso): non viene duplicata, ma riceve la rarità della tabella
    e la riga di proprietà magiche (secondo valore restituito: {id: rarità}).
    L'oggetto generico resta, con rarità "Vario". Pergamena magica, Pietra di
    Ioun e Statuina del potere meraviglioso non hanno una tabella di varianti
    con rarità e non vengono espansi.
    """
    oggetti, pm, rarita_esistenti = [], [], {}
    # una variante con lo stesso nome di un oggetto già nel catalogo (es.
    # "Pozione di guarigione", già presente nell'equipaggiamento) non viene
    # duplicata
    esistenti = {make_id(e['nome']) for e in entita
                 if e.get('tipo') == 'oggetti' and e.get('nome')}

    def aggiungi(padre, nome, descrizione, rarita, magico_se_esistente=False):
        oid = make_id(nome)
        if oid in esistenti:
            if not magico_se_esistente or oid in rarita_esistenti:
                return
            rarita_esistenti[oid] = norm_enum(rarita, ENUM_RARITA, 'Vario')
        else:
            esistenti.add(oid)
            oggetti.append(_riga_oggetto_variante(
                oid, map_tipo_oggetto(padre.get('tipo-oggetto')), nome,
                descrizione, norm_enum(rarita, ENUM_RARITA, 'Vario')))
        correggi = _correggi_oggetto_a_gradi(padre)
        pm.append(OrderedDict([
            ('id', make_id(nome + '-proprieta-magiche')), ('id_oggetto', oid),
            ('richiede_sintonia', bool(correggi.get('richiede-sintonia'))),
            ('armonizzazione_prerequisiti',
             correggi.get('sintonia-dettagli') if correggi.get('richiede-sintonia') else None),
            ('cariche', None),
            ('categoria', (padre.get('tipo-oggetto') or '').strip() or None),
            ('oggetto_base', padre.get('sottotipo') or None),
        ]))

    for e in entita:
        if e.get('tipo') != 'oggetti':
            continue
        nome = e.get('nome') or ''
        descr = _RE_TABELLA_NEL_TESTO.sub('', _correggi_oggetto_a_gradi(e).get('descrizione') or '').strip()
        if nome in _OGGETTI_A_GRADI:
            base, rarita, _ = _OGGETTI_A_GRADI[nome]
            for n, r in enumerate(rarita, start=1):
                aggiungi(e, f'{base} +{n}', f'{descr} Grado: +{n}.', r)
            continue
        tab = e.get('tabella') if isinstance(e.get('tabella'), dict) else {}
        righe = tab.get('righe') or []
        if righe and 'variante' in righe[0] and 'rarità' in righe[0]:
            for r in righe:
                extra = f" Forza: {r['forza']}." if r.get('forza') else ''
                aggiungi(e, f"{nome} {r['variante']}", f'{descr}{extra}', r['rarità'])
        elif (tab.get('dado') and righe and isinstance(righe[0].get('valori'), dict)
              and 'Rarità' in righe[0]['valori']):
            for r in righe:
                v = r['valori']
                etichetta = next((v[k] for k in v if k != 'Rarità'), None)
                if etichetta:
                    aggiungi(e, f'{nome} ({etichetta})', descr, v['Rarità'])
        elif nome == 'Pozioni di guarigione':
            for r in righe:
                v = r.get('valori') or {}
                if v.get('Pozione') and v.get('PF recuperati') and v.get('Rarità'):
                    aggiungi(e, v['Pozione'], f"{descr} Punti ferita recuperati: {v['PF recuperati']}.",
                             v['Rarità'], magico_se_esistente=True)
    _conta('varianti oggetti: oggetti generati', len(oggetti))
    return {'oggetti': oggetti, 'proprieta_magiche_oggetto': pm}, rarita_esistenti


def _costruisci_varianti_utensili(entita):
    """Varianti degli utensili con 'tabella-varianti' (Gioco: Dadi, Carte da
    gioco, ...; Strumento musicale: Liuto, Flauto, ...) come oggetti a sé,
    con il proprio costo e peso e la caratteristica dell'utensile generico,
    collegati da utensili_varianti. Stesso schema dei focus da incantatore:
    il nome è "<variante> (<utensile>)"."""
    oggetti, utensili, varianti = [], [], []
    for e in entita:
        if e.get('tipo') != 'oggetti' or map_tipo_oggetto(e.get('tipo-oggetto')) != 'Utensile':
            continue
        pid = make_id(e['nome'])
        for v in ((e.get('tabella-varianti') or {}).get('righe')) or []:
            if not v.get('nome'):
                continue
            nome_completo = f"{v['nome']} ({e['nome']})"
            vid = make_id(nome_completo)
            peso, costo = _parse_peso(v.get('peso')), _parse_costo(v.get('costo'))
            oggetti.append(OrderedDict([
                ('id', vid), ('tipo_oggetto', 'Utensile'), ('nome', nome_completo),
                ('descrizione', None), ('quantita', 1), ('rarita', 'Nessuna'),
                ('doc_riferimento', DOC)]))
            utensili.append(OrderedDict([
                ('id', vid), ('competenza', None),
                ('caratteristica_associata', norm_enum(e.get('caratteristica'), ENUM_CARATTERISTICA)),
                ('peso_valore', peso[0] if peso else None), ('peso_unita', peso[1] if peso else None),
                ('costo_quantita', costo[0] if costo else None),
                ('costo_tipo_moneta', costo[1] if costo else None),
                ('costo_valore_oro', costo[2] if costo else None)]))
            varianti.append(OrderedDict([
                ('id', _id_figlia(pid, 'var', v['nome'])), ('id_utensile', pid),
                ('id_oggetto_variante', vid)]))
    _conta('varianti utensili: oggetti generati', len(oggetti))
    return {'oggetti': oggetti, 'utensili': utensili, 'utensili_varianti': varianti}


def _riga_oggetto_sintetico(oid, nome, descrizione):
    return OrderedDict([
        ('id', oid),
        ('tipo_oggetto', 'Focus Incantesimo'),
        ('nome', nome),
        ('descrizione', descrizione),
        ('quantita', 1),
        ('rarita', 'Nessuna'),
        ('doc_riferimento', DOC),
    ])


def _riga_focus_incantesimo(oid, peso, costo):
    return OrderedDict([
        ('id', oid),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
        ('peso_valore', peso[0] if peso else None),
        ('peso_unita', peso[1] if peso else None),
    ])


def _costruisci_focus_incantesimo_generici(entita):
    """Genera gli oggetti sintetici delle forme fisiche di Focus arcano/
    druidico/Simbolo sacro (vedi commento sopra). Restituisce
    {'oggetti': [...], 'focus_incantesimo': [...],
    'focus_incantesimo_variazioni': [...]}."""
    righe_oggetti, righe_focus, righe_var = [], [], []
    for e in entita:
        if (e.get('tipo') != 'oggetti'
                or e.get('nome') not in _NOMI_FOCUS_INCANTESIMO_GENERICI):
            continue
        pid = make_id(e['nome'])
        righe_oggetti.append(_riga_oggetto_sintetico(
            pid, e['nome'], e.get('descrizione')))
        righe_focus.append(_riga_focus_incantesimo(pid, None, None))

        for v in ((e.get('tabella-varianti') or {}).get('righe')) or []:
            nome_v = v.get('nome')
            if not nome_v:
                continue
            nome_completo = f'{nome_v} ({e["nome"]})'
            vid = make_id(nome_completo)
            righe_oggetti.append(_riga_oggetto_sintetico(
                vid, nome_completo, None))
            righe_focus.append(_riga_focus_incantesimo(
                vid, _parse_peso(v.get('peso')), _parse_costo(v.get('costo'))))
            righe_var.append(OrderedDict([
                ('id', _id_figlia(pid, 'var', nome_v)),
                ('id_focus', pid),
                ('id_oggetto', vid),
            ]))
    return {
        'oggetti': righe_oggetti,
        'focus_incantesimo': righe_focus,
        'focus_incantesimo_variazioni': righe_var,
    }


# ---- Cibo / Bevanda / Alloggio / Servizio ----------------------------------
#
# Il sorgente non ha un campo esplicito che distingua Cibo/Bevanda/Alloggio:
# la classificazione avviene per parola-chiave nel nome (insieme chiuso e
# verificato sulle 17 voci reali 'Vitto e alloggio'). 'Servizio' (Gregario
# abile/inesperto, Messaggero) è una quarta categoria dello stesso
# tipo-oggetto sorgente ('Servizio', mappato comunque su 'Cibo Bevanda o
# Alloggio' lato oggetti principali). La fascia di qualità delle locande
# ("Locanda (al giorno) (Agiato)") è estratta in tipo_alloggio; nessun altro
# campo del sorgente ha un concetto di fascia/qualità strutturabile (es. i
# Pasti hanno anch'essi una fascia nel nome, ma lo schema non prevede un
# campo per Cibo/Bevanda — resta solo nel nome principale dell'oggetto).
_TIPI_ALLOGGIO = {
    'squallido', 'povero', 'modesto', 'agiato', 'ricco', 'aristocratico',
}
_RE_FASCIA_ALLOGGIO = re.compile(r'\(([^()]+)\)\s*$')


def _classifica_cibo_bevanda_alloggio(nome, tipo_oggetto_raw):
    if tipo_oggetto_raw == 'servizio':
        return 'Servizio'
    n = (nome or '').strip().lower()
    if n.startswith('locanda'):
        return 'Alloggio'
    if n.startswith('birra') or n.startswith('vino'):
        return 'Bevanda'
    return 'Cibo'


def _map_cibo_bevanda_alloggio(e, oid):
    """Costruisce la riga cibi_bevande_alloggi per Cibo/Bevanda/Alloggio/
    Servizio."""
    tipo_oggetto_raw = (e.get('tipo-oggetto') or '').strip().lower()
    nome = e.get('nome') or ''
    tipo = _classifica_cibo_bevanda_alloggio(nome, tipo_oggetto_raw)

    tipo_alloggio = None
    if tipo == 'Alloggio':
        m = _RE_FASCIA_ALLOGGIO.search(nome)
        if m and m.group(1).strip().lower() in _TIPI_ALLOGGIO:
            tipo_alloggio = m.group(1).strip()

    costo = _parse_costo(e.get('costo'))
    peso = _parse_peso(e.get('peso'))
    riga = OrderedDict([
        ('id', oid),
        ('tipo', tipo),
        ('tipo_alloggio', tipo_alloggio),
        ('costo_quantita', costo[0] if costo else None),
        ('costo_tipo_moneta', costo[1] if costo else None),
        ('costo_valore_oro', costo[2] if costo else None),
        ('peso_valore', peso[0] if peso else None),
        ('peso_unita', peso[1] if peso else None),
    ])
    return {'cibi_bevande_alloggi': [riga]}


_RE_CARICHE_N = re.compile(
    r"\b(?:ha|possiede|dispone di|contiene)\s+(\d+)\s+cariche|delle sue (\d+) cariche",
    re.IGNORECASE)
# "all'alba" può precedere ("All'alba di ogni giorno, la bacchetta recupera
# 1d6 + 1 cariche") o seguire ("recupera 1d4 + 1 cariche consumate
# all'alba"): l'ordine è verificato sulla frase, vedi _cariche_oggetto
_RE_RECUPERO_DADI = re.compile(
    r"recupera\s+(\d+)d(\d+)(?:\s*\+\s*(\d+))?(?=\s+cariche|\s+all'alba)",
    re.IGNORECASE)   # anche "ne recupera 1d3 all'alba" (Flauto dei topi)
_RE_RECUPERO_FISSO = re.compile(
    r"recupera\s+(\d+)\s+caric(?:a|he)", re.IGNORECASE)
_RE_RECUPERO_TUTTE = re.compile(
    r"recupera\s+tutte\s+le\s+(?:sue\s+)?cariche", re.IGNORECASE)


def _frase_con(testo, m):
    """La frase che contiene il match (tra il punto precedente e il
    successivo): serve a verificare che parli di recupero all'alba."""
    inizio = testo.rfind('.', 0, m.start()) + 1
    fine = testo.find('.', m.end())
    return testo[inizio:fine if fine != -1 else len(testo)]


def _cariche_oggetto(e, pid):
    """
    Cariche di un oggetto magico dalla frase fissa "ha N cariche e recupera
    XdY [+ Z] cariche consumate all'alba di ogni giorno" (anche nel testo
    degli effetti), nella forma dello schema Risorsa. Varianti: recupero di
    un numero fisso o di tutte le cariche. Nessun numero di cariche
    riconoscibile → None (la colonna era sempre NULL).
    """
    testo = ' '.join([e.get('descrizione') or ''] + [
        (x.get('testo') or '') for x in (e.get('effetti') or [])
        if isinstance(x, dict)])
    m = _RE_CARICHE_N.search(testo)
    if not m:
        return None
    n = int(m.group(1) or m.group(2))
    ris = OrderedDict([
        ('id', f'{pid}-cariche'), ('nome', 'Cariche'),
        ('valore-attuale', n), ('valore-massimo', n),
        ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', False),
        ('reset-alba', False),
    ])
    def all_alba(rx):
        # solo un recupero nella stessa frase di "all'alba", in qualsiasi
        # ordine (esclude ad es. "recupera 1 carica se...")
        for m_r in rx.finditer(testo):
            if "all'alba" in _frase_con(testo, m_r).lower():
                return m_r
        return None
    m_d = all_alba(_RE_RECUPERO_DADI)
    m_t = all_alba(_RE_RECUPERO_TUTTE)
    m_f = all_alba(_RE_RECUPERO_FISSO)
    if m_d:
        rec = OrderedDict([('tipo-recupero', 'Tiro di Dado'),
                           ('numero-di-dadi', int(m_d.group(1))),
                           ('tipo-di-dado', 'd' + m_d.group(2))])
        if m_d.group(3):
            rec['bonus'] = int(m_d.group(3))
    elif m_t:
        rec = OrderedDict([('tipo-recupero', 'Pieno')])
    elif m_f:
        rec = OrderedDict([('tipo-recupero', 'Fisso'),
                           ('valore', int(m_f.group(1)))])
    else:
        rec = None
    if rec:
        ris['reset-alba'] = True
        ris['proprietà-recupero'] = rec
    _conta('cariche oggetti: con numero di cariche')
    if rec:
        _conta('cariche oggetti: con recupero all\'alba')
    return ris


def map_oggetto(e):
    """
    oggetti (schema reale: id, tipo_oggetto, nome, descrizione, quantita,
    rarita, doc_riferimento) + proprieta_magiche_oggetto per gli oggetti
    magici (sintonia/cariche/effetti).
    """
    if e.get('nome') in _NOMI_FOCUS_INCANTESIMO_GENERICI:
        # Gestite interamente da _costruisci_focus_incantesimo_generici
        # (oggetto sintetico proprio + varianti), non dal percorso normale.
        return {}
    e = _correggi_oggetto_a_gradi(e)
    oid = make_id(e['nome'])
    riga_o = OrderedDict([
        ('id', oid),
        ('tipo_oggetto', map_tipo_oggetto(e.get('tipo-oggetto'))),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione')),
        ('quantita', e.get('quantità', 1) or 1),
        ('rarita', norm_enum(e.get('rarità'), ENUM_RARITA, 'Nessuna')),
        ('doc_riferimento', DOC),
    ])
    out = {'oggetti': [riga_o]}
    # proprietà magiche: presenti se l'oggetto richiede sintonia, ha effetti
    # o tabelle/cariche, oppure è un'arma magica multi-variante (es.
    # "Ammazzadraghi", utilizzabile come più armi base — riconoscibile perché
    # le sue voci 'attacchi' hanno una chiave 'arma' annidata). NON basta la
    # sola presenza di 'attacchi': le armi mondane hanno anch'esse un profilo
    # di danno base in quel campo, ma senza la chiave 'arma' annidata.
    ha_attacchi_multi_variante = any(
        isinstance(a, dict) and a.get('arma') for a in (e.get('attacchi') or [])
    )
    # Un oggetto con rarità (comune, non comune, ..., manufatto) viene dalla
    # sezione oggetti magici: è magico anche senza sintonia, effetti o tabella
    # (es. Anello del nuotare, Armatura +1). Prima 89 oggetti magici su 258
    # restavano senza riga proprieta_magiche_oggetto.
    rarita_norm = norm_enum(e.get('rarità'), ENUM_RARITA, 'Nessuna')
    ha_magia = (rarita_norm != 'Nessuna' or e.get('richiede-sintonia') or
                e.get('effetti') or e.get('tabella') or
                ha_attacchi_multi_variante)
    if ha_magia:
        pid = make_id(e['nome'] + '-proprieta-magiche')
        cariche = _cariche_oggetto(e, pid)
        riga_pm = OrderedDict([
            ('id', pid),
            ('id_oggetto', oid),
            # il sorgente usa 'sintonia-dettagli' (es. "con un
            # incantatore"); 'prerequisiti-sintonia' non esiste, per questo
            # la colonna era sempre NULL.
            # la sintonia serve anche quando non ha prerequisiti: senza
            # questo flag si sapeva solo per gli oggetti con un prerequisito
            ('richiede_sintonia', bool(e.get('richiede-sintonia'))),
            ('armonizzazione_prerequisiti',
             e.get('sintonia-dettagli') if e.get('richiede-sintonia')
             else None),
            ('cariche', cariche),
            # categoria originale: tipo_oggetto la riconduce ai 7 valori del
            # CHECK (Anello/Pozione → Attrezzatura da Avventuriero, ...)
            ('categoria', (e.get('tipo-oggetto') or '').strip() or None),
            ('oggetto_base', e.get('sottotipo') or None),
        ])
        out['proprieta_magiche_oggetto'] = [riga_pm]
        # effetti magici → effetti_magici_oggetto
        effetti = e.get('effetti') or []
        if effetti:
            righe_em = []
            for ef in effetti:
                righe_em.append(OrderedDict([
                    ('id', make_id(f"{e['nome']}-{ef.get('nome','effetto')}")),
                    ('id_proprieta_magiche', pid),
                    ('cariche_da_spendere', None),
                    ('effetto_magico_tipo', 'Effetto'),
                    ('effetto_magico_json', {'nome': ef.get('nome'),
                                             'descrizione': ef.get('testo')}),
                ]))
            out['effetti_magici_oggetto'] = righe_em
    # armi/armature mondane (non magiche): uniche con dati meccanici
    # strutturati per popolare le tabelle specializzate (vedi
    # _map_arma_mondana/_map_armatura_mondana).
    tipo_oggetto_raw = (e.get('tipo-oggetto') or '').strip().lower()
    if tipo_oggetto_raw == 'arma' and e.get('categoria-arma'):
        for tabella, righe in _map_arma_mondana(e, oid).items():
            out.setdefault(tabella, []).extend(righe)
    elif tipo_oggetto_raw == 'armatura (non magica)':
        for tabella, righe in _map_armatura_mondana(e, oid).items():
            out.setdefault(tabella, []).extend(righe)
    elif tipo_oggetto_raw == 'strumento':
        for tabella, righe in _map_utensile(e, oid).items():
            out.setdefault(tabella, []).extend(righe)
    elif tipo_oggetto_raw == "equipaggiamento d'avventura":
        for tabella, righe in _map_attrezzatura_avventuriero(e, oid).items():
            out.setdefault(tabella, []).extend(righe)
    elif tipo_oggetto_raw in ('cavalcatura', 'veicolo', 'veicolo aereo o imbarcazione'):
        for tabella, righe in _map_cavalcatura_veicolo(e, oid).items():
            out.setdefault(tabella, []).extend(righe)
    elif tipo_oggetto_raw in ('vitto e alloggio', 'servizio'):
        righe_cba = _map_cibo_bevanda_alloggio(e, oid)
        if righe_cba:
            for tabella, righe in righe_cba.items():
                out.setdefault(tabella, []).extend(righe)
    return out


# Equipaggiamento dei 4 background, elenco curato a mano leggendo il campo
# sorgente 'equipaggiamento' (stesso approccio di
# _EQUIPAGGIAMENTO_INIZIALE_CLASSI). Testi reali:
#   Accolito:  (A) scorte da calligrafo, libro (preghiere), simbolo sacro,
#              pergamena (10 fogli), tunica, 8 mo; o (B) 50 mo
#   Criminale: (A) 2 pugnali, arnesi da scasso, piede di porco, 2 borse, abiti
#              da viaggiatore, 16 mo; o (B) 50 mo
#   Sapiente:  (A) bastone ferrato, scorte da calligrafo, libro (storia)
#              pergamena (8 fogli), tunica, 8 mo; o (B) 50 mo
#   Soldato:   (A) lancia, arco corto, 20 frecce, gioco (lo stesso scelto
#              sopra), borsa del guaritore, faretra, abiti da viaggiatore,
#              14 mo; o (B) 50 mo
# "libro (preghiere)"/"libro (storia)" → generico 'Libro' (unica voce di
# catalogo); "gioco (lo stesso scelto sopra)" → generico 'Gioco' (il tipo di
# gioco è la scelta fatta per la competenza). L'opzione B è sempre solo
# denaro: va nella colonna equipaggiamento_opzione_b (Importo singolo).
_EQUIPAGGIAMENTO_BACKGROUND = {
    'Accolito': {
        'A': [('oggetto', 'Scorte da calligrafo', 1), ('oggetto', 'Libro', 1),
              ('oggetto', 'Simbolo sacro', 1), ('oggetto', 'Pergamena', 10),
              ('oggetto', 'Tunica', 1), ('denaro', 8, 'mo')],
        'B': ('denaro', 50, 'mo'),
    },
    'Criminale': {
        'A': [('oggetto', 'Pugnale', 2), ('oggetto', 'Arnesi da scasso', 1),
              ('oggetto', 'Piede di porco', 1), ('oggetto', 'Borsa', 2),
              ('oggetto', 'Abiti da viaggiatore', 1), ('denaro', 16, 'mo')],
        'B': ('denaro', 50, 'mo'),
    },
    'Sapiente': {
        'A': [('oggetto', 'Bastone ferrato', 1),
              ('oggetto', 'Scorte da calligrafo', 1), ('oggetto', 'Libro', 1),
              ('oggetto', 'Pergamena', 8), ('oggetto', 'Tunica', 1),
              ('denaro', 8, 'mo')],
        'B': ('denaro', 50, 'mo'),
    },
    'Soldato': {
        'A': [('oggetto', 'Lancia', 1), ('oggetto', 'Arco corto', 1),
              ('oggetto', 'Frecce', 20), ('oggetto', 'Gioco', 1),
              ('oggetto', 'Borsa del guaritore', 1), ('oggetto', 'Faretra', 1),
              ('oggetto', 'Abiti da viaggiatore', 1), ('denaro', 14, 'mo')],
        'B': ('denaro', 50, 'mo'),
    },
}


def _importo(quantita, moneta):
    """Oggetto Importo dello swagger: {quantità, valuta{tipo-moneta,
    valore-in-monete-oro}}."""
    return OrderedDict([
        ('quantità', quantita),
        ('valuta', OrderedDict([
            ('tipo-moneta', moneta),
            ('valore-in-monete-oro', quantita * _CONV_MONETA_ORO.get(moneta,
                                                                     1.0)),
        ])),
    ])


def _equipaggiamento_background(bid, nome):
    """(righe background_equipaggiamento_opzione_a, Importo opzione B)."""
    spec = _EQUIPAGGIAMENTO_BACKGROUND.get(nome)
    if not spec:
        return [], None
    righe = []
    for idx, el in enumerate(spec.get('A', []), start=1):
        # indice a 2 cifre nell'id: il Go legge le righe con ORDER BY id,
        # così l'ordine resta quello del testo sorgente.
        rid = _id_figlia(bid, 'eq-a', f'{idx:02d}')
        if el[0] == 'denaro':
            righe.append(OrderedDict([
                ('id', rid), ('id_background', bid), ('id_oggetto', None),
                ('quantita', 1), ('borsellino', [_importo(el[1], el[2])]),
            ]))
        else:
            righe.append(OrderedDict([
                ('id', rid), ('id_background', bid),
                ('id_oggetto', make_id(el[1])), ('quantita', el[2]),
                ('borsellino', None),
            ]))
    b = spec.get('B')
    return righe, (_importo(b[1], b[2]) if b else None)


def _id_talento_background(testo):
    """
    "Iniziato alla magia (chierico) (vedi capitolo "Talenti")" →
    id di "Iniziato alla magia". Prima l'id veniva costruito dall'intero
    testo, rimando al capitolo compreso, e puntava a un talento inesistente
    per tutti e 4 i background. La variante tra parentesi ("chierico",
    "mago": la lista di incantesimi del talento) non ha un campo nello
    schema Background e resta solo nel testo sorgente.
    """
    if not testo:
        return None
    nome = re.sub(r'\s*\(vedi[^)]*\)\s*', ' ', str(testo))
    nome = re.sub(r'\s*\([^)]*\)\s*', ' ', nome).strip()
    return make_id(nome) if nome else None


def map_background(e):
    """background + tabelle figlie (caratteristiche, competenze, equip.)."""
    bid = make_id(e['nome'])
    righe_eq_a, opzione_b = _equipaggiamento_background(bid, e['nome'])
    riga = OrderedDict([
        ('id', bid),
        ('nome', e['nome']),
        ('doc_riferimento', DOC),
        ('id_talento', _id_talento_background(e.get('talento'))),
        ('equipaggiamento_opzione_b', opzione_b),
    ])
    out = {'background': [riga]}
    if righe_eq_a:
        out['background_equipaggiamento_opzione_a'] = righe_eq_a
    # punteggi-caratteristica: "Intelligenza, Saggezza, Carisma" — stringa
    # a virgole, non lista ('caratteristiche' non esiste nel sorgente: la
    # chiave era sbagliata, per questo la tabella è sempre stata vuota).
    for car in parse_lista_virgole(e.get('punteggi-caratteristica')):
        out.setdefault('background_caratteristiche', []).append(
            {'id': _id_figlia(bid, 'car', car), 'id_background': bid,
             'caratteristica': car})
    # competenze-abilità: "Intuizione e Religione" — stringa "X e Y", non
    # lista (prima veniva iterata carattere per carattere: 'I','n','t',...
    # invece dei due nomi di abilità reali).
    for ab in re.split(r'\s+e\s+', e.get('competenze-abilità') or ''):
        ab = ab.strip()
        if not ab:
            continue
        out.setdefault('background_competenze_abilita', []).append(
            {'id': _id_figlia(bid, 'abil', ab), 'id_background': bid,
             'abilita': ab})
    # competenza-strumenti: "scorte da calligrafo" — un solo utensile per
    # background nel dataset attuale. id_utensile è un riferimento in
    # sospeso: la tabella 'utensili' non è ancora popolata (nessun vincolo
    # FK la impone, stesso pattern già usato per maestrie_armi.id_arma).
    # Alcuni background offrono una scelta libera anziché un utensile
    # fisso (es. Soldato: "Un tipo di gioco a scelta (vedi
    # 'Equipaggiamento')") — non è un nome di utensile reale, non
    # fabbrichiamo un id per un testo descrittivo.
    utensile = e.get('competenza-strumenti')
    if utensile and 'a scelta' not in utensile.lower():
        out.setdefault('background_competenze_utensili', []).append(
            {'id': _id_figlia(bid, 'utensile', utensile),
             'id_background': bid, 'id_utensile': make_id(utensile)})
    return out


def _dado_vita(testo):
    """ "D12 per ogni livello da barbaro" → "d12". """
    if not testo:
        return 'd8'
    m = re.search(r'[dD](\d+)', str(testo))
    return f'd{m.group(1)}' if m else 'd8'




def _incantesimi_di_classe(p, oltre_slot=None):
    """
    Costruisce 'incantesimi-di-classe' ({slot-incantesimi, incantesimi-
    preparati, trucchetti-conosciuti}, forma swagger) dai campi grezzi di
    una voce di progressione:
    - 'incantesimi-preparati' e 'slot-incantesimo-per-livello' (dict
      {'slot-livello-N': '<numero>' | '�' (nessuno slot)}) per gli
      incantatori standard;
    - 'slot'/'livello-di-slot' (Warlock, Magia del Patto: un solo livello
      di slot alla volta, non una progressione multi-livello) — stessa
      forma slot-incantesimi di uno o due elementi;
    - 'trucchetti' (trucchetti conosciuti), quando presente.
    Restituisce None se la voce di progressione non ha alcun dato di
    incantatore (classi marziali).
    """
    slot_raw = p.get('slot-incantesimo-per-livello')
    prep = p.get('incantesimi-preparati')
    trucchetti = p.get('trucchetti')
    slot_patto = p.get('slot')
    livello_slot_patto = p.get('livello-di-slot')
    if (not slot_raw and prep is None and trucchetti is None
            and slot_patto is None):
        return None

    slot_incantesimi = []
    if isinstance(slot_raw, dict):
        for chiave, valore in slot_raw.items():
            m = re.match(r'slot-livello-(\d+)', chiave)
            if not m:
                continue
            try:
                numero_slot = int(str(valore).strip())
            except (TypeError, ValueError):
                continue
            if numero_slot <= 0:
                continue
            slot_incantesimi.append(OrderedDict([
                ('numero-slot', numero_slot),
                ('livello-slot-incantesimo', int(m.group(1))),
            ]))
    if slot_patto is not None and livello_slot_patto is not None:
        try:
            numero_slot = int(str(slot_patto).strip())
            livello_slot = int(str(livello_slot_patto).strip())
        except (TypeError, ValueError):
            numero_slot = livello_slot = None
        if numero_slot and livello_slot:
            slot_incantesimi.append(OrderedDict([
                ('numero-slot', numero_slot),
                ('livello-slot-incantesimo', livello_slot),
            ]))
    slot_incantesimi.sort(key=lambda s: s['livello-slot-incantesimo'])

    out = OrderedDict([('slot-incantesimi', slot_incantesimi)])
    # incantesimi di livello più alto degli slot, concessi da un privilegio
    # (Arcanum mistico): senza questo dato sembrerebbero fuori portata
    massimo_slot = max([s['livello-slot-incantesimo'] for s in slot_incantesimi], default=0)
    if oltre_slot and oltre_slot > massimo_slot:
        out['livello-massimo-incantesimi'] = oltre_slot
    try:
        out['incantesimi-preparati'] = int(str(prep).strip())
    except (TypeError, ValueError):
        pass
    try:
        out['trucchetti-conosciuti'] = int(str(trucchetti).strip())
    except (TypeError, ValueError):
        pass
    return out


# ---- Privilegi ricorrenti (es. "Aumento dei punteggi di caratteristica") --
#
# Alcuni privilegi vengono estratti una sola volta (al primo livello in cui
# compaiono) ma si ripetono a più livelli, dichiarati in prosa nel loro
# stesso testo con una frase-modello identica su tutte le 12 classi:
# "...si ottiene nuovamente al 6°, all'8°, al 12°, al 14° e al 16° livello
# da guerriero." Non è un parser NLP: la frase è un template fisso (stessa
# struttura verificata a mano su tutte le classi), l'unica parte variabile
# sono i numeri. '°'/'º' coprono sia il segno tipografico corretto sia la
# sostituzione che compare nei dati estratti (font PDF con mappatura non
# standard per il simbolo di grado).

# nella stessa frase ([^.]): l'Arcanum mistico del warlock dice «lanciare
# nuovamente in questo modo. [...] livelli 13 (incantesimo di 7º livello)
# [...] livello da warlock» e senza il limite finiva anche al 7º, 8º e 9º
_RE_RICORRENZA_BLOCCO = re.compile(
    r'nuovamente([^.]*?)livello da', re.IGNORECASE | re.DOTALL)
_RE_NUMERO_ORDINALE = re.compile(r'(\d+)[°º]')


def _estrai_livelli_ricorrenza(testo):
    """Restituisce i livelli di ricorrenza aggiuntivi di un privilegio, o
    [] se il testo non contiene il pattern "si ottiene nuovamente..."."""
    if not testo:
        return []
    m = _RE_RICORRENZA_BLOCCO.search(testo)
    if not m:
        return []
    return [int(n) for n in _RE_NUMERO_ORDINALE.findall(m.group(1))]


def _espandi_privilegi_ricorrenti(priv_per_liv):
    """Duplica sui livelli di ricorrenza reali i privilegi che si ripetono
    (vedi _estrai_livelli_ricorrenza), così da comparire in classi_tratti a
    ogni livello reale invece che solo al primo."""
    aggiunte = []
    for liv, lista in priv_per_liv.items():
        for p in lista:
            for liv_extra in _estrai_livelli_ricorrenza(p.get('testo')):
                if liv_extra != liv:
                    aggiunte.append((liv_extra, p))
    for liv_extra, p in aggiunte:
        priv_per_liv.setdefault(liv_extra, []).append(p)
    return priv_per_liv


# ---- Risorse di classe (colonne dinamiche della tabella di avanzamento) --
#
# Oltre a bonus-competenza/privilegi/incantesimi, la tabella di avanzamento
# di alcune classi ha colonne dinamiche che scalano per livello (es.
# Barbaro: ire/danni-dell'ira/padronanza-d'armi). Mappa chiave grezza ->
# (nome risorsa, tipo valore, reset-riposo-breve, reset-riposo-lungo).
# tipo: 'intero' (valore diretto, es. "3"/"+2") o 'dado' (notazione NdM,
# es. "1d6"). I flag di reset sono stati verificati a mano leggendo il
# testo del privilegio che introduce ciascuna risorsa (non dedotti con un
# parser generico sulla prosa, per non rischiare falsi positivi su frasi
# di reset non standard):
#   - Ire, Recuperare energie, Incanalare Divinità: "ne recupera uno dopo
#     aver completato un riposo breve e li recupera tutti dopo un riposo
#     lungo" -> entrambi i reset, con il quinto valore = utilizzi
#     recuperati a riposo breve (proprietà-recupero-riposo-breve: Fisso 1;
#     proprietà-recupero: Pieno, che vale per il riposo lungo);
#   - Nemico Prescelto: "ripristinati dopo un riposo lungo" -> reset_lungo;
#   - Danni dell'Ira, Padronanza d'Armi, Attacco Furtivo, Suppliche
#     Occulte: bonus/conteggi passivi che scalano per livello, non
#     "consumati" né "resettati" -> nessun reset.
_RISORSE_CLASSE = {
    'ire': ('Ire', 'intero', True, True, 1),
    "danni-dell'ira": ("Danni dell'Ira", 'intero', False, False, None),
    "padronanza-d'armi": ("Padronanza d'Armi", 'intero', False, False, None),
    # stesso nome del privilegio, a cui Recuperare energie si collega per nome
    # (prima "Recupero d'Emergenza", nome inesistente nell'SRD italiano)
    'recuperare-energie': ('Recuperare energie', 'intero', True, True, 1),
    'attacco-furtivo': ('Attacco Furtivo', 'dado', False, False, None),
    'incanalare-divinità': ('Incanalare Divinità', 'intero', True, True, 1),
    'nemico-prescelto': ('Nemico Prescelto', 'intero', False, True, None),
    'suppliche-occulte': ('Suppliche Occulte', 'intero', False, False, None),
    # colonne degli incantatori completi (prima non estratte dal PDF),
    # reset verificati sul testo dei privilegi:
    #   - Forma selvatica: "ne recupera uno dopo aver completato un riposo
    #     breve e li recupera tutti dopo un riposo lungo";
    #   - Punti stregoneria: "recupera tutti i punti stregoneria spesi
    #     quando completa un riposo lungo" (Fonte di magia);
    #   - Dado bardico: taglia del dado di Ispirazione bardica, non si
    #     consuma (gli utilizzi dipendono dal Carisma).
    'forma-selvatica': ('Forma selvatica', 'intero', True, True, 1),
    'punti-stregoneria': ('Punti stregoneria', 'intero', False, True, None),
    'dado-bardico': ('Dado bardico', 'dado', False, False, None),
    # Monaco: le due colonne ora arrivano separate (prima fuse in
    # 'arti-punti-marziali-concentrazione', vedi il caso speciale sotto)
    'arti-marziali': ('Dado di Arti Marziali', 'dado', False, False, None),
    'punti-concentrazione': ('Punti Concentrazione', 'intero', True, True, None),
}

# Esito 78: le colonne che sono valori della tabella (crescono con il livello,
# non si spendono né si ricaricano) restano in classi_risorse ma con
# valore_di_classe vero e l'id "-valore-": l'API le espone in valori-di-classe.
_VALORI_CLASSE = {
    "Danni dell'Ira", "Padronanza d'Armi", 'Attacco Furtivo', 'Suppliche Occulte',
    'Dado bardico', 'Dado di Arti Marziali',
}

_RE_DADO_RISORSA = re.compile(r'^(\d*)[dD](\d+)')


def _parse_valore_intero_risorsa(raw):
    """"3" -> 3. "+2" -> 2. None/'�'/'-' -> None (nessun dato a questo
    livello, es. una risorsa non ancora ottenuta)."""
    if raw is None:
        return None
    s = str(raw).strip()
    if not s or not re.search(r'\d', s):
        return None
    m = re.search(r'-?\d+', s)
    return int(m.group()) if m else None


def _parse_valore_dado_risorsa(raw):
    """"1d6" -> (1, 'd6'); "D8" (Dado bardico) -> (1, 'd8'). None se il testo
    non è in notazione a dadi."""
    if not raw:
        return None
    m = _RE_DADO_RISORSA.match(str(raw).strip())
    if not m:
        return None
    return int(m.group(1) or 1), f'd{m.group(2)}'


def _riga_risorsa_classe(cid, prop_id, liv, nome, val_attuale, val_massimo,
                          numero_dadi, tipo_dado, reset_breve, reset_lungo,
                          recupero_breve=None):
    """recupero_breve: utilizzi recuperati con un riposo breve quando non
    sono tutti (a riposo lungo si recuperano tutti). Le colonne di
    _VALORI_CLASSE sono valori della tabella (esito 78)."""
    valore = nome in _VALORI_CLASSE
    return OrderedDict([
        ('id', _id_figlia(cid, 'valore' if valore else 'risorsa', nome, liv)),
        ('id_classe', cid),
        ('id_proprieta', prop_id),
        ('livello_classe', liv),
        ('nome', nome),
        ('valore_attuale', val_attuale),
        ('valore_massimo', val_massimo),
        ('numero_dadi', numero_dadi),
        ('tipo_dado', tipo_dado),
        ('reset_con_riposo_breve', reset_breve),
        ('reset_con_riposo_lungo', reset_lungo),
        ('reset_alba', False),
        ('proprieta_recupero',
         OrderedDict([('tipo-recupero', 'Pieno')]) if recupero_breve else None),
        ('proprieta_recupero_riposo_breve',
         OrderedDict([('tipo-recupero', 'Fisso'), ('valore', recupero_breve)]) if recupero_breve else None),
        ('valore_di_classe', valore),
    ])


_RE_ARTI_MARZIALI = re.compile(r'^(\d+d\d+)\s*(.*)$')


def _parse_arti_marziali_concentrazione(raw):
    """
    Caso speciale Monaco: 'arti-punti-marziali-concentrazione' combina in
    un'unica stringa il dado di Arti marziali e i Punti concentrazione
    ("1d6 4" -> dado 1d6, 4 punti; "1d6 �" -> dado 1d6, nessun punto al
    livello 1, dove i Punti concentrazione non sono ancora ottenuti).
    Restituisce (dado_o_None, punti_o_None).
    """
    if not raw:
        return None, None
    m = _RE_ARTI_MARZIALI.match(str(raw).strip())
    if not m:
        return None, None
    dado = _parse_valore_dado_risorsa(m.group(1))
    punti = _parse_valore_intero_risorsa(m.group(2))
    return dado, punti


_RE_MOVIMENTO_VALORE = re.compile(r'([\d.,]+)')


def _parse_movimento_senza_armatura(raw):
    """
    Monaco: 'movimento-senza-armatura' ("+3 m", "+4,5 m") -> lista con un
    ModificatoreVelocita ({tipo: Corsa, tipo-modifica: somma, valore}),
    stessa struttura già usata per il oneOf Modificatore altrove nel
    progetto. 'valore' preserva il valore reale, anche frazionario (4.5
    per "4,5 m") — ModificatoreVelocita.Valore è float64, a differenza
    degli altri Modificatore* che sono int32. Restituisce None se il testo
    è assente/illeggibile (es. livello 1, dove il privilegio non è ancora
    ottenuto).
    """
    if not raw:
        return None
    m = _RE_MOVIMENTO_VALORE.search(str(raw))
    if not m:
        return None
    try:
        valore = float(m.group(1).replace(',', '.'))
    except ValueError:
        return None
    if valore.is_integer():
        valore = int(valore)
    return [OrderedDict([
        ('tipo', 'Corsa'),
        ('tipo-modifica', 'somma'),
        ('valore', valore),
    ])]


def _costruisci_risorse_classe(prog, cid):
    """Costruisce le righe classi_risorse dalle colonne dinamiche della
    tabella di avanzamento (vedi _RISORSE_CLASSE). Valori mancanti/
    illeggibili vengono saltati senza inventare un default."""
    righe = []
    for row in prog:
        try:
            liv = int(str(row.get('livello')).strip())
        except (TypeError, ValueError):
            continue
        prop_id = _id_figlia(cid, 'prop', liv)

        for chiave, (nome, tipo, reset_breve, reset_lungo, recupero_breve) in _RISORSE_CLASSE.items():
            if chiave not in row:
                continue
            if tipo == 'intero':
                valore = _parse_valore_intero_risorsa(row.get(chiave))
                if valore is None:
                    continue
                righe.append(_riga_risorsa_classe(
                    cid, prop_id, liv, nome, valore, valore,
                    None, None, reset_breve, reset_lungo, recupero_breve))
            else:
                d = _parse_valore_dado_risorsa(row.get(chiave))
                if not d:
                    continue
                n_dadi, tipo_dado = d
                righe.append(_riga_risorsa_classe(
                    cid, prop_id, liv, nome, n_dadi, n_dadi,
                    n_dadi, tipo_dado, reset_breve, reset_lungo))

        if 'arti-punti-marziali-concentrazione' in row:
            dado, punti = _parse_arti_marziali_concentrazione(
                row.get('arti-punti-marziali-concentrazione'))
            if dado:
                n_dadi, tipo_dado = dado
                righe.append(_riga_risorsa_classe(
                    cid, prop_id, liv, 'Dado di Arti Marziali',
                    n_dadi, n_dadi, n_dadi, tipo_dado, False, False))
            if punti is not None:
                righe.append(_riga_risorsa_classe(
                    cid, prop_id, liv, 'Punti Concentrazione',
                    punti, punti, None, None, True, True))
    return righe


# ---- Equipaggiamento di partenza (classi) e contenuto delle dotazioni -----
#
# 'equipaggiamento-iniziale' è un unico testo libero che descrive tutte le
# opzioni insieme (es. Barbaro: "A scelta tra A e B: (A) Un'ascia bipenne,
# 4 asce, una dotazione da esploratore e 15 mo; o (B) 75 mo"). Il testo ha
# ambiguità non risolvibili in modo affidabile con un parser generico (es.
# "2 custodie per mappe o pergamene" è UN oggetto con "o" interno al nome,
# non un elenco separato da "o"; diverse parole risultano spezzate da
# interruzioni di pagina del PDF, es. "dota zione", "arma tura"). Elenco
# quindi hand-curato per classe e per dotazione, verificato leggendo a mano
# tutti i 12 testi di equipaggiamento-iniziale e le 7 descrizioni delle
# dotazioni — stesso approccio già usato per _RISORSE_CLASSE.
#
# Elementi del testo sorgente omessi perché non risolvibili con sicurezza
# (nessuna voce di catalogo corrispondente univoca, o scelta libera del
# giocatore non registrabile senza inventare un valore):
#   Bardo A: "uno strumento musicale (a scelta)"; Monaco A: "uno strumento
#   da artigiano o uno strumento musicale... a scelta". "Veste" (Mago A) è
#   invece risolta su "Tunica" (indicazione esplicita dell'utente). "libro
#   degli incantesimi" (Mago) e "libro (scienze occulte)" (Warlock) sono
#   risolti sul generico "Libro" (unica voce di catalogo per libri, nessuna
#   variante specifica esiste). "N frecce"/"quadrelli" sono risolti sul
#   generico "Munizioni" (unica voce di catalogo per munizioni, nessuna
#   voce per tipo specifico).
#
# Tipi di elemento nelle liste sotto:
#   ('oggetto', 'Nome esatto in oggetti', quantità)
#   ('focus', 'Focus arcano'|'Focus druidico', 'Nome esatto variante', quantità)
#   ('dotazione', 'Nome esatto dotazione')  -- espansa nei suoi contenuti
#   ('denaro', quantità, 'mo'|'ma'|'mr'|'mp')
_EQUIPAGGIAMENTO_INIZIALE_CLASSI = {
    'Barbaro': {
        'A': [
            ('oggetto', 'Ascia bipenne', 1),
            ('oggetto', 'Ascia', 4),
            ('dotazione', 'Dotazione da esploratore'),
            ('denaro', 15, 'mo'),
        ],
        'B': [('denaro', 75, 'mo')],
    },
    'Bardo': {
        'A': [
            ('oggetto', 'Armatura di cuoio', 1),
            ('oggetto', 'Pugnale', 2),
            ('dotazione', 'Dotazione da intrattenitore'),
            ('denaro', 19, 'mo'),
        ],
        'B': [('denaro', 90, 'mo')],
    },
    'Chierico': {
        'A': [
            ('oggetto', 'Giaco di maglia', 1),
            ('oggetto', 'Scudo', 1),
            ('oggetto', 'Mazza', 1),
            ('oggetto', 'Simbolo sacro', 1),
            ('dotazione', 'Dotazione da sacerdote'),
            ('denaro', 7, 'mo'),
        ],
        'B': [('denaro', 110, 'mo')],
    },
    'Druido': {
        'A': [
            ('oggetto', 'Armatura di cuoio', 1),
            ('oggetto', 'Scudo', 1),
            ('oggetto', 'Falcetto', 1),
            ('focus', 'Focus druidico',
             'Bastone di legno (anche bastone ferrato)', 1),
            ('dotazione', 'Dotazione da esploratore'),
            ('oggetto', 'Borsa da erborista', 1),
            ('denaro', 9, 'mo'),
        ],
        'B': [('denaro', 50, 'mo')],
    },
    'Guerriero': {
        'A': [
            ('oggetto', 'Cotta di maglia', 1),
            ('oggetto', 'Spadone', 1),
            ('oggetto', 'Mazzafrusto', 1),
            ('oggetto', 'Giavellotto', 8),
            ('dotazione', 'Dotazione da avventuriero'),
            ('denaro', 4, 'mo'),
        ],
        'B': [
            ('oggetto', 'Armatura di cuoio borchiato', 1),
            ('oggetto', 'Scimitarra', 1),
            ('oggetto', 'Spada corta', 1),
            ('oggetto', 'Arco lungo', 1),
            ('oggetto', 'Munizioni', 20),
            ('oggetto', 'Faretra', 1),
            ('dotazione', 'Dotazione da avventuriero'),
            ('denaro', 11, 'mo'),
        ],
        'C': [('denaro', 155, 'mo')],
    },
    'Ladro': {
        'A': [
            ('oggetto', 'Armatura di cuoio', 1),
            ('oggetto', 'Pugnale', 2),
            ('oggetto', 'Spada corta', 1),
            ('oggetto', 'Arco corto', 1),
            ('oggetto', 'Munizioni', 20),
            ('oggetto', 'Faretra', 1),
            ('oggetto', 'Arnesi da scasso', 1),
            ('dotazione', 'Dotazione da scassinatore'),
            ('denaro', 8, 'mo'),
        ],
        'B': [('denaro', 100, 'mo')],
    },
    'Mago': {
        'A': [
            ('oggetto', 'Pugnale', 2),
            ('focus', 'Focus arcano', 'Bastone (anche bastone ferrato)', 1),
            ('oggetto', 'Tunica', 1),
            ('oggetto', 'Libro', 1),
            ('dotazione', 'Dotazione da studioso'),
            ('denaro', 5, 'mo'),
        ],
        'B': [('denaro', 55, 'mo')],
    },
    'Monaco': {
        'A': [
            ('oggetto', 'Lancia', 1),
            ('oggetto', 'Pugnale', 5),
            ('dotazione', 'Dotazione da esploratore'),
            ('denaro', 11, 'mo'),
        ],
        'B': [('denaro', 50, 'mo')],
    },
    'Paladino': {
        'A': [
            ('oggetto', 'Cotta di maglia', 1),
            ('oggetto', 'Scudo', 1),
            ('oggetto', 'Spada lunga', 1),
            ('oggetto', 'Giavellotto', 6),
            ('oggetto', 'Simbolo sacro', 1),
            ('dotazione', 'Dotazione da sacerdote'),
            ('denaro', 9, 'mo'),
        ],
        'B': [('denaro', 150, 'mo')],
    },
    'Ranger': {
        'A': [
            ('oggetto', 'Armatura di cuoio borchiato', 1),
            ('oggetto', 'Scimitarra', 1),
            ('oggetto', 'Spada corta', 1),
            ('oggetto', 'Arco lungo', 1),
            ('oggetto', 'Munizioni', 20),
            ('oggetto', 'Faretra', 1),
            ('focus', 'Focus druidico', 'Rametto di vischio', 1),
            ('dotazione', 'Dotazione da esploratore'),
            ('denaro', 7, 'mo'),
        ],
        'B': [('denaro', 150, 'mo')],
    },
    'Stregone': {
        'A': [
            ('oggetto', 'Lancia', 1),
            ('oggetto', 'Pugnale', 2),
            ('focus', 'Focus arcano', 'Cristallo', 1),
            ('dotazione', 'Dotazione da avventuriero'),
            ('denaro', 28, 'mo'),
        ],
        'B': [('denaro', 50, 'mo')],
    },
    'Warlock': {
        'A': [
            ('oggetto', 'Armatura di cuoio', 1),
            ('oggetto', 'Falcetto', 1),
            ('oggetto', 'Pugnale', 2),
            ('focus', 'Focus arcano', 'Globo', 1),
            ('oggetto', 'Libro', 1),
            ('dotazione', 'Dotazione da studioso'),
            ('denaro', 15, 'mo'),
        ],
        'B': [('denaro', 100, 'mo')],
    },
}

# Contenuto delle 7 dotazioni, verificato a mano sul campo 'descrizione' di
# ciascuna entità "Dotazione *" (es. "Una dotazione da esploratore contiene
# i seguenti oggetti: zaino, giaciglio, 2 ampolle di olio, ..."). 'ampolla
# di olio' risolve su 'Olio' (l'ampolla è l'unità di vendita di Olio, non il
# contenitore generico 'Ampolla'); 'campana' su 'Campanella' (variante
# informale). Le 10 ampolle di olio della Dotazione da studioso stanno a
# inizio pagina nel PDF: il preprocessore ne perdeva il numero insieme al
# numero di pagina (esito 73).
_DOTAZIONI_CONTENUTO = {
    'Dotazione da avventuriero': [
        ('Zaino', 1), ('Triboli', 1), ('Piede di porco', 1), ('Olio', 2),
        ('Razioni', 10), ('Corda', 1), ('Acciarino con pietra focaia', 1),
        ('Torcia', 10), ('Otre', 1),
    ],
    'Dotazione da diplomatico': [
        ('Forziere', 1), ('Abiti eleganti', 1), ('Inchiostro', 1),
        ('Pennino', 5), ('Lampada', 1),
        ('Custodia per mappe o pergamene', 2), ('Olio', 4), ('Carta', 5),
        ('Pergamena', 5), ('Profumo', 1), ('Acciarino con pietra focaia', 1),
    ],
    'Dotazione da esploratore': [
        ('Zaino', 1), ('Giaciglio', 1), ('Olio', 2), ('Razioni', 10),
        ('Corda', 1), ('Acciarino con pietra focaia', 1), ('Torcia', 10),
        ('Otre', 1),
    ],
    'Dotazione da intrattenitore': [
        ('Zaino', 1), ('Giaciglio', 1), ('Campanella', 1),
        ('Lanterna a lente sporgente', 1), ('Costume', 3), ('Specchio', 1),
        ('Olio', 8), ('Razioni', 9), ('Otre', 1),
    ],
    'Dotazione da sacerdote': [
        ('Zaino', 1), ('Coperta', 1), ('Acqua santa', 1), ('Lampada', 1),
        ('Razioni', 7), ('Tunica', 1), ('Acciarino con pietra focaia', 1),
    ],
    'Dotazione da scassinatore': [
        ('Zaino', 1), ('Sfere metalliche', 1), ('Campanella', 1),
        ('Candela', 10), ('Piede di porco', 1), ('Lanterna schermabile', 1),
        ('Olio', 7), ('Razioni', 5), ('Corda', 1),
        ('Acciarino con pietra focaia', 1), ('Otre', 1),
    ],
    'Dotazione da studioso': [
        ('Zaino', 1), ('Libro', 1), ('Inchiostro', 1), ('Pennino', 1),
        ('Lampada', 1), ('Olio', 10), ('Pergamena', 10),
        ('Acciarino con pietra focaia', 1),
    ],
}


def _id_focus_variante(parent, variante):
    """Stesso schema id di _costruisci_focus_incantesimo_generici:
    make_id('<variante> (<parent>)')."""
    return make_id(f'{variante} ({parent})')


def _costruisci_oggetti_dotazioni(entita):
    """Popola oggetti_dotazioni per le 7 entità 'Dotazione *' reali, usando
    _DOTAZIONI_CONTENUTO come sorgente dei contenuti verificati a mano."""
    righe = []
    for e in entita:
        if e.get('tipo') != 'oggetti' or e.get('nome') not in _DOTAZIONI_CONTENUTO:
            continue
        did = make_id(e['nome'])
        for nome_oggetto, quantita in _DOTAZIONI_CONTENUTO[e['nome']]:
            righe.append(OrderedDict([
                ('id', _id_figlia(did, 'cont', nome_oggetto)),
                ('id_dotazione', did),
                ('id_oggetto', make_id(nome_oggetto)),
                ('quantita', quantita),
            ]))
    return righe


def _righe_equipaggiamento_opzioni(cid, nome_classe):
    """Espande _EQUIPAGGIAMENTO_INIZIALE_CLASSI[nome_classe] in righe
    classi_equipaggiamento_opzioni, espandendo ogni riferimento a una
    dotazione nei suoi contenuti reali (non un riferimento alla dotazione
    stessa, per non obbligare i consumatori a un'ulteriore risoluzione)."""
    spec = _EQUIPAGGIAMENTO_INIZIALE_CLASSI.get(nome_classe)
    if not spec:
        return []
    righe = []
    idx = 0
    for opzione, elementi in spec.items():
        for el in elementi:
            idx += 1
            tipo = el[0]
            if tipo == 'denaro':
                _, quantita, moneta = el
                valore_oro = quantita * _CONV_MONETA_ORO.get(moneta, 1.0)
                righe.append(OrderedDict([
                    ('id', _id_figlia(cid, 'eq', opzione, idx)),
                    ('id_classe', cid),
                    ('opzione', opzione),
                    ('id_oggetto', None),
                    ('quantita', 1),
                    ('borsellino', [OrderedDict([
                        ('quantità', quantita),
                        ('valuta', OrderedDict([
                            ('tipo-moneta', moneta),
                            ('valore-in-monete-oro', valore_oro),
                        ])),
                    ])]),
                ]))
            elif tipo == 'oggetto':
                _, nome_oggetto, quantita = el
                righe.append(OrderedDict([
                    ('id', _id_figlia(cid, 'eq', opzione, idx)),
                    ('id_classe', cid),
                    ('opzione', opzione),
                    ('id_oggetto', make_id(nome_oggetto)),
                    ('quantita', quantita),
                    ('borsellino', None),
                ]))
            elif tipo == 'focus':
                _, parent, variante, quantita = el
                righe.append(OrderedDict([
                    ('id', _id_figlia(cid, 'eq', opzione, idx)),
                    ('id_classe', cid),
                    ('opzione', opzione),
                    ('id_oggetto', _id_focus_variante(parent, variante)),
                    ('quantita', quantita),
                    ('borsellino', None),
                ]))
            elif tipo == 'dotazione':
                _, nome_dotazione = el
                for nome_oggetto, quantita in _DOTAZIONI_CONTENUTO.get(
                        nome_dotazione, []):
                    idx += 1
                    righe.append(OrderedDict([
                        ('id', _id_figlia(cid, 'eq', opzione, idx)),
                        ('id_classe', cid),
                        ('opzione', opzione),
                        ('id_oggetto', make_id(nome_oggetto)),
                        ('quantita', quantita),
                        ('borsellino', None),
                    ]))
    return righe


# enum NomeAbilita dello swagger; la chiave senza spazi serve a riconoscere
# anche i nomi spezzati dall'estrazione PDF ("Intimi dire", "Perce zione")
_ABILITA = ['Acrobazia', 'Atletica', 'Arcano', 'Addestrare Animali',
            'Furtività', 'Rapidità di mano', 'Religione', 'Sopravvivenza',
            'Persuasione', 'Inganno', 'Intimidire', 'Indagare', 'Storia',
            'Medicina', 'Natura', 'Percezione', 'Intrattenere', 'Intuizione']
_ABILITA_PER_CHIAVE = {re.sub(r'\s+', '', a.lower()): a for a in _ABILITA}
_NUMERI_PAROLA = {'una': 1, 'uno': 1, 'due': 2, 'tre': 3, 'quattro': 4,
                  'cinque': 5}


def _elenco_caratteristiche(testo):
    """ "Forza e Costituzione" / "Forza o Destrezza" → (["Forza", ...],
    "tutte"|"una"). Solo caratteristiche riconosciute dall'enum."""
    if not testo:
        return [], 'tutte'
    combinazione = 'una' if re.search(r'\so\s', testo) else 'tutte'
    elenco = []
    for p in re.split(r',|\se\s|\so\s', testo):
        car = ENUM_CARATTERISTICA.get(p.strip().lower())
        if car and car not in elenco:
            elenco.append(car)
    return elenco, combinazione


def _competenze_abilita(testo):
    """ "Due a scelta tra: Arcano, Storia o Natura" → {numero-scelte: 2,
    opzioni: [...], descrizione}. "Tre abilità a scelta (vedi ...)" (Bardo,
    scelta libera) → opzioni vuote."""
    if not testo:
        return None
    m = re.match(r'^\s*(\w+)', testo)
    numero = _NUMERI_PAROLA.get(m.group(1).lower(), 0) if m else 0
    opzioni = []
    if ':' in testo:
        for p in re.split(r',|\so\s', testo.split(':', 1)[1]):
            ab = _ABILITA_PER_CHIAVE.get(re.sub(r'\s+', '', p.strip().lower()))
            if ab and ab not in opzioni:
                opzioni.append(ab)
    return OrderedDict([('numero-scelte', numero), ('opzioni', opzioni),
                        ('descrizione', testo)])


# Le frasi delle competenze in armature e armi hanno poche forme: gli elenchi
# strutturati si leggono da quelle, e una forma nuova ferma la generazione.
_RE_ARMATURE_CLASSE = re.compile(r'^armature (leggere|medie|pesanti)(?:, (medie))?(?: e (medie|pesanti))?(?:(?:;| e) (scudi))?$')
_RE_ARMI_CLASSE = re.compile(r'^armi semplici(?: e (?:armi )?da guerra(?: con la proprietà (\w+)(?: o (\w+))?)?)?$')


def _categorie_armature(classe, frase):
    """ "Armature leggere e medie; scudi" → ["Leggera", "Media", "Scudo"]; None se la frase manca."""
    if not frase:
        return None
    t = frase.strip().lower()
    if t in ('nessuno', 'nessuna'):
        return []
    if not _RE_ARMATURE_CLASSE.match(t):
        raise ValueError(f'competenze di {classe}: non so leggere le armature in {frase!r}')
    return [nome for parola, nome in (('legger', 'Leggera'), ('medi', 'Media'), ('pesant', 'Pesante'), ('scud', 'Scudo')) if parola in t]


def _categorie_armi(classe, frase):
    """ "Armi semplici e armi da guerra con la proprietà accurata o leggera" →
    (["Semplice", "Marziale"], ["Accurata", "Leggera"]); (None, None) se la frase manca."""
    if not frase:
        return None, None
    t = frase.strip().lower()
    if t in ('nessuno', 'nessuna'):
        return [], None
    m = _RE_ARMI_CLASSE.match(t)
    if not m:
        raise ValueError(f'competenze di {classe}: non so leggere le armi in {frase!r}')
    categorie = ['Semplice'] + (['Marziale'] if 'da guerra' in t else [])
    return categorie, [p.capitalize() for p in m.groups() if p]


def _competenze_classe(e):
    """Caratteristiche primarie e competenze dalla tabella "Tratti del
    <classe>": estratte da sempre ma mai mappate (nessuna colonna)."""
    prim, comb = _elenco_caratteristiche(e.get('caratteristiche-primarie'))
    caratteristiche = (OrderedDict([('elenco', prim), ('combinazione', comb)])
                       if prim else None)
    ts, _ = _elenco_caratteristiche(e.get('competenze-tiri-salvezza'))
    competenze = OrderedDict([
        ('tiri-salvezza', ts),
        ('abilità', _competenze_abilita(e.get('competenze-abilità'))),
        ('armi', e.get('competenze-armi')),
        ('armature', e.get('competenze-armature')),
        ('categorie-armature', _categorie_armature(e.get('nome'), e.get('competenze-armature'))),
        ('categorie-armi', _categorie_armi(e.get('nome'), e.get('competenze-armi'))[0]),
        ('proprietà-armi-da-guerra', _categorie_armi(e.get('nome'), e.get('competenze-armi'))[1] or None),
        ('strumenti', e.get('competenze-strumenti')),
    ])
    competenze = OrderedDict((k, v) for k, v in competenze.items()
                             if v not in (None, ''))
    return caratteristiche, competenze or None


# ---- Multiclasse -----------------------------------------------------------
# Le regole del multiclasse (SRD pp. 27-29) arrivano dal preprocessore in
# un'entità di tipo "multiclasse": le frasi "Come personaggio multiclasse" di
# ogni classe, le classi i cui livelli contano per intero o per metà nel
# calcolo degli slot, la classe con la Magia del patto e la tabella
# "Incantatore multiclasse". Qui le frasi diventano struttura: la lettura di
# ogni frase è fissata a mano e vale solo se il PDF dice ancora la stessa
# cosa, altrimenti la generazione si ferma.

_MULTICLASSE_ESTRATTO = {}


def _imposta_multiclasse(entita):
    """Tiene da parte l'entità "multiclasse" per i mapper delle classi."""
    trovate = [e for e in entita if e.get('tipo') == 'multiclasse']
    if len(trovate) != 1:
        raise SystemExit(f'multiclasse: nell\'estratto ci sono {len(trovate)} entità di tipo "multiclasse", ne serve una '
                         '(rigenerare l\'estratto con srd_preprocessor.py)')
    _MULTICLASSE_ESTRATTO.clear()
    _MULTICLASSE_ESTRATTO.update(trovate[0])


def _progressione_incantesimi(nome):
    """Come i livelli della classe contano per gli slot di un multiclasse."""
    m = _MULTICLASSE_ESTRATTO
    if nome in m['livelli-interi']:
        return 'completa'
    if nome in m['livelli-meta']:
        return 'metà'
    if nome == m['magia-del-patto']:
        return 'patto'
    return None


def _multiclasse(testo, armature=(), armi_da_guerra=False, abilita=None, strumenti=None):
    d = OrderedDict([('testo', testo), ('armature', list(armature)), ('armi-da-guerra', armi_da_guerra)])
    if abilita:
        d['abilità'] = OrderedDict([('numero-scelte', abilita[0]), ('dalla-lista-della-classe', abilita[1])])
    if strumenti:
        d['strumenti'] = strumenti
    return d


# La lettura di ogni frase "Come personaggio multiclasse": vale per il testo
# indicato, che deve essere quello estratto dal PDF.
_MULTICLASSE = {
    'Barbaro': _multiclasse('Dado Vita, competenza nelle armi da guerra e negli scudi.', ['Scudo'], True),
    'Bardo': _multiclasse("Dado Vita, competenza in un'abilità a scelta, competenza in uno strumento musicale a scelta e competenza nelle armature leggere.",
                          ['Leggera'], abilita=(1, False), strumenti='uno strumento musicale a scelta'),
    'Chierico': _multiclasse('Dado Vita, competenza nelle armature leggere, medie e negli scudi.', ['Leggera', 'Media', 'Scudo']),
    'Druido': _multiclasse('Dado Vita e competenza nelle armature leggere e negli scudi.', ['Leggera', 'Scudo']),
    'Guerriero': _multiclasse('Dado Vita, competenza nelle armi da guerra, nelle armature leggere, medie e negli scudi.', ['Leggera', 'Media', 'Scudo'], True),
    'Ladro': _multiclasse("Dado Vita, competenza in un'abilità a scelta dalla lista delle abilità del ladro, competenza negli arnesi da scasso e nelle armature leggere.",
                          ['Leggera'], abilita=(1, True), strumenti='arnesi da scasso'),
    'Mago': _multiclasse('Dado Vita.'),
    'Monaco': _multiclasse('Dado Vita.'),
    'Paladino': _multiclasse('Dado Vita, competenza nelle armi da guerra, nelle armature leggere, medie e negli scudi.', ['Leggera', 'Media', 'Scudo'], True),
    'Ranger': _multiclasse("Dado Vita, competenza nelle armi da guerra, competenza in un'abilità a scelta dalla lista delle abilità del ranger, oltre che competenza in armature leggere, medie e scudi.",
                           ['Leggera', 'Media', 'Scudo'], True, abilita=(1, True)),
    'Stregone': _multiclasse('Dado Vita.'),
    'Warlock': _multiclasse('Dado Vita e competenza nelle armature leggere.', ['Leggera']),
}


def _multiclasse_classe(nome):
    """Ciò che la classe dà come seconda classe, se la frase del PDF è quella
    per cui la lettura è stata fissata."""
    estratta = _MULTICLASSE_ESTRATTO['classi'].get(nome)
    letta = _MULTICLASSE.get(nome)
    if estratta is None or letta is None or letta['testo'] != estratta:
        raise SystemExit(f'multiclasse: la frase "Come personaggio multiclasse" di {nome} nel PDF è {estratta!r}, '
                         f'la lettura fissata in _MULTICLASSE vale per {letta["testo"] if letta else None!r}')
    _conta('classi: competenze da multiclasse')
    return letta


_RE_CARATTERISTICA_INCANTATORE = (
    re.compile(r'\b(Forza|Destrezza|Costituzione|Intelligenza|Saggezza|Carisma) è la caratteristica da incantatore (?:usata )?per gli incantesimi da \w+'),
    re.compile(r'\bLa caratteristica da incantatore per gli incantesimi da \w+ è (?:il |la )?(Forza|Destrezza|Costituzione|Intelligenza|Saggezza|Carisma)\b'),
)


def _caratteristica_incantatore(e):
    """La caratteristica da incantatore della classe, dalla frase fissa del
    privilegio Incantesimi (o Magia del patto). Una classe che ha gli slot e
    non la dice, o che ne dice più d'una, ferma la generazione."""
    testo = json.dumps(e.get('privilegi') or [], ensure_ascii=False)
    trovate = {m.group(1) for r in _RE_CARATTERISTICA_INCANTATORE for m in r.finditer(testo)}
    attesa = _progressione_incantesimi(e['nome']) is not None
    if len(trovate) > 1 or (attesa and not trovate) or (trovate and not attesa):
        raise SystemExit(f'caratteristica da incantatore di {e["nome"]}: trovate {sorted(trovate)}, '
                         f'{"attesa" if attesa else "non attesa"} secondo la regola sugli slot del multiclasse')
    if trovate:
        _conta('classi: caratteristica da incantatore')
    return next(iter(trovate), None)


def _regola_incantatore_multiclasse(accumulato):
    righe = []
    for livello, slot in enumerate(_MULTICLASSE_ESTRATTO['slot'], 1):
        riga = OrderedDict([('Livello', str(livello))])
        for n in range(1, 10):
            riga[str(n)] = str(slot[n - 1]) if n <= len(slot) else '—'
        righe.append(riga)
    interi = [n.lower() for n in _MULTICLASSE_ESTRATTO['livelli-interi']]
    meta = [n.lower() for n in _MULTICLASSE_ESTRATTO['livelli-meta']]
    accumulato.setdefault('regole', []).append(OrderedDict([
        ('id', make_id('Incantatore multiclasse')),
        ('nome', 'Incantatore multiclasse'),
        ('descrizione', f"Per determinare gli slot incantesimo disponibili, il personaggio somma tutti i suoi livelli nelle classi del {', '.join(interi[:-1])} e {interi[-1]} "
                        f"e metà dei suoi livelli (arrotondati per eccesso) nelle classi del {' e del '.join(meta)}. Cercherà poi "
                        "questo totale nella colonna Livello della tabella Incantatore multiclasse."),
        ('doc_riferimento', DOC),
        ('tabelle', [righe]),
    ]))


# Opzioni di classe (esito 77): le opzioni di Metamagia dello stregone e le
# Suppliche occulte del warlock, che il PDF elenca dopo la descrizione della
# classe e che il personaggio sceglie. Ogni gruppo dice da quale privilegio
# viene, quante opzioni spettano a ogni livello della classe e, per ogni
# opzione, il prerequisito (testo e, dove si legge, livello minimo e altre
# opzioni richieste), se è ripetibile e quanti punti stregoneria costa.
# Quante opzioni: per lo stregone dal testo del privilegio Metamagia (due al
# 2º livello, due in più al 10º e al 17º), per il warlock dalla colonna
# "Suppliche occulte" della progressione.
_OPZIONI_DI_CLASSE = {
    'Stregone': dict(privilegio='Metamagia', livello_privilegio=2,
                     frasi=('ottiene due opzioni di Metamagia',
                            'Lo stregone ottiene due ulteriori opzioni al 10º livello e altre due al 17º livello'),
                     numero=[(2, 2), (10, 4), (17, 6)], risorsa='Punti stregoneria'),
    'Warlock': dict(privilegio='Suppliche occulte', colonna='suppliche-occulte'),
}
_RE_COSTO_METAMAGIA = re.compile(r'^Costo: (\d+) punt[oi] stregoneria\b')
_RE_PREREQUISITO_LIVELLO = re.compile(r'\b(?:warlock|stregone) di (\d+)º livello o superiore', re.I)
_RE_PREREQUISITO_SUPPLICA = re.compile(r'^supplica (?:del |della |dello )?(.+)$', re.I)


def _opzioni_di_classe(e, cid):
    regola = _OPZIONI_DI_CLASSE.get(e.get('nome'))
    opz = e.get('opzioni')
    if regola is None:
        if opz:
            raise ValueError(f"{e.get('nome')}: opzioni di classe senza una regola in _OPZIONI_DI_CLASSE")
        return None
    voci = (opz or {}).get('voci') if isinstance(opz, dict) else None
    if not voci:
        raise ValueError(f"{e['nome']}: mancano le opzioni ({regola['privilegio']}) nell'estratto")
    privilegio = next((pr for pr in e.get('privilegi') or [] if pr.get('nome') == regola['privilegio']), None)
    if privilegio is None:
        raise ValueError(f"{e['nome']}: manca il privilegio {regola['privilegio']}")
    if 'frasi' in regola:
        for frase in regola['frasi']:
            if frase not in str(privilegio.get('testo') or ''):
                raise ValueError(f"{e['nome']}: il privilegio {regola['privilegio']} non dice più {frase!r}")
        numero = regola['numero']
    else:
        numero, prima = [], None
        for r in e.get('progressione') or []:
            n = int(r[regola['colonna']])
            if n != prima:
                numero.append((int(r['livello']), n))
                prima = n
        if not numero:
            raise ValueError(f"{e['nome']}: la progressione non ha la colonna {regola['colonna']!r}")
    gid = _id_figlia(cid, 'opzioni', regola['privilegio'])
    ids = {v['nome'].lower(): _id_figlia(cid, 'opzione', v['nome']) for v in voci}
    opzioni = []
    for v in voci:
        testo = str(v.get('testo') or '').strip()
        o = OrderedDict([('id', ids[v['nome'].lower()]), ('nome', v['nome']), ('descrizione', testo)])
        prerequisito = (v.get('prerequisito') or '').strip()
        if prerequisito:
            o['prerequisito'] = prerequisito
            m = _RE_PREREQUISITO_LIVELLO.search(prerequisito)
            if m:
                o['livello-minimo'] = int(m.group(1))
            richieste = []
            for parte in prerequisito.split(', '):
                m = _RE_PREREQUISITO_SUPPLICA.match(parte.strip())
                if m:
                    citata = ids.get(m.group(1).strip().lower())
                    if citata is None:
                        raise ValueError(f"{e['nome']}: {v['nome']} richiede {m.group(1)!r}, che non è tra le opzioni")
                    richieste.append(citata)
            if richieste:
                o['id-opzioni-richieste'] = richieste
        if re.search(r'\bRipetibile\.', testo):
            o['ripetibile'] = True
        if regola.get('risorsa'):
            m = _RE_COSTO_METAMAGIA.match(testo)
            if not m:
                raise ValueError(f"{e['nome']}: {v['nome']} non comincia con il costo in punti stregoneria")
            o['consumo-risorsa'] = OrderedDict([('nome-risorsa', regola['risorsa']), ('quantità', int(m.group(1)))])
        opzioni.append(o)
    _conta('classi: opzioni di classe', len(opzioni))
    return [OrderedDict([
        ('id', gid),
        ('nome', opz.get('nome-sezione') or regola['privilegio']),
        ('privilegio', regola['privilegio']),
        ('numero-per-livello', [OrderedDict([('livello', l), ('numero', n)]) for l, n in numero]),
        ('opzioni', opzioni),
    ])]


def map_classe(e):
    """
    classi + classi_proprieta (1 per livello, id testuale) + classi_tratti
    (id_proprieta testuale → niente CTE necessaria).
    """
    cid = make_id(e['nome'])
    caratteristiche_primarie, competenze = _competenze_classe(e)
    riga = OrderedDict([
        ('id', cid),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione')),
        ('doc_riferimento', DOC),
        ('dado_vita', _dado_vita(e.get('dado-vita'))),
        ('caratteristiche_primarie', caratteristiche_primarie),
        ('competenze', competenze),
        ('caratteristica_incantatore', _caratteristica_incantatore(e)),
        ('progressione_incantesimi', _progressione_incantesimi(e['nome'])),
    ])
    riga['multiclasse'] = _multiclasse_classe(e['nome'])
    riga['opzioni_di_classe'] = _opzioni_di_classe(e, cid)
    out = {'classi': [riga]}
    righe_equip = _righe_equipaggiamento_opzioni(cid, e['nome'])
    if righe_equip:
        out['classi_equipaggiamento_opzioni'] = righe_equip
    prog = e.get('progressione') or []
    privilegi = e.get('privilegi') or []
    priv_per_liv = {}
    for p in privilegi:
        try:
            liv = int(str(p.get('livello')).strip())
        except (TypeError, ValueError):
            continue
        priv_per_liv.setdefault(liv, []).append(p)
    priv_per_liv = _espandi_privilegi_ricorrenti(priv_per_liv)
    oltre_slot = _incantesimi_oltre_gli_slot(privilegi)

    righe_prop = []
    righe_tratti = []
    for p in prog:
        try:
            liv = int(str(p.get('livello')).strip())
        except (TypeError, ValueError):
            continue
        prop_id = _id_figlia(cid, 'prop', liv)
        righe_prop.append(OrderedDict([
            ('id', prop_id),
            ('id_classe', cid),
            ('livello_classe', liv),
            ('bonus_competenza', parse_modificatore(p.get('bonus-competenza'))
             or 2),
            ('incantesimi_di_classe', _incantesimi_di_classe(
                p, max([v for l, v in oltre_slot.items() if l <= liv], default=None))),
            ('modificatori_velocita', _parse_movimento_senza_armatura(
                p.get('movimento-senza-armatura'))),
        ]))
        for t in priv_per_liv.get(liv, []):
            tr = _tratto_jsonb(t, 'Classe', cid)
            tr['id'] = _id_figlia(cid, 'tratto', t.get('nome', 'x'), liv)
            righe_tratti.append(_tratto_riga_figlia(
                tr, 'Classe', cid, 'Classe',
                id_proprieta=prop_id, livello=liv))
    if righe_prop:
        out['classi_proprieta'] = righe_prop
    if righe_tratti:
        out['tratti'] = righe_tratti
    righe_risorse = _costruisci_risorse_classe(prog, cid)
    if righe_risorse:
        out['classi_risorse'] = righe_risorse
    return out


def map_sottoclasse(e):
    """sottoclassi + sottoclassi_proprieta + sottoclassi_tratti (id testuali)."""
    sid = make_id(e['nome'])
    cid = make_id(e['classe']) if e.get('classe') else None
    riga = OrderedDict([
        ('id', sid),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione')),
        ('doc_riferimento', DOC),
        ('id_classe', cid),
    ])
    out = {'sottoclassi': [riga]}
    privilegi = e.get('privilegi') or []
    righe_prop = []
    righe_tratti = []
    prop_per_liv = {}
    for p in privilegi:
        try:
            liv = int(str(p.get('livello')).strip())
        except (TypeError, ValueError):
            continue
        if liv not in prop_per_liv:
            prop_id = _id_figlia(sid, 'prop', liv)
            prop_per_liv[liv] = prop_id
            righe_prop.append(OrderedDict([
                ('id', prop_id),
                ('id_sottoclasse', sid),
                ('livello_classe', liv),
                ('bonus_competenza', None),
                ('incantesimi_di_classe', None),
            ]))
        tr = _tratto_jsonb(p, 'Sottoclasse', sid)
        tr['id'] = _id_figlia(sid, 'tratto', p.get('nome', 'x'), liv)
        righe_tratti.append(_tratto_riga_figlia(
            tr, 'Sottoclasse', sid, 'Sottoclasse',
            id_proprieta=prop_per_liv[liv], livello=liv))
    if righe_prop:
        out['sottoclassi_proprieta'] = righe_prop
    if righe_tratti:
        out['tratti'] = righe_tratti
    return out


def map_regola(e):
    """regole (con colonna JSONB tabelle) + regole_sottopunti."""
    rid = make_id(e['nome'])
    riga = OrderedDict([
        ('id', rid),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione')),
        ('doc_riferimento', DOC),
        ('tabelle', e.get('tabelle')),   # JSONB: array di tabelle o NULL
    ])
    out = {'regole': [riga]}
    sotto = e.get('sottopunti') or []
    if sotto:
        out['regole_sottopunti'] = [
            OrderedDict([
                ('id', _id_figlia(rid, 'sp', s.get('nome', i))),
                ('id_regola', rid),
                ('nome', s.get('nome')),
                ('descrizione', s.get('descrizione') or s.get('testo')),
            ]) for i, s in enumerate(sotto)
        ]
    return out


def map_linguaggio(e):
    """linguaggi."""
    lid = make_id(e['nome'])
    # «standard» o «rara» (la tabella da cui viene) va in tipo, non nella
    # descrizione: l'SRD 2024 non descrive le singole lingue (esito 86)
    riga = OrderedDict([
        ('id', lid),
        ('nome', e['nome']),
        ('descrizione', e.get('descrizione') or ''),
        ('tipo', e.get('categoria') if e.get('categoria') in ('standard', 'rara') else None),
        ('doc_riferimento', DOC),
    ])
    return {'linguaggi': [riga]}


# dispatch tipo-entità → funzione mapper
MAPPERS = {
    'incantesimi': map_incantesimo,
    'mostri': map_mostro,
    'oggetti': map_oggetto,
    'specie': map_specie,
    'maestrie': map_maestria,
    'talenti': map_talento,
    'condizioni': map_condizione,
    'background': map_background,
    'classi': map_classe,
    'sottoclassi': map_sottoclasse,
    'regole': map_regola,
    'linguaggi': map_linguaggio,
    'budget-pe': map_budget_pe,
}

# ordine di emissione (padri prima delle figlie, per le FK)
ORDINE_TABELLE = [
    'linguaggi',
    'oggetti', 'oggetti_dotazioni', 'proprieta_magiche_oggetto', 'effetti_magici_oggetto',
    'armi', 'armi_danno', 'armi_proprieta', 'armi_azioni', 'armature',
    'utensili', 'utensili_utilizzo', 'utensili_tipo_creazione', 'utensili_varianti',
    'attrezzature_avventuriero', 'attrezzature_variazioni',
    'focus_incantesimo', 'focus_incantesimo_variazioni', 'focus_incantesimo_classi',
    'cavalcature_veicoli',
    'cibi_bevande_alloggi',
    'maestrie', 'maestrie_armi',
    'condizioni', 'talenti', 'incontri_budget_pe',
    'specie', 'specie_velocita', 'specie_lingue', 'specie_lignaggi',
    'incantesimi', 'incantesimi_componenti',
    'mostri', 'mostri_velocita', 'mostri_caratteristiche', 'mostri_abilita',
    'mostri_difese', 'mostri_sensi',
    'mostri_punti_esperienza', 'mostri_attacchi',
    'mostri_azioni', 'mostri_risorse',
    'classi', 'classi_equipaggiamento_opzioni',
    'classi_proprieta', 'classi_risorse',
    'sottoclassi', 'sottoclassi_proprieta',
    # queste 3 dipendono sia da 'classi'/'sottoclassi' che, per le prime due,
    # anche da 'incantesimi' (FK id_classe/id_sottoclasse/id_incantesimo) —
    # vanno scritte dopo tutti e tre i blocchi, non raggruppate con le
    # tabelle 'incantesimi_*'/'classi_*' a cui assomigliano per nome.
    'classi_sottoclassi', 'incantesimi_classi', 'sottoclassi_incantesimi',
    # tabella unica per i tratti di Classe/Sottoclasse/Mostro/Specie/Talento
    # (consolida le precedenti classi_tratti/sottoclassi_tratti/
    # mostri_tratti/specie_tratti/talenti_benefici) — nessun vincolo FK
    # reale la obbliga a questa posizione (owner_id non è vincolata a
    # livello DB), ma va comunque dopo tutte le tabelle proprietarie per
    # coerenza logica.
    'tratti',
    'background', 'background_caratteristiche',
    'background_competenze_abilita', 'background_competenze_utensili',
    'background_equipaggiamento_opzione_a',
    'regole', 'regole_sottopunti',
]


def _costruisci_maestrie_armi(entita):
    """
    Costruisce le righe maestrie_armi incrociando gli oggetti di tipo 'Arma'
    con le maestrie che dichiarano di possedere. L'associazione non è sulla
    maestria ma sull'oggetto-arma stesso:
    - armi mondane hanno un campo 'maestria' diretto (es. "Ascia" → "maestria":
      "Vessazione");
    - armi magiche multi-variante (es. "Ammazzadraghi", utilizzabile come più
      armi base) hanno 'maestria' annidato per ciascuna variante in
      attacchi[].maestria — in quel caso l'oggetto viene associato a tutte le
      maestrie distinte che compaiono tra le sue varianti.
    """
    righe = []
    visti = set()
    for e in entita:
        if e.get('tipo') != 'oggetti':
            continue
        if (e.get('tipo-oggetto') or '').lower() != 'arma':
            continue
        oid = make_id(e['nome'])

        nomi_maestrie = set()
        if e.get('maestria'):
            nomi_maestrie.add(e['maestria'])
        for a in (e.get('attacchi') or []):
            if isinstance(a, dict) and a.get('maestria'):
                nomi_maestrie.add(a['maestria'])

        for nome_maestria in sorted(nomi_maestrie):
            mid = make_id(nome_maestria)
            chiave = (mid, oid)
            if chiave in visti:
                continue
            visti.add(chiave)
            righe.append(OrderedDict([
                ('id', f'{mid}-{oid}'),
                ('id_maestria', mid),
                ('id_arma', oid),
            ]))
    return righe


# Alcune condizioni dell'ElencoCondizioni dello swagger non sono documentate
# nel capitolo "Condizioni" della SRD (dove il glossario le marca con il
# descrittore "[condizione]"), ma altrove: "In fiamme" è un pericolo del
# glossario delle regole, "Sorpreso" è descritto nella voce "Sorpresa" dello
# stesso glossario (rimando a "Combattimento" > "Iniziativa"). _parse_glossario
# le classifica quindi come 'regole'; qui le duplichiamo come condizioni a sé
# stanti, riusando il testo già estratto.
_REGOLE_COME_CONDIZIONI = {
    'In fiamme': 'In fiamme',
    'Sorpresa': 'Sorpreso',
}


def _costruisci_condizioni_extra(entita):
    """Duplica come condizioni le regole del glossario che rappresentano in
    realtà condizioni (vedi _REGOLE_COME_CONDIZIONI)."""
    righe = []
    for e in entita:
        if e.get('tipo') != 'regole':
            continue
        nome_condizione = _REGOLE_COME_CONDIZIONI.get(e.get('nome'))
        if not nome_condizione:
            continue
        righe.append(map_condizione({
            'nome': nome_condizione,
            'descrizione': e.get('descrizione'),
        })['condizioni'][0])
    return righe


def _costruisci_classi_sottoclassi(entita):
    """
    Costruisce le righe classi_sottoclassi incrociando le sottoclassi con la
    classe a cui appartengono (ogni entità sottoclasse dichiara già 'classe':
    stesso pattern di _costruisci_maestrie_armi, nessuna nuova estrazione
    necessaria).
    """
    righe = []
    for e in entita:
        if e.get('tipo') != 'sottoclassi':
            continue
        if not e.get('classe'):
            continue
        cid = make_id(e['classe'])
        sid = make_id(e['nome'])
        righe.append(OrderedDict([
            ('id', f'{cid}-{sid}'),
            ('id_classe', cid),
            ('id_sottoclasse', sid),
        ]))
    return righe


def _incantesimi_tabella_a_righe(tabelle):
    """
    Converte una tabella embedded in un privilegio di sottoclasse (stessa
    forma già letta per Regola.tabelle: {intestazioni, righe}) in coppie
    (livello:int, nome_incantesimo). Riconosce solo le tabelle con colonne
    'livello'/'incantesimi' (es. "Incantesimi del Dominio della Vita"),
    ignora le altre (es. le tabelle di progressione di Forma selvatica/Fonte
    di magia, che non sono liste di incantesimi). "Aiuto, benedizione, cura
    ferite e ristorare" → nomi separati su virgola e sulla congiunzione " e ".
    """
    if not tabelle:
        return []
    out = []
    for tab in tabelle:
        intestazioni = [str(h).lower() for h in (tab.get('intestazioni') or [])]
        if 'livello' not in intestazioni or 'incantesimi' not in intestazioni:
            continue
        for riga in tab.get('righe') or []:
            try:
                liv = int(str(riga.get('livello')).strip())
            except (TypeError, ValueError):
                continue
            for pezzo in (riga.get('incantesimi') or '').split(','):
                pezzo = pezzo.strip()
                # la " e " separa due incantesimi, ma non dentro un nome che
                # la contiene ("Protezione dal bene e dal male")
                nomi = [pezzo] if pezzo.lower() in _NOMI_INCANTESIMI else re.split(r'\s+e\s+', pezzo)
                for nome in nomi:
                    nome = nome.strip()
                    if nome:
                        out.append((liv, nome))
    return out


def _costruisci_incantesimi_sottoclasse(entita):
    """
    Incrocia le tabelle "incantesimi di dominio/patrono/giuramento" embedded
    nei privilegi di sottoclasse con gli incantesimi reali, per popolare
    sottoclassi_incantesimi (id-riferimento leggero, stesso pattern di
    _costruisci_maestrie_armi). id_proprieta punta sempre alla proprietà del
    privilegio che dichiara la tabella (il livello a cui la funzionalità
    viene concessa), 'livello' traccia invece il livello di sblocco del
    singolo incantesimo.

    I nomi che non corrispondono esattamente (senza riguardo alle maiuscole)
    a un incantesimo del catalogo vengono scartati, senza tentare
    corrispondenze approssimate. Dal 13/10/2026 il preprocessore legge le
    tabelle dentro la loro colonna e le 4 sottoclassi hanno tutte le 40 voci
    (esito 72): uno scarto qui è di nuovo il segno di una tabella sporca.
    """
    nomi_incantesimo = {
        e['nome'].lower(): make_id(e['nome'])
        for e in entita if e.get('tipo') == 'incantesimi'
    }
    righe = []
    for e in entita:
        if e.get('tipo') != 'sottoclassi':
            continue
        sid = make_id(e['nome'])
        for p in (e.get('privilegi') or []):
            try:
                liv_privilegio = int(str(p.get('livello')).strip())
            except (TypeError, ValueError):
                continue
            prop_id = _id_figlia(sid, 'prop', liv_privilegio)
            for liv, nome in _incantesimi_tabella_a_righe(p.get('tabelle')):
                iid = nomi_incantesimo.get(nome.lower())
                if not iid:
                    continue
                righe.append(OrderedDict([
                    ('id', _id_figlia(sid, 'inc', liv, nome)),
                    ('id_sottoclasse', sid),
                    ('id_proprieta', prop_id),
                    ('livello', liv),
                    ('id_incantesimo', iid),
                ]))
    return righe


def prepara_contesto(entita):
    """Dati trasversali che alcuni mapper per-entità devono conoscere (oggi:
    i nomi del catalogo oggetti, per risolvere l'equipaggiamento dei mostri).
    Va chiamata prima dei mapper; processa() lo fa da sé."""
    _imposta_multiclasse(entita)
    _NOMI_OGGETTI.clear()
    _NOMI_INCANTESIMI.clear()
    for e in entita:
        if e.get('tipo') == 'oggetti' and e.get('nome'):
            _NOMI_OGGETTI.setdefault(e['nome'].lower(), e['nome'])
        if e.get('tipo') == 'incantesimi' and e.get('nome'):
            _NOMI_INCANTESIMI.setdefault(e['nome'].lower(), e['nome'])


# ---- swagger v2.0: tratti di specie, privilegi di classe/sottoclasse e
# benefici dei talenti strutturati
#
# Parser generico (forme fisse, solo benefici del proprietario) + tabella
# curata per i privilegi che il parser non può coprire, verificata a mano sul
# testo come _RISORSE_CLASSE. Le scelte libere in una categoria ("un'abilità
# a scelta") sono una Scelta senza opzioni; le opzioni si elencano solo
# quando il testo le restringe. I privilegi con usi a livello si collegano
# alle risorse di classe per nome (consumo-risorsa.nome-risorsa).

_RE_TR_COMP_TS = re.compile(
    r'competenza (?:in|nei) (tutti i )?tiri salvezza(?: su ([A-Z]\w+(?:(?:, | e )[A-Z]\w+)*))?', re.IGNORECASE)
_RE_TR_COMP_SCELTA = re.compile(
    r"competenza in (un'?(?:altra)?|una|due|tre|quattro)\s?abilità a (?:sua |tua )?scelta|"
    r"competenza in una combinazione di (tre) abilità o strumenti a scelta", re.IGNORECASE)
_RE_TR_COMP_ELENCO = re.compile(r"competenza nell(?:e|')\s?abilità ([A-Z][^.;]*?)(?=\.|;|$)")
_RE_TR_MAESTRIA = re.compile(
    r"maestria\b[^.]{0,40}?\b(?:in|nelle?)\s+(un'?|una|due|tre)\s+(?:abilità|competenze|delle competenze)",
    re.IGNORECASE)
_RE_TR_MAESTRIA_ELENCO = re.compile(
    r"Scegli una delle seguenti abilità in cui il personaggio ha competenza: ([A-Z][^.]*)\.[^.]*maestria", re.IGNORECASE)
_RE_TR_LINGUE = re.compile(r"(un'altra|una|due|tre) lingu[ae] a (?:sua |tua )?scelta", re.IGNORECASE)
_RE_TR_TALENTO = re.compile(r"talento(?: ([A-Z][\w ]*?))? a (?:sua |tua )?scelta", re.IGNORECASE)
_RE_TR_ASI_SCELTA = re.compile(
    r'punteggio di ([A-Z]\w+)(?:, ([A-Z]\w+))? o ([A-Z]\w+) aumenta di (\d+), fino a un massimo di (\d+)')
_RE_TR_ASI_LIBERO = re.compile(
    r'punteggio di una sua caratteristica a scelta aumenta di (\d+), fino a un massimo di (\d+)')
_RE_TR_INNESCO = re.compile(r'^(Quando|Ogni volta che)\b([^,]{5,160}),')
_NUMERI_TR = {"un": 1, "un'": 1, "una": 1, "un'altra": 1, "unaltra": 1, 'due': 2, 'tre': 3, 'quattro': 4}


def _num_tr(parola):
    return _NUMERI_TR.get((parola or 'una').lower().replace(' ', ''), 1)


def _comp_abilita(abilita, competenza='Competenza'):
    return OrderedDict([('tipo-modificatore', 'TipoModCompetenzaAbilita'),
                        ('abilità', OrderedDict([('abilità', abilita), ('competenza', True),
                                                 ('expertise', competenza == 'Expertise')])),
                        ('competenza', competenza)])


def _abilita_elenco(testo):
    """Abilità riconosciute in un elenco "Intuizione, Percezione o Sopravvivenza"."""
    return [_ABILITA_PER_CHIAVE[re.sub(r'\s+', '', p.lower())] for p in re.split(r',\s*|\s+[eo]\s+', testo)
            if re.sub(r'\s+', '', p.lower()) in _ABILITA_PER_CHIAVE]


def _scelta(categoria, numero, descrizione, opzioni=None):
    s = OrderedDict([('numero-scelte', numero), ('categoria', categoria), ('descrizione', descrizione)])
    if opzioni:
        s['opzioni'] = opzioni
    _conta('tratti: scelte')
    return s


def _competenze_e_scelte(testo):
    """(modificatori di competenza, scelte) di un tratto."""
    mods, scelte = [], []
    for m in _RE_TR_COMP_TS.finditer(testo):
        cars = ['Forza', 'Destrezza', 'Costituzione', 'Intelligenza', 'Saggezza', 'Carisma'] if m.group(1) \
            else _caratteristiche_elenco(m.group(2))
        for c in cars:
            mods.append(OrderedDict([('tipo-modificatore', 'TipoModCompetenzaTiroSalvezza'),
                                     ('caratteristica', c), ('competenza', 'Competenza')]))
    m = _RE_TR_COMP_SCELTA.search(testo)
    if m:
        n = _num_tr(m.group(1)) if m.group(1) else 3
        scelte.append(_scelta('Abilità', n, m.group(0)))
    else:
        m = _RE_TR_COMP_ELENCO.search(testo)
        if m:
            abilita = _abilita_elenco(m.group(1))
            if abilita and re.search(r'\so\s', m.group(1)):
                scelte.append(_scelta('Abilità', 1, m.group(0), [
                    OrderedDict([('nome', a), ('modificatori', [_comp_abilita(a)])]) for a in abilita]))
            else:
                mods += [_comp_abilita(a) for a in abilita]
    m = _RE_TR_MAESTRIA_ELENCO.search(testo)
    if m:
        abilita = _abilita_elenco(m.group(1))
        scelte.append(_scelta('Abilità', 1, 'Maestria (competenza raddoppiata) in una delle abilità elencate', [
            OrderedDict([('nome', a), ('modificatori', [_comp_abilita(a, 'Expertise')])]) for a in abilita]))
    else:
        m = _RE_TR_MAESTRIA.search(testo)
        if m:
            scelte.append(_scelta('Abilità', _num_tr(m.group(1)),
                                  'Maestria (competenza raddoppiata) in abilità in cui ha già competenza'))
    m = _RE_TR_LINGUE.search(testo)
    if m:
        scelte.append(_scelta('Lingua', _num_tr(m.group(1)), m.group(0)))
    m = _RE_TR_TALENTO.search(testo)
    if m and 'talento' in testo.lower():
        scelte.append(_scelta('Talento', 1, m.group(0)))
    m = _RE_TR_ASI_SCELTA.search(testo)
    if m:
        cars = [c for c in (m.group(1), m.group(2), m.group(3)) if c and c.lower() in _CAR_ABBR]
        scelte.append(_scelta('Caratteristica', 1, m.group(0), [OrderedDict([
            ('nome', _CAR_ABBR[c.lower()]), ('modificatori', [OrderedDict([
                ('tipo-modificatore', 'TipoModBonusCaratteristica'), ('caratteristica', _CAR_ABBR[c.lower()]),
                ('valore', int(m.group(4))), ('massimo', int(m.group(5)))])])]) for c in cars]))
    m = _RE_TR_ASI_LIBERO.search(testo)
    if m:
        scelte.append(_scelta('Caratteristica', 1, m.group(0)))
    return mods, scelte


_RE_RECUPERO_UNO_BREVE = re.compile(
    r'ne recupera uno dopo aver completato un riposo breve e li recupera tutti dopo un riposo lungo')


def _risorsa_tratto(testo, rid, nome):
    """Risorsa degli usi limitati di un tratto: pari al bonus di competenza o
    a un modificatore (minimo 1), oppure un solo uso, con reset ai riposi
    citati; None se il testo non ne descrive. I tratti che concedono
    incantesimi da lanciare senza slot non vengono considerati (un uso per
    ogni incantesimo, non un contatore unico)."""
    if re.search(r'senza (?:consumare|spendere) (?:uno|alcuno) slot', testo):
        return None
    formula, valore = None, None
    # il reset si legge dalla frase che pone il limite (o da quella che
    # segue): "Quando completa un riposo breve, ..." è l'innesco, non il reset
    frasi = _frasi_testo(testo)
    trovata = None
    for i, f in enumerate(frasi):
        if re.search(r'numero di volte pari al (?:valore del )?(?:suo |proprio )?bonus di competenza', f):
            formula = OrderedDict([('bonus-competenza', True)])
        else:
            m = re.search(r'numero di volte pari al (?:valore del )?(?:suo |proprio )?modificatore di (\w+)', f)
            if m and m.group(1).lower() in _CAR_ABBR:
                formula = OrderedDict([('caratteristica', _CAR_ABBR[m.group(1).lower()]), ('minimo', 1)])
            elif re.search(r"non può (?:riutilizzarlo|riutilizzare questo|farlo di nuovo|ripetere l'azione|"
                           r"usarlo di nuovo)[^.]*riposo|prima di poterlo (?:fare|lanciare) (?:di nuovo|nuovamente)", f):
                valore = 1
            else:
                continue
        trovata = ' '.join(frasi[i:i + 2]) if 'riposo' not in f else f
        break
    if not trovata or 'riposo' not in trovata:
        return None
    r = OrderedDict([('id', rid), ('nome', nome), ('valore-attuale', valore or 0),
                     ('valore-massimo', valore or 0),
                     ('reset-con-riposo-breve', bool(re.search(r'riposo breve', trovata))),
                     ('reset-con-riposo-lungo', bool(re.search(r'riposo (?:breve o )?lungo', trovata))),
                     ('reset-alba', False)])
    if formula:
        r['formula-valore-massimo'] = formula
    r['proprietà-recupero'] = OrderedDict([('tipo-recupero', 'Pieno')])
    # "ne recupera uno dopo aver completato un riposo breve e li recupera
    # tutti dopo un riposo lungo": a riposo breve un solo utilizzo
    if _RE_RECUPERO_UNO_BREVE.search(testo):
        r['reset-con-riposo-breve'] = r['reset-con-riposo-lungo'] = True
        r['proprietà-recupero-riposo-breve'] = OrderedDict([('tipo-recupero', 'Fisso'), ('valore', 1)])
        _conta('tratti: recupero parziale a riposo breve')
    _conta('tratti: usi limitati come Risorsa')
    return r


def _cure_tratto(testo):
    """Punti ferita temporanei pari al bonus di competenza (es. Scarica di adrenalina)."""
    if re.search(r'punti ferita temporanei pari al (?:suo |proprio )?bonus di competenza', testo):
        return [OrderedDict([('tipo-elemento', 'cura'),
                             ('valore', OrderedDict([('bonus-competenza', True)])),
                             ('punti-ferita-temporanei', True)])]
    return []


def _danno_ira():
    return OrderedDict([('tipo-modificatore', 'TipoModDanno'),
                        ('valore', OrderedDict([('valore-fisso', 2), ('livello-riferimento', 'classe'),
                                                ('scalatura', [OrderedDict([('livello', 9), ('valore-fisso', 3)]),
                                                               OrderedDict([('livello', 16), ('valore-fisso', 4)])]),
                                                ('descrizione', "Danni dell'ira")])),
                        ('si-applica-a', 'Tutti'), ('caratteristica-attacco', 'Forza')])


def _difesa(tipo, tipo_danno=None, condizione=None):
    det = (OrderedDict([('categoria', 'Danno'), ('tipo-di-danno', tipo_danno)]) if tipo_danno
           else OrderedDict([('categoria', 'Condizione'), ('tipo-di-condizione', condizione)]))
    return OrderedDict([('tipo-modificatore', 'TipoModDifesa'), ('tipo', tipo), ('difesa', det)])


def _vantaggio(si_applica_a, caratteristica='Tutte', situazione=None):
    det = OrderedDict([('si-applica-a', si_applica_a), ('caratteristica-bersaglio', caratteristica)])
    vs = OrderedDict([('tipo', 'Vantaggio'), ('dettaglio', det)])
    if situazione:
        vs['situazione'] = situazione
    return OrderedDict([('tipo-modificatore', 'TipoModVantaggioSvantaggio'), ('vantaggio-svantaggio', vs)])


def _effetto_curato(descrizione, modificatori=None, **campi):
    ef = OrderedDict([('tipo-elemento', 'effetto'), ('descrizione', descrizione)])
    for k, v in campi.items():
        ef[k.replace('_', '-')] = v
    if modificatori:
        ef['modificatori'] = modificatori
    return ef


def _tratti_curati(tabella_antenati):
    """Struttura curata a mano (verificata sul testo SRD) dei privilegi che il
    parser generico non può coprire, per (nome proprietario, nome tratto).
    Ogni voce sostituisce i campi corrispondenti del parser generico."""
    tipi_drago = sorted({r['tipo-di-danni'] for r in tabella_antenati}) or \
        ['Acido', 'Freddo', 'Fulmine', 'Fuoco', 'Veleno']
    return {
        ('Barbaro', 'Ira'): {
            'tipo-azione': 'Azione Bonus',
            'condizione-applicazione': "se non indossa un'armatura pesante",
            'effetti': [_effetto_curato(
                "Mentre l'ira è in atto: resistenza ai danni contundenti, perforanti e taglienti; danni "
                "dell'ira agli attacchi basati sulla Forza; vantaggio alle prove e ai tiri salvezza su Forza.",
                [_difesa('Resistenza', 'Contundente'), _difesa('Resistenza', 'Perforante'),
                 _difesa('Resistenza', 'Tagliente'), _danno_ira(),
                 _vantaggio('prova di caratteristica', 'Forza'), _vantaggio('tiro salvezza', 'Forza')],
                condizione_applicazione="mentre l'ira è in atto",
                durata=OrderedDict([('tipo', 'Speciale'), ('descrizione',
                                    "fino al termine del turno successivo, prolungabile fino a 10 minuti")]),
                consumo_risorsa=OrderedDict([('nome-risorsa', 'Ire'), ('quantità', 1)]))],
        },
        ('Barbaro', 'Difesa senza armatura'): {'effetti': [_effetto_curato(
            "Classe Armatura base 10 + Destrezza + Costituzione, anche con lo scudo.",
            [OrderedDict([('tipo-modificatore', 'TipoModClasseArmaturaBase'), ('valore-base', 10),
                          ('caratteristiche', ['Destrezza', 'Costituzione']), ('consente-scudo', True)])],
            condizione_applicazione="se non indossa un'armatura")]},
        ('Monaco', 'Difesa senza armatura'): {'effetti': [_effetto_curato(
            "Classe Armatura base 10 + Destrezza + Saggezza.",
            [OrderedDict([('tipo-modificatore', 'TipoModClasseArmaturaBase'), ('valore-base', 10),
                          ('caratteristiche', ['Destrezza', 'Saggezza']), ('consente-scudo', False)])],
            condizione_applicazione="se non indossa un'armatura e non impugna uno scudo")]},
        # "una volta per turno": una risorsa del privilegio da un uso che torna a
        # inizio turno. Prima consumava la colonna Attacco Furtivo, che è il
        # numero di dadi della tabella e non si ricarica (esito 78)
        ('Ladro', 'Attacco furtivo'): {'effetti': [_effetto_curato(
            "Una volta per turno, danni extra a una creatura colpita con un'arma accurata o a distanza, "
            "con vantaggio o con un alleato entro 1,5 metri dal bersaglio.",
            [OrderedDict([('tipo-modificatore', 'TipoModDanno'), ('valore', OrderedDict([
                ('numero-di-dadi', 1), ('tipo-di-dado', 'd6'), ('livello-riferimento', 'classe'),
                ('scalatura', [OrderedDict([('livello', l), ('numero-di-dadi', (l + 1) // 2)])
                               for l in range(3, 20, 2)])])),
                ('si-applica-a', 'Arma')])],
            condizione_applicazione="con vantaggio al tiro per colpire, o con un alleato non incapacitato "
                                    "entro 1,5 metri dal bersaglio; arma accurata o a distanza",
            consumo_risorsa=OrderedDict([('nome-risorsa', 'Attacco furtivo (una volta per turno)'), ('quantità', 1)]))],
            'risorse': [OrderedDict([
                ('id', None), ('nome', 'Attacco furtivo (una volta per turno)'), ('valore-attuale', 1), ('valore-massimo', 1),
                ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', False), ('reset-alba', False),
                ('reset-inizio-turno', True)])]},
        ('Guerriero', 'Recuperare energie'): {
            'tipo-azione': 'Azione Bonus',
            'cure': [OrderedDict([('tipo-elemento', 'cura'), ('valore', OrderedDict([
                ('numero-di-dadi', 1), ('tipo-di-dado', 'd10'), ('moltiplicatore-livello', 1),
                ('livello-riferimento', 'classe'), ('descrizione', '1d10 + livello da guerriero')])),
                ('consumo-risorsa', OrderedDict([('nome-risorsa', 'Recuperare energie'), ('quantità', 1)]))])],
        },
        ('Guerriero', 'Indomabile'): {'risorse': [OrderedDict([
            ('id', None), ('nome', 'Indomabile'), ('valore-attuale', 1), ('valore-massimo', 1),
            ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', True), ('reset-alba', False),
            ('formula-valore-massimo', OrderedDict([('valore-fisso', 1), ('livello-riferimento', 'classe'),
                                                    ('scalatura', [OrderedDict([('livello', 13), ('valore-fisso', 2)]),
                                                                   OrderedDict([('livello', 17), ('valore-fisso', 3)])])])),
            ('proprietà-recupero', OrderedDict([('tipo-recupero', 'Pieno')]))])]},
        ('Guerriero', 'Azione impetuosa'): {'risorse': [OrderedDict([
            ('id', None), ('nome', 'Azione impetuosa'), ('valore-attuale', 1), ('valore-massimo', 1),
            ('reset-con-riposo-breve', True), ('reset-con-riposo-lungo', True), ('reset-alba', False),
            ('formula-valore-massimo', OrderedDict([('valore-fisso', 1), ('livello-riferimento', 'classe'),
                                                    ('scalatura', [OrderedDict([('livello', 17), ('valore-fisso', 2)])])])),
            ('proprietà-recupero', OrderedDict([('tipo-recupero', 'Pieno')]))])]},
        ('Paladino', 'Aura di protezione'): {'effetti': [_effetto_curato(
            "Il paladino e gli alleati nell'emanazione di 3 metri aggiungono ai tiri salvezza il modificatore "
            "di Carisma del paladino (minimo +1).",
            [OrderedDict([('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['tiro salvezza']),
                          ('caratteristica', 'Tutte'),
                          ('valore', OrderedDict([('caratteristica', 'Carisma'), ('minimo', 1)]))])],
            condizione_applicazione="entro l'emanazione di 3 metri, se il paladino non è incapacitato")]},
        ('Paladino', 'Imposizione delle mani'): {
            'tipo-azione': 'Azione Bonus',
            'risorse': [OrderedDict([
                ('id', None), ('nome', 'Imposizione delle mani'), ('valore-attuale', 0), ('valore-massimo', 0),
                ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', True), ('reset-alba', False),
                ('formula-valore-massimo', OrderedDict([('moltiplicatore-livello', 5), ('livello-riferimento', 'classe'),
                                                        ('descrizione', '5 × livello da paladino')])),
                ('proprietà-recupero', OrderedDict([('tipo-recupero', 'Pieno')]))])],
        },
        ('Bardo', 'Ispirazione bardica'): {
            'tipo-azione': 'Azione Bonus',
            'risorse': [OrderedDict([
                ('id', None), ('nome', 'Ispirazione bardica'), ('valore-attuale', 0), ('valore-massimo', 0),
                ('numero-dadi', 1), ('tipo-dado', 'd6'),
                ('reset-con-riposo-breve', False), ('reset-con-riposo-lungo', True), ('reset-alba', False),
                ('formula-valore-massimo', OrderedDict([('caratteristica', 'Carisma'), ('minimo', 1)])),
                ('proprietà-recupero', OrderedDict([('tipo-recupero', 'Pieno')]))])],
        },
        ('Cammino del berserker', 'Ira incontenibile'): {'effetti': [_effetto_curato(
            "Non può essere affascinato o spaventato mentre è in ira.",
            [_difesa('Immunità', condizione='Affascinato'), _difesa('Immunità', condizione='Spaventato')],
            condizione_applicazione="mentre l'ira è in atto")]},
        ('Allerta', 'Competenza in iniziativa'): {'effetti': [_effetto_curato(
            "Aggiunge il bonus di competenza ai tiri per l'iniziativa.",
            [OrderedDict([('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['tiro iniziativa']),
                          ('valore', OrderedDict([('bonus-competenza', True)]))])])]},
        # l'antenato si sceglie come lignaggio (esito 83): la resistenza sta
        # nel tratto di ogni lignaggio, il tratto qui non ha più scelte
        # «L'orco può utilizzare l'azione di Scatto come azione bonus»: il
        # parser lasciava il tipo di azione a Nessuna, e la cura (PF
        # temporanei) non compariva nel turno della scheda (2/12/2026)
        ('Orco', 'Scarica di adrenalina'): {'tipo-azione': 'Azione Bonus'},
        ('Dragonide', 'Discendenza draconica'): {'scelte': []},
        ('Dragonide', 'Resistenza ai danni'): {},
        ('Dragonide', 'Soffio'): {
            'attacchi': [OrderedDict([
                ('tipo-elemento', 'attacco'), ('nome', 'Soffio'), ('tipo', 'Tiro Salvezza'),
                ('tipo-di-azione', 'Azione'),
                ('descrizione', "Sostituisce un attacco dell'azione di Attacco: cono di 4,5 metri o linea di "
                                "9 × 1,5 metri; tipo di danno della Discendenza draconica."),
                ('forma-area-effetto', 'cono'),
                ('dimensione-area-effetto', OrderedDict([('valore', 4.5), ('unità-di-misura', 'm')])),
                ('consumo-risorsa', OrderedDict([('nome-risorsa', 'Soffio'), ('quantità', 1)])),
                ('effetto-attacco', OrderedDict([
                    ('tiro-salvezza', 'Destrezza'),
                    ('cd-formula', OrderedDict([('valore-fisso', 8), ('caratteristica', 'Costituzione'),
                                                ('bonus-competenza', True)])),
                    ('danni-al-successo', 'Metà'),
                    ('fallimento', OrderedDict([('descrizione', '1d10 danni del tipo della Discendenza draconica'),
                                                ('effetto', [OrderedDict([
                                                    ('tipo-di-danno', _tipi_di_danno(*tipi_drago)),
                                                    ('numero-di-dadi', 1), ('tipo-di-dado', 'd10'),
                                                    ('caratteristica-associata', 'Nessuna'),
                                                    ('scalatura', [OrderedDict([('livello', l), ('numero-di-dadi', n)])
                                                                   for l, n in ((5, 2), (11, 3), (17, 4))])])])])),
                    ('successo', OrderedDict([('descrizione', 'metà dei danni'), ('effetto', [])]))]))])],
        },
    }


def _struttura_tratti(accumulato, entita):
    """Struttura i tratti di Classe/Sottoclasse/Specie/Talento della tabella
    'tratti': effetti (benefici del proprietario), competenze, scelte,
    risorse d'uso, innesco; poi applica la tabella curata."""
    nomi = {}
    for tab in ('classi', 'sottoclassi', 'specie', 'talenti'):
        for r in accumulato.get(tab) or []:
            nomi[r['id']] = r['nome']
    antenati = []
    for e in entita:
        if e.get('tipo') == 'specie' and e.get('nome') == 'Dragonide':
            for t in e.get('tratti') or []:
                if (t.get('tabella') or {}).get('righe'):
                    antenati = t['tabella']['righe']
    curati = _tratti_curati(antenati)
    corretti = set()
    for r in accumulato.get('tratti') or []:
        if r['owner_type'] not in ('Classe', 'Sottoclasse', 'Specie', 'Talento'):
            continue
        corr = _CORREZIONI_TESTO_TRATTI.get((nomi.get(r['owner_id']), r['nome']))
        if corr:
            vecchio, nuovo = corr
            if vecchio not in (r.get('descrizione') or ''):
                raise ValueError(f"correzione del tratto {r['nome']!r}: non trovo {vecchio!r}")
            r['descrizione'] = r['descrizione'].replace(vecchio, nuovo)
            corretti.add((nomi.get(r['owner_id']), r['nome']))
            _conta('tratti: testi corretti')
        testo = r.get('descrizione') or ''
        effetti = []
        # opzioni alternative ("una delle seguenti opzioni a scelta"): non
        # sono benefici cumulativi
        for f in _frasi_testo(_RE_INC_OPZIONI.split(testo)[0]):
            ef = _effetto_da_frase(f, parser_danni=_danni_inc, durata_se_assente={}, solo_buff=True)
            if ef:
                effetti.append(ef)
        mods, scelte = _competenze_e_scelte(testo)
        if mods:
            effetti.append(_effetto_curato('Competenze', mods))
        risorse = list(r.get('risorse') or [])
        if not risorse:
            ris = _risorsa_tratto(testo, _id_figlia(r['id'], 'risorsa'), r['nome'])
            if ris:
                risorse.append(ris)
        mi = _RE_TR_INNESCO.match(testo)
        # "Quando il personaggio raggiunge il 5º livello" è un requisito di
        # livello, non un innesco
        if mi and not r.get('innesco') and not re.search(r'raggiunge', mi.group(2)):
            r['innesco'] = (mi.group(1) + mi.group(2)).strip()
        if effetti and not r.get('effetti'):
            r['effetti'] = effetti
        if scelte and not r.get('scelte'):
            r['scelte'] = _scelte_con_id(r['id'], r['nome'], scelte)
        elif scelte:
            # il tratto ha già delle scelte (es. aggiunte in _scelte_privilegi):
            # quelle lette dal testo si aggiungono se sono di un'altra
            # categoria (Esploratore esperto: la Maestria e le due lingue)
            # prima quelle del testo, che c'erano già: tengono il loro id
            # (scelta-1…), a cui i personaggi salvati hanno risposto
            gia = {s.get('categoria') for s in r['scelte']}
            nuove = [s for s in scelte if s.get('categoria') not in gia]
            if nuove:
                r['scelte'] = nuove + list(r['scelte'])
        if risorse:
            r['risorse'] = risorse
        cure = _cure_tratto(testo)
        if cure and not r.get('cure'):
            r['cure'] = cure
        curato = curati.get((nomi.get(r['owner_id']), r['nome']))
        if curato is not None:
            _conta('tratti: struttura curata')
            if not curato:      # struttura spostata in un altro tratto
                r['effetti'] = []
            for k, v in curato.items():
                if k == 'risorse':
                    for i, ris in enumerate(v):
                        ris = OrderedDict(ris)
                        ris['id'] = _id_figlia(r['id'], 'risorsa', i)
                        v[i] = ris
                colonna = {'tipo-azione': 'tipo_azione',
                           'condizione-applicazione': 'condizione_applicazione'}.get(k, k)
                r[colonna] = v
            # il Soffio consuma la propria risorsa d'uso (bonus di competenza)
            for atk in curato.get('attacchi') or []:
                if r.get('risorse'):
                    atk['consumo-risorsa'] = OrderedDict([('id-risorsa', r['risorse'][0]['id']),
                                                          ('nome-risorsa', r['risorse'][0]['nome']),
                                                          ('quantità', 1)])
        # qualunque strada le abbia messe nel tratto (parser o tabella
        # curata), le scelte escono con il loro id
        if r.get('scelte'):
            r['scelte'] = _scelte_con_id(r['id'], r['nome'], r['scelte'])
        # la regola speciale del multiclasse (SRD, "Privilegi di classe"):
        # Attacco extra, Incantesimi (e la Magia del patto, che ha le sue
        # regole nello stesso paragrafo) e i modi alternativi di calcolare la
        # Classe Armatura, riconosciuti dal modificatore che li esprime
        if r['owner_type'] in ('Classe', 'Sottoclasse'):
            if r['nome'] == 'Attacco extra':
                r['regola_multiclasse'] = 'Non cumulativo'
            elif r['nome'] in ('Incantesimi', 'Magia del patto'):
                r['regola_multiclasse'] = 'Incantatore multiclasse'
            elif any(m.get('tipo-modificatore') == 'TipoModClasseArmaturaBase'
                     for ef in r.get('effetti') or [] for m in ef.get('modificatori') or []):
                r['regola_multiclasse'] = 'Un solo calcolo della classe armatura'
            if r.get('regola_multiclasse'):
                _conta('tratti: privilegi con una regola del multiclasse')
        if r.get('effetti') or r.get('scelte') or r.get('risorse') or r.get('attacchi') or r.get('cure'):
            _conta('tratti: tratti strutturati')
    mancanti = set(_CORREZIONI_TESTO_TRATTI) - corretti
    if mancanti and accumulato.get('specie'):
        raise ValueError(f'correzioni dei testi dei tratti: non trovo {sorted(mancanti)}')


# Errori di battitura nei testi dei tratti: {(proprietario, tratto): (testo
# sbagliato, testo giusto)}. Se il testo sbagliato non c'è più, la
# generazione si ferma.
_CORREZIONI_TESTO_TRATTI = {
    # «Dispone di vantaggio a i tiri salvezza…» (segnalato il 2/12/2026)
    ('Gnomo', 'Astuzia gnomesca'): ('vantaggio a i tiri salvezza', 'vantaggio ai tiri salvezza'),
}


# ---- swagger v2.0: tabelle degli oggetti nello schema unico TabellaOggetto
#
# Il preprocessore produce le tabelle in forme diverse (a dado, "incantesimo →
# costo", varianti, per piano, leve, sotto-tabelle, ...). Qui diventano tutte
#   {titolo?, dado?, colonne: [{chiave, nome, tipo}],
#    righe: [{intervallo?: {min, max}, valori: {chiave: cella}}],
#    sotto-tabelle?: [...]}
# e finiscono in oggetti.tabella (oggetti magici e non). Il tipo di una
# colonna si deduce dalle sue celle; le celle delle colonne che nominano voci
# del catalogo (incantesimi, oggetti, mostri) sono {testo, id-...} quando il
# nome coincide esattamente con una voce, mai per approssimazione.

_RE_TAB_DADI = re.compile(r'^\d+d\d+(?:\s*[+\-−]\s*\d+)?$')
_RE_TAB_INTERVALLO = re.compile(r'^(\d+)(?:\s*[–\-−]\s*(\d+))?$')
_TABELLE_OGGETTI = {}      # id oggetto → TabellaOggetto, per i riferimenti agli incantesimi


def _intervallo_tabella(testo, dado):
    """"01–40" → {min: 1, max: 40}; "00" vale 100 su un d100. None se non è
    un intervallo."""
    m = _RE_TAB_INTERVALLO.match(str(testo).strip()) if testo is not None else None
    if not m:
        return None
    cento = (dado or '').endswith('d100')
    estremi = [100 if (cento and int(x) == 0) else int(x) for x in m.groups() if x is not None]
    return OrderedDict([('min', estremi[0]), ('max', estremi[-1])])


def _chiave_colonna(nome, usate):
    base = re.sub(r"[^0-9a-zà-ù]+", '-', nome.lower()).strip('-') or 'colonna'
    chiave, n = base, 2
    while chiave in usate:
        chiave, n = f'{base}-{n}', n + 1
    usate.add(chiave)
    return chiave


# Nomi con cui il resto dell'SRD cita alcuni mostri, diversi dal nome della
# scheda (verificati sul testo: tabella del Mazzo delle illusioni ed esempi
# della sezione "Difficoltà dei combattimenti"). Sono le stesse creature:
# la scheda è "Bugbear guerriero", il testo scrive "Guerriero bugbear".
_ALIAS_MOSTRI = {
    'guerriero bugbear': 'bugbear guerriero',
    'guerriero coboldo': 'coboldo guerriero',
    'guerriero gnoll': 'gnoll guerriero',
    'guerriero goblin': 'goblin guerriero',
    'guerriero hobgoblin': 'hobgoblin guerriero',
    'capitano bandito': 'capo dei banditi',
}


def _riferimento_cella(testo, catalogo, padre, cataloghi):
    """Cella {testo, id-...} se il testo nomina una voce del catalogo."""
    pulito = re.sub(r'\s*\([^)]*\)\s*$', '', testo).strip()
    prec = testo[len(pulito):]
    if catalogo == 'incantesimo':
        nome = _NOMI_INCANTESIMI.get(pulito.lower())
        if not nome:
            return None
        cella = OrderedDict([('testo', testo), ('id-incantesimo', make_id(nome))])
        m = re.search(r'(\d)º livello', prec)
        if m:
            cella['livello'] = int(m.group(1))
        m = re.search(r'CD (?:del tiro salvezza )?(\d+)', prec)
        if m:
            cella['classe-difficoltà'] = int(m.group(1))
        return cella
    nomi = cataloghi[catalogo]
    candidati = [testo, pulito]
    if catalogo == 'oggetto' and padre:
        # prima la variante dell'oggetto ("Piuma di Quaal (Frusta)"), poi il
        # nome da solo ("Frusta" è anche un'arma)
        candidati = [f'{padre} ({testo})', f'{padre} {testo}', f'{testo} ({padre})',
                     f'{pulito} ({padre})'] + candidati
    if catalogo == 'mostro':
        candidati += [_ALIAS_MOSTRI[c.lower()] for c in (testo, pulito) if c.lower() in _ALIAS_MOSTRI]
    for c in candidati:
        if c.lower() in nomi:
            return OrderedDict([('testo', testo), ('id-' + catalogo, nomi[c.lower()])])
    return None


def _tabella_unificata(titolo, dado, intestazioni, righe, padre, cataloghi):
    """righe: [(intervallo o None, [celle])]. Restituisce TabellaOggetto."""
    usate = set()
    colonne, per_colonna = [], []
    intervalli = [_intervallo_tabella(iv, dado) if iv is not None else None for iv, _ in righe]
    # un intervallo non leggibile resta come prima colonna di testo
    if dado and any(iv is not None and x is None for (iv, _), x in zip(righe, intervalli)):
        intestazioni = [dado] + list(intestazioni)
        righe = [(None, [iv] + list(celle)) for iv, celle in righe]
        intervalli = [None] * len(righe)
    for j, nome in enumerate(intestazioni):
        celle = [(c[j] if j < len(c) else None) for _, c in righe]
        celle = [int(x) if isinstance(x, str) and re.fullmatch(r'\d+', x.strip()) else
                 (x.strip() if isinstance(x, str) else x) for x in celle]
        piene = [x for x in celle if x not in (None, '')]
        testi = [x for x in piene if isinstance(x, str)]
        tipo = 'testo'
        if not piene:
            continue    # colonna vuota (es. peso assente in tutte le varianti)
        if re.match(r'1d\d+', nome) and all(_intervallo_tabella(x, nome.split()[0]) for x in piene):
            tipo = 'intervallo'
            celle = [_intervallo_tabella(x, nome.split()[0]) if x not in (None, '') else None for x in celle]
        elif all(isinstance(x, int) for x in piene):
            tipo = 'intero'
        elif len(testi) == len(piene) and all(_RE_TAB_DADI.match(x) for x in testi):
            tipo = 'dadi'
        # (lettura diretta dell'enum: è una sonda sul tipo della colonna, non
        # una normalizzazione che può fallire)
        elif len(testi) == len(piene) and all(ENUM_RARITA.get(x.lower()) for x in testi):
            tipo = 'rarità'
            celle = [ENUM_RARITA[x.lower()] if x else None for x in celle]
        elif len(testi) == len(piene) and all(ENUM_TIPO_DANNO.get(x.lower()) for x in testi):
            tipo = 'tipo-di-danno'
            celle = [ENUM_TIPO_DANNO[x.lower()] if x else None for x in celle]
        elif len(testi) == len(piene):
            # colonna di riferimenti: la maggioranza delle celle nomina voci
            # dello stesso catalogo
            migliori = (0, None, None)
            for catalogo in ('incantesimo', 'oggetto', 'mostro'):
                rif = [_riferimento_cella(x, catalogo, padre, cataloghi) if isinstance(x, str) else None
                       for x in celle]
                trovati = sum(1 for r in rif if r)
                if trovati > migliori[0]:
                    migliori = (trovati, catalogo, rif)
            if migliori[0] and migliori[0] * 2 >= len(testi):
                tipo = migliori[1]
                celle = [r or (OrderedDict([('testo', x)]) if isinstance(x, str) else x)
                         for r, x in zip(migliori[2], celle)]
        if tipo == 'testo':
            celle = [x if x != '' else None for x in celle]
        colonne.append(OrderedDict([('chiave', _chiave_colonna(nome, usate)), ('nome', nome), ('tipo', tipo)]))
        per_colonna.append(celle)
    out = OrderedDict()
    if titolo:
        out['titolo'] = titolo
    if dado:
        out['dado'] = dado
    out['colonne'] = colonne
    out['righe'] = []
    for i in range(len(righe)):
        riga = OrderedDict()
        if intervalli[i]:
            riga['intervallo'] = intervalli[i]
        riga['valori'] = OrderedDict((col['chiave'], celle[i]) for col, celle in zip(colonne, per_colonna)
                                     if celle[i] is not None)
        out['righe'].append(riga)
    return out


def _maiuscola(s):
    return s[:1].upper() + s[1:] if isinstance(s, str) else s


def _tabella_oggetto(e, cataloghi, munizioni):
    """TabellaOggetto dell'entità, da qualunque forma del preprocessore; None
    se l'oggetto non ha tabelle."""
    padre = e.get('nome')

    def unifica(titolo, dado, intestazioni, righe):
        return _tabella_unificata(titolo, dado, intestazioni, righe, padre, cataloghi)

    tv = e.get('tabella-varianti')
    if isinstance(tv, dict) and tv.get('righe'):
        return unifica(tv.get('titolo'), None, ['Nome', 'Peso', 'Costo'],
                       [(None, [r.get('nome'), r.get('peso'), r.get('costo')]) for r in tv['righe']])
    if padre == 'Munizioni' and munizioni:
        return unifica('Munizioni', None, ['Tipo', 'Quantità', 'Conservazione', 'Peso', 'Costo'],
                       [(None, [m.get('nome'), m.get('quantità'), m.get('conservazione'), m.get('peso'),
                                m.get('costo')]) for m in munizioni])
    t = e.get('tabella')
    if not isinstance(t, dict):
        return None
    titolo = t.get('titolo')
    if t.get('sotto-tabelle'):
        out = OrderedDict([('titolo', t.get('intestazione') or titolo), ('sotto-tabelle', [])])
        for st in t['sotto-tabelle']:
            out['sotto-tabelle'].append(unifica(
                _maiuscola(st.get('variante')), st.get('dado'), [st.get('intestazione') or 'Esito'],
                [(r.get('intervallo'), [r.get('esito')]) for r in st.get('righe') or []]))
        return out
    righe = t.get('righe') or []
    if not righe:
        return None
    r0 = righe[0]
    intest = t.get('intestazioni') or []
    if 'esito' in r0:
        return unifica(titolo, t.get('dado'), [t.get('intestazione') or 'Esito'],
                       [(r.get('intervallo'), [r.get('esito')]) for r in righe])
    if isinstance(r0.get('valori'), dict):
        return unifica(titolo, t.get('dado'), intest,
                       [(r.get('intervallo'), [r['valori'].get(h) for h in intest]) for r in righe])
    if 'incantesimo' in r0 and 'costo' in r0:
        return unifica(titolo, None, ['Incantesimo', 'Costo in cariche'],
                       [(None, [r.get('incantesimo'), r.get('costo')]) for r in righe])
    if 'incantesimi' in r0 and 'piano' in r0:
        # "Camminare sull'acqua (2 cariche), creare o distruggere acqua (1
        # carica), ...": una riga per incantesimo
        espanse = []
        for r in righe:
            trovati = _nomi_incantesimi_da(r['incantesimi'])
            if len(trovati) != r['incantesimi'].count('('):
                espanse = None      # elenco non interamente riconosciuto: resta com'è
                break
            for nome, prec in trovati:
                m = re.search(r'(\d+)\s+caric', prec)
                espanse.append((None, [r['piano'], nome, int(m.group(1)) if m else None]))
        if espanse:
            return unifica(t.get('intestazione') or titolo, None, ['Piano', 'Incantesimo', 'Costo in cariche'],
                           espanse)
        return unifica(t.get('intestazione') or titolo, None, ['Piano', 'Incantesimi'],
                       [(None, [r['piano'], r['incantesimi']]) for r in righe])
    if 'nome' in r0 and 'valore' in r0 and len(intest) == 2:
        return unifica(titolo, None, intest, [(None, [r.get('nome'), r.get('valore')]) for r in righe])
    if intest and all(h in r0 for h in intest):
        dado = next((h.split()[0] for h in intest if re.match(r'1d\d+', h)), None)
        return unifica(titolo, dado, [_maiuscola(h) for h in intest],
                       [(None, [r.get(h) for h in intest]) for r in righe])
    _conta('tabelle oggetti: forma non riconosciuta')
    return None


def _struttura_tabelle_oggetti(accumulato, entita):
    """oggetti.tabella (schema unico) per ogni oggetto con una tabella;
    proprieta_magiche_oggetto.tabella non è più valorizzata."""
    _TABELLE_OGGETTI.clear()
    cataloghi = {
        'oggetto': {r['nome'].lower(): r['id'] for r in accumulato.get('oggetti') or []},
        'mostro': {r['nome'].lower(): r['id'] for r in accumulato.get('mostri') or []},
    }
    munizioni = [e for e in entita if e.get('tipo') == 'oggetti' and e.get('tipo-oggetto') == 'Munizioni']
    for e in entita:
        if e.get('tipo') != 'oggetti' or not e.get('nome'):
            continue
        tab = _tabella_oggetto(e, cataloghi, munizioni)
        if tab:
            _TABELLE_OGGETTI[make_id(e['nome'])] = tab
    for r in accumulato.get('oggetti') or []:
        r['tabella'] = _TABELLE_OGGETTI.get(r['id'])
    tutte = [t for tab in _TABELLE_OGGETTI.values() for t in [tab] + (tab.get('sotto-tabelle') or [])]
    _conta('tabelle oggetti: oggetti con tabella', len(_TABELLE_OGGETTI))
    for tipo in ('incantesimo', 'oggetto', 'mostro'):
        _conta(f'tabelle oggetti: celle collegate ({tipo})', sum(
            1 for t in tutte for riga in t.get('righe') or [] for v in riga['valori'].values()
            if isinstance(v, dict) and ('id-' + tipo) in v))


# ---- swagger v2.0: effetti degli oggetti magici
#
# effetti_magici_oggetto viene ricostruita per ogni oggetto magico (anche le
# varianti generate): effetti passivi con i parser condivisi (solo benefici
# di chi lo usa), bonus dei gradi +1/+2/+3, Forza delle cinture dei giganti,
# guarigione delle pozioni (campo cura), incantesimi lanciabili come
# riferimento leggero al catalogo (tabelle "incantesimo → costo" e frasi
# "consumare N cariche per lanciare X (CD del tiro salvezza 15)").

_RE_OGG_GRADO = re.compile(r'Grado: \+(\d)\.')
_RE_OGG_FORZA = re.compile(r'Forza: (\d+)\.')
_RE_OGG_PF = re.compile(r'Punti ferita recuperati: (\d+)d(\d+) \+ (\d+)')
_RE_OGG_RECUPERA_PF = re.compile(r'\brecuper\w+ (\d+)d(\d+)(?: \+ (\d+))? punti ferita', re.IGNORECASE)
# "lanciare charme su persone", "lancia l'incantesimo spostamento planare",
# "lanciare uno dei seguenti incantesimi (CD del tiro salvezza 18), ...: luce
# diurna (opale), ...", "è sotto l'effetto dell'incantesimo benedizione"
_RE_OGG_LANCIARE = re.compile(
    r"(?:\blanci(?:are|a)\s+|\beffett\w+ dell'incantesimo\s+)"
    r"(?:(?:l'|un |uno |gli )?incantesim[oi]\s+|"
    r"(?:uno dei |uno degli |i |gli )?(?:seguenti incantesimi|incantesimi seguenti)[^:]*:\s*)?", re.IGNORECASE)
_RE_OGG_CARICHE = re.compile(r'consumare (\d+) (?:o più |delle sue \d+ )?caric', re.IGNORECASE)
_RE_OGG_CD = re.compile(r'CD del tiro salvezza (?:di )?(\d+)')
_RE_OGG_SEPARATORE = re.compile(r'\s*•\s*|\s*,\s*(?:[oe]\s+)?|\s+[oe]\s+')
# chi beneficia dell'effetto è chi usa l'oggetto (anche con soggetto
# sottinteso: "Ha resistenza ai danni da veleno")
_RE_OGG_UTENTE = re.compile(
    r"\b(?:personaggio|possessore)\b|\bchi (?:lo|la|li|le) (?:indossa|impugna)\b|"
    r"^(?:Inoltre,\s+)?(?:Ha|Ottiene|Dispone|Riceve|Il suo|La sua|I suoi)\b")
# esempi, proprietà che restano dopo la perdita della magia, esiti di un tiro
# salvezza: non sono benefici dell'oggetto
_RE_OGG_FRASE_ESCLUSA = re.compile(
    r'\bper esempio\b|\bmantiene\b|^In caso di\b|\bsensore\b|non ha(?:nno)? alcun effetto', re.IGNORECASE)
# "finché il personaggio indossa questo anello": vale per ogni oggetto
# magico, non è una condizione di applicazione
_RE_OGG_INDOSSATO = re.compile(
    r"^(?:finché|mentre|quando|fintanto che)\b(?![^,]*\bnon\b)[^,]{0,45}\b(?:indossa|impugna|ha con sé|porta)\b[^,]{0,45}$",
    re.IGNORECASE)
_RE_OGG_COND_CA = re.compile(r'(?:Classe Armatura|CA)\s+(se non [^.]+|contro [^.,;]+)|effettuati (con tali armi)')
_RE_OGG_SITUAZIONE_PROVA = re.compile(r'\s*((?:effettuate per|eseguite per|basate su)[^.,;]*)')
_MOD_OGGETTO_SENZA_UTENTE = ('TipoModTiro', 'TipoModDanno', 'TipoModClasseArmatura')
_NOMI_INCANTESIMI_ORDINATI = []


def _nomi_incantesimi_da(testo):
    """[(nome, precisazione tra parentesi)] degli incantesimi del catalogo
    elencati all'inizio di un testo ("charme su persone, comando o ...",
    "guarigione (consumando 1 carica) o resurrezione (consumando 5 cariche)").
    L'elenco finisce al primo elemento che non è un incantesimo (nessun
    fuzzy-match: i nomi comuni altrove nella frase non vengono presi)."""
    if len(_NOMI_INCANTESIMI_ORDINATI) != len(_NOMI_INCANTESIMI):
        _NOMI_INCANTESIMI_ORDINATI[:] = sorted(_NOMI_INCANTESIMI, key=len, reverse=True)
    out = []
    testo = testo.replace('\xa0', ' ')
    pos = len(testo) - len(testo.lstrip(' \t•'))
    while True:
        basso = testo[pos:].lower()
        candidato = next((n for n in _NOMI_INCANTESIMI_ORDINATI if basso.startswith(n)
                          and not re.match(r'[a-zà-ù]', basso[len(n):len(n) + 1])), None)
        if not candidato:
            break
        pos += len(candidato)
        mp = re.match(r'\s*\(([^)]*)\)', testo[pos:])
        if mp:
            pos += mp.end()
        out.append((_NOMI_INCANTESIMI[candidato], mp.group(1) if mp else ''))
        ms = _RE_OGG_SEPARATORE.match(testo[pos:])
        if not ms:
            break
        pos += ms.end()
    return out


def _rif_incantesimo_oggetto(nome, precisazione='', cd=None, nota=None):
    """(RiferimentoIncantesimoOggetto, cariche della precisazione)."""
    ref = OrderedDict([('id-incantesimo', make_id(nome)), ('nome', nome)])
    m = re.search(r'(\d)º livello', precisazione)
    if m:
        ref['livello'] = int(m.group(1))
    m = re.search(r'CD (?:del tiro salvezza )?(\d+)', precisazione)
    if m or cd:
        ref['classe-difficoltà'] = int(m.group(1)) if m else cd
    if nota:
        ref['nota'] = nota
    m = re.search(r'(\d+)\s+caric', precisazione)
    return ref, int(m.group(1)) if m else None


def _effetti_oggetto(testo, sottinteso=False):
    """[(Effetto swagger, cariche da spendere)] dalle forme fisse di un
    testo; solo benefici di chi usa l'oggetto. I modificatori senza
    condizioni finiscono in un unico effetto; ogni frase con una condizione
    di applicazione, una durata o un costo in cariche è un effetto a sé.
    sottinteso: negli effetti con nome il soggetto può essere sottinteso
    ("Ha resistenza ai danni da veleno"); nella descrizione una frase così
    parla dell'oggetto ("Ha una velocità di volo pari a 15 metri")."""
    liberi, frasi_libere, out = [], [], []
    for f in _frasi_testo(_RE_INC_OPZIONI.split(testo or '')[0]):
        # "... dal Piano Elementale a cui è collegato: Acqua. ...": da qui in
        # poi le proprietà sono alternative, non cumulative
        if re.search(r':\s*[A-ZÀ-Ú][a-zà-ù]*\.$', f):
            break
        if _RE_OGG_FRASE_ESCLUSA.search(f):
            continue
        ef = _effetto_da_frase(f, parser_danni=_danni_inc, durata_se_assente={}, solo_buff=True) or {}
        mu = _RE_OGG_UTENTE.search(f)
        utente = bool(mu) and (sottinteso or mu.start() > 0 or bool(re.match(r'Il personaggio\b', f)))
        mods, dadi = [], False
        for m in ef.get('modificatori') or []:
            t = m['tipo-modificatore']
            if not utente and t not in _MOD_OGGETTO_SENZA_UTENTE:
                continue    # CA, immunità, velocità dell'oggetto o di una creatura evocata
            if t == 'TipoModDifesa' and re.search(r'a meno che|\bcreatura\b[^.]{0,60}\bimmun', f):
                continue
            if t == 'TipoModVantaggioSvantaggio' and re.search(r'\bcreature\b[^.;]*\bsubiscono svantaggio', f):
                continue
            if t == 'TipoModDanno' and 'numero-di-dadi' in m['valore']:
                if re.search(r'tiro salvezza|per (?:ogni |ciascuna )?carica\b', f, re.I) or (dadi and re.search(r'\boggetti\b', f)):
                    continue
                dadi = True
            mods.append(m)
        if utente:
            # "dispone di vantaggio alle prove di Destrezza (Furtività)"
            mv = re.search(r'dispon\w+ di vantaggio\b([^.;]*)', f)
            for ma in re.finditer(r'prov[ae] di [A-Z]\w+ \(([^)]+)\)', mv.group(1) if mv else ''):
                abilita = _ABILITA_PER_CHIAVE.get(re.sub(r'\s+', '', ma.group(1).lower()))
                if abilita:
                    vs = OrderedDict([('tipo', 'Vantaggio'), ('dettaglio', OrderedDict([
                        ('si-applica-a', 'prova di abilità'), ('abilità-bersaglio', abilita)]))])
                    msit = _RE_OGG_SITUAZIONE_PROVA.match(mv.group(1)[ma.end():])
                    if msit:
                        vs['situazione'] = msit.group(1)
                    mods.append(OrderedDict([('tipo-modificatore', 'TipoModVantaggioSvantaggio'),
                                             ('vantaggio-svantaggio', vs)]))
        if not mods:
            continue
        cond = ef.get('condizione-applicazione')
        if cond and _RE_OGG_INDOSSATO.match(cond):
            cond = None
        if not cond:
            mc = _RE_OGG_COND_CA.search(f)
            cond = (mc.group(1) or mc.group(2)) if mc else None
        m_car = _RE_OGG_CARICHE.search(f)
        if cond or m_car or ef.get('durata'):
            e = OrderedDict([('tipo-elemento', 'effetto'), ('descrizione', f)])
            if cond:
                e['condizione-applicazione'] = cond
            if ef.get('durata'):
                e['durata'] = ef['durata']
            e['modificatori'] = mods
            out.append((e, int(m_car.group(1)) if m_car else None))
        else:
            liberi += [m for m in mods if m not in liberi]
            frasi_libere.append(f)
    if liberi:
        out.insert(0, (OrderedDict([('tipo-elemento', 'effetto'), ('descrizione', ' '.join(frasi_libere)),
                                    ('modificatori', liberi)]), None))
    return out


def _incantesimi_oggetto(e, descr, testi_nominati):
    """[(RiferimentoIncantesimoOggetto, cariche)] degli incantesimi che
    l'oggetto fa lanciare: colonne di incantesimi della sua tabella (con il
    costo in cariche e il piano, se ci sono) e frasi "consumare N cariche per
    lanciare X (CD del tiro salvezza 15)"."""
    out, visti = [], set()

    def aggiungi(nome, precisazione, cd, cariche, nota=None):
        if (nome, nota) in visti:
            return
        visti.add((nome, nota))
        ref, cariche_precisazione = _rif_incantesimo_oggetto(nome, precisazione, cd, nota)
        out.append((ref, cariche_precisazione if cariche_precisazione is not None else cariche))

    tab = _TABELLE_OGGETTI.get(make_id(e['nome'])) if e.get('nome') else None
    # la tabella va presa solo se il testo dell'oggetto la annuncia
    if tab and re.search(r'tabella', descr, re.I) and re.search(r'incantesim', descr, re.I):
        m_cd = _RE_OGG_CD.search(descr)
        cd = int(m_cd.group(1)) if m_cd else None
        for tb in [tab] + (tab.get('sotto-tabelle') or []):
            colonne = tb.get('colonne') or []
            col_inc = next((c['chiave'] for c in colonne if c['tipo'] == 'incantesimo'), None)
            col_costo = next((c['chiave'] for c in colonne if c['chiave'].startswith('costo')), None)
            col_nota = next((c for c in colonne if c['chiave'] == 'piano'), None)
            for r in (tb.get('righe') or []) if col_inc else []:
                cella = r['valori'].get(col_inc)
                if not isinstance(cella, dict) or 'id-incantesimo' not in cella:
                    continue
                pulito = re.sub(r'\s*\([^)]*\)\s*$', '', cella['testo']).strip()
                costo = r['valori'].get(col_costo) if col_costo else None
                nota = (f"{col_nota['nome']}: {r['valori'][col_nota['chiave']]}"
                        if col_nota and r['valori'].get(col_nota['chiave']) else None)
                aggiungi(_NOMI_INCANTESIMI[pulito.lower()], cella['testo'][len(pulito):], cd,
                         costo if isinstance(costo, int) else None, nota)
    for f in _frasi_testo((descr + ' ' + ' '.join(testi_nominati)).replace('\xa0', ' ')):
        m_cd, m_car = _RE_OGG_CD.search(f), _RE_OGG_CARICHE.search(f)
        for ml in _RE_OGG_LANCIARE.finditer(f):
            for n, prec in _nomi_incantesimi_da(f[ml.end():]):
                aggiungi(n, prec, int(m_cd.group(1)) if m_cd else None, int(m_car.group(1)) if m_car else None)
    return out


def _struttura_oggetti_magici(accumulato, entita):
    """Ricostruisce effetti_magici_oggetto per tutti gli oggetti magici."""
    per_id = {make_id(e['nome']): e for e in entita if e.get('tipo') == 'oggetti' and e.get('nome')}
    oggetti = {r['id']: r for r in accumulato.get('oggetti') or []}
    righe = []

    def riga(pid, chiave, tipo, payload, cariche=None):
        righe.append(OrderedDict([
            ('id', make_id(f'{pid}-{chiave}')), ('id_proprieta_magiche', pid),
            ('cariche_da_spendere', cariche), ('effetto_magico_tipo', tipo),
            ('effetto_magico_json', payload)]))

    def effetto(descrizione, modificatori):
        return OrderedDict([('tipo-elemento', 'effetto'), ('descrizione', descrizione),
                            ('modificatori', modificatori)])

    def cura(dadi, dado, bonus):
        return OrderedDict([('tipo-elemento', 'cura'), ('numero-di-dadi', int(dadi)), ('tipo-di-dado', 'd' + dado),
                            ('bonus', int(bonus or 0)), ('caratteristica-associata', 'Nessuna')])

    for pm in accumulato.get('proprieta_magiche_oggetto') or []:
        pid, ogg = pm['id'], oggetti.get(pm['id_oggetto'])
        if not ogg:
            continue
        e = per_id.get(ogg['id']) or {}
        nome, descr = ogg['nome'], ogg.get('descrizione') or ''
        prima = len(righe)
        # effetti con nome del sorgente: sempre presenti, strutturati se possibile
        testi_nominati = []
        for ef in e.get('effetti') or []:
            testo = ef.get('testo') or ''
            testi_nominati.append(testo)
            m_car = _RE_OGG_CARICHE.search(testo)
            cariche_testo = int(m_car.group(1)) if m_car else None
            strutturati = _effetti_oggetto(testo, sottinteso=True) or [(OrderedDict([('tipo-elemento', 'effetto')]), None)]
            for i, (st, cariche) in enumerate(strutturati):
                # il primo porta il testo completo dell'effetto, gli altri la loro frase
                dati = OrderedDict([('tipo-elemento', 'effetto'), ('nome', ef.get('nome')),
                                    ('descrizione', testo if i == 0 else st['descrizione'])])
                dati.update((k, v) for k, v in st.items() if k not in ('tipo-elemento', 'descrizione'))
                riga(pid, (ef.get('nome') or 'effetto') + (f'-{i + 1}' if i else ''), 'Effetto', dati,
                     cariche if cariche is not None else cariche_testo)
        # effetti passivi della descrizione (le frasi già negli effetti con
        # nome non vengono ripetute)
        frasi_descr = [f for f in _frasi_testo(descr) if not any(f in t for t in testi_nominati)]
        gia = [m for r in righe[prima:] for m in r['effetto_magico_json'].get('modificatori') or []]
        for i, (st, cariche) in enumerate(_effetti_oggetto(' '.join(frasi_descr))):
            st['modificatori'] = [m for m in st['modificatori'] if m not in gia]
            if st['modificatori']:
                riga(pid, 'effetto-passivo' + (f'-{i + 1}' if i else ''), 'Effetto', st, cariche)
        # gradi +1/+2/+3, Forza delle cinture, guarigione
        m = _RE_OGG_GRADO.search(descr)
        if m:
            n = int(m.group(1))
            fisso = OrderedDict([('valore-fisso', n)])
            if nome.startswith(('Armatura', 'Scudo')):
                mods = [OrderedDict([('tipo-modificatore', 'TipoModClasseArmatura'),
                                     ('tipo-modifica', 'somma'), ('valore', n)])]
            elif nome.startswith(('Arma', 'Munizione')):
                mods = [OrderedDict([('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['tiro per colpire']),
                                     ('tipo-attacco', 'Arma'), ('valore', fisso)]),
                        OrderedDict([('tipo-modificatore', 'TipoModDanno'), ('valore', fisso),
                                     ('si-applica-a', 'Arma')])]
            else:   # Bacchetta del mago da guerra
                mods = [OrderedDict([('tipo-modificatore', 'TipoModTiro'), ('si-applica-a', ['tiro per colpire']),
                                     ('tipo-attacco', 'Incantesimo'), ('valore', fisso)])]
            riga(pid, 'grado', 'Effetto', effetto(f'Bonus magico +{n}', mods))
        m = _RE_OGG_FORZA.search(descr)
        if m:
            riga(pid, 'forza', 'Effetto', effetto(f'Punteggio di Forza pari a {m.group(1)}', [OrderedDict([
                ('tipo-modificatore', 'TipoModValoreTotaleCaratteristica'), ('caratteristica', 'Forza'),
                ('tipo-modifica', 'sovrascrittura'), ('valore', int(m.group(1)))])]))
        m = _RE_OGG_PF.search(descr)
        if m:
            riga(pid, 'cura', 'Cura', cura(*m.groups()))
        else:
            for f in _frasi_testo(descr + ' ' + ' '.join(testi_nominati)):
                m = _RE_OGG_RECUPERA_PF.search(f)
                if m and not any(r['effetto_magico_tipo'] == 'Cura' for r in righe[prima:]):
                    m_car = _RE_OGG_CARICHE.search(f)
                    dati = cura(*m.groups())
                    dati['descrizione'] = f
                    riga(pid, 'cura', 'Cura', dati, int(m_car.group(1)) if m_car else None)
        incantesimi = _incantesimi_oggetto(e, descr, testi_nominati)
        for ref, cariche in incantesimi:
            riga(pid, 'incantesimo-' + ref['nome'] + ('-' + ref['nota'] if ref.get('nota') else ''),
                 'Incantesimo', ref, cariche)
        if incantesimi:
            _conta('oggetti magici: con incantesimi collegati al catalogo')
        if len(righe) > prima:
            _conta('oggetti magici: con effetti strutturati o collegati')
    accumulato['effetti_magici_oggetto'] = righe
    _conta('oggetti magici: effetti magici', len(righe))
    _conta('oggetti magici: riferimenti a incantesimi',
           sum(1 for r in righe if r['effetto_magico_tipo'] == 'Incantesimo'))
    _conta('oggetti magici: effetti con modificatori',
           sum(1 for r in righe if r['effetto_magico_tipo'] == 'Effetto' and r['effetto_magico_json'].get('modificatori')))
    _conta('oggetti magici: cure', sum(1 for r in righe if r['effetto_magico_tipo'] == 'Cura'))


# Nomi di incantesimo che il PDF traduce in modo diverso dal catalogo: il
# testo viene riportato al nome del catalogo, così il riferimento si collega.
_CORREZIONI_TESTO_OGGETTI = {
    'Bastone dello charme': [('comprensione delle lingue', 'comprensione dei linguaggi')],
}


# Refusi del sorgente verificati sul PDF: la voce "Incapacitato" inizia con
# 'Quando il tuo personaggio ha la condizione "paralizzato"' (pagina 208).
_CORREZIONI_TESTO_CONDIZIONI = {
    'Incapacitato': [('ha la condizione "paralizzato"', 'ha la condizione "incapacitato"')],
}


# Frasi che il preprocessore perde perché nel PDF seguono il titolo di una
# tabella: {oggetto: (fine attesa della descrizione, frase da riattaccare)}.
# Se la descrizione non finisce più così la generazione si ferma. Trovata con
# scripts/confronta_it_en_sezioni.py ("The cube starts with 10 charges, and it
# regains 1d6 expended charges daily at dawn").
_CODE_TESTO_OGGETTI = {
    'Cubo di forza': ("come indicato nella tabella",
                      " Facce del cubo di forza. Inizialmente il cubo ha 10 cariche e recupera 1d6 cariche "
                      "consumate all'alba di ogni giorno."),
}


# Valori dell'equipaggiamento sbagliati nel PDF italiano, trovati con
# scripts/confronta_it_en_sezioni.py (esito 73): {oggetto: {campo: (scritto,
# corretto)}}. La cerbottana ha gittata 25/100 piedi (7,5/30 m, come scrivono
# le altre armi: 1 piede = 0,3 m); la dotazione da scassinatore pesa 42 libbre
# (21 kg, la somma degli oggetti che contiene). Se il valore scritto non c'è
# più la generazione si ferma.
_CORREZIONI_CAMPI_OGGETTI = {
    'Cerbottana': {'proprietà': ('gittata 7/30', 'gittata 7,5/30')},
    'Dotazione da scassinatore': {'peso': ('19 kg', '21 kg')},
}


# Mazzo delle meraviglie: la scheda dell'avatar della morte, che nel PDF segue
# le carte, finisce nell'ultima carta e i suoi tratti e azioni diventano
# "effetti" dell'oggetto. L'avatar è già un mostro del catalogo.
_MAZZO_VOCI_AVATAR = ('Movimento incorporeo', 'Multiattacco', 'Falce del mietitore')
_MAZZO_INIZIO_SCHEDA = ' Avatar della morte Non morto'


def _correggi_mazzo_delle_meraviglie(e):
    effetti = e.get('effetti') or []
    nomi = [ef.get('nome') for ef in effetti]
    teschio = next((ef for ef in effetti if ef.get('nome') == 'Teschio'), None)
    vuoto = next((ef for ef in effetti if ef.get('nome') == 'Vuoto'), None)
    if teschio is None or vuoto is None or any(n not in nomi for n in _MAZZO_VOCI_AVATAR) \
            or _MAZZO_INIZIO_SCHEDA not in teschio['testo'] or not vuoto['testo'].endswith(' Tratti'):
        raise ValueError("Mazzo delle meraviglie: la scheda dell'avatar della morte non è più dove la correzione la cerca")
    teschio['testo'] = teschio['testo'][:teschio['testo'].index(_MAZZO_INIZIO_SCHEDA)].rstrip()
    vuoto['testo'] = vuoto['testo'][:-len(' Tratti')].rstrip()
    e['effetti'] = [ef for ef in effetti if ef.get('nome') not in _MAZZO_VOCI_AVATAR]
    descrizione = str(e.get('descrizione') or '')
    if _MAZZO_INIZIO_SCHEDA in descrizione:
        e['descrizione'] = descrizione[:descrizione.index(_MAZZO_INIZIO_SCHEDA)].rstrip()
    if 'MODSALV' in json.dumps(e, ensure_ascii=False):
        raise ValueError("Mazzo delle meraviglie: resta un pezzo della scheda dell'avatar")


def _correggi_testi_oggetti(entita):
    for e in entita:
        if e.get('tipo') == 'oggetti' and e.get('nome') == 'Mazzo delle meraviglie':
            _correggi_mazzo_delle_meraviglie(e)
        if e.get('tipo') == 'oggetti' and e.get('nome') in _CODE_TESTO_OGGETTI:
            fine, coda = _CODE_TESTO_OGGETTI[e['nome']]
            descrizione = str(e.get('descrizione') or '')
            if coda.strip() not in descrizione:
                if not descrizione.rstrip().endswith(fine):
                    raise ValueError(f"coda del testo di {e['nome']!r}: la descrizione non finisce con {fine!r}")
                e['descrizione'] = descrizione.rstrip() + coda
        if e.get('tipo') == 'oggetti' and e.get('nome') in _CORREZIONI_CAMPI_OGGETTI:
            for campo, (scritto, corretto) in _CORREZIONI_CAMPI_OGGETTI[e['nome']].items():
                valore = str(e.get(campo) or '')
                if corretto not in valore:
                    if scritto not in valore:
                        raise ValueError(f"{e['nome']}: {campo} non contiene più {scritto!r} ({valore!r})")
                    e[campo] = valore.replace(scritto, corretto)
        if e.get('tipo') == 'condizioni' and isinstance(e.get('descrizione'), str):
            for vecchio, nuovo in _CORREZIONI_TESTO_CONDIZIONI.get(e.get('nome'), []):
                e['descrizione'] = e['descrizione'].replace(vecchio, nuovo)
        if e.get('tipo') != 'oggetti' or e.get('nome') not in _CORREZIONI_TESTO_OGGETTI:
            continue
        for vecchio, nuovo in _CORREZIONI_TESTO_OGGETTI[e['nome']]:
            if isinstance(e.get('descrizione'), str):
                e['descrizione'] = e['descrizione'].replace(vecchio, nuovo)
            for ef in e.get('effetti') or []:
                if isinstance(ef.get('testo'), str):
                    ef['testo'] = ef['testo'].replace(vecchio, nuovo)



# ---------------------------------------------------------------------------
# Mostri: errori del PDF italiano trovati con scripts/confronta_it_en_sezioni.py
# e letti sul testo inglese dell'SRD 5.2.1
# ---------------------------------------------------------------------------

# {mostro: [(campo, voce, testo del PDF italiano, testo corretto)]}. Il campo è
# "sensi" (una stringa) o una sezione di voci (tratti, azioni, ...): in quel
# caso la voce è il nome, o il suo inizio. Ogni testo deve trovarsi esattamente
# una volta, altrimenti la generazione si ferma.
#   - Drago verde antico, Squarcio: "17 (2d8 + 8) Slashing damage" (2d6 + 8 fa 15);
#   - Marilith, Lama del patto: "10 (1d10 + 5) Slashing damage";
#   - Rakshasa: "Truesight 60 ft.";
#   - Ragno lupo gigante: "Passive Perception 13" (Percezione +3);
#   - Spirito draconico: "Blindsight 30 ft., Darkvision 60 ft.; Passive Perception 12";
#   - Troll, Arti abominevoli: "took 15+ Slashing damage", cioè 15 o più.
_CORREZIONI_MOSTRI = {
    'Drago verde antico': [('azioni', 'Squarcio', '17 (2d6 + 8) danni taglienti', '17 (2d8 + 8) danni taglienti')],
    'Marilith': [('azioni', 'Lama del patto', '10 (1d8 + 5) danni taglienti', '10 (1d10 + 5) danni taglienti')],
    'Rakshasa': [('sensi', None, 'vista pura 36 m', 'vista pura 18 m')],
    'Ragno lupo gigante': [('sensi', None, 'Percezione passiva 10', 'Percezione passiva 13')],
    'Spirito draconico': [('sensi', None, 'Percezione passiva 30', 'Percezione passiva 12'),
                          ('sensi', None, 'vista cieca 3 m', 'vista cieca 9 m')],
    'Troll': [('tratti', 'Arti abominevoli', 'subisce più di 15 danni taglienti', 'subisce 15 o più danni taglienti')],
}

# Aboleth: il secondo capoverso di Nube di muco ("While the cursed creature is
# outside a body of water...") nel PDF italiano è impaginato dopo Sonda
# telepatica, perché i tratti sono stati riordinati per nome.
_ABOLETH_CAPOVERSO = ("Finché la creatura maledetta si trova fuori da uno specchio d'acqua, subisce 6 (1d12) danni da acido "
                      "a intervalli di 10 minuti, a meno che la sua pelle non venga inumidita prima che siano trascorsi i 10 minuti.")


# Refusi di spaziatura del PDF italiano nelle schede: "in mischia:+5",
# "su Forza:CD 18", "più24 (7d6)", "(ricarica5-6)".
_SPAZI_MOSTRI = (
    (re.compile(r'(?<=[a-zà]):(?=[+\dA-Z])'), ': '),
    (re.compile(r'\bpiù(?=\d)'), 'più '),
    (re.compile(r'\bricarica(?=\d)', re.IGNORECASE), 'ricarica '),
)


def _spazi_mostro(testo):
    for modello, nuovo in _SPAZI_MOSTRI:
        testo = modello.sub(nuovo, testo)
    return testo


# Residui della tabella dei privilegi finiti dentro il testo di un privilegio
# (la tabella sta nella stessa pagina): {(classe, privilegio): (testo prima,
# testo dopo)}. Tutto ciò che sta tra i due viene tolto; se i due testi non ci
# sono, o se tra loro non c'è più nulla, la generazione si ferma.
# Dal 27/11/2026 il preprocessore riconosce dal font le righe delle tabelle e
# non le mette nel testo: i tre casi di qui (Ira del barbaro, Mira ferma del
# ladro, Arti marziali del monaco) escono già puliti. Il meccanismo resta per
# eventuali casi nuovi.
_RESIDUI_PRIVILEGI = {}


def _correggi_testi_privilegi(entita):
    visti = set()
    for e in entita:
        if e.get('tipo') != 'classi':
            continue
        for p in e.get('privilegi') or []:
            chiave = (e.get('nome'), p.get('nome'))
            if chiave not in _RESIDUI_PRIVILEGI:
                continue
            visti.add(chiave)
            prima, dopo = _RESIDUI_PRIVILEGI[chiave]
            testo = str(p.get('testo') or '')
            i = testo.find(prima)
            j = testo.find(dopo, i + len(prima)) if i >= 0 else -1
            if i < 0 or j < 0 or not 0 < j - (i + len(prima)) <= 500:
                raise ValueError(f'residuo di tabella in {chiave}: non trovo il testo tra {prima!r} e {dopo!r}')
            p['testo'] = testo[:i + len(prima)] + testo[j:]
            _conta('classi: residui di tabella tolti dai privilegi')
    mancanti = set(_RESIDUI_PRIVILEGI) - visti
    if mancanti and any(e.get('tipo') == 'classi' for e in entita):
        raise ValueError(f'residui di tabella nei privilegi: non trovo {sorted(mancanti)}')


def _voce_mostro(e, sezione, nome):
    voci = [v for v in e.get(sezione) or [] if isinstance(v, dict) and str(v.get('nome') or '').startswith(nome)]
    if len(voci) != 1:
        raise ValueError(f"correzione di {e.get('nome')!r}: in {sezione} le voci {nome!r} sono {len(voci)}, non una")
    return voci[0]


def _correggi_testi_mostri(entita):
    visti = set()
    for e in entita:
        if e.get('tipo') != 'mostri':
            continue
        nome = e.get('nome')
        for sezione in ('tratti', 'azioni', 'azioni-bonus', 'reazioni'):
            for v in e.get(sezione) or []:
                for k in ('nome', 'testo'):
                    if isinstance(v, dict) and isinstance(v.get(k), str):
                        v[k] = _spazi_mostro(v[k])
        leggendarie = e.get('azioni-leggendarie')
        if isinstance(leggendarie, dict):
            for v in leggendarie.get('azioni') or []:
                for k in ('nome', 'testo'):
                    if isinstance(v.get(k), str):
                        v[k] = _spazi_mostro(v[k])
        for campo, voce, vecchio, nuovo in _CORREZIONI_MOSTRI.get(nome, []):
            visti.add(nome)
            dove, chiave = (e, campo) if voce is None else (_voce_mostro(e, campo, voce), 'testo')
            testo = dove.get(chiave)
            if not isinstance(testo, str) or testo.count(vecchio) != 1:
                raise ValueError(f"correzione di {nome!r}: {vecchio!r} non trovato una volta in {campo} ({testo!r})")
            dove[chiave] = testo.replace(vecchio, nuovo)
            _conta('mostri: correzioni al testo')
        if nome == 'Aboleth':
            visti.add(nome)
            sonda, nube = _voce_mostro(e, 'tratti', 'Sonda telepatica'), _voce_mostro(e, 'tratti', 'Nube di muco')
            if sonda['testo'].count(_ABOLETH_CAPOVERSO) != 1:
                raise ValueError("correzione di 'Aboleth': il capoverso di Nube di muco non è più in Sonda telepatica")
            sonda['testo'] = sonda['testo'].replace(_ABOLETH_CAPOVERSO, '').strip()
            nube['testo'] = nube['testo'].rstrip() + ' ' + _ABOLETH_CAPOVERSO
            _conta('mostri: correzioni al testo')
        if nome == 'Drago bianco giovane':
            # "Int 6 -2 2": il tiro salvezza è senza segno, anche nel PDF inglese
            visti.add(nome)
            intelligenza = (e.get('caratteristiche') or {}).get('intelligenza') or {}
            if (intelligenza.get('modificatore'), intelligenza.get('tiro-salvezza')) != ('-2', '2'):
                raise ValueError(f"correzione di 'Drago bianco giovane': Intelligenza attesa -2 e 2, trovata {intelligenza!r}")
            intelligenza['tiro-salvezza'] = '-2'
            _conta('mostri: correzioni al testo')
    mancanti = (set(_CORREZIONI_MOSTRI) | {'Aboleth', 'Drago bianco giovane'}) - visti
    if mancanti and any(e.get('tipo') == 'mostri' for e in entita):
        raise ValueError(f'correzioni ai mostri: non trovo {sorted(mancanti)}')


# ---------------------------------------------------------------------------
# Incantesimi: correzioni al testo e tabelle, verificate sul PDF
# ---------------------------------------------------------------------------

_LIVELLO_ACQUA = ("Il livello dell'acqua rimane elevato fino al termine dell'incantesimo o finché l'incantatore "
                  "non sceglie un effetto diverso. Se questo effetto produce un'onda, questa si ripete all'inizio "
                  "del turno successivo dell'incantatore finché l'effetto di inondazione permane.")

# Sostituzioni nella descrizione di un incantesimo: ognuna deve trovare il
# proprio testo esattamente una volta, altrimenti la generazione si ferma (il
# sorgente è cambiato e la correzione va rivista).
#
# Due generi di correzione:
# - errori del PDF italiano, verificati sul testo inglese dell'SRD 5.2.1:
#   Santificare ("Fear. Creatures of any types you choose have the Frightened
#   condition while in the area"), Mano arcana ("When you cast the spell and as
#   a Bonus Action on your later turns"), Controllare acqua (il capoverso sul
#   livello dell'acqua appartiene a Inondazione, non a Gorgo: nel PDF italiano
#   è impaginato prima del titolo);
# - residui delle tabelle, che il preprocessore toglie dalla prosa lasciando
#   il titolo o un'intestazione: la tabella è in incantesimi.tabella.
_CORREZIONI_TESTO_INCANTESIMI = {
    'Santificare': [(
        "Paura. Le creature di qualsiasi tipo scelto dall'incantatore non possono essere spaventate finché si trovano nell'area.",
        "Paura. Le creature di qualsiasi tipo scelto dall'incantatore sono spaventate finché si trovano nell'area.")],
    'Mano arcana': [(
        "Quando l'incantatore lancia l'incantesimo come azione bonus nei suoi turni successivi, può",
        "Quando l'incantatore lancia l'incantesimo e come azione bonus nei suoi turni successivi, può")],
    'Controllare acqua': [
        (" " + _LIVELLO_ACQUA + " Inondazione.", " Inondazione."),
        ("probabilità del 25% di capovolgersi. Separare le acque.",
         "probabilità del 25% di capovolgersi. " + _LIVELLO_ACQUA + " Separare le acque.")],
    'Muro prismatico': [(" Strati prismatici Ordine", "")],
    # inglese: "can travel 13 miles in an hour": altrove la traduzione usa 1 miglio = 1,5 km
    'Destriero fantomatico': [("può percorrere 20 chilometri in un'ora", "può percorrere 19,5 chilometri in un'ora")],
    # inglese: "composed of ten 10-foot-by-10-foot panels": nell'italiano manca il numero dei pannelli
    'Muro di pietra': [("ed è composto da pannelli con lato di 3 metri", "ed è composto da dieci pannelli con lato di 3 metri")],
    'Spruzzo prismatico': [("consultando la tabella Raggi prismatici. Raggi prismatici", "consultando la tabella Raggi prismatici.")],
    'Parola divina': [(" Effetti della parola divina Punti ferita", "")],
    'Teletrasporto': [("le spiegazioni successive. Risultato del teletrasporto Familiarità.", "le spiegazioni successive. Familiarità.")],
    # il testo che nel PDF segue la tabella andava perso (o finiva in una cella)
    'Scrutare': [(
        " L'incantatore conosce il bersaglio in",
        " In caso di tiro salvezza superato, il bersaglio non viene influenzato dall'incantesimo, che l'incantatore "
        "non può lanciare su di esso per 24 ore. In caso di fallimento, l'incantesimo crea un sensore invisibile e "
        "intangibile entro 3 metri dal bersaglio, attraverso cui l'incantatore può vedere e sentire come se si "
        "trovasse sul posto. Il sensore si muove insieme al bersaglio, rimanendo entro 3 metri da esso per la durata "
        "dell'incantesimo. Se qualcosa è in grado di vedere il sensore, esso appare come un globo luminoso grande "
        "all'incirca quanto un pugno umano. Invece di bersagliare una creatura, l'incantatore può bersagliare un "
        "luogo che ha già visto. Quando lo fa, il sensore appare in quel luogo e non si muove.")],
}

# Testo che nel PDF segue la tabella dell'incantesimo e che il preprocessore
# non riporta nella descrizione: va in coda.
# Errori del PDF italiano nel paragrafo "Utilizzo di uno slot incantesimo di
# livello superiore" (campo effetti-avanzati), trovati con
# scripts/confronta_it_en.py e letti sul testo inglese: due incantesimi di 5º
# livello dicono "superiore al 4º" dove l'inglese ha "above 5".
_CORREZIONI_LIVELLI_SUPERIORI = {
    'Nube mortale': [("per ogni slot di livello superiore al 4º", "per ogni slot di livello superiore al 5º")],
    'Evoca elementale': [("per ogni slot di livello superiore al 4º", "per ogni slot di livello superiore al 5º")],
}

# Gittate in cui la traduzione italiana converte le miglia in un modo diverso
# dal resto del testo (1 miglio = 1,5 km): {incantesimo: (gittata del PDF
# italiano, gittata uniformata)}. Inglese: "Range: 500 miles".
_CORREZIONI_GITTATA = {
    'Immagine proiettata': ('800 chilometri', '750 chilometri'),
}

_CODE_TESTO_INCANTESIMI = {
    'Confusione': "Alla fine di ogni suo turno, un bersaglio influenzato ripete il tiro salvezza e, se lo supera, "
                  "termina l'incantesimo su di sé.",
    'Reincarnazione': "La creatura reincarnata compie le scelte indicate nella descrizione della specie scelta e "
                      "ricorda la sua vita precedente. Conserva le capacità che possedeva nella sua forma originale, "
                      "ad eccezione del fatto che i tratti della sua specie originaria vengono sostituiti dai tratti "
                      "della nuova specie.",
    'Presagio': "L'incantesimo non tiene conto delle circostanze, come altri incantesimi, che potrebbero modificare "
                "i risultati. Se l'incantatore lancia l'incantesimo più volte prima di completare un riposo lungo, "
                "esiste una probabilità cumulativa del 25% di non ottenere risposta per ogni lancio dopo il primo.",
}


def _correggi_testi_incantesimi(entita):
    for e in entita:
        if e.get('tipo') != 'incantesimi' or not isinstance(e.get('descrizione'), str):
            continue
        for vecchio, nuovo in _CORREZIONI_TESTO_INCANTESIMI.get(e.get('nome'), []):
            if e['descrizione'].count(vecchio) != 1:
                raise ValueError(f"correzione del testo di {e['nome']!r}: {vecchio[:60]!r} trovato "
                                 f"{e['descrizione'].count(vecchio)} volte invece di 1")
            e['descrizione'] = e['descrizione'].replace(vecchio, nuovo).strip()
            _conta('incantesimi: correzioni al testo')
        if e.get('nome') in _CORREZIONI_GITTATA:
            vecchia, nuova = _CORREZIONI_GITTATA[e['nome']]
            gittata = e.get('gittata')
            if not isinstance(gittata, dict) or gittata.get('distanza') != vecchia:
                raise ValueError(f"correzione della gittata di {e['nome']!r}: attesa {vecchia!r}, trovata {gittata!r}")
            gittata['distanza'] = nuova
            _conta('incantesimi: correzioni al testo')
        for vecchio, nuovo in _CORREZIONI_LIVELLI_SUPERIORI.get(e.get('nome'), []):
            avanzati = e.get('effetti-avanzati')
            if not isinstance(avanzati, str) or avanzati.count(vecchio) != 1:
                raise ValueError(f"correzione dei livelli superiori di {e['nome']!r}: {vecchio!r} non trovato una volta in {avanzati!r}")
            e['effetti-avanzati'] = avanzati.replace(vecchio, nuovo)
            _conta('incantesimi: correzioni al testo')
        coda = _CODE_TESTO_INCANTESIMI.get(e.get('nome'))
        if coda and coda not in e['descrizione']:
            e['descrizione'] = e['descrizione'].rstrip() + ' ' + coda
            _conta('incantesimi: testo dopo la tabella recuperato')


# Tabelle degli incantesimi. Il preprocessore estrae le righe (e['tabelle']),
# ma titoli e intestazioni non sempre: qui ogni tabella ha titolo, dado e
# colonne come nel PDF. 'da' è l'indice della tabella estratta; 'colonne' sono
# coppie (chiave nelle righe estratte, nome della colonna); con 'dado' la
# prima colonna è l'intervallo del tiro; 'righe' sostituisce le righe estratte
# quando il preprocessore le rovina; 'ritocchi' toglie da una cella il testo
# che non le appartiene: {(indice riga, chiave): testo da togliere}.
_TABELLE_INCANTESIMI = {
    'Confusione': [dict(da=0, dado='1d10', colonne=[('1d10', '1d10'), ('Comportamento per il turno', 'Comportamento per il turno')],
                        ritocchi={(3, 'Comportamento per il turno'): ' ' + _CODE_TESTO_INCANTESIMI['Confusione']})],
    'Controllare tempo atmosferico': [
        dict(da=0, titolo='Precipitazioni', colonne=[('Precipitazioni', 'Grado'), ('Grado', 'Condizione')]),
        dict(da=1, titolo='Temperatura', colonne=[('Temperatura', 'Grado'), ('Grado', 'Condizione')]),
        dict(da=2, titolo='Vento', colonne=[('Vento', 'Grado'), ('Grado', 'Condizione')])],
    'Creazione': [dict(da=0, titolo='Materiali', colonne=[('Materiale', 'Materiale'), ('Durata', 'Durata')])],
    'Muro prismatico': [dict(da=0, titolo='Strati prismatici', colonne=[('Effetti', 'Ordine'), ('col2', 'Effetti')],
                             ritocchi={(5, 'col2'): ' Ordine'})],
    'Parola divina': [dict(da=0, titolo='Effetti della parola divina', colonne=[('Effetto', 'Punti ferita'), ('col2', 'Effetto')])],
    'Presagio': [dict(da=0, titolo='Presagi', colonne=[('Presagio', 'Presagio'), ('Con risultati...', 'Con risultati...')])],
    # nel PDF la tabella è su due colonne affiancate: il preprocessore ne alterna le righe
    'Reincarnazione': [dict(da=0, dado='1d10', colonne=[('1d10', '1d10'), ('Specie', 'Specie')], righe=[
        ('1', 'Il personaggio tira di nuovo'), ('2', 'Dragonide'), ('3', 'Elfo'), ('4', 'Gnomo'), ('5', 'Goliath'),
        ('6', 'Halfling'), ('7', 'Nano'), ('8', 'Orchesco'), ('9', 'Tiefling'), ('10', 'Umano')])],
    'Scrutare': [
        dict(da=0, colonne=[('Modificatore', "L'incantatore conosce il bersaglio in maniera..."), ('al tiro salvezza', 'Modificatore al tiro salvezza')]),
        dict(da=1, colonne=[('Modificatore', "L'oggetto del bersaglio che l'incantatore possiede è..."), ('al tiro salvezza', 'Modificatore al tiro salvezza')])],
    'Spruzzo prismatico': [dict(da=0, titolo='Raggi prismatici', dado='1d8', colonne=[('1d8', '1d8'), ('Raggio', 'Raggio')])],
    'Teletrasporto': [dict(da=0, titolo='Risultato del teletrasporto', colonne=[
        ('Familiarità', 'Familiarità'), ('Errore', 'Errore'), ('Area simile', 'Area simile'),
        ('Fuori bersaglio', 'Fuori bersaglio'), ('Sul bersaglio', 'Sul bersaglio')])],
}


def _tabella_incantesimo(e):
    """TabellaOggetto dell'incantesimo (una tabella, o più sotto-tabelle);
    None se non ne ha."""
    estratte = e.get('tabelle') or []
    definizioni = _TABELLE_INCANTESIMI.get(e.get('nome'))
    if not estratte and not definizioni:
        return None
    if not definizioni or len(definizioni) != len(estratte):
        # tabella estratta ma non descritta qui (o il contrario): meglio
        # nessuna tabella che una con le intestazioni sbagliate
        _conta('incantesimi: tabelle senza definizione')
        return None
    senza_riferimenti = {'oggetto': {}, 'mostro': {}}
    tabelle = []
    for d in definizioni:
        chiavi = [c for c, _ in d['colonne']]
        righe = d.get('righe')
        if righe is None:
            righe = []
            for i, r in enumerate(estratte[d['da']]):
                if any(c not in r for c in chiavi):
                    raise ValueError(f"tabella di {e['nome']!r}: la riga {i} non ha le colonne attese {chiavi}: {list(r)}")
                celle = []
                for c in chiavi:
                    cella = r[c]
                    da_togliere = (d.get('ritocchi') or {}).get((i, c))
                    if da_togliere:
                        if not cella.endswith(da_togliere):
                            raise ValueError(f"tabella di {e['nome']!r}, riga {i}: {da_togliere!r} non è in coda alla cella")
                        cella = cella[:-len(da_togliere)]
                    celle.append(cella)
                righe.append(celle)
        nomi = [n for _, n in d['colonne']]
        if d.get('dado'):
            dati = [(r[0], list(r[1:])) for r in righe]
            tabelle.append(_tabella_unificata(d.get('titolo'), d['dado'], nomi[1:], dati, None, senza_riferimenti))
        else:
            tabelle.append(_tabella_unificata(d.get('titolo'), None, nomi, [(None, list(r)) for r in righe],
                                              None, senza_riferimenti))
    _conta('incantesimi: tabelle', len(tabelle))
    if len(tabelle) == 1:
        return tabelle[0]
    return OrderedDict([('sotto-tabelle', tabelle)])


# Oggetti base delle armi e armature magiche. Il sorgente dice a parole su
# quale oggetto è costruito l'oggetto magico ("mazza", "arco corto o arco
# lungo", "qualsiasi arma da mischia"): qui il testo diventa l'elenco degli
# id degli oggetti del catalogo che lo soddisfano. Le categorie sono queste
# forme fisse; ogni altro testo è un elenco di nomi, e ogni nome deve essere
# quello di un'arma o di un'armatura del catalogo, altrimenti la generazione
# si ferma (un testo nuovo va letto, non indovinato).
_BASI_PER_CATEGORIA = {
    'qualsiasi arma semplice o da guerra': ('armi', lambda r: True),
    'qualsiasi semplice o da guerra': ('armi', lambda r: True),
    'qualsiasi arma da mischia': ('armi', lambda r: r.get('tipo') == 'Melee'),
    'leggera, media o pesante': ('armature', lambda r: r.get('categoria') in ('Leggera', 'Media', 'Pesante')),
}
# "media, pesante, ma non di pelle": l'armatura di pelle è l'unica esclusa
_BASE_NON_DI_PELLE = 'media, pesante, ma non di pelle'
_ARMATURA_DI_PELLE = 'armatura di pelle'
# "qualsiasi munizione": il catalogo ha una sola voce, generica
_BASE_MUNIZIONI, _NOME_MUNIZIONI = 'qualsiasi munizione', 'munizioni'


def _collega_oggetti_base(accumulato):
    oggetti = {r['id']: r for r in accumulato.get('oggetti') or []}
    tabelle = {'armi': accumulato.get('armi') or [], 'armature': accumulato.get('armature') or []}
    # nome → id, per le sole armi e armature con le loro statistiche
    per_nome = {}
    for righe in tabelle.values():
        for r in righe:
            if r['id'] in oggetti:
                per_nome.setdefault(oggetti[r['id']]['nome'].strip().lower(), []).append(r['id'])

    def uno(nome, testo):
        ids = per_nome.get(nome) or []
        if len(ids) != 1:
            raise SystemExit(f'oggetto base: "{nome}" (in "{testo}") corrisponde a {len(ids)} armi o armature del catalogo: '
                             'correggere il nome o aggiungere la forma a _BASI_PER_CATEGORIA')
        return ids[0]

    for pm in accumulato.get('proprieta_magiche_oggetto') or []:
        pm['oggetti_base'] = None
        ogg, testo = oggetti.get(pm['id_oggetto']), (pm.get('oggetto_base') or '').strip().lower()
        if not ogg or not testo or ogg.get('tipo_oggetto') not in ('Arma', 'Armatura'):
            continue
        if testo in _BASI_PER_CATEGORIA:
            tabella, adatto = _BASI_PER_CATEGORIA[testo]
            ids = [r['id'] for r in tabelle[tabella] if r['id'] in oggetti and adatto(r)]
        elif testo == _BASE_NON_DI_PELLE:
            esclusa = uno(_ARMATURA_DI_PELLE, testo)
            ids = [r['id'] for r in tabelle['armature']
                   if r['id'] in oggetti and r.get('categoria') in ('Media', 'Pesante') and r['id'] != esclusa]
        elif testo == _BASE_MUNIZIONI:
            ids = [r['id'] for r in oggetti.values() if r['nome'].strip().lower() == _NOME_MUNIZIONI]
            if len(ids) != 1:
                raise SystemExit(f'oggetto base: la voce "Munizioni" compare {len(ids)} volte nel catalogo')
        else:
            ids = [uno(nome.strip(), testo) for nome in re.split(r',\s*|\s+o\s+', testo) if nome.strip()]
        # un oggetto magico non è la base di se stesso
        ids = [i for i in ids if i != ogg['id']]
        if not ids:
            raise SystemExit(f'oggetto base: "{testo}" di {ogg["nome"]} non porta a nessun oggetto')
        pm['oggetti_base'] = ids
        _conta('oggetti magici: con oggetti base')


def _struttura_tabelle_incantesimi(accumulato, entita):
    """incantesimi.tabella, nello stesso schema delle tabelle degli oggetti."""
    per_id = {}
    for e in entita:
        if e.get('tipo') == 'incantesimi' and e.get('nome'):
            tab = _tabella_incantesimo(e)
            if tab:
                per_id[make_id(e['nome'])] = tab
    for r in accumulato.get('incantesimi') or []:
        r['tabella'] = per_id.get(r['id'])
    _conta('incantesimi: con tabella', len(per_id))


# "Arma da mischia (eccetto randello, randello pesante), armatura media" è un
# elenco di due voci: la virgola dentro una parentesi non separa.
def _lista_virgole_fuori_parentesi(testo):
    if not testo:
        return []
    parti, corrente, aperte = [], '', 0
    for ch in str(testo):
        if ch == '(':
            aperte += 1
        elif ch == ')':
            aperte = max(0, aperte - 1)
        if ch in ',;' and aperte == 0:
            parti.append(corrente)
            corrente = ''
        else:
            corrente += ch
    parti.append(corrente)
    return [p.strip() for p in parti if p.strip()]


_RE_ARCANUM_PRIMO = re.compile(r'incantesimo da \w+ di (\d)º livello a scelta')
_RE_ARCANUM_ALTRI = re.compile(r'(\d+) \(incantesimo di (\d)º livello\)')


def _incantesimi_oltre_gli_slot(privilegi):
    """{livello di classe: livello massimo degli incantesimi} per i privilegi
    che concedono incantesimi senza slot (Arcanum mistico del Warlock: "un
    incantesimo da warlock di 6º livello a scelta ... senza spendere alcuno
    slot incantesimo ... livelli 13 (incantesimo di 7º livello), 15
    (incantesimo di 8º livello) e 17 (incantesimo di 9º livello)")."""
    out = {}
    for p in privilegi or []:
        testo = p.get('testo') or ''
        if 'senza spendere alcuno slot incantesimo' not in testo:
            continue
        primo = _RE_ARCANUM_PRIMO.search(testo)
        try:
            livello = int(str(p.get('livello')).strip())
        except (TypeError, ValueError):
            continue
        if not primo:
            continue
        out[livello] = int(primo.group(1))
        for m in _RE_ARCANUM_ALTRI.finditer(testo):
            out[int(m.group(1))] = int(m.group(2))
    return out


# Glossario, "Malnutrizione": la tabella "Fabbisogno di cibo giornaliero" ha
# due coppie di colonne e il preprocessore la legge riga per riga; l'ultima
# cella si porta dietro "Mastodontica 32 chili" e il testo delle tre voci che
# seguono (Morte, Mostro, Mutaforma, che sono anche voci a sé). Trovato con
# scripts/confronta_it_en_sezioni.py (esito 73): la tabella inglese ha sei
# righe, dalla Minuscola alla Mastodontica.
_ORDINE_TAGLIE = ['Minuscola', 'Piccola', 'Media', 'Grande', 'Enorme', 'Mastodontica']
_CODA_MALNUTRIZIONE = '0,5 chili Mastodontica 32 chili '


def _correggi_tabelle_regole(entita):
    for e in entita:
        if e.get('tipo') != 'regole' or e.get('nome') != 'Malnutrizione':
            continue
        righe = (e.get('tabelle') or [[]])[0]
        coda = next((r for r in righe if str(r.get('Cibo') or '').startswith(_CODA_MALNUTRIZIONE)), None)
        if coda is not None:
            coda['Cibo'] = '0,5 chili'
            righe.append(OrderedDict([('Taglia', 'Mastodontica'), ('Cibo', '32 chili')]))
        if sorted(r.get('Taglia') for r in righe) != sorted(_ORDINE_TAGLIE) or any(len(str(r.get('Cibo') or '')) > 12 for r in righe):
            raise ValueError(f'Malnutrizione: tabella inattesa {righe}')
        righe.sort(key=lambda r: _ORDINE_TAGLIE.index(r['Taglia']))


def processa(entita):
    """Applica i mapper a tutte le entità → dict {tabella: [righe accumulate]}."""
    _correggi_testi_oggetti(entita)
    _correggi_tabelle_regole(entita)
    _correggi_testi_incantesimi(entita)
    _correggi_testi_mostri(entita)
    _correggi_testi_privilegi(entita)
    prepara_contesto(entita)
    _STATISTICHE.clear()
    accumulato = {}
    saltati = {}
    for e in entita:
        tipo = e.get('tipo')
        if tipo == 'multiclasse':
            continue  # non ha righe sue: la usano i mapper delle classi
        fn = MAPPERS.get(tipo)
        if not fn:
            saltati[tipo] = saltati.get(tipo, 0) + 1
            continue
        try:
            res = fn(e)
        except Exception:
            saltati[f'{tipo}:errore'] = saltati.get(f'{tipo}:errore', 0) + 1
            continue
        for tab, righe in res.items():
            accumulato.setdefault(tab, []).extend(righe)

    righe_ma = _costruisci_maestrie_armi(entita)
    if righe_ma:
        accumulato.setdefault('maestrie_armi', []).extend(righe_ma)

    righe_cond_extra = _costruisci_condizioni_extra(entita)
    if righe_cond_extra:
        accumulato.setdefault('condizioni', []).extend(righe_cond_extra)

    righe_cs = _costruisci_classi_sottoclassi(entita)
    if righe_cs:
        accumulato.setdefault('classi_sottoclassi', []).extend(righe_cs)

    righe_is = _costruisci_incantesimi_sottoclasse(entita)
    if righe_is:
        accumulato.setdefault('sottoclassi_incantesimi', []).extend(righe_is)

    for tabella, righe in _costruisci_focus_incantesimo_generici(entita).items():
        if righe:
            accumulato.setdefault(tabella, []).extend(righe)

    for tabella, righe in _costruisci_varianti_utensili(entita).items():
        if righe:
            accumulato.setdefault(tabella, []).extend(righe)

    righe_od = _costruisci_oggetti_dotazioni(entita)
    if righe_od:
        accumulato.setdefault('oggetti_dotazioni', []).extend(righe_od)

    varianti, rarita_esistenti = _costruisci_varianti_oggetti(entita)
    for tabella, righe in varianti.items():
        if righe:
            accumulato.setdefault(tabella, []).extend(righe)
    for r in accumulato.get('oggetti') or []:
        if r['id'] in rarita_esistenti:
            r['rarita'] = rarita_esistenti[r['id']]

    _struttura_tratti(accumulato, entita)
    _struttura_tabelle_oggetti(accumulato, entita)
    _struttura_tabelle_incantesimi(accumulato, entita)
    _struttura_oggetti_magici(accumulato, entita)
    _regola_incantatore_multiclasse(accumulato)
    _dedup_id(accumulato)
    _collega_oggetti_base(accumulato)
    return accumulato, saltati




def _dedup_id(accumulato):
    """
    Garantisce id univoci in TUTTE le tabelle a PK testuale. In caso di
    collisione appende '-2', '-3', ... Per gli oggetti propaga il rename alle
    figlie proprieta_magiche_oggetto (via id_oggetto).
    Le tabelle figlie (velocità, abilità, ecc.) possono avere collisioni
    legittime (es. due velocità "Corsa") che vanno rese univoche.
    """
    pm = accumulato.get('proprieta_magiche_oggetto') or []
    pm_by_obj = {}
    for p in pm:
        pm_by_obj.setdefault(p.get('id_oggetto'), []).append(p)

    for tab, righe in accumulato.items():
        if not righe or 'id' not in righe[0]:
            continue
        visti = {}
        for r in righe:
            vid = r.get('id')
            if vid is None:
                continue
            if vid not in visti:
                visti[vid] = 1
            else:
                visti[vid] += 1
                nuovo = f'{vid}-{visti[vid]}'
                if tab == 'oggetti':
                    for p in pm_by_obj.get(vid, []):
                        if not p.get('_renamed'):
                            p['id_oggetto'] = nuovo
                            p['_renamed'] = True
                            break
                r['id'] = nuovo
    for p in pm:
        p.pop('_renamed', None)


def genera_sql(accumulato, out_dir):
    """Scrive seed_completo.sql con gli INSERT in ordine FK-safe (id testuali)."""
    os.makedirs(out_dir, exist_ok=True)
    # migration separata: aggiunge la colonna JSONB 'tabelle' a regole
    mig_file = os.path.join(out_dir, '011_alter_regole_tabelle.sql')
    with open(mig_file, 'w', encoding='utf-8') as f:
        f.write('-- Migration: aggiunge la colonna JSONB "tabelle" a regole\n')
        f.write('-- (per le tabelle-dato strutturate: Tipi di danno, '
                'Disidratazione, ecc.)\n')
        f.write('ALTER TABLE regole\n'
                '    ADD COLUMN IF NOT EXISTS tabelle JSONB;\n\n')
        f.write('-- indice GIN per query sul contenuto delle tabelle\n')
        f.write('CREATE INDEX IF NOT EXISTS idx_regole_tabelle\n'
                '    ON regole USING GIN(tabelle);\n\n')
        f.write('-- Migration: i linguaggi dei mostri diventano una colonna\n')
        f.write('-- JSONB su mostri (non c\'è sempre corrispondenza 1:1 con la\n')
        f.write('-- tabella linguaggi). Rimuoviamo mostri_linguaggi.\n')
        f.write('ALTER TABLE mostri\n'
                '    ADD COLUMN IF NOT EXISTS linguaggi JSONB;\n\n')
        f.write('DROP TABLE IF EXISTS mostri_linguaggi;\n\n')
        f.write('CREATE INDEX IF NOT EXISTS idx_mostri_linguaggi_gin\n'
                '    ON mostri USING GIN(linguaggi);\n\n')
        f.write('-- Migration: modificatori/bonus con segno esplicito ("+7")\n')
        f.write('-- diventano stringhe (VARCHAR) per conservare il segno.\n')
        f.write('ALTER TABLE mostri\n'
                '    ALTER COLUMN modificatore_iniziativa TYPE VARCHAR(10)\n'
                "    USING modificatore_iniziativa::text;\n\n")
        f.write('ALTER TABLE mostri_abilita\n'
                '    ALTER COLUMN modificatore TYPE VARCHAR(10)\n'
                '    USING modificatore::text;\n\n')
        f.write('ALTER TABLE mostri_attacchi\n'
                '    ALTER COLUMN bonus TYPE VARCHAR(10)\n'
                '    USING bonus::text;\n\n')
        f.write('-- Migration: le portate/gittate diventano double per gestire\n')
        f.write('-- i valori frazionari (es. 4,5 m).\n')
        f.write('ALTER TABLE mostri_attacchi\n'
                '    ALTER COLUMN gittata_min TYPE DOUBLE PRECISION\n'
                '    USING gittata_min::double precision,\n'
                '    ALTER COLUMN gittata_max TYPE DOUBLE PRECISION\n'
                '    USING gittata_max::double precision;\n\n')
        f.write('ALTER TABLE mostri_sensi\n'
                '    ALTER COLUMN gittata_min TYPE DOUBLE PRECISION\n'
                '    USING gittata_min::double precision,\n'
                '    ALTER COLUMN gittata_max TYPE DOUBLE PRECISION\n'
                '    USING gittata_max::double precision;\n')

    file_unico = os.path.join(out_dir, 'seed_completo.sql')
    with open(file_unico, 'w', encoding='utf-8') as f:
        f.write('-- Seed generato da srd_to_db.py (secondo processing)\n')
        f.write('-- Allineato allo schema reale del DB (pg_dump).\n')
        f.write('-- NB: eseguire prima 011_alter_regole_tabelle.sql per la '
                'colonna regole.tabelle\n')
        f.write('BEGIN;\n\n')
        # db/migrations/srd_tables_migration (pg_dump) fa
        # `SET search_path = ''` per sicurezza — se questo seed viene
        # eseguito nella stessa sessione/connessione subito dopo la
        # migration, quel search_path vuoto resta attivo e i nomi tabella
        # non qualificati qui sotto (es. "linguaggi" invece di
        # "public.linguaggi") non si risolvono più, anche se le tabelle
        # esistono: "relazione X non esiste". Lo resettiamo esplicitamente
        # così il seed è autosufficiente indipendentemente dallo stato
        # della sessione che lo esegue.
        f.write("SET search_path = public;\n\n")
        for tab in ORDINE_TABELLE:
            righe = accumulato.get(tab)
            if not righe:
                continue
            f.write(f'-- {tab} ({len(righe)} righe)\n')
            f.write(insert_stmt(tab, righe))
            f.write('\n\n')
        f.write('COMMIT;\n')
    return file_unico


def _intero_con_segno(v):
    """'+14' / '-2' / 3 → intero (modificatori salvati con il segno)."""
    if v is None or isinstance(v, int):
        return v
    try:
        return int(str(v).replace('+', ''))
    except ValueError:
        return None


def _mostri_swagger(accumulato):
    """
    Mostri completi nella forma dello schema Mostro, ricostruiti dalle righe
    già generate per il seed (mostri e tabelle figlie, tratti): stessa
    composizione che fa il Go in lettura. Prima l'export conteneva solo 10
    campi per mostro.
    """
    per_mostro = {}
    for tab in ('mostri_velocita', 'mostri_caratteristiche', 'mostri_abilita',
                'mostri_difese', 'mostri_sensi', 'mostri_punti_esperienza',
                'mostri_attacchi', 'mostri_azioni', 'mostri_risorse'):
        for r in accumulato.get(tab) or []:
            per_mostro.setdefault((tab, r['id_mostro']), []).append(r)
    tratti = {}
    for r in accumulato.get('tratti') or []:
        if r['owner_type'] == 'Mostro':
            tratti.setdefault(r['owner_id'], []).append(r)

    def figlie(tab, mid):
        return per_mostro.get((tab, mid), [])

    def difese(mid, tipo):
        out = []
        for d in figlie('mostri_difese', mid):
            if d['tipo_difesa'] != tipo:
                continue
            if d['categoria'] == 'Danno':
                out.append(OrderedDict([('categoria', 'Danno'),
                                        ('tipo-di-danno', d['tipo_danno'])]))
            else:
                out.append(OrderedDict([('categoria', 'Condizione'),
                                        ('tipo-di-condizione', d['tipo_condizione'])]))
        return out

    risultato = []
    for m in accumulato.get('mostri') or []:
        mid = m['id']
        obj = OrderedDict([
            ('id', mid), ('nome', m['nome']), ('descrizione', m.get('descrizione')),
            ('documentazione-di-riferimento', DOC), ('taglia', m['taglia']),
            ('dettaglio-taglia', m.get('dettaglio_taglia')),
            ('allineamento', m.get('allineamento')),
            ('tipo-creatura', m['tipo_creatura']), ('sotto-tipo', m.get('sotto_tipo')),
            ('classe-armatura', m['classe_armatura']),
            ('classe-armatura-formula', m.get('classe_armatura_formula')),
            ('modificatore-iniziativa', _intero_con_segno(m['modificatore_iniziativa'])),
            ('grado-sfida', m['grado_sfida']),
            ('punti-ferita', m.get('punti_ferita')),
            ('punti-ferita-formula', m.get('punti_ferita_formula')),
            ('bonus-competenza', m['bonus_competenza']),
            ('velocità', [OrderedDict([('tipo', v['tipo']), ('valore', v['valore']),
                                       ('unità-di-misura', v['unita_di_misura'])])
                          for v in figlie('mostri_velocita', mid)]),
            ('caratteristiche', [OrderedDict([
                ('caratteristica', c['caratteristica']), ('valore', c['valore']),
                ('modificatore', c['modificatore']),
                ('tiro-salvezza', c['tiro_salvezza'])])
                for c in figlie('mostri_caratteristiche', mid)]),
            ('abilità', [OrderedDict([('abilità', a['abilita']),
                                      ('modificatore', _intero_con_segno(a['modificatore']))])
                         for a in figlie('mostri_abilita', mid)]),
            ('resistenze', difese(mid, 'Resistenza')),
            ('immunità', difese(mid, 'Immunità')),
            ('vulnerabilità', difese(mid, 'Vulnerabilità')),
            ('sensi', [OrderedDict([('nome', s['nome']), ('descrizione', s.get('descrizione'))] +
                                   ([('gittata', OrderedDict([
                                       ('distanza-minima', s.get('gittata_min') or 0),
                                       ('distanza-massima', s['gittata_max']),
                                       ('unità-di-misura', s.get('unita_misura') or 'm')]))]
                                    if s.get('gittata_max') is not None else []))
                       for s in figlie('mostri_sensi', mid)]),
            ('linguaggi', m.get('linguaggi') or []),
            ('punti-esperienza', [OrderedDict([('valore', p['valore']),
                                               ('situazione', p.get('situazione'))])
                                  for p in figlie('mostri_punti_esperienza', mid)]),
            ('tratti', [OrderedDict([
                ('id', t['id']), ('nome', t['nome']), ('descrizione', t.get('descrizione')),
                ('tipo-azione', t.get('tipo_azione')),
                ('tipo-di-sorgente', t.get('tipo_di_sorgente')),
                ('id-dettaglio-sorgente', t.get('id_dettaglio_sorgente')),
                ('risorse', t.get('risorse') or None)])
                for t in tratti.get(mid, [])]),
            ('attacchi', [OrderedDict([('id', a['id'])] + list(_attacco_riga_a_swagger(a).items()))
                          for a in figlie('mostri_attacchi', mid)]),
            ('azioni', [OrderedDict([
                ('id', a['id']), ('nome', a['nome']), ('tipo-elemento', a['tipo_elemento']),
                ('descrizione', a.get('descrizione')), ('tipo-azione', a.get('tipo_azione')),
                ('consumo-risorsa', a.get('consumo_risorsa')),
                ('multiattacco', a.get('multiattacco'))])
                for a in figlie('mostri_azioni', mid)]),
            ('risorse', [OrderedDict([
                ('id', r['id']), ('nome', r['nome']),
                ('valore-attuale', r['valore_attuale']), ('valore-massimo', r['valore_massimo']),
                ('reset-con-riposo-breve', r['reset_con_riposo_breve']),
                ('reset-con-riposo-lungo', r['reset_con_riposo_lungo']),
                ('reset-alba', r['reset_alba']),
                ('proprietà-recupero', r.get('proprieta_recupero')),
                ('ricarica', r.get('ricarica')),
                ('valore-massimo-situazionale', r.get('valore_massimo_situazionale'))])
                for r in figlie('mostri_risorse', mid)]),
            ('incantesimi', m.get('incantesimi') or []),
            ('equipaggiamento', m.get('equipaggiamento') or []),
            ('azioni-leggendarie', m.get('azioni_leggendarie')),
        ])
        for a in obj['attacchi']:
            a['bonus'] = _intero_con_segno(a.get('bonus'))
        # come il Go: i campi opzionali assenti vengono omessi, non emessi null
        risultato.append(_senza_nulli(obj))
    return risultato


def _senza_nulli(o):
    """Toglie ricorsivamente le chiavi con valore None dai dizionari."""
    if isinstance(o, dict):
        return OrderedDict((k, _senza_nulli(v)) for k, v in o.items() if v is not None)
    if isinstance(o, list):
        return [_senza_nulli(v) for v in o]
    return o


def genera_json_swagger(entita, out_dir, accumulato=None):
    """
    Produce conforme_swagger.json, export secondario non usato
    dall'orchestrazione Go. Forma per tipo:
      - mostri: oggetti completi nella forma dello schema Mostro, ricostruiti
        da `accumulato` (le righe del seed);
      - incantesimi: forma swagger parziale (campi principali, effetti
        avanzati, sintesi e area: ciò che serve alle carte, vedi
        internal/deck/carte_test.go);
      - gli altri tipi: la riga principale della tabella DB (nomi snake_case),
        non la forma swagger.
    La rappresentazione conforme di riferimento resta la risposta dell'API,
    validata contro lo swagger.
    """
    os.makedirs(out_dir, exist_ok=True)
    risultato = {}
    if accumulato is not None:
        risultato['mostri'] = _mostri_swagger(accumulato)
    for e in entita:
        tipo = e.get('tipo')
        if tipo == 'incantesimi':
            iid = make_id(e['nome'])
            _, g_js = _gittata_incantesimo(e.get('gittata'))
            # dalla riga del seed: ciò che il mapper ricava o aggiunge
            riga = map_incantesimo(e)['incantesimi'][0]
            obj = OrderedDict([
                ('id', iid),
                ('nome', e['nome']),
                ('livello', e.get('livello', 0)),
                ('scuola-di-magia', norm_enum(e.get('scuola-di-magia'),
                                              ENUM_SCUOLA, 'Evocazione')),
                ('tempo-di-lancio', e.get('tempo-di-lancio')),
                ('gittata', g_js),
                ('componenti', e.get('componenti') or []),
                ('componenti-materiali', e.get('componenti-materiali')),
                ('durata', e.get('durata')),
                ('concentrazione', bool(e.get('concentrazione', False))),
                ('rituale', bool(e.get('rituale', False))),
                ('sempre-preparato', bool(e.get('sempre-preparato',
                                                e.get('livello', 1) == 0))),
                ('descrizione', e.get('descrizione')),
                ('classi', [make_id(c) for c in e.get('classi') or []]),
                ('documentazione-di-riferimento', DOC),
            ])
            if riga.get('effetti_avanzati'):
                obj['effetti-avanzati'] = riga['effetti_avanzati']
            if riga.get('sintesi'):
                obj['sintesi'] = riga['sintesi']
            tab = _tabella_incantesimo(e)
            if tab:
                obj['tabella'] = tab
            if riga.get('area_valore') and riga.get('tipo_area'):
                obj['area'] = OrderedDict([('valore', riga['area_valore']), ('unità-di-misura', riga.get('area_unita') or 'm')])
                obj['tipo-area'] = riga['tipo_area']
            risultato.setdefault('incantesimi', []).append(obj)
        elif tipo == 'mostri' and accumulato is None:
            mob = map_mostro(e)['mostri'][0]
            obj = OrderedDict([
                ('id', mob['id']),
                ('nome', mob['nome']),
                ('taglia', mob['taglia']),
                ('allineamento', mob['allineamento']),
                ('tipo-creatura', mob['tipo_creatura']),
                ('classe-armatura', mob['classe_armatura']),
                ('grado-sfida', mob['grado_sfida']),
                ('bonus-competenza', mob['bonus_competenza']),
                ('velocità', parse_velocita(e.get('velocità'))),
                ('documentazione-di-riferimento', DOC),
            ])
            risultato.setdefault('mostri', []).append(obj)
        elif tipo in ('specie', 'talenti', 'maestrie', 'condizioni',
                      'oggetti', 'classi', 'sottoclassi', 'background'):
            fn = MAPPERS.get(tipo)
            principale = fn(e)
            if not principale:
                # es. le forme generiche di Focus Incantesimo (Focus arcano/
                # druidico, Simbolo sacro): gestite interamente come oggetti
                # sintetici da _costruisci_focus_incantesimo_generici, non
                # da map_oggetto per questa entità.
                continue
            primo_tab = list(principale.keys())[0]
            risultato.setdefault(tipo, []).append(principale[primo_tab][0])
    out_file = os.path.join(out_dir, 'conforme_swagger.json')
    with open(out_file, 'w', encoding='utf-8') as f:
        json.dump(risultato, f, ensure_ascii=False, indent=1)
    return out_file


def main():
    ap = argparse.ArgumentParser(description='Mapper SRD → PostgreSQL/swagger')
    ap.add_argument('-i', '--input', default='output_completo.json')
    ap.add_argument('-o', '--output-dir', default='./db_seed')
    args = ap.parse_args()

    with open(args.input, encoding='utf-8') as f:
        data = json.load(f)
    entita = data.get('entita', data if isinstance(data, list) else [])

    accumulato, saltati = processa(entita)
    # copertura misurata solo sulla generazione del seed (l'export JSON
    # richiama alcuni mapper una seconda volta)
    statistiche = dict(_STATISTICHE)
    sql_file = genera_sql(accumulato, args.output_dir)
    json_file = genera_json_swagger(entita, args.output_dir, accumulato)

    print(f'Entità processate: {len(entita)}')
    print('Righe per tabella:')
    for tab in ORDINE_TABELLE:
        if accumulato.get(tab):
            print(f'  {tab}: {len(accumulato[tab])}')
    if saltati:
        print('Saltati:', saltati)
    if statistiche:
        print('Copertura dei parser a frase fissa:')
        for chiave in sorted(statistiche):
            print(f'  {chiave}: {statistiche[chiave]}')
    print(f'\nSQL → {sql_file}')
    print(f'JSON → {json_file}')


if __name__ == '__main__':
    main()