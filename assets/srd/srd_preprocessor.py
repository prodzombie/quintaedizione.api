#!/usr/bin/env python3
"""
preprocessore.py — Converte il PDF SRD 5e 2024 italiano in JSON strutturato.

Casi limite gestiti (verificati sull'analisi reale del PDF):
  1. Classi su due righe: "(bardo, chierico, druido," → "paladino, ranger)"
  2. Gittata su due token: "Gittata:" → "9 metri" (separati su righe diverse)
  3. Nome con spaziatura PDF: "A r m a t u r a m a g i c a"
  4. Componenti materiali su più righe
  5. Tempo di lancio multiriga (reazioni con descrizione lunga)
  6. Incantesimo che attraversa sx→dx della stessa pagina
  7. Incantesimo che attraversa dx(pag.N)→sx(pag.N+1)

Utilizzo:
  python3 preprocessore.py -i srd-5e-2024-IT.pdf -o output.json
  python3 preprocessore.py -i srd-5e-2024-IT.pdf -o output.json -d -c "palla di fuoco"
"""

import argparse
import json
import re
import sys
from collections import defaultdict, Counter
from pathlib import Path

try:
    import pdfplumber
except ImportError:
    print("Installa pdfplumber: pip install pdfplumber")
    sys.exit(1)

try:
    import fitz  # PyMuPDF — per l'estrazione del testo
except ImportError:
    print("Installa PyMuPDF: pip install pymupdf")
    sys.exit(1)


# ============================================================================
# PATTERN REGEX
# ============================================================================

# Tutte le scuole di magia nel SRD italiano 2024
# Nota: l'SRD usa sia "Illusionismo" che "Illusione", sia "Incantamento" che "Ammaliamento"
_SCUOLE_MAGIA = (
    r'Abiurazione|Divinazione|Evocazione|Invocazione|'
    r'Necromamzia|Necromanzia|Illusionismo|Illusione|'
    r'Trasmutazione|Transmutazione|Incantamento|Ammaliamento'
)

RE_INC_LIVELLO = re.compile(
    r'^(' + _SCUOLE_MAGIA + r')\s+di\s+(\d+)[°º]\s+livello'
    r'(?:\s*\(([^)]*)\))?',
    re.IGNORECASE
)
RE_INC_TRUCCH = re.compile(
    r'^Trucchetto\s+di\s+(' + _SCUOLE_MAGIA + r')'
    r'(?:\s*\(([^)]*)\))?',
    re.IGNORECASE
)
RE_TEMPO   = re.compile(r'^Tempo\s+di\s+lancio\s*:\s*(.*)', re.IGNORECASE)
RE_GITTATA = re.compile(r'^Gittata\s*:\s*(.*)', re.IGNORECASE)
RE_COMP    = re.compile(r'^Component[ei]\s*:\s*(.*)', re.IGNORECASE)
RE_DURATA  = re.compile(r'^Durata\s*:\s*(.*)', re.IGNORECASE)

# Header che segnalano un nuovo blocco (non devono essere letti come testo descrittivo)
RE_TUTTI_HEADER = re.compile(
    r'^(Tempo\s+di\s+lancio|Gittata|Component[ei]|Durata)\s*:',
    re.IGNORECASE
)

# Parole chiave effetti avanzati (slot superiore / livelli successivi)
# Parole chiave per gli effetti a slot superiore nel SRD IT 2024.
# La sezione inizia SEMPRE con "Utilizzo di uno slot incantesimo di livello superiore."
# (Il soft-hyphen spezza la riga in "...livello supe\xad" + "riore." → dopo il join: "superiore.")
KEYWORDS_AVANZATI = [
    # Starter canonici SRD IT 2024
    r'^utilizzo di uno slot incantesimo di livello superiore',
    r'^trucchetto potenziato',
    # Continuazioni sicure (non iniziano mai nomi di incantesimi)
    r'^i danni aumentano',
    r'^per ogni slot di livello superiore',
    r'^per ogni slot incantesimo di livello superiore',
    r'^aggiuntivo per ogni slot',
    r'^aggiuntiva per ogni slot',
    # Rimosso: r'^la durata', r'^il raggio', r'^il cubo', r'^la barriera',
    # r'^entrambi i tipi' — troppo generici, causano falsi positivi
]
RE_AVANZATI = re.compile('|'.join(KEYWORDS_AVANZATI), re.IGNORECASE)

# Numero pagina / watermark da ignorare
RE_IGNORA = re.compile(
    r'^\d+\s+System Reference|^System Reference Document',
    re.IGNORECASE
)


# ============================================================================
# ESTRAZIONE TESTO
# ============================================================================

# Correzioni per nomi uniti senza separatori (es: due aggettivi/sostantivi)
# Non auto-rilevabili senza dizionario italiano
_CORREZIONI_NOMI = {
    'ritiratarapida':        'Ritirata rapida',
    'stregoneriaesplosiva':  'Stregoneria esplosiva',
    'traslazionearborea':    'Traslazione arborea',
    'trasportovegetale':     'Trasporto vegetale',
    'armaturamagica':        'Armatura magica',
    'artificiodruidico':     'Artificio druidico',
    'maledizionedelsangue':  'Maledizione del sangue',
    'frecciamultipla':       'Freccia multipla',
    'balzoacrobaticoelfo':   'Balzo acrobatico elfo',
}

# Preposizioni e articoli italiani usati come separatori di parola
# nei nomi di incantesimi composti
_PREPS_ITALIANE = [
    'degli', 'delle', 'della', "dell'", 'del', 'dei',
    'alle', 'alla', 'agli', 'all', 'al',
    'nei', 'nel', 'nella', 'negli', 'nelle',
    'dai', 'dal', 'dalla', 'dagli', 'dalle',
    ' con ', ' per ', ' tra ', ' fra ', ' su ',
    ' di ', ' da ', ' in ', ' a ', ' e ',
]


def normalizza_nome(testo):
    """
    Normalizza nomi con spaziatura PDF tipo "A r m a t u r a m a g i c a"
    → "Armatura magica".

    Gestisce tre casi:
    1. Token tutti singoli (lettere spaziate): raggruppa per token lunghi separatori
    2. Token misti corti/lunghi: token lunghi = separatori di parola
    3. Token unico lungo senza spazi (es: "Piagadegliinsetti"): split su preposizioni

    """
    parti = testo.split(' ')

    # Token singolo o pochi token: non modificare
    if len(parti) < 4:
        return testo

    corti = sum(1 for p in parti if len(p) <= 2)
    if corti / len(parti) < 0.6:
        return testo

    # Raggruppa i token corti consecutivi in parole.
    # Regola: un token multi-char (>2) è un SEPARATORE di parola solo se
    # ha lunghezza > 4. Se è lungo 2-4 char ed è circondato da token singoli,
    # è un FRAMMENTO PDF (es: 'ifi' in 'A r t ifi c i o') → uniscilo alla parola.
    parola_corrente = ''
    parole = []
    for idx_t, token in enumerate(parti):
        if len(token) <= 2:
            parola_corrente += token
        elif len(token) <= 4:
            # Frammento corto: controlla se è circondato da token singoli
            prev_singolo = idx_t > 0 and len(parti[idx_t - 1]) <= 2
            next_singolo = idx_t < len(parti) - 1 and len(parti[idx_t + 1]) <= 2
            if prev_singolo or next_singolo:
                # È un frammento PDF → unisci alla parola corrente
                parola_corrente += token
            else:
                # È una parola separata (es: preposizione breve come 'di')
                if parola_corrente:
                    parole.append(parola_corrente)
                    parola_corrente = ''
                parole.append(token)
        else:
            # Token lungo (>4): sicuro separatore di parola
            if parola_corrente:
                parole.append(parola_corrente)
                parola_corrente = ''
            parole.append(token)

    if parola_corrente:
        parole.append(parola_corrente)

    result = ' '.join(parole) if parole else testo

    # Se il risultato è ancora una parola unica lunga (tutti i token erano
    # singoli senza token-separatori), prova lo split su preposizioni italiane.
    if ' ' not in result and len(result) > 8:
        result = _split_su_preposizioni(result)

    # Ultimo resort: CamelCase
    if ' ' not in result and len(result) > 8:
        result = re.sub(
            r'(?<=[a-zàèéìòùáéíóú])(?=[A-ZÀÈÉÌÒÙÁÉÍÓÚ])', ' ', result
        )

    return result


def _split_su_preposizioni(s):
    """
    Inserisce spazi prima delle preposizioni/articoli italiani in una stringa
    senza spazi, per ricostruire nomi composti uniti dal PDF.
    Es: 'Piagadegliinsetti' → 'Piaga degli insetti'
    Es: 'Vigilanzaeinterdizione' → 'Vigilanza e interdizione'
    """
    # Preposizioni ordinate dalla più lunga alla più corta per evitare
    # match parziali (es: 'del' prima di 'dell')
    preps = sorted(
        ['degli', 'delle', 'della', 'del', 'dei',
         'alle', 'alla', 'agli', 'all', 'dal', 'dalla', 'dagli', 'dalle',
         'nel', 'nella', 'negli', 'nelle', 'nei',
         'con', 'per', 'tra', 'fra'],
        key=len, reverse=True
    )

    result = s
    s_lower = s.lower()

    for prep in preps:
        idx = s_lower.find(prep, 3)  # non cercare nelle prime 3 char
        if idx <= 0:
            continue

        before = result[:idx]
        after  = result[idx + len(prep):]

        # Vincoli per evitare falsi positivi:
        # 1. La parte prima deve terminare con vocale (fine parola italiana tipica)
        #    es: 'Piag**a**degli' ✓  'Teletr**a**sporto' → 'a' vocale ma...
        # 2. La parte prima deve essere >= 3 char
        # 3. La parte dopo deve essere >= 3 char
        if len(before) < 3 or (after and len(after) < 3):
            continue

        # La parte prima deve terminare con vocale
        if before[-1].lower() not in 'aeiouàèéìòù':
            continue

        # La prep NON deve essere seguita da lettere che formano
        # una parola comune (es: 'tra' + 'sporto' = 'trasporto' ≠ 'tra sporto')
        # Euristica: se after inizia con 'sp','st','str','sc','sn' → skip
        # (consonant cluster = inizio di parola composta, non dopo prep)
        if after and re.match(r'^(sp|st|str|sc|sn|squ|skr)', after, re.IGNORECASE):
            continue

        # Inserisci spazi intorno alla preposizione
        if after:
            result = before + ' ' + prep + ' ' + after
        else:
            result = before + ' ' + prep
        # Aggiorna per ulteriori split
        s_lower = result.lower()

    # Gestione di 'e' come congiunzione.
    # Applicata SOLO quando la parola precedente termina con una vocale
    # (es: 'Vigilanza'+'e'+'interdizione' → 'Vigilanza e interdizione')
    # NON applicata quando la 'e' è dentro una parola
    # (es: 'Resurrezione' → 'Resurr' NON termina con vocale → skip)
    result = re.sub(
        r'([a-zàèéìòù]{4,}[aeiouàèéìòù])([eE])([a-zA-ZàèéìòùÀÈÉÌÒÙ]{4,})',
        r'\1 \2 \3', result
    )

    return result.strip()


_GUTTER_PX = 5  # Gutter ridotto: PyMuPDF gestisce bene la separazione colonne

# Caratteri speciali da normalizzare nell'output PyMuPDF
_NBSP  = '\xa0'   # non-breaking space
_SHYPH = '\xad'   # soft hyphen — da rimuovere (non convertire in trattino)
_FIGSP = '\u2009'  # thin space


def _normalizza_testo_mupdf(t):
    """Normalizza caratteri speciali prodotti da PyMuPDF."""
    t = t.replace(_NBSP, ' ')   # non-breaking space → spazio normale
    t = t.replace(_FIGSP, ' ')  # thin space → spazio normale
    # Rimuovi tutti i soft hyphen \xad TRANNE quello a fine riga
    # (quello a fine riga viene usato da _pulisci_righe per join sillabazione)
    # es: "filo \xadd'argento" → "filo d'argento"
    # es: "supe\xad" (fine riga) → resta per join con "riore."
    if _SHYPH in t:
        if t.endswith(_SHYPH):
            # Rimuovi tutti i ­ interni, mantieni quello finale
            t = t[:-1].replace(_SHYPH, '') + _SHYPH
        else:
            # Rimuovi tutti i ­ (nessuno a fine riga)
            t = t.replace(_SHYPH, '')
    return t.strip()


def e_riga_garbled(t):
    """
    Rileva righe garbled: testo da due colonne mescolato allo stesso livello Y.
    Con PyMuPDF questo è molto raro grazie al clip rettangolare,
    ma lo check rimane come salvaguardia.
    Quattro segnali:
    1. Token lungo (>7) con maiuscola interna non all'inizio
    2. 2+ maiuscole interne nella riga
    3. Consonante tripla ripetuta (lll, nnn...)
    4. 2+ token alpha senza vocali di lunghezza >= 3. Le sigle di due lettere
       (CD, cm, km, GM, GS, BC, PF, mr) non contano: con la soglia a 2 si
       perdevano righe valide come "la CD per sfuggire è pari alla CD" o
       "ogni 30 cm di movimento gli costano 30 cm".
    """
    if not t or len(t) < 8:
        return False
    for token in t.split():
        if len(token) > 7 and re.search(r'(?<=[a-z])[A-Z]', token):
            return True
    if len(re.findall(r'(?<=[a-z])[A-Z]', t)) >= 2:
        return True
    if re.search(r'([bcdfghjklmnpqrstvwxyz])\1\1', t.lower()):
        return True
    no_vowel = [tok for tok in t.split()
                if len(tok) >= 3
                and not re.search(r'[aeiouyàèéìòù]', tok.lower())
                and re.match(r'^[a-zA-Z]+$', tok)]
    if len(no_vowel) >= 2:
        return True
    return False


def _split_righe_composite(righe):
    """
    Divide righe che contengono la fine di uno spell e l'inizio del nome
    del prossimo. Es: '...al 1°. Comando' → ['...al 1°.', 'Comando']
    """
    result = []
    for riga in righe:
        m = re.search(
            r'\.\s+([A-ZÀÈÉÌÒÙ][a-zA-ZàèéìòùÀÈÉÌÒÙ][a-zA-ZàèéìòùÀÈÉÌÒÙ '
            r"\'\.\-\/]{0,50})\s*$",
            riga
        )
        if m:
            candidato = m.group(1).strip()
            if _e_nome_valido_incantesimo(normalizza_nome(candidato)):
                prima = riga[:m.start() + 1].strip()
                if prima:
                    result.append(prima)
                result.append(candidato)
                continue
        result.append(riga)
    return result


def _pulisci_righe(righe):
    """
    Post-processing sulle righe estratte:
    1. Unisce parole sillabare con soft-hyphen o trattino a fine riga
    2. Corregge split di particelle italiane tipo "d ell'" → "dell'"
    """
    # Step 1: sillabazione
    result = []
    i = 0
    while i < len(righe):
        riga = righe[i]
        # Trattino (normale o soft) a fine riga → unisci con riga successiva SENZA trattino
        # Il soft hyphen \xad indica sillabazione: "supe\xad" + "riore" → "superiore"
        while (riga.endswith('-') or riga.endswith(_SHYPH)) and i + 1 < len(righe):
            riga = riga.rstrip('-').rstrip(_SHYPH)  # rimuovi il trattino/soft-hyphen
            prossima = righe[i + 1]
            parti = prossima.split(' ', 1)
            riga = riga + parti[0]
            if len(parti) > 1:
                righe[i + 1] = parti[1]
            else:
                righe.pop(i + 1)
        result.append(riga)
        i += 1
    # Step 2: particelle italiane split
    def correggi(r):
        # "d ell'" → "dell'", "l 'area" → "l'area"
        r = re.sub(r"\b([dlnsu]l?l?)\s+([\']\w)", lambda m: m.group(1) + m.group(2), r)
        r = re.sub(r"\b([a-z])\s+'(\w)", lambda m: m.group(1) + "'" + m.group(2), r)
        return r
    result_post = [correggi(r) for r in result]
    return _split_righe_composite(result_post)


def estrai_colonne_pagina(page_fitz):
    """
    Estrae le righe di testo da una pagina usando PyMuPDF.
    Usa fitz.Rect clip per separare le due colonne con gutter centrale.
    Molto più preciso di pdfplumber per PDF a doppia colonna.

    Args:
        page_fitz: fitz.Page (PyMuPDF page object)

    Returns:
        (righe_sx, righe_dx) — liste di stringhe ordinate per Y
    """
    w = page_fitz.rect.width
    h = page_fitz.rect.height
    sep = w / 2

    rect_sx = fitz.Rect(0, 0, sep - _GUTTER_PX, h)
    rect_dx = fitz.Rect(sep + _GUTTER_PX, 0, w, h)

    def righe_da_rect(rect):
        testo = page_fitz.get_text("text", clip=rect)
        righe = []
        for line in testo.split('\n'):
            line = _normalizza_testo_mupdf(line)
            if not line:
                continue
            if RE_IGNORA.match(line):
                continue
            # Filtra numeri di pagina standalone (es: "121", "122")
            if re.match(r'^\d{2,4}$', line):
                continue
            if e_riga_garbled(line):
                continue
            righe.append(line)
        return _pulisci_righe(righe)

    return righe_da_rect(rect_sx), righe_da_rect(rect_dx)


def trova_pagina_marker(pdf_path, marker, da_pagina=0, a_pagina=None):
    """
    Cerca un marker testuale nel PDF come RIGA STANDALONE.
    Ignora le occorrenze embedded in frasi più lunghe
    (es: riferimenti come 'vedi "Glossario delle regole"').

    Per gestire titoli spezzati su più righe (es: "Glossario delle" + "regole"),
    considera anche la concatenazione di righe consecutive.

    Restituisce l'indice 0-based della prima pagina dove appare come titolo.
    """
    marker_lower = marker.lower()
    # Salta le prime 4 pagine (indice/sommario) se da_pagina non è specificato
    da_pagina_eff = max(da_pagina, 4)

    doc = fitz.open(pdf_path)
    fine = a_pagina or len(doc)
    try:
        for i in range(da_pagina_eff, fine):
            # Estrai testo completo della pagina (senza gutter)
            # per non perdere titoli centrati
            text = doc[i].get_text("text")
            prima_parola = marker_lower.split()[0]
            if prima_parola not in text.lower():
                continue

            tutte = [_normalizza_testo_mupdf(l) for l in text.split('\n') if l.strip()]

            for j, riga in enumerate(tutte):
                r = riga.strip()
                r_lower = r.lower()

                # 1. Riga esatta
                if r_lower == marker_lower:
                    return i

                # 2. Riga che inizia con il marker (titolo standalone)
                if r_lower.startswith(marker_lower) and len(r) <= len(marker) + 5:
                    return i

                # 3. Titolo spezzato su più righe consecutive (fino a 3)
                combined = r_lower
                for k in range(1, 4):
                    if j + k < len(tutte):
                        combined = (combined + ' ' + tutte[j+k].strip()).lower()
                        combined_clean = ' '.join(combined.split())
                        if combined_clean == marker_lower:
                            return i
                        if combined_clean.startswith(marker_lower):
                            return i
    finally:
        doc.close()

    return None


def costruisci_flusso_lineare(pdf_path, pag_inizio, pag_fine):
    """
    Costruisce il flusso lineare del testo nelle pagine [pag_inizio, pag_fine].
    Ordine: sx(N) → dx(N) → sx(N+1) → dx(N+1) → ...
    Usa PyMuPDF per l'estrazione del testo.

    Restituisce lista di dict: {testo, pagina, col}
    """
    flusso = []
    doc = fitz.open(pdf_path)
    try:
        for i in range(pag_inizio, min(pag_fine + 1, len(doc))):
            sx, dx = estrai_colonne_pagina(doc[i])
            for r in sx:
                flusso.append({'testo': r, 'pagina': i+1, 'col': 'sx'})
            for r in dx:
                flusso.append({'testo': r, 'pagina': i+1, 'col': 'dx'})
    finally:
        doc.close()
    return flusso


# ============================================================================
# PARSER INCANTESIMI
# ============================================================================

def parse_incantesimi(pdf_path, debug=False):
    """
    Estrae tutti gli incantesimi dalla sezione "Descrizioni degli incantesimi"
    fino a "Glossario delle regole".
    """
    print("Ricerca limiti sezione incantesimi...")

    marker_inizio = "Descrizioni degli incantesimi"
    marker_fine   = "Glossario delle regole"

    pag_inizio = trova_pagina_marker(pdf_path, marker_inizio)
    pag_fine   = trova_pagina_marker(pdf_path, marker_fine,
                                     da_pagina=(pag_inizio or 0) + 1)

    if pag_inizio is None:
        print(f"ERRORE: marker '{marker_inizio}' non trovato")
        return []
    if pag_fine is None:
        print(f"WARN: marker '{marker_fine}' non trovato, uso fine PDF")
        with pdfplumber.open(pdf_path) as pdf:
            pag_fine = len(pdf.pages) - 1

    print(f"  Sezione incantesimi: pagine {pag_inizio+1} → {pag_fine+1}")

    # Costruisci il flusso lineare
    flusso = costruisci_flusso_lineare(pdf_path, pag_inizio, pag_fine)
    print(f"  Righe nel flusso: {len(flusso)}")

    # Parsa gli incantesimi dal flusso
    incantesimi = _estrai_incantesimi_da_flusso(flusso, debug, pdf_path)

    # Deduplica per (tipo, nome): un incantesimo e la sua scheda-mostro
    # possono avere lo stesso nome (es. "Insetto gigante") e devono coesistere.
    visti = set()
    uniche = []
    for inc in incantesimi:
        k = (inc.get('tipo', 'incantesimi'), inc['nome'].lower().strip())
        if k not in visti:
            visti.add(k)
            uniche.append(inc)

    n_inc = sum(1 for x in uniche if x.get('tipo') == 'incantesimi')
    n_mob = sum(1 for x in uniche if x.get('tipo') == 'mostri')
    print(f"  Incantesimi trovati: {n_inc}"
          + (f" (+{n_mob} schede-mostro incorporate)" if n_mob else ""))
    return uniche


def _e_header_incantesimo(testo):
    """Restituisce (tipo, match) se la riga è un header incantesimo."""
    m = RE_INC_LIVELLO.match(testo)
    if m:
        return 'livello', m
    m = RE_INC_TRUCCH.match(testo)
    if m:
        return 'trucchetto', m
    return None, None


def _estrai_incantesimi_da_flusso(flusso, debug, pdf_path_corrente=None):
    """
    Parsa il flusso lineare estraendo i blocchi incantesimo.
    Usa un dizionario di stato esplicito invece di locals().
    """
    risultati = []
    n = len(flusso)
    i = 0

    while i < n:
        testo = flusso[i]['testo'].strip()
        tipo_header, m = _e_header_incantesimo(testo)

        if not tipo_header:
            i += 1
            continue

        pagina = flusso[i]['pagina']

        # Estrai scuola, livello, classi dall'header
        classi_str = ''
        if tipo_header == 'livello':
            scuola     = _normalizza_scuola(m.group(1))
            livello    = int(m.group(2))
            classi_str = m.group(3) or ''
        else:  # trucchetto
            scuola     = _normalizza_scuola(m.group(1))
            livello    = 0
            classi_str = m.group(2) or ''

        i += 1

        # Le classi possono continuare sulla riga successiva
        # es: header="...livello (bardo, chierico, druido," → riga succ → "paladino, ranger)"
        # Quando la riga header non chiude la parentesi, m.group(3) è None
        # quindi classi_str è vuoto — usiamo il testo originale dell'header
        if '(' in testo and ')' not in testo:
            idx_paren = testo.index('(')
            classi_str = testo[idx_paren + 1:]  # es: "bardo, chierico, druido,"
            while i < n:
                prossima = flusso[i]['testo'].strip()
                # Stop se incontriamo un campo header o un nuovo incantesimo
                if (RE_TEMPO.match(prossima) or RE_GITTATA.match(prossima) or
                        RE_COMP.match(prossima) or RE_DURATA.match(prossima) or
                        _e_header_incantesimo(prossima)[0]):
                    break
                classi_str += ' ' + prossima
                i += 1
                if ')' in prossima:
                    break

        classi = _parse_classi(classi_str)

        # Cerca il nome nelle righe precedenti.
        # Poiché la riga-header PROVA già che si tratta di un incantesimo,
        # il nome è la riga-titolo immediatamente sopra: qui usiamo una
        # validazione PERMISSIVA (_e_nome_titolo_incantesimo) che scarta solo
        # header/campi/numeri/testo spurio, ma accetta i titoli con infinito
        # o preposizione (es. "Fermare il tempo", "Protezione dal bene e
        # dal male") che la validazione stretta rifiuterebbe.
        nome = ''
        for k in range(i - 2, max(0, i - 12) - 1, -1):
            candidato_raw = flusso[k]['testo'].strip()
            candidato = normalizza_nome(candidato_raw)
            # Applica correzioni per nomi uniti senza separatori
            candidato_lower = candidato.lower().replace(' ', '')
            if candidato_lower in _CORREZIONI_NOMI:
                candidato = _CORREZIONI_NOMI[candidato_lower]
            elif ' ' not in candidato and len(candidato) > 10:
                # Tenta split su preposizioni per token singolo lungo
                split_attempt = _split_su_preposizioni(candidato)
                if split_attempt != candidato:
                    candidato = split_attempt
            if _e_nome_titolo_incantesimo(candidato):
                nome = candidato
                break

        if not nome:
            if debug:
                print(f"  [SKIP] nome non trovato prima di riga {i-1} pag.{pagina}")
            continue

        # Stato dei campi header — dizionario esplicito
        stato = {
            'tempo':        None,
            'gittata':      None,
            'componenti':   [],
            'mat_comp':     None,
            'durata':       None,
            'concentrazione': False,
            'rituale':      False,
            'campo_attivo': None,   # campo attualmente in lettura
            'valore_acc':   '',     # valore accumulato del campo attivo
        }

        def finalizza_campo(s):
            """Salva il valore accumulato nel campo attivo."""
            campo = s['campo_attivo']
            val   = s['valore_acc'].strip()
            if not campo or not val:
                s['campo_attivo'] = None
                s['valore_acc']   = ''
                return
            if campo == 'tempo':
                s['tempo'] = val
                if 'rituale' in val.lower():
                    s['rituale'] = True
                    s['tempo'] = re.sub(
                        r'\s*o\s*rituale', '', val, flags=re.IGNORECASE
                    ).strip()
            elif campo == 'gittata':
                s['gittata'] = val
            elif campo == 'componenti':
                comps, mat = _parse_componenti(val)
                s['componenti'] = comps
                s['mat_comp']   = mat
            elif campo == 'durata':
                s['durata'] = val
                if 'concentrazione' in val.lower():
                    s['concentrazione'] = True
            s['campo_attivo'] = None
            s['valore_acc']   = ''

        # Leggi i campi header
        header_completo = False
        while i < n:
            r = flusso[i]['testo'].strip()
            if not r:
                i += 1
                continue

            m_t = RE_TEMPO.match(r)
            m_g = RE_GITTATA.match(r)
            m_c = RE_COMP.match(r)
            m_d = RE_DURATA.match(r)

            if m_t:
                finalizza_campo(stato)
                stato['campo_attivo'] = 'tempo'
                stato['valore_acc']   = m_t.group(1).strip()
                i += 1

            elif m_g:
                finalizza_campo(stato)
                stato['campo_attivo'] = 'gittata'
                stato['valore_acc']   = m_g.group(1).strip()
                i += 1

            elif m_c:
                finalizza_campo(stato)
                stato['campo_attivo'] = 'componenti'
                stato['valore_acc']   = m_c.group(1).strip()
                i += 1

            elif m_d:
                finalizza_campo(stato)
                stato['campo_attivo'] = 'durata'
                stato['valore_acc']   = m_d.group(1).strip()
                i += 1
                finalizza_campo(stato)
                header_completo = True
                break

            else:
                # Continuazione del campo attivo o fine header
                campo = stato['campo_attivo']
                if campo == 'gittata' and not stato['valore_acc']:
                    # Caso: "Gittata:" su riga, valore sulla riga successiva
                    stato['valore_acc'] = r
                    i += 1
                elif campo == 'componenti':
                    # Materiali su più righe — si fermano al prossimo campo
                    if RE_TUTTI_HEADER.match(r):
                        finalizza_campo(stato)
                        continue  # Riprocessa senza avanzare i
                    stato['valore_acc'] += ' ' + r
                    i += 1
                elif campo == 'tempo':
                    # Reazione multiriga: continua se non inizia un nuovo campo
                    if RE_TUTTI_HEADER.match(r) or _e_header_incantesimo(r)[0]:
                        finalizza_campo(stato)
                        break
                    stato['valore_acc'] += ' ' + r
                    i += 1
                elif campo:
                    # Altro campo: fine inattesa
                    finalizza_campo(stato)
                    break
                else:
                    # Non siamo in nessun campo — è la descrizione
                    break

        # Se non abbiamo trovato Durata, finalizza l'ultimo campo aperto
        if not header_completo:
            finalizza_campo(stato)

        # Raccogli descrizione e effetti avanzati
        desc_righe      = []
        avanzati_righe  = []
        in_avanzati     = False
        statblock_righe = []   # blocco-statistiche di mostro embedded

        while i < n:
            r = flusso[i]['testo'].strip()
            if not r:
                i += 1
                continue

            # Fine incantesimo: riga corrente è header del prossimo
            if _e_header_incantesimo(r)[0]:
                break

            # Blocco-statistiche di mostro embedded (es. "Insetto gigante",
            # "Animare oggetti"): una riga-tipo creatura ("Bestia Grande,
            # senza allineamento") segnala l'inizio di una scheda mostro
            # incorporata nell'incantesimo. Raccogliamo da qui in poi come
            # statblock separato e interrompiamo la descrizione.
            if _e_riga_tipo_mostro(r) and _conferma_statblock(flusso, i, n):
                # Il nome del mostro è la riga-titolo immediatamente
                # precedente. Va prelevata dalla lista in cui è finita:
                # se stiamo leggendo gli effetti-avanzati è in avanzati_righe,
                # altrimenti in desc_righe. La estraiamo solo se è plausibile
                # come nome (riga breve, non una frase che termina con punto).
                def _pop_nome(lista):
                    if lista:
                        cand = lista[-1].strip()
                        if (len(cand) <= 50 and len(cand.split()) <= 6 and
                                not cand.endswith('.')):
                            return lista.pop().strip()
                    return None
                if in_avanzati:
                    nome_sb = _pop_nome(avanzati_righe) or _pop_nome(desc_righe)
                else:
                    nome_sb = _pop_nome(desc_righe) or _pop_nome(avanzati_righe)
                statblock_righe.append(('__NOME__', nome_sb, flusso[i]['pagina']))
                # raccogli tutte le righe fino al prossimo header incantesimo
                while i < n:
                    rr = flusso[i]['testo'].strip()
                    if rr and _e_header_incantesimo(rr)[0]:
                        break
                    if rr:
                        statblock_righe.append(('__RIGA__', rr,
                                                flusso[i]['pagina']))
                    i += 1
                break

            # Fine incantesimo: la riga corrente è il nome del prossimo
            # incantesimo se la PROSSIMA riga non vuota è una riga-header
            # ("Scuola di Nº livello (classi)"). Questo segnale è affidabile
            # e indipendente dalla validazione del nome: cattura anche i nomi
            # con infinito/preposizione (es. "Invocare il fulmine",
            # "Individuazione del bene e del male") che la validazione stretta
            # rifiuterebbe, evitando che finiscano nella descrizione.
            # Si escludono le intestazioni di tabella: una riga seguita da una
            # riga numerata ("1 Sereno") è l'header di una tabella, non un nome.
            if r and not _e_header_incantesimo(r)[0]:
                # è una riga-header di tabella?
                is_tabella = False
                prossima_non_vuota = None
                for j_tab in range(i + 1, min(i + 6, n)):
                    rj_tab = flusso[j_tab]['testo'].strip()
                    if not rj_tab:
                        continue
                    if prossima_non_vuota is None:
                        prossima_non_vuota = rj_tab
                    if re.match(r'^\d+\s+\S', rj_tab):
                        is_tabella = True
                    break

                if not is_tabella and prossima_non_vuota is not None and \
                        _e_header_incantesimo(prossima_non_vuota)[0] is not None \
                        and _e_nome_titolo_incantesimo(normalizza_nome(r)):
                    # la riga corrente è il nome del prossimo incantesimo →
                    # interrompi SENZA aggiungerla alla descrizione
                    break


            # Effetti avanzati
            # Check anche per "Utilizzo..." spezzato su 2 righe (es: Arma magica)
            r_low = r.lower()
            if not in_avanzati and (
                RE_AVANZATI.match(r_low) or
                r_low.startswith('utilizzo di uno slot incantesimo di livello')
            ):
                in_avanzati = True

            if in_avanzati:
                avanzati_righe.append(r)
            else:
                desc_righe.append(r)

            i += 1

        descrizione      = ' '.join(desc_righe).strip()
        # Rimuovi "Utilizzo di uno slot incantesimo di livello superiore."
        # dall'inizio degli effetti-avanzati (è il titolo ridondante della sezione).
        # Se la riga contiene SOLO il titolo → rimuovi la riga intera.
        # Se la riga ha il titolo + testo (es: Arma magica) → rimuovi solo il prefisso.
        # Rimuovi "Utilizzo di uno slot incantesimo di livello superiore."
        # dall'inizio degli effetti-avanzati (titolo ridondante della sezione).
        # Gestisce anche il caso spezzato su 2 righe (Arma magica):
        #   riga 1: "Utilizzo di uno slot incantesimo di livello"   (no "superiore")
        #   riga 2: "superiore. Il bonus aumenta a +2..."
        # Stripping "Trucchetto potenziato."
        _TRUCCH = re.compile(r'^trucchetto potenziato\.?\s*', re.IGNORECASE)
        if avanzati_righe:
            p_tr = avanzati_righe[0]
            if _TRUCCH.match(p_tr.lower()):
                resto_tr = _TRUCCH.sub('', p_tr).strip()
                if resto_tr:
                    avanzati_righe[0] = resto_tr
                else:
                    avanzati_righe = avanzati_righe[1:]

        _PREFIX_BASE = 'utilizzo di uno slot incantesimo di livello'
        _STOP_FULL   = re.compile(
            r'^utilizzo di uno slot incantesimo di livello(\s+superiore)?[.\s\xad]*',
            re.IGNORECASE
        )
        if avanzati_righe:
            prima     = avanzati_righe[0]
            prima_low = prima.lower().strip()
            if prima_low.startswith(_PREFIX_BASE):
                resto = _STOP_FULL.sub('', prima).strip()
                if not resto:
                    # Riga intera era il titolo → rimuovila
                    avanzati_righe = avanzati_righe[1:]
                    # Se la riga successiva inizia con "superiore." (caso spezzato)
                    # rimuovi quel prefisso residuo
                    if avanzati_righe:
                        nxt = avanzati_righe[0]
                        avanzati_righe[0] = re.sub(
                            r'^superiore\.\s*', '', nxt, flags=re.IGNORECASE
                        ).strip()
                else:
                    avanzati_righe[0] = resto

        effetti_avanzati = ' '.join(avanzati_righe).strip() or None

        # Tronca la descrizione al marker di fine sezione
        # (es: l'ultimo incantesimo include testo del Glossario)
        for _marker in ['Glossario delle regole', 'Glossario delle Regole',
                         'Convenzioni del glossario']:
            if _marker in descrizione:
                descrizione = descrizione[:descrizione.index(_marker)].strip()
            if effetti_avanzati and _marker in effetti_avanzati:
                effetti_avanzati = effetti_avanzati[
                    :effetti_avanzati.index(_marker)
                ].strip() or None

        if not nome or not scuola:
            continue

        # Estrai tabelle dalle RIGHE della descrizione (struttura intatta:
        # grado su riga propria + testo su righe successive). Rimuovi poi
        # le righe-tabella dalla prosa per non inquinare la descrizione.
        tabelle, idx_tab = _estrai_tabelle_da_righe(desc_righe)
        if tabelle:
            desc_pulite = [r for k, r in enumerate(desc_righe)
                           if k not in idx_tab]
            descrizione = ' '.join(desc_pulite).strip()
            for _marker in ['Glossario delle regole', 'Glossario delle Regole',
                             'Convenzioni del glossario']:
                if _marker in descrizione:
                    descrizione = descrizione[
                        :descrizione.index(_marker)].strip()
        else:
            # fallback al vecchio estrattore basato su stringa piatta
            tabelle = _estrai_tabelle_da_descrizione(descrizione)

        # Trasforma le tabelle nel formato richiesto: ogni tabella diventa un
        # array di oggetti-riga {<intestazione1>: <val>, ...} invece di
        # {intestazioni:[...], righe:[[...]]}.
        tabelle = _tabelle_a_righe_oggetto(tabelle)

        inc = {
            'tipo':                 'incantesimi',
            'nome':                 nome,
            'pagina':               pagina,
            'livello':              livello,
            'scuola-di-magia':      scuola,
            'classi':               classi,
            'tempo-di-lancio':      stato['tempo'],
            'gittata':              _parse_gittata(stato['gittata']) if stato['gittata'] else None,
            'componenti':           stato['componenti'],
            'componenti-materiali': stato['mat_comp'],
            'durata':               stato['durata'],
            'concentrazione':       stato['concentrazione'],
            'rituale':              stato['rituale'],
            'sempre-preparato':     livello == 0,
            'descrizione':          descrizione,
            'tabelle':              tabelle if tabelle else None,
            'effetti-avanzati':     effetti_avanzati,
            'documentazione-di-riferimento': 'DND 2024',
        }

        # Scheda-statistiche di mostro incorporata (es. Insetto gigante)
        mostro_embedded = None
        if statblock_righe:
            mostro_embedded = _statblock_to_mostro(statblock_righe, nome,
                                                   pdf_path_corrente)
            if mostro_embedded:
                inc['scheda-statistiche'] = mostro_embedded['nome']

        # Rimuovi None e liste vuote
        inc = {k: v for k, v in inc.items()
               if v is not None and v != [] and v != False or
               k in ('concentrazione', 'rituale', 'sempre-preparato', 'livello')}

        risultati.append(inc)
        if mostro_embedded:
            risultati.append(mostro_embedded)

        if debug:
            print(f"  [OK] {nome} Lv.{livello} {scuola} | "
                  f"T:{stato['tempo']} G:{stato['gittata']} "
                  f"D:{stato['durata']} conc:{stato['concentrazione']}")

    return risultati


def _salva_campo(campo, valore, ctx, concentrazione, rituale):
    """
    Salva il valore del campo corrente nel dizionario locale del chiamante.
    Usato come helper per evitare duplicazione.
    """
    if not campo or not valore:
        return

    if campo == 'tempo':
        ctx['tempo_lancio'] = valore.strip()
        if 'rituale' in valore.lower():
            ctx['rituale'] = True
            ctx['tempo_lancio'] = re.sub(
                r'\s*o\s*rituale', '', ctx['tempo_lancio'],
                flags=re.IGNORECASE
            ).strip()

    elif campo == 'gittata':
        ctx['gittata'] = valore.strip()

    elif campo == 'componenti':
        comps, mat = _parse_componenti(valore)
        ctx['componenti'] = comps
        ctx['mat_comp'] = mat

    elif campo == 'durata':
        ctx['durata'] = valore.strip()
        if 'concentrazione' in valore.lower():
            ctx['concentrazione'] = True

    ctx['campo_corrente'] = None
    ctx['valore_corrente'] = ''


# ============================================================================
# HELPERS COMUNI
# ============================================================================

def _e_nome_valido_incantesimo(testo):
    """
    Verifica che la stringa possa essere un nome di incantesimo.
    I nomi nel PDF sono sempre capitalizzati (prima lettera maiuscola).
    """
    t = testo.strip()
    if not t or len(t) > 60:
        return False
    if re.match(r'^\d', t):
        return False
    if RE_INC_LIVELLO.match(t) or RE_INC_TRUCCH.match(t):
        return False
    if RE_TUTTI_HEADER.match(t):
        return False
    if re.match(r'^(System Reference|Descrizioni|Glossario)', t, re.IGNORECASE):
        return False
    if re.match(r'^[+\-]\d', t):
        return False
    if not re.search(r"[a-zA-ZàèéìòùÀÈÉÌÒÙ]", t):
        return False
    # Deve iniziare con una LETTERA maiuscola (non parentesi, trattini, ecc.)
    if not t[0].isalpha() or t[0].islower():
        return False
    # I nomi di incantesimi hanno al massimo 5 parole
    # Righe più lunghe sono testo descrittivo (es: "Sussurrando agli spiriti della natura")
    if len(t.split()) > 5:
        return False
    # Righe con punto INTERNO seguìto da testo sono frasi/paragrafi, non nomi
    # es: "Fioritura. L'incantatore fa..." → ". L" interno → NON è un nome
    # es: "Cambiare aspetto. L'incantatore altera..." → ". L" → NON è un nome
    if re.search(r'\.\s+\S', t):
        return False
    # Termina con punto/virgola = fine frase
    if t.endswith('.') or t.endswith(','):
        return False
    # Parentesi aperta senza chiusa → frase incompleta, non nome
    if '(' in t and ')' not in t:
        return False
    # Testo garbled: "Z o n a d i v e r i t à" — lettere separate da spazi.
    # Rileva se la MAGGIORANZA dei token è di 1 carattere.
    # Questi sono testi spuri dalla doppia colonna, non nomi di incantesimi.
    _parti = t.split(' ')
    if len(_parti) >= 4:
        _singoli = sum(1 for p in _parti if len(p) == 1)
        # Se >= 60% sono singoli → testo garbled → rifiuta
        if _singoli / len(_parti) >= 0.6:
            return False
    # Effetti avanzati
    if RE_AVANZATI.match(t.lower()):
        return False
    # Articoli/preposizioni come prima parola
    # Spazio OBBLIGATORIO dopo 'I', 'A', 'E' per non matchare 'Invisibilità', ecc.
    if re.match(
        r"^(Un[ao]? |Il |Lo |La |Le |Gli |I |L[' ]|"
        r"Dell[aeo']?|Degli |Delle |In |Di |Da |Con |"
        r"Per[\s]|Tra |Fra |Su |A |E )",
        t
    ):
        return False
    # Verbi tipici del testo descrittivo
    if re.search(
        r'\\b(viene|rimane|subisce|effettua|ottiene|permane|torna|'
        r'deve|può|riesce|supera|fallisce|muove|oppure|aggiuntivo|'
        r'diventa|appare|appaiono|scompare|lancia|sceglie|'
        r'colpisce|ottengono|ricevono|possono|devono|'
        r'dispongono|assumono|presenta|necessita|hanno|'
        r'subiscono|effettuano|permangono|perdono|ignorano)\\b',
        t, re.IGNORECASE
    ):
        return False
    # Righe che iniziano con parole tipiche del testo narrativo italiano
    # NON sono nomi di incantesimi (es: "Quando l'incantatore modifica...")
    if re.match(
        r"^(Quando|Mentre|Poich[eé]|Dopo|Prima|Finch[eé]|Sebbene|"
        r"Se\b|Anche\b|Salvo\b|Tranne\b|"
        r"Ogni\b|Alcune\b|Alcuni\b|"
        r"Uno |Due |Tre |Quattro |Cinque |Sei |Sette |Otto |Nove |Dieci |"
        # Preposizioni articolate (richiedono spazio/apostrofo dopo, non matching parziale)
        # "Al " → "Al momento", "Al termine" — ma NON "Allarme", "Alleato"
        # "Alla " → "Alla fine" — ma NON "Allarme" (All+a+r)
        # "Alle " → "Alle creature" — ma NON "Alleato" (All+e+a)
        # "All'" → "All'inizio" — ma NON "Allarme"
        r"^Al\s|^All'|^Alla\s|^Alle\s|^Allo\s|^Agli\s|^Ad\s|^Ai\s|"
        r"Fino\b|Affinché\b|Pertanto\b|Quindi\b|"
        r"Inoltre|Tuttavia|Al termine|Alla fine|Durante|"
        r"Per\b|Per ogni|Per tutta|In questo|In questo caso)",
        t, re.IGNORECASE
    ):
        return False
    # Infinitivo italiano + articolo diretto = frase descrittiva, non nome
    # "Consumare il" → False | "Parlare con" → True | "Camminare nel" → True
    _pts = t.split()
    if len(_pts) >= 2:
        _fw = _pts[0].lower()
        _sw = _pts[1].lower().strip("'")
        if (_fw.endswith('are') or _fw.endswith('ere') or _fw.endswith('ire')):
            if _sw in {'il','lo','la','le','gli','un','uno','una','l'}:
                return False
    return True


def _statblock_to_mostro(statblock_righe, nome_incantesimo, pdf_path):
    """
    Converte un blocco-statistiche embedded (lista di tuple ('__NOME__'|
    '__RIGA__', testo, pagina)) in un'entità mostro, riusando i parser del
    modulo srd_sezioni. Le caratteristiche sono lette per coordinate dalla
    pagina del blocco.
    """
    try:
        import srd_sezioni
    except Exception:
        return None

    nome_sb = None
    pagina = None
    righe = []
    for tag, testo, pag in statblock_righe:
        if tag == '__NOME__':
            nome_sb = testo
            pagina = pag
        else:
            righe.append(testo)
            if pagina is None:
                pagina = pag
    if not righe:
        return None

    # prima riga = "Tipo Taglia, allineamento"
    riga_tipo = righe[0]
    inizio_meta = 1
    # riga-tipo che va a capo dentro una parentesi (Cavalcatura ultraterrena:
    # "Celestiale Grande, folletto o immondo (a scelta" + "dell'incantatore),
    # neutrale"): senza la riga successiva l'allineamento si perde. Stessa
    # regola di parse_mostri in srd_sezioni.
    if riga_tipo.count('(') > riga_tipo.count(')') and len(righe) > 1:
        riga_tipo = riga_tipo + ' ' + righe[1]
        inizio_meta = 2
    m = (srd_sezioni.RE_RIGA_TIPO.match(riga_tipo) or
         srd_sezioni.RE_RIGA_TIPO_INV.match(riga_tipo))
    if not m:
        return None
    sotto_tipo = None
    if srd_sezioni.RE_RIGA_TIPO.match(riga_tipo):
        tipo_cr, taglia = m.group(1), m.group(2)
        if m.group(3):
            sotto_tipo = m.group(3).strip()
        allin = m.group(4)
    else:
        taglia, tipo_cr = m.group(1), m.group(2)
        if m.group(3):
            sotto_tipo = m.group(3).strip()
        allin = m.group(4)

    # separa meta (fino a "Tratti"/"Azioni") dal corpo
    idx_corpo = len(righe)
    for k, rr in enumerate(righe):
        if rr in srd_sezioni._SEZIONI_MOSTRO:
            idx_corpo = k
            break
    meta = srd_sezioni._parse_meta_mostro(righe[inizio_meta:idx_corpo])
    # corpo via testo (font non disponibile in modo affidabile qui)
    sezioni = srd_sezioni._parse_blocchi_azioni(righe[idx_corpo:])
    # caratteristiche per coordinate sulla pagina
    caratteristiche = None
    if pagina:
        try:
            doc = fitz.open(pdf_path)
            caratteristiche = srd_sezioni._caratteristiche_su_pagine(
                doc, pagina, nome_sb or nome_incantesimo)
            doc.close()
        except Exception:
            caratteristiche = None

    mostro = {
        'tipo': 'mostri',
        'nome': nome_sb or f"{nome_incantesimo} (scheda)",
        'pagina': pagina,
        'tipo-creatura': tipo_cr.capitalize(),
        'taglia': taglia.capitalize(),
        'sotto-tipo': sotto_tipo,
        'allineamento': (allin or '').strip(' ,') or None,
        'da-incantesimo': nome_incantesimo,
        **meta,
        'caratteristiche': caratteristiche or None,
        'tratti': sezioni.get('Tratti'),
        'azioni': sezioni.get('Azioni'),
        'azioni-bonus': sezioni.get('Azioni bonus'),
        'reazioni': sezioni.get('Reazioni'),
        'azioni-leggendarie': sezioni.get('Azioni leggendarie'),
        'documentazione-di-riferimento': 'DND 2024',
    }
    return {k: v for k, v in mostro.items() if v is not None}


def _e_riga_tipo_mostro(riga):
    """
    True se la riga è la riga-tipo di una scheda mostro incorporata in un
    incantesimo (es. "Bestia Grande, senza allineamento"). Riusa le regex
    del modulo srd_sezioni.
    """
    try:
        import srd_sezioni
    except Exception:
        return False
    r = riga.strip()
    # Una vera riga-tipo è breve e autoconclusiva; le frasi di prosa che
    # contengono "bestia Grande..." sono più lunghe e non terminano con un
    # allineamento. Limitiamo la lunghezza per ridurre i falsi positivi.
    if len(r) > 55 or len(r.split()) > 7:
        return False
    return bool(srd_sezioni.RE_RIGA_TIPO.match(r) or
                srd_sezioni.RE_RIGA_TIPO_INV.match(r))


def _conferma_statblock(flusso, idx, n):
    """
    Conferma che a partire da `idx` (riga-tipo) inizi davvero una scheda
    mostro: entro le 3 righe non vuote successive deve comparire una riga
    che inizia con "CA " (Classe Armatura) e/o "PF " (Punti Ferita).
    Evita i falsi positivi su prosa tipo "bestia Grande o Piccola a scelta".
    """
    trovate = 0
    ca = pf = False
    for j in range(idx + 1, min(idx + 6, n)):
        rj = flusso[j]['testo'].strip()
        if not rj:
            continue
        trovate += 1
        if re.match(r'^CA\b', rj):
            ca = True
        if re.match(r'^PF\b', rj):
            pf = True
        if trovate >= 3:
            break
    return ca or pf


def _e_nome_titolo_incantesimo(testo):
    """
    Validazione PERMISSIVA per il nome-titolo che precede una riga-header.
    Usata SOLO quando un header di incantesimo è già stato individuato:
    in quel contesto la riga-titolo sopra è quasi certamente il nome, quindi
    scartiamo solo ciò che chiaramente NON è un titolo (header, campi,
    numeri, effetti-avanzati, testo spurio/garbled), ma accettiamo i titoli
    con infinito o preposizione (es. "Fermare il tempo", "Riscaldare il
    metallo", "Protezione dal bene e dal male") che la validazione stretta
    rifiuterebbe.
    """
    t = testo.strip()
    if not t or len(t) > 60:
        return False
    if re.match(r'^\d', t):
        return False
    if RE_INC_LIVELLO.match(t) or RE_INC_TRUCCH.match(t):
        return False
    if RE_TUTTI_HEADER.match(t):
        return False
    if re.match(r'^(System Reference|Descrizioni|Glossario)', t,
                re.IGNORECASE):
        return False
    if re.match(r'^[+\-]\d', t):
        return False
    if not re.search(r"[a-zA-ZàèéìòùÀÈÉÌÒÙ]", t):
        return False
    if not t[0].isalpha() or t[0].islower():
        return False
    # I titoli non superano le ~6 parole
    if len(t.split()) > 6:
        return False
    # Frasi (punto interno + testo) o fine-frase → non titoli
    if re.search(r'\.\s+\S', t):
        return False
    if t.endswith('.') or t.endswith(','):
        return False
    if '(' in t and ')' not in t:
        return False
    # Testo garbled "Z o n a d i ..." (maggioranza token di 1 carattere)
    _parti = t.split(' ')
    if len(_parti) >= 4:
        _singoli = sum(1 for p in _parti if len(p) == 1)
        if _singoli / len(_parti) >= 0.6:
            return False
    # Effetti avanzati
    if RE_AVANZATI.match(t.lower()):
        return False
    return True


def _parse_classi(s):
    """Parsa la stringa classi da "(mago, stregone)" → ['mago', 'stregone']."""
    if not s:
        return []
    s = s.strip().strip('()')
    return [c.strip().lower() for c in s.split(',') if c.strip()]


def _parse_gittata(s):
    """Converte la stringa gittata in struttura dati."""
    if not s:
        return None
    s = s.strip()
    if re.match(r'^(incantatore|sé stesso|se stesso)$', s, re.IGNORECASE):
        return {'distanza': 'Sé Stessi'}
    if re.match(r'^contatto$', s, re.IGNORECASE):
        return {'distanza': 'Tocco'}
    m = re.search(r'(\d+(?:[,.]\d+)?)\s*metri', s, re.IGNORECASE)
    if m:
        val_str = m.group(1).replace(',', '.')
        try:
            # "4,5 metri" resta 4,5 (prima diventava 4: Salvare i morenti,
            # Parola del ritiro); i valori interi restano interi
            val = float(val_str)
            if val == int(val):
                val = int(val)
        except ValueError:
            val = 0
        return {
            'distanza-minima':  0,
            'distanza-massima': val,
            'unità-di-misura':  'm',
        }
    return {'distanza': s}


def _parse_componenti(s):
    """Parsa "V, S, M (materiali)" → (['V','S','M'], 'materiali')."""
    if not s:
        return [], None
    comps = []
    mat   = None
    parti = s.split('(', 1)
    if len(parti) > 1:
        mat = parti[1].rstrip(')').strip()
    for c in parti[0].split(','):
        c = c.strip()
        if c in ('V', 'S', 'M'):
            comps.append(c)
    return comps, mat if mat else None


def _normalizza_scuola(s):
    mappa = {
        'trasmutazione': 'Transmutazione',
        'transmutazione': 'Transmutazione',
        'necromanzia':   'Necromamzia',
        'necromamzia':   'Necromamzia',
        'illusione':     'Illusionismo',  # variante usata nell'SRD IT 2024
        'illusionismo':  'Illusionismo',
        'ammaliamento':  'Incantamento',  # variante → normalizza a Incantamento
        'incantamento':  'Incantamento',
    }
    key = s.strip().lower()
    return mappa.get(key, s.strip().capitalize())


def _estrai_tabelle_da_righe(desc_righe):
    """
    Estrae tabelle dalla LISTA di righe della descrizione (prima della
    concatenazione), dove la struttura è intatta:
      - una riga-dado ("1d8", "1d10", "1d12", "1d100", "d%") segna l'inizio
        della tabella; possono seguire 1-3 righe di intestazione di colonna
        (es. "Raggio", "Effetto", "Grado"/"Condizione");
      - righe-grado: un numero o un intervallo ("1", "2–6", "01–50") su riga
        propria, seguito da una o più righe di testo (la cella descrizione).
    Gestisce anche le tabelle a due sotto-blocchi (es. due colonne "1d10"
    affiancate) trattando ogni riga-dado come inizio di una sotto-tabella.
    Restituisce (tabelle, indici_righe_consumate).
    """
    RE_GRADO = re.compile(r'^(\d{1,3}(?:\s*[–\-]\s*\d{1,3})?)$')
    RE_DADO = re.compile(r'^(?:\d?d\d+|d%)$', re.IGNORECASE)
    # intestazioni di colonna note (oltre alle righe-dado)
    INTEST = {'grado', 'condizione', 'comportamento per il turno',
              'comportamento', 'effetto', 'effetti', 'risultato', 'risultati',
              'temperatura', 'vento', 'precipitazioni', 'area', 'reazione',
              'oggetto', 'creatura', 'raggio', 'colore', 'materiale',
              'durata', 'familiarità', 'familiarita', 'lingua', 'tipo',
              'livello', 'd%'}

    def e_intestazione(s):
        sl = s.lower().strip()
        if RE_DADO.match(s) or sl in INTEST:
            return True
        # intestazione generica: riga breve, capitalizzata, 1-2 parole,
        # senza punto finale e non un grado
        if (s and s[0].isupper() and len(s) <= 22 and
                len(s.split()) <= 2 and not s.endswith('.') and
                not RE_GRADO.match(s)):
            return True
        return False

    tabelle = []
    consumati = set()
    n = len(desc_righe)
    i = 0
    while i < n:
        riga = desc_righe[i].strip()
        rl = riga.lower()

        # --- Caso A: tabella-grado avviata da riga-dado ("1d8") ---
        avvio_dado = bool(RE_DADO.match(riga))
        # --- Caso A2: tabella-grado avviata da intestazione nota
        #     ("Ordine"/"Effetti", "Grado"/"Condizione") senza dado ---
        avvio_intest_grado = (rl in INTEST and rl != 'd%')

        if avvio_dado or avvio_intest_grado:
            start = i
            intestazioni = []
            j = i
            while j < n:
                rj = desc_righe[j].strip()
                if RE_GRADO.match(rj):
                    break
                if e_intestazione(rj):
                    intestazioni.append(rj)
                    j += 1
                else:
                    break
            # devono seguire righe-grado
            if j < n and RE_GRADO.match(desc_righe[j].strip()):
                righe_tab = []
                while j < n:
                    rj = desc_righe[j].strip()
                    if not RE_GRADO.match(rj):
                        break
                    grado = rj
                    cella = []
                    j += 1
                    while j < n:
                        rk = desc_righe[j].strip()
                        rkl = rk.lower()
                        if RE_GRADO.match(rk) or RE_DADO.match(rk):
                            break
                        # Una parola-intestazione (es. "Effetti") chiude la
                        # cella SOLO se è un vero header isolato: cioè seguita
                        # da una riga-grado o da un'altra intestazione. Se è
                        # seguita da prosa (es. "Effetti" + "aggiuntivi:...")
                        # fa parte del testo della cella.
                        if rkl in INTEST:
                            nxt = desc_righe[j + 1].strip() if j + 1 < n else ''
                            if RE_GRADO.match(nxt) or RE_DADO.match(nxt) or \
                                    nxt.lower() in INTEST or nxt == '':
                                break
                        cella.append(rk)
                        j += 1
                    righe_tab.append([grado, _giunta_righe(cella)])
                    # Se la prossima riga è una riga-dado o un'intestazione,
                    # potrebbe essere: (a) l'header RIPETUTO della stessa
                    # tabella su nuova colonna/pagina → da saltare e proseguire;
                    # (b) l'inizio di una sotto-tabella diversa → da lasciare.
                    if j < n:
                        nxt = desc_righe[j].strip()
                        if RE_DADO.match(nxt) or nxt.lower() in INTEST:
                            jj = j
                            salto = []
                            while jj < n and (
                                    RE_DADO.match(desc_righe[jj].strip()) or
                                    desc_righe[jj].strip().lower() in INTEST or
                                    e_intestazione(desc_righe[jj].strip())):
                                salto.append(jj)
                                jj += 1
                            # header saltato (normalizzato) per confronto
                            hdr_skip = [desc_righe[s].strip() for s in salto]
                            stesso_header = (
                                [h.lower() for h in hdr_skip] ==
                                [h.lower() for h in (intestazioni or [])])
                            if (jj < n and RE_GRADO.match(desc_righe[jj].strip())
                                    and stesso_header):
                                # continuazione della STESSA tabella (header
                                # ripetuto su nuova colonna/pagina)
                                for s in salto:
                                    consumati.add(s)
                                j = jj
                                continue
                            # header diverso o assente → nuova sotto-tabella
                            break
                if len(righe_tab) >= 1:
                    tabelle.append({
                        'intestazioni': intestazioni or None,
                        'righe': righe_tab,
                        'testo-raw': ' '.join(f"{g} {t}"
                                              for g, t in righe_tab),
                    })
                    for x in range(start, j):
                        consumati.add(x)
                    i = j
                    continue
            # non era una tabella-grado valida
            i = start + 1
            continue

        i += 1

    # --- Caso C: tabella-matrice 2D (es. Risultato del teletrasporto) ---
    tab_mat, cons_mat = _estrai_tabella_matrice(desc_righe, consumati)
    if tab_mat:
        tabelle.append(tab_mat)
        consumati |= cons_mat

    # --- Caso D: tabella a due colonne con intestazione ripetuta
    #     (es. "Antenati draconici" del Dragonide) ---
    tab_2c, cons_2c = _estrai_tabella_due_colonne(desc_righe, consumati)
    if tab_2c:
        tabelle.extend(tab_2c)
        consumati |= cons_2c

    # --- Caso B: tabelle chiave→valore (prima colonna testuale) ---
    tab_kv, cons_kv = _estrai_tabelle_kv(desc_righe, consumati)
    if tab_kv:
        tabelle.extend(tab_kv)
        consumati |= cons_kv

    return (tabelle if tabelle else None), consumati


def _estrai_tabella_matrice(desc_righe, gia_consumati):
    """
    Estrae una tabella-matrice 2D in cui ogni riga è composta da
    un'etichetta di riga (1+ righe di testo) seguita da N celle-valore
    formate da intervalli percentuali ("01–05", "54–00") o da un trattino
    ("—"). Pensata per la tabella "Risultato del teletrasporto".
    Restituisce (tabella|None, indici_consumati).
    """
    n = len(desc_righe)
    norm = [r.strip() for r in desc_righe]
    RE_CELLA = re.compile(r'^(?:\d{1,3}\s*[–\-]\s*\d{1,3}|—|–|-)$')

    # individua l'inizio: la riga "Familiarità" (header riga-1 della matrice)
    start = None
    for k in range(n):
        if k in gia_consumati:
            continue
        if norm[k].lower() == 'familiarità' or norm[k].lower() == 'familiarita':
            start = k
            break
    if start is None:
        return None, set()

    # Trova la prima cella-valore: le righe-etichetta immediatamente
    # precedenti formano la PRIMA riga-dati; tutto ciò che sta tra
    # "Familiarità" e quella etichetta sono intestazioni di colonna.
    first_cell = None
    for t in range(start + 1, n):
        if RE_CELLA.match(norm[t]):
            first_cell = t
            break
        if len(norm[t]) > 45 or norm[t].endswith('.'):
            break
    if first_cell is None:
        return None, set()
    # Le righe tra "Familiarità" e la prima cella contengono SIA le
    # intestazioni di colonna SIA l'etichetta della prima riga. Le colonne
    # risultato sono 4 (= numero di celle per riga). I frammenti d'intestazione
    # noti sono: Errore, Area simile, Fuori bersaglio, Sul bersaglio (7 righe).
    # L'etichetta della prima riga è ciò che resta (le ultime 1-2 righe).
    blocco = [norm[x] for x in range(start + 1, first_cell)]
    # numero celle della prima riga
    nc = 0
    t = first_cell
    while t < n and RE_CELLA.match(norm[t]):
        nc += 1
        t += 1
    # ricostruisci le intestazioni di colonna note unendo i frammenti
    _COLONNE_NOTE = ['Errore', 'Area simile', 'Fuori bersaglio',
                     'Sul bersaglio']
    intest = ['Familiarità'] + _COLONNE_NOTE
    # l'etichetta della prima riga = frammenti del blocco non appartenenti
    # alle colonne note
    testo_blocco = ' '.join(blocco)
    for c in _COLONNE_NOTE + ['Errore', 'Area', 'simile', 'Fuori',
                              'bersaglio', 'Sul']:
        testo_blocco = testo_blocco.replace(c, '', 1)
    prima_etichetta = ' '.join(testo_blocco.split()).strip()
    j = first_cell
    righe_tab = []
    consumati = set(range(start, first_cell))
    # prima riga con la sua etichetta ricostruita
    celle = []
    while j < n and RE_CELLA.match(norm[j]):
        celle.append(norm[j])
        j += 1
    if prima_etichetta:
        righe_tab.append([prima_etichetta] + celle)
        for x in range(start, j):
            consumati.add(x)

    # ora leggiamo le righe successive: etichetta (righe non-cella) + N celle
    while j < n:
        # raccogli etichetta finché non iniziano le celle
        etich = []
        while j < n and not RE_CELLA.match(norm[j]):
            # stop se la riga è prosa lunga di chiusura tabella
            if len(norm[j]) > 45:
                break
            etich.append(norm[j])
            j += 1
        if not etich or j >= n or not RE_CELLA.match(norm[j]):
            break
        celle = []
        while j < n and RE_CELLA.match(norm[j]):
            celle.append(norm[j].replace('–', '–'))
            j += 1
        riga = [_giunta_righe(etich)] + celle
        righe_tab.append(riga)
        for x in range(start, j):
            consumati.add(x)

    if len(righe_tab) >= 2:
        return ({
            'intestazioni': intest or None,
            'righe': righe_tab,
            'testo-raw': ' | '.join(' '.join(r) for r in righe_tab),
        }, consumati)
    return None, set()


def _estrai_tabella_due_colonne(desc_righe, gia_consumati):
    """
    Estrae una tabella a due colonne affiancate con intestazione ripetuta,
    es. "Drago | Tipo di danni | Drago | Tipo di danni" seguito da coppie
    chiave→valore interlacciate (Argento, Freddo, Oro, Fuoco, ...).
    Riconosce il pattern: 4 righe d'intestazione brevi formate da due coppie
    identiche (A, B, A, B), poi righe brevi alternate chiave/valore.
    Restituisce (tabelle, indici_consumati).
    """
    n = len(desc_righe)
    norm = [r.strip() for r in desc_righe]
    tabelle = []
    consumati = set()

    def breve(s):
        return s and len(s) <= 28 and not s.endswith('.') and \
            not re.search(r'[.;:]', s)

    i = 0
    while i < n:
        if i in gia_consumati or i in consumati:
            i += 1
            continue
        # intestazione ripetuta: norm[i]==norm[i+2] e norm[i+1]==norm[i+3]
        if (i + 4 < n and breve(norm[i]) and breve(norm[i + 1]) and
                norm[i] == norm[i + 2] and norm[i + 1] == norm[i + 3] and
                norm[i] != norm[i + 1]):
            col_a, col_b = norm[i], norm[i + 1]
            j = i + 4
            righe_tab = []
            # leggi coppie chiave/valore brevi finché plausibile
            while j + 1 < n and breve(norm[j]) and breve(norm[j + 1]):
                righe_tab.append([norm[j], norm[j + 1]])
                j += 2
            # talvolta resta una chiave spaiata seguita da valore breve
            if len(righe_tab) >= 3:
                tabelle.append({
                    'intestazioni': [col_a, col_b],
                    'righe': righe_tab,
                    'testo-raw': ' | '.join(f"{a} {b}" for a, b in righe_tab),
                })
                for x in range(i, j):
                    consumati.add(x)
                i = j
                continue
        i += 1

    return tabelle, consumati


def _estrai_tabelle_kv(desc_righe, gia_consumati):
    """
    Estrae tabelle a due colonne testuali (chiave → valore) prive di numeri-
    grado, identificate da intestazioni di colonna-valore note:
      - "Durata"            (Creazione: Materiale → Durata)
      - "Modificatore al tiro salvezza" (Scrutare)
      - "Con risultati..."  (Presagio: Presagio → Con risultati...)
    Il valore di ogni riga è una riga che corrisponde a una forma-valore
    (durata "N ore/minuti", modificatore "+N/−N", o breve frase di risultato);
    le righe precedenti formano la chiave.
    Restituisce (tabelle, indici_consumati).
    """
    n = len(desc_righe)
    norm = [r.strip() for r in desc_righe]

    # Header che introducono una colonna-valore (tutta la stringa, normalizzata)
    HDR_VALORE = {
        'durata', 'modificatore al tiro salvezza', 'modificatore',
        'con risultati...', 'con risultati', 'al tiro salvezza',
    }
    # forme che identificano una cella-VALORE
    RE_VAL_DURATA = re.compile(r'^\d+\s*(or[ae]|minut[oi]|giorn[oi]|round)\b',
                               re.IGNORECASE)
    RE_VAL_MOD = re.compile(r'^[+\-−–]\s*\d+$')
    VAL_PRESAGIO = {'positivi', 'negativi', 'positivi e negativi',
                    'né positivi né negativi', 'ne positivi ne negativi'}

    def e_valore(s):
        sl = s.lower().strip()
        return bool(RE_VAL_DURATA.match(s) or RE_VAL_MOD.match(s) or
                    sl in VAL_PRESAGIO)

    tabelle = []
    consumati = set()
    i = 0
    while i < n:
        if i in gia_consumati:
            i += 1
            continue
        hl = norm[i].lower()
        # cerca un header di colonna-valore; il/i nome/i di colonna possono
        # essere su 1-2 righe (es. "Modificatore" + "al tiro salvezza")
        header_match = None
        if hl in HDR_VALORE:
            header_match = i
        elif (hl in ('modificatore',) and i + 1 < n and
              norm[i + 1].lower() in ('al tiro salvezza',)):
            header_match = i + 1
        if header_match is None:
            i += 1
            continue

        # le righe dopo l'header sono coppie chiave(1+ righe)→valore(1 riga)
        j = header_match + 1
        righe_tab = []
        chiave_buf = []
        while j < n:
            rj = norm[j]
            if not rj:
                j += 1
                continue
            # stop se incontriamo un nuovo header-valore o una riga-dado/grado
            if rj.lower() in HDR_VALORE or re.match(r'^(?:\d?d\d+|d%)$', rj,
                                                    re.IGNORECASE):
                break
            if e_valore(rj):
                chiave = _giunta_righe(chiave_buf)
                if chiave:
                    righe_tab.append([chiave, rj])
                chiave_buf = []
                j += 1
                # se la riga successiva NON è chiave (è prosa lunga che chiude
                # la tabella) il while di testa la gestirà; continuiamo finché
                # troviamo coppie plausibili
                continue
            # euristica di fine tabella: una riga di prosa lunga (> 60 char)
            # che non porta a un valore entro 3 righe
            if len(rj) > 60 and not any(
                    e_valore(norm[t]) for t in range(j + 1, min(j + 4, n))):
                break
            chiave_buf.append(rj)
            j += 1

        if len(righe_tab) >= 2:
            # intestazioni: prova a recuperare la riga-chiave-header e il titolo
            intest = []
            # header colonna-chiave: riga subito prima dell'header-valore
            ph = header_match - 1
            if ph >= 0 and norm[ph] and not e_valore(norm[ph]):
                intest.append(norm[ph])
            intest.append(norm[header_match])
            tabelle.append({
                'intestazioni': intest or None,
                'righe': righe_tab,
                'testo-raw': ' '.join(f"{k} {v}" for k, v in righe_tab),
            })
            for x in range(header_match, j):
                consumati.add(x)
            # consuma anche l'eventuale header-chiave e titolo sopra
            if ph >= 0:
                consumati.add(ph)
                if ph - 1 >= 0 and norm[ph - 1] and \
                        len(norm[ph - 1].split()) <= 2:
                    consumati.add(ph - 1)
            i = j
        else:
            i = header_match + 1

    return tabelle, consumati


def _tabelle_a_righe_oggetto(tabelle):
    """
    Converte le tabelle dal formato {intestazioni:[c1,c2,...],
    righe:[[v1,v2,...],...]} al formato richiesto: per ogni tabella, un array di
    oggetti-riga [{c1:v1, c2:v2, ...}, ...]. Se una riga ha meno valori delle
    intestazioni, le colonne mancanti sono omesse; se ne ha di più, le extra
    sono indicizzate. Restituisce la lista di tabelle trasformate (ognuna è
    l'array di righe-oggetto) oppure None.
    """
    if not tabelle:
        return None
    out = []
    for tab in tabelle:
        if not isinstance(tab, dict):
            out.append(tab)
            continue
        intest = tab.get('intestazioni') or []
        righe = tab.get('righe') or []
        righe_obj = []
        for r in righe:
            # r può essere una lista di valori o già un dict
            if isinstance(r, dict):
                righe_obj.append(r)
                continue
            if not isinstance(r, (list, tuple)):
                r = [r]
            obj = {}
            for idx_c, val in enumerate(r):
                col = intest[idx_c] if idx_c < len(intest) else f'col{idx_c+1}'
                obj[col] = val
            righe_obj.append(obj)
        out.append(righe_obj)
    return out or None


def _giunta_righe(righe):
    """Unisce righe gestendo la sillabazione (trattino/soft-hyphen finale)."""
    SH = '\xad'
    out = ''
    for r in righe:
        r = r.strip()
        if out.endswith('-') or out.endswith(SH):
            out = out.rstrip('-').rstrip(SH) + r
        elif out:
            out += ' ' + r
        else:
            out = r
    return out.strip()


def _estrai_tabelle_da_descrizione(descrizione):
    """
    Cerca sequenze tabellari nella descrizione dell'incantesimo.
    Una tabella è riconoscibile da righe del tipo "N Testo" (grado + condizione).
    Restituisce lista di dict {testo-raw, righe} o None.
    """
    if not descrizione:
        return None

    # Cerca blocchi con 3+ voci consecutive "N qualcosa"
    # es: "1 Sereno 2 Poco nuvoloso 3 Nuvoloso 4 Pioggia"
    RE_VOCE = re.compile(r'(\d+)\s+([A-Za-zàèéìòùÀÈÉÌÒÙ][^\d]{2,30}?)(?=\s*\d|$)')
    voci = RE_VOCE.findall(descrizione)

    if len(voci) < 3:
        return None

    # Raggruppa le voci in tabelle consecutive
    tabelle = []
    tabella_corrente = []
    prev_num = None

    for num_str, testo in voci:
        num = int(num_str)
        testo = testo.strip()
        if prev_num is None or num == prev_num + 1 or num == 1:
            tabella_corrente.append([num_str, testo])
        else:
            if len(tabella_corrente) >= 3:
                tabelle.append({
                    'testo-raw': ' '.join(
                        f"{r[0]} {r[1]}" for r in tabella_corrente
                    ),
                    'righe': tabella_corrente,
                })
            tabella_corrente = [[num_str, testo]]
        prev_num = num

    if len(tabella_corrente) >= 3:
        tabelle.append({
            'testo-raw': ' '.join(f"{r[0]} {r[1]}" for r in tabella_corrente),
            'righe': tabella_corrente,
        })

    return tabelle if tabelle else None


_RE_INTESTAZIONE_PAGINA = re.compile(
    r'\s*System Reference Document \d+(?:\.\d+)*\s+\d{1,4}\b')
_RE_PAROLA = re.compile(r"[a-zàèéìòù]+")


def _stringhe(o):
    """Tutte le stringhe annidate in un'entità."""
    if isinstance(o, dict):
        for v in o.values():
            yield from _stringhe(v)
    elif isinstance(o, list):
        for v in o:
            yield from _stringhe(v)
    elif isinstance(o, str):
        yield o


def _mappa_stringhe(o, fn):
    if isinstance(o, dict):
        return {k: _mappa_stringhe(v, fn) for k, v in o.items()}
    if isinstance(o, list):
        return [_mappa_stringhe(v, fn) for v in o]
    if isinstance(o, str):
        return fn(o)
    return o


def pulisci_testo_entita(entita):
    """
    Passo finale sul testo estratto:
      - toglie le intestazioni di pagina rimaste nel testo ("System Reference
        Document 5.2.1 107");
      - ricongiunge le parole spezzate da uno spazio dalla giustificazione del
        PDF ("dota zione", "perce zione"). Una coppia di parole viene unita
        solo se la parola intera compare almeno 3 volte nell'SRD e la metà
        più rara compare al massimo 2 volte: le frasi normali ("di un") hanno
        metà frequenti e non vengono toccate. La soglia esclude "muta forma"
        (verbo "mutare" + "forma", corretto: "muta" compare 3 volte), che
        con soglia 3 diventava "mutaforma".
    Restituisce (entità pulite, numero di sostituzioni).
    """
    freq = Counter()
    for e in entita:
        for s in _stringhe(e):
            freq.update(_RE_PAROLA.findall(s.lower()))
    sostituzioni = Counter()

    def unisci(m):
        # la seconda parola è in lookahead (non consumata): ogni coppia di
        # parole adiacenti viene valutata, anche "il perso naggio"
        a, b = m.group(1), m.group(2)
        intera = (a + b).lower()
        if freq[intera] >= 3 and min(freq[a.lower()], freq[b.lower()]) <= 2:
            sostituzioni['parole ricongiunte'] += 1
            return a
        return m.group(0)

    def pulisci(s):
        nuovo, n = _RE_INTESTAZIONE_PAGINA.subn('', s)
        sostituzioni['intestazioni di pagina'] += n
        return re.sub(
            r'\b([A-Za-zàèéìòùÀÈÉÌÒÙ]{2,}) (?=([a-zàèéìòù]{2,})\b)',
            unisci, nuovo)

    pulite = [_mappa_stringhe(e, pulisci) for e in entita]
    return pulite, dict(sostituzioni)


def salva_json(entita, output_path):
    per_tipo = Counter(e['tipo'] for e in entita)
    output = {
        'meta': {
            'fonte':    Path(output_path).name,
            'totale':   len(entita),
            'per_tipo': dict(per_tipo),
        },
        'entita': entita,
    }
    with open(output_path, 'w', encoding='utf-8') as f:
        json.dump(output, f, ensure_ascii=False, indent=2)

    print(f"\nJSON salvato: {output_path}")
    print(f"Totale entità: {len(entita)}")
    for tipo, count in sorted(per_tipo.items()):
        print(f"  {tipo}: {count}")


# ============================================================================
# ENTRY POINT
# ============================================================================

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--input',  '-i', required=True)
    parser.add_argument('--output', '-o', required=True)
    parser.add_argument('--tipi',   '-t', default='incantesimi',
                        help='Tipi da estrarre, separati da virgola. '
                             'Disponibili: incantesimi, mostri, oggetti, '
                             'classi, specie, linguaggi, maestrie, talenti, '
                             'sottoclassi, background, regole, condizioni, '
                             'armi, tutti (default: incantesimi)')
    parser.add_argument('--debug',  '-d', action='store_true')
    parser.add_argument('--cerca',  '-c', default='')
    args = parser.parse_args()

    if not Path(args.input).exists():
        print(f"ERRORE: {args.input} non trovato")
        sys.exit(1)

    tipi = [t.strip() for t in args.tipi.split(',')]
    if 'tutti' in tipi:
        tipi = ['incantesimi', 'mostri', 'oggetti', 'classi',
                'specie', 'linguaggi', 'maestrie', 'talenti',
                'sottoclassi', 'background', 'regole', 'condizioni', 'armi',
                'equipaggiamento', 'budget-pe']
    print(f"Input: {args.input}\nOutput: {args.output}\nTipi: {tipi}\n")

    entita = []

    if 'incantesimi' in tipi:
        print("=== INCANTESIMI ===")
        entita += parse_incantesimi(args.input, debug=args.debug)

    # Parser per le altre sezioni (modulo srd_sezioni)
    _SEZIONI_EXTRA = ('mostri', 'oggetti', 'classi', 'specie', 'linguaggi',
                      'maestrie', 'talenti', 'sottoclassi', 'background',
                      'regole', 'condizioni', 'armi', 'equipaggiamento',
                      'budget-pe')
    if any(t in tipi for t in _SEZIONI_EXTRA):
        import srd_sezioni
        if 'mostri' in tipi:
            entita += srd_sezioni.parse_mostri(args.input, debug=args.debug)
        if 'oggetti' in tipi:
            entita += srd_sezioni.parse_oggetti(args.input, debug=args.debug)
        if 'armi' in tipi:
            entita += srd_sezioni.parse_armi(args.input, debug=args.debug)
        if 'equipaggiamento' in tipi:
            entita += srd_sezioni.parse_equipaggiamento(args.input,
                                                        debug=args.debug)
        if 'classi' in tipi:
            entita += srd_sezioni.parse_classi(args.input, debug=args.debug)
            entita += srd_sezioni.parse_multiclasse(args.input, debug=args.debug)
        if 'specie' in tipi:
            entita += srd_sezioni.parse_specie(args.input, debug=args.debug)
        if 'linguaggi' in tipi:
            entita += srd_sezioni.parse_linguaggi(args.input, debug=args.debug)
        if 'maestrie' in tipi:
            entita += srd_sezioni.parse_maestrie(args.input, debug=args.debug)
        if 'talenti' in tipi:
            entita += srd_sezioni.parse_talenti(args.input, debug=args.debug)
        if 'sottoclassi' in tipi:
            entita += srd_sezioni.parse_sottoclassi(args.input,
                                                    debug=args.debug)
        if 'background' in tipi:
            entita += srd_sezioni.parse_background(args.input,
                                                   debug=args.debug)
        if 'regole' in tipi:
            entita += srd_sezioni.parse_regole(args.input, debug=args.debug)
        if 'condizioni' in tipi:
            entita += srd_sezioni.parse_condizioni(args.input,
                                                   debug=args.debug)
        if 'budget-pe' in tipi:
            entita += srd_sezioni.parse_budget_pe(args.input, debug=args.debug)

    # titolo della tabella rimasto in coda alla descrizione: quando la
    # tabella di un oggetto porta il suo stesso nome ("Munizioni", "Mazzo
    # delle illusioni"), il titolo veniva letto come ultima parola del testo
    for e in entita:
        descr, nome = e.get('descrizione'), e.get('nome')
        if e.get('tipo') != 'oggetti' or not isinstance(descr, str) or not nome:
            continue
        corpo = descr.rstrip()
        # solo dopo la fine di una frase: una descrizione che termina con il
        # nome dell'oggetto dentro una frase non viene toccata
        if corpo.endswith(('. ' + nome, ') ' + nome)):
            e['descrizione'] = corpo[:-len(nome)].rstrip()

    entita, sostituzioni = pulisci_testo_entita(entita)
    print(f"\nPulizia del testo: {sostituzioni}")
    salva_json(entita, args.output)

    if args.cerca:
        print(f"\n--- Ricerca '{args.cerca}' ---")
        trovate = [e for e in entita
                   if args.cerca.lower() in e.get('nome','').lower()]
        if trovate:
            for e in trovate[:3]:
                print(f"\n{'='*60}")
                print(f"Nome:    {e['nome']}")
                print(f"Livello: {e.get('livello')} | Scuola: {e.get('scuola-di-magia')}")
                print(f"Classi:  {e.get('classi')}")
                print(f"Tempo:   {e.get('tempo-di-lancio')}")
                gitt = e.get('gittata')
                print(f"Gittata: {gitt}")
                print(f"Comp:    {e.get('componenti')} | Mat: {e.get('componenti-materiali')}")
                print(f"Durata:  {e.get('durata')} | Conc: {e.get('concentrazione')} | Rit: {e.get('rituale')}")
                print(f"Pagina:  {e.get('pagina')}")
                print(f"\nDescrizione:\n{e.get('descrizione','')[:500]}")
                if e.get('effetti-avanzati'):
                    print(f"\nEffetti avanzati:\n{e['effetti-avanzati'][:300]}")
        else:
            print(f"Nessun incantesimo con nome '{args.cerca}'")


if __name__ == '__main__':
    main()