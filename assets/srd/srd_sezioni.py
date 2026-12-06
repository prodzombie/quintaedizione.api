#!/usr/bin/env python3
"""
srd_sezioni.py — Parser per le sezioni del SRD 5e 2024 IT diverse dagli incantesimi:
mostri, oggetti magici, classi, specie, linguaggi.

Importa le utility di estrazione testo da srd_preprocessor (PyMuPDF, colonne, ecc.).
Tutte le funzioni restituiscono liste di dict con la chiave 'tipo'.
"""

import re
import fitz

from srd_preprocessor import (
    _normalizza_testo_mupdf,
    trova_pagina_marker,
    RE_IGNORA,
)

# ============================================================================
# UTILITY COMUNI DI BASSO LIVELLO
# ============================================================================

_GUTTER = 5


def _righe_da_rect(page, rect):
    """Estrae righe (stringhe normalizzate) da un rettangolo della pagina."""
    testo = page.get_text("text", clip=rect)
    out = []
    for line in testo.split('\n'):
        line = _normalizza_testo_mupdf(line)
        if not line:
            continue
        if RE_IGNORA.match(line):
            continue
        if re.match(r'^\d{1,4}$', line):   # numero pagina standalone
            continue
        out.append(line)
    return out


def _colonne(page):
    """Restituisce (righe_sx, righe_dx) di una pagina a due colonne."""
    w, h = page.rect.width, page.rect.height
    sep = w / 2
    sx = _righe_da_rect(page, fitz.Rect(0, 0, sep - _GUTTER, h))
    dx = _righe_da_rect(page, fitz.Rect(sep + _GUTTER, 0, w, h))
    return sx, dx


def _flusso_righe(doc, pag_inizio, pag_fine):
    """Flusso lineare sx→dx per le pagine indicate (indici 0-based inclusivi)."""
    flusso = []
    for i in range(pag_inizio, min(pag_fine + 1, len(doc))):
        sx, dx = _colonne(doc[i])
        for r in sx:
            flusso.append({'testo': r, 'pagina': i + 1})
        for r in dx:
            flusso.append({'testo': r, 'pagina': i + 1})
    return flusso


def _giunta_sillabazione(righe):
    """Unisce le parole spezzate da trattino/soft-hyphen a fine riga."""
    SH = '\xad'
    out = []
    i = 0
    while i < len(righe):
        r = righe[i]
        while (r.endswith('-') or r.endswith(SH)) and i + 1 < len(righe):
            r = r.rstrip('-').rstrip(SH)
            nxt = righe[i + 1].split(' ', 1)
            r = r + nxt[0]
            if len(nxt) > 1:
                righe[i + 1] = nxt[1]
            else:
                righe.pop(i + 1)
        out.append(r)
        i += 1
    return out


def _testo_pulito(righe):
    """Unisce una lista di righe in un paragrafo pulito."""
    righe = _giunta_sillabazione(list(righe))
    return ' '.join(righe).strip()


# ============================================================================
# MOSTRI
# ============================================================================

_TIPI_CREATURA = (
    r'Aberrazione|Bestia|Celestiale|Costrutto|Drago|Elementale|Fata|Folletto|'
    r'Gigante|Immondo|Melma|Mostruosità|Mostruosita|Non morto|Pianta|Vegetale|'
    r'Umanoide'
)
_TAGLIE = (r'Minuscol[ao]|Piccol[ao]|Medi[ao]|Grande|Enorme|Mastodontic[ao]')
_TAGLIES_ALT = _TAGLIE   # seconda taglia in "X o Y"

# Taglia può essere composta ("Medio o Piccolo") e seguita da un
# sottotipo tra parentesi ("(goblinoide)") prima della virgola.
# Il gruppo tiene l'intera taglia, scelta compresa ("Medio o Piccolo",
# "Enorme o inferiore"): prima ne restava solo la prima parola, e "o
# inferiore" finiva nell'allineamento (esito 69).
_TAGLIA_GRP = (r'((?:' + _TAGLIE + r')(?:\s+o\s+(?:' + _TAGLIES_ALT + r'|inferiore))?)')
RE_RIGA_TIPO = re.compile(
    r'^(' + _TIPI_CREATURA + r')\s+' + _TAGLIA_GRP +
    r'\s*(?:\(([^)]*)\))?\s*,?\s*(.*)$',
    re.IGNORECASE,
)
# Alcune schede invertono: "Taglia Tipo"
RE_RIGA_TIPO_INV = re.compile(
    r'^((?:' + _TAGLIE + r')(?:\s+o\s+(?:' + _TAGLIES_ALT + r'))?)\s+(' +
    _TIPI_CREATURA + r')\s*(?:\(([^)]*)\))?\s*,?\s*(.*)$',
    re.IGNORECASE,
)
# Schede "Sciame": "Sciame <taglia> di <tipo plurale> <taglia componenti>,
# <allineamento>" (es. "Sciame Medio di non morti Minuscoli, neutrale
# malvagio"). Il tipo-creatura risultante è "Sciame".
RE_RIGA_TIPO_SCIAME = re.compile(
    r'^Sciame\s+(' + _TAGLIE + r')\s+di\s+(.+?)\s*,\s*(.*)$',
    re.IGNORECASE,
)

_CARATT = ['For', 'Des', 'Cos', 'Int', 'Sag', 'Car']
_CARATT_FULL = {
    'For': 'forza', 'Des': 'destrezza', 'Cos': 'costituzione',
    'Int': 'intelligenza', 'Sag': 'saggezza', 'Car': 'carisma',
}

_SEZIONI_MOSTRO = ('Tratti', 'Azioni', 'Azioni bonus', 'Reazioni',
                   'Azioni leggendarie')


def _parse_stat_block_caratteristiche(page, rect):
    """
    Estrae la griglia delle caratteristiche (For/Des/Cos/Int/Sag/Car)
    usando le coordinate delle parole. Ogni caratteristica ha:
    nome, punteggio, modificatore, tiro salvezza.
    Restituisce dict {carat: {punteggio, mod, tiro-salvezza}} o {}.
    """
    words = page.get_text("words", clip=rect)
    # Trova le righe (banda Y) che contengono i nomi delle caratteristiche
    abbr_pos = {}   # 'For' -> (x, y)
    for wd in words:
        t = wd[4].strip()
        if t in _CARATT:
            abbr_pos[t] = (wd[0], wd[1])

    if len(abbr_pos) < 6:
        return {}

    # Per ciascuna caratteristica, raccogli i numeri sulla stessa banda Y
    # e immediatamente a destra del nome, fino al prossimo nome caratteristica.
    # Costruiamo per ogni riga (y) la sequenza ordinata di token.
    risultato = {}
    # bande Y delle due righe della griglia
    ys = sorted({round(y) for (_, y) in abbr_pos.values()})

    for abbr, (ax, ay) in abbr_pos.items():
        # token numerici sulla stessa banda y (±3) con x >= ax
        same = [wd for wd in words
                if abs(round(wd[1]) - round(ay)) <= 3
                and wd[0] >= ax - 1
                and re.match(r'^[+\-−–]?\d', wd[4].strip())]
        same.sort(key=lambda wd: wd[0])
        # Limita ai token prima della prossima abbreviazione sulla stessa riga
        next_abbr_x = min(
            [x for (a, (x, y)) in abbr_pos.items()
             if a != abbr and abs(round(y) - round(ay)) <= 3 and x > ax],
            default=1e9,
        )
        nums = [wd[4].strip().replace('−', '-').replace('–', '-')
                for wd in same if wd[0] < next_abbr_x]
        # Attesi: punteggio, mod, tiro-salvezza
        punteggio = mod = salv = None
        if len(nums) >= 1:
            try:
                punteggio = int(nums[0])
            except ValueError:
                pass
        if len(nums) >= 2:
            mod = nums[1]
        if len(nums) >= 3:
            salv = nums[2]
        elif len(nums) == 2:
            salv = nums[1]   # alcune schede ripetono mod = salv
        risultato[_CARATT_FULL[abbr]] = {
            'punteggio': punteggio,
            'modificatore': mod,
            'tiro-salvezza': salv,
        }
    return risultato


def _parse_meta_mostro(righe):
    """
    Parsa le righe di metadati (CA, Iniziativa, PF, Velocità, Abilità,
    Sensi, Lingue, GS, Immunità, Resistenze, ...).
    Restituisce dict con i campi trovati e l'indice della prima riga
    NON-metadato (inizio Tratti/descrizione).
    """
    meta = {}
    testo = ' '.join(righe)

    def cattura(label, stop_labels):
        # estrae da "label X" fino al prossimo label noto.
        # Case-sensitive (niente re.IGNORECASE): le etichette vere sono
        # sempre capitalizzate a inizio riga nello statblock (es. "Sensi
        # Percezione passiva 13"), ma la stessa parola può comparire in
        # minuscolo dentro il testo di un'altra lista, es. "... privo di
        # sensi, spaventato" dentro Immunità — con IGNORECASE lo stop
        # scattava lì, troncando Immunità e "inghiottendo" il resto (Sensi
        # compreso) dentro il valore catturato. Trovato su "Avatar della
        # morte" e altri 12 mostri (perdita di "spaventato" e troncamento a
        # "privo di" in mostri_difese, dati spuri in mostri_sensi).
        pat = (r'\b' + re.escape(label) + r'\b\s*[:]?\s*(.*?)'
               r'(?=' + '|'.join(r'\b' + re.escape(s) + r'\b'
                                 for s in stop_labels) + r'|$)')
        m = re.search(pat, testo, re.DOTALL)
        return m.group(1).strip(' ;,\t') if m else None

    LABELS = ['CA', 'Iniziativa', 'PF', 'Velocità', 'Velocita',
              'Immunità', 'Immunita', 'Resistenze', 'Vulnerabilità',
              'Vulnerabilita', 'Abilità', 'Abilita', 'Attrezzatura',
              'Sensi', 'Lingue',
              'GS', 'MOD', 'SALV', 'Tratti', 'Azioni', 'Reazioni']

    def stops(curr):
        return [l for l in LABELS if l.lower() != curr.lower()]

    ca = cattura('CA', stops('CA'))
    if ca:
        m = re.match(r'(\d+)', ca)
        meta['classe-armatura'] = int(m.group(1)) if m else ca
        # le creature evocate hanno una CA a formula ("14 + il livello
        # dell'incantesimo"): il numero è la base, il testo resta accanto
        if m and ca[m.end():].strip():
            meta['classe-armatura-formula'] = ca
    ini = cattura('Iniziativa', stops('Iniziativa'))
    if ini:
        meta['iniziativa'] = ini
    pf = cattura('PF', stops('PF'))
    if pf:
        m = re.match(r'(\d+)\s*(?:\(([^)]*)\))?', pf)
        if m:
            meta['punti-ferita'] = int(m.group(1))
            if pf[m.end():].strip(' ;,'):
                # "50 + 10 per ogni livello di incantesimo sopra il 5º",
                # "10 (taglia Media o inferiore), 20 (taglia Grande), 40
                # (taglia Enorme)": la formula è l'intero testo, non la
                # prima parentesi
                meta['punti-ferita-formula'] = pf
            elif m.group(2):
                meta['punti-ferita-formula'] = m.group(2).strip()
        else:
            meta['punti-ferita'] = pf
    for lab, key in [('Velocità', 'velocità'), ('Velocita', 'velocità')]:
        v = cattura(lab, stops(lab))
        if v:
            meta['velocità'] = v
            break
    for lab in ('Immunità', 'Immunita'):
        v = cattura(lab, stops(lab))
        if v:
            meta['immunità'] = v
            break
    v = cattura('Resistenze', stops('Resistenze'))
    if v:
        meta['resistenze'] = v
    for lab in ('Vulnerabilità', 'Vulnerabilita'):
        v = cattura(lab, stops(lab))
        if v:
            meta['vulnerabilità'] = v
            break
    for lab in ('Abilità', 'Abilita'):
        v = cattura(lab, stops(lab))
        if v:
            meta['abilità'] = v
            break
    v = cattura('Attrezzatura', stops('Attrezzatura'))
    if v:
        meta['equipaggiamento'] = v
    v = cattura('Sensi', stops('Sensi'))
    if v:
        meta['sensi'] = v
    v = cattura('Lingue', stops('Lingue'))
    if v:
        meta['lingue'] = v
    v = cattura('GS', stops('GS'))
    if v:
        m = re.match(r'([\d/]+)\s*(?:\(([^)]*)\))?', v)
        if m:
            meta['grado-sfida'] = m.group(1)
            dettagli = m.group(2).strip() if m.group(2) else None
            if dettagli:
                meta['grado-sfida-dettagli'] = dettagli
                # i dettagli hanno forma "PE <punti>; BC <bonus>".
                # Il blocco PE può contenere virgole (es. "5.900, o 7.200
                # nella tana"), quindi separiamo su "; BC" o "BC".
                m_pe = re.search(r'PE\s+(.+?)(?:\s*;?\s*BC\s+([+\-]?\d+))?\s*$',
                                 dettagli)
                if m_pe:
                    pe = m_pe.group(1).strip().rstrip(';').strip()
                    if pe:
                        meta['punti-esperienza'] = pe
                    if m_pe.group(2):
                        meta['bonus-competenza'] = m_pe.group(2).strip()
                else:
                    # fallback: cerca BC ovunque
                    m_bc = re.search(r'BC\s+([+\-]?\d+)', dettagli)
                    if m_bc:
                        meta['bonus-competenza'] = m_bc.group(1).strip()
        else:
            # grado sfida non numerico delle schede-modello ("nessuno (PE 0;
            # BC uguale a quello dell'evocatore)"): solo la parola iniziale e
            # i dettagli tra parentesi; il testo che segue è di un'altra
            # voce (Avatar della morte: la descrizione del Mazzo delle
            # meraviglie finiva nel grado sfida)
            m = re.match(r'(\S+)\s*(?:\(([^)]*)\))?', v)
            meta['grado-sfida'] = m.group(1) if m else v
            if m and m.group(2):
                meta['grado-sfida-dettagli'] = m.group(2).strip()
    return meta


def _parse_corpo_mostro_font(doc, pag_inizio_1b, pag_fine_1b, nome):
    """
    Estrae le sezioni del corpo del mostro (Tratti/Azioni/Azioni bonus/
    Reazioni/Azioni leggendarie) usando i font:
      - GillSans dimensione ~12 = header di sezione
      - Optima-BoldItalic = nome di una voce
      - resto = testo della voce
    Comincia dopo il nome del mostro e si ferma alla riga-tipo del mostro
    successivo. Restituisce dict sezione -> lista {nome, testo}.
    """
    sezioni = {}
    sez_corrente = None
    nome_voce = None
    buffer = []
    iniziato = False

    def flush_voce():
        if sez_corrente and (nome_voce or buffer):
            t = re.sub(r'\xad', '', _testo_pulito(buffer))
            # rimuovi il footer di pagina "<numero> System Reference Document
            # 5.2.1" che cade in mezzo alle descrizioni a fine pagina
            t = re.sub(r'\s*\d{1,4}\s+System Reference Document[\d. ]*',
                       ' ', t)
            t = re.sub(r'\s*System Reference Document[\d. ]*', ' ', t)
            t = re.sub(r'\s{2,}', ' ', t).strip()
            nv = nome_voce
            if nv:
                # rimuovi duplicazione consecutiva ("Trafiggere Trafiggere")
                mdup = re.match(r'^(.+?)\s+\1$', nv)
                if mdup:
                    nv = mdup.group(1)
            sezioni.setdefault(sez_corrente, []).append(
                {'nome': nv, 'testo': t})

    primo_token_nome = nome.split()[0] if nome else None

    for p in range(pag_inizio_1b - 1, min(pag_fine_1b, len(doc))):
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        for rect in (fitz.Rect(0, 0, sep - _GUTTER, h),
                     fitz.Rect(sep + _GUTTER, 0, w, h)):
            d = page.get_text("dict", clip=rect)
            for b in d['blocks']:
                for l in b.get('lines', []):
                    # gli span di soli spazi non servono a riconoscere nomi e
                    # sezioni, ma separano le parole: il testo delle voci si
                    # ricompone da tutti gli span (vedi testo_da)
                    tutti = l['spans']
                    spans = [s for s in tutti if s['text'].strip()]
                    if not spans:
                        continue
                    riga = _normalizza_testo_mupdf(
                        ''.join(s['text'] for s in spans)).strip()

                    def testo_da(k):
                        """Testo della riga dallo span k (degli span non
                        vuoti) in poi, con gli spazi originali."""
                        if k >= len(spans):
                            return ''
                        inizio = next(i for i, s in enumerate(tutti) if s is spans[k])
                        return ''.join(s['text'] for s in tutti[inizio:])

                    # salta il footer di pagina ("<n> System Reference
                    # Document 5.2.1") che compare a fondo colonna
                    if re.match(r'^\d{0,4}\s*System Reference Document', riga) \
                            or re.match(r'^\d{1,4}\s+System Reference', riga):
                        continue
                    # salta il numero di pagina isolato che compare nel margine
                    # inferiore (è uno span separato dal footer "System
                    # Reference Document", sulla stessa baseline)
                    y_riga = spans[0]['bbox'][1]
                    if re.fullmatch(r'\d{1,4}', riga) and y_riga > h - 60:
                        continue
                    # avvio: SOLO sul vero titolo del mostro (sz>=15 GillSans-
                    # SemiBold) il cui testo COINCIDE col nome del mostro. Non
                    # basta il primo token, perché mostri della stessa famiglia
                    # condividono il primo token (es. "Diavolo barbuto" e
                    # "Diavolo cornuto" iniziano entrambi con "Diavolo").
                    if not iniziato:
                        e_titolo = (
                            nome and riga == nome and
                            any('GillSans' in s['font'] and s['size'] >= 14
                                for s in spans))
                        if e_titolo:
                            iniziato = True
                        continue

                    # stop: nuova scheda mostro. Ci fermiamo sia sulla riga-
                    # tipo del mostro successivo, sia su un TITOLO sz>=15 il
                    # cui testo è DIVERSO dal nome del mostro corrente (gestisce
                    # due schede sulla stessa pagina/colonna, anche della stessa
                    # famiglia come "Diavolo barbuto" → "Diavolo cornuto").
                    if sez_corrente is not None:
                        e_altro_titolo = (
                            any('GillSans' in s['font'] and
                                round(s['size']) >= 15 for s in spans) and
                            riga != nome and len(riga) < 45 and
                            not riga.startswith(('CA', 'PF', 'GS',
                                                 'Velocità', 'Iniziativa')))
                        if (RE_RIGA_TIPO.match(riga) or
                                RE_RIGA_TIPO_INV.match(riga) or
                                RE_RIGA_TIPO_SCIAME.match(riga) or
                                e_altro_titolo):
                            flush_voce()
                            return sezioni

                    # header di sezione (GillSans ~12)
                    is_header = (riga in _SEZIONI_MOSTRO and
                                 any('GillSans' in s['font'] and
                                     s['size'] >= 11 for s in spans))
                    if is_header or riga in _SEZIONI_MOSTRO:
                        flush_voce()
                        sez_corrente = riga
                        nome_voce = None
                        buffer = []
                        continue

                    if sez_corrente is None:
                        continue

                    # run iniziale di span bold-italic = nome voce.
                    # I nomi-tratto sono di norma in *-BoldItalic, ma alcuni
                    # sotto-tratti (es. "Acqua corrente." sotto le debolezze
                    # del vampiro) usano *-Bold semplice: li accettiamo solo se
                    # il run in grassetto termina con un punto (pattern
                    # "Nome. Testo"), per non confondere grassetti a metà frase.
                    heading = ''
                    k = 0
                    while k < len(spans) and \
                            'BoldItalic' in spans[k]['font']:
                        heading += spans[k]['text']
                        k += 1
                    if not heading.strip():
                        # prova con run in *-Bold che termina con punto
                        kk = 0
                        h2 = ''
                        while kk < len(spans) and \
                                'Bold' in spans[kk]['font'] and \
                                'BoldItalic' not in spans[kk]['font']:
                            h2 += spans[kk]['text']
                            kk += 1
                        if h2.strip().endswith('.') and kk < len(spans):
                            heading = h2
                            k = kk
                    # la punteggiatura che chiude il nome può avere un altro
                    # font (es. "Artiglio" in BoldItalic e "." in Bold): fa
                    # parte del nome, non del testo della voce
                    if heading.strip():
                        while k < len(spans) and \
                                re.fullmatch(r'\s*[.:]\s*', spans[k]['text']):
                            heading += spans[k]['text']
                            k += 1
                    resto = testo_da(k)
                    # ...oppure stare in testa allo span del testo
                    # ("Assorbimento del fulmine" + ". Ogni volta che...")
                    if heading.strip():
                        resto = re.sub(r'^\s*[.:]\s+', '', resto)

                    if heading.strip():
                        heading_norm = _normalizza_testo_mupdf(heading).strip()
                        # se il run in grassetto ha inglobato anche il corpo
                        # (es. "Multiattacco. Il triceratopo effettua...") che
                        # è tutto in BoldItalic, spezza al primo punto: la
                        # parte prima è il nome, il resto va nel corpo.
                        mcap = re.match(r'^(.{2,45}?[.])\s+(\S.*)$',
                                        heading_norm)
                        if mcap and mcap.group(1).count('.') == 1:
                            resto = (mcap.group(2) + ' ' + resto).strip()
                            heading_norm = mcap.group(1)
                        # Continuazione di un nome-voce spezzato su più righe:
                        # il nome precedente non aveva ancora corpo e non
                        # terminava con parentesi chiusa o punto.
                        if (nome_voce is not None and not buffer and
                                not nome_voce.endswith((')', '.'))):
                            nome_voce = (nome_voce + ' ' +
                                         heading_norm.rstrip('.')).strip()
                            buffer = [resto] if resto.strip() else []
                            continue
                        flush_voce()
                        nome_voce = heading_norm.rstrip('.').strip()
                        buffer = [resto] if resto.strip() else []
                    else:
                        buffer.append(_normalizza_testo_mupdf(testo_da(0)).strip())

    flush_voce()
    return sezioni


def _parse_blocchi_azioni(righe):
    """
    Divide le righe (dopo la griglia caratteristiche) nelle sezioni:
    Tratti, Azioni, Azioni bonus, Reazioni, Azioni leggendarie.
    Ogni sezione è una lista di voci {nome, testo} dove il nome è il
    testo in grassetto prima del primo punto (es: "Anfibio.").
    """
    sezioni = {}
    corrente = None
    buffer = []

    def flush():
        if corrente and buffer:
            sezioni[corrente] = _voci_da_paragrafo(_testo_pulito(buffer))

    for r in righe:
        rs = r.strip()
        if rs in _SEZIONI_MOSTRO:
            flush()
            corrente = rs
            buffer = []
        elif corrente is None:
            # Testo prima di qualsiasi header → tratti impliciti
            corrente = 'Tratti'
            buffer = [r]
        else:
            buffer.append(r)
    flush()
    return sezioni


def _voci_da_paragrafo(testo):
    """
    Divide un paragrafo in voci. Ogni voce inizia con un nome seguito
    da punto: "Nome capacità. Testo...". Euristica: maiuscola iniziale
    + parole brevi + primo punto entro ~60 char.
    """
    voci = []
    # Pattern: "Nome (eventuale parentesi). " all'inizio di una voce.
    # Il nome può contenere "(2/giorno)" ecc.
    pat = re.compile(
        r'([A-ZÀÈÉÌÒÙ][^.]{0,70}?(?:\([^)]*\))?)\.\s+(?=[A-ZÀÈÉÌÒÙ])'
    )
    # Approccio: trova gli "inizi voce" come posizioni dei nomi.
    indices = []
    for m in re.finditer(
        r'(?:^|(?<=[.)]\s))'
        r'([A-ZÀÈÉÌÒÙ][A-Za-zàèéìòùÀÈÉÌÒÙ\' ]{1,45}?'
        r'(?:\s*\([^)]*\))?)\.\s',
        testo,
    ):
        nome = m.group(1).strip()
        # Le parole si contano sul nome senza la parentesi finale: "Passo
        # fatato (solo folletto; ricarica dopo un riposo lungo)" è un nome di
        # 2 parole, non di 9 (prima veniva scartato, e la prima frase del
        # corpo diventava il nome al suo posto).
        nome_base = re.sub(r'\s*\([^)]*\)$', '', nome)
        # Un candidato che inizia esattamente dove finisce il nome
        # precedente è la prima frase del corpo di quella voce, non un nuovo
        # nome: ogni voce deve avere un corpo non vuoto.
        if indices and m.start(1) <= indices[-1][1]:
            continue
        # Scarta se "nome" contiene troppe parole o sembra una frase
        if len(nome_base.split()) <= 7 and not re.search(
            r'\b(il|lo|la|le|gli|un|una|che|di|del|e|o)\b\s*$',
            nome_base, re.IGNORECASE,
        ):
            indices.append((m.start(1), m.end(), nome))

    if not indices:
        return [{'nome': None, 'testo': testo}] if testo else []

    voci = []
    for k, (start, end_nome, nome) in enumerate(indices):
        fine = indices[k + 1][0] if k + 1 < len(indices) else len(testo)
        corpo = testo[end_nome:fine].strip()
        voci.append({'nome': nome, 'testo': corpo})
    # Testo iniziale prima della prima voce (descrizione generica)
    pre = testo[:indices[0][0]].strip()
    if pre:
        voci.insert(0, {'nome': None, 'testo': pre})
    return voci


def _nome_mostro_da_titolo(doc, pagina_1b, riga_tipo_testo, occorrenza=0):
    """
    Trova il nome del mostro come il titolo sz15 (GillSans-SemiBold)
    immediatamente sopra la riga-tipo, nella stessa colonna. `occorrenza`
    indica quale occorrenza della riga-tipo considerare sulla pagina (0 =
    prima), necessario quando più schede hanno la STESSA riga-tipo (es. i tre
    goblin "Folletto Piccolo (goblinoide), ...").
    """
    p = pagina_1b - 1
    if p < 0 or p >= len(doc):
        return None
    page = doc[p]
    frase = riga_tipo_testo[:30]
    # raccogli TUTTE le occorrenze della riga-tipo (con bbox)
    occ = []
    for b in page.get_text('dict')['blocks']:
        for l in b.get('lines', []):
            testo_l = ''.join(s['text'] for s in l['spans']).strip()
            if testo_l.startswith(frase):
                occ.append((l['spans'][0]['bbox'][0], l['spans'][0]['bbox'][1]))
    if not occ:
        return None
    # ordina per (colonna x, poi y) per un ordine di lettura stabile
    occ.sort(key=lambda c: (round(c[0] / 50), c[1]))
    idx = min(occorrenza, len(occ) - 1)
    x_tipo, y_tipo = occ[idx]
    # cerca le RIGHE-titolo sz15 GillSans-SemiBold sopra la riga-tipo, stessa
    # colonna. Si raccoglie per riga intera (unendo gli span) perché un titolo
    # come "Melma grigia" può essere spezzato in più span sulla stessa riga.
    candidati = []
    for b in page.get_text('dict')['blocks']:
        for l in b.get('lines', []):
            span_tit = [s for s in l['spans']
                        if s['text'].strip() and round(s['size']) == 15 and
                        'GillSans-SemiBold' in s['font']]
            if not span_tit:
                continue
            y = span_tit[0]['bbox'][1]
            x = span_tit[0]['bbox'][0]
            if y < y_tipo and abs(x - x_tipo) < 60:
                # ricostruisci il titolo inserendo uno spazio tra span quando
                # c'è un gap orizzontale (gli span di "Melma grigia" sono
                # separati ma get_text li concatena senza spazio)
                testo_tit = ''
                prev_x1 = None
                for s in span_tit:
                    txt = s['text']
                    x0 = s['bbox'][0]
                    if (prev_x1 is not None and x0 - prev_x1 > 1 and
                            testo_tit and not testo_tit.endswith(' ') and
                            not txt.startswith(' ')):
                        testo_tit += ' '
                    testo_tit += txt
                    prev_x1 = s['bbox'][2]
                testo_tit = re.sub(r'\s{2,}', ' ', testo_tit).strip()
                if testo_tit:
                    candidati.append((y, testo_tit))
    if not candidati:
        return None
    candidati.sort(key=lambda c: c[0])
    return candidati[-1][1]


def _titolo_sezione_mostro(doc, pagina_1b, nome_mostro, riga_tipo_testo):
    """
    Regola 2 per il sotto-tipo: cerca un TITOLO DI SEZIONE (font GillSans-
    SemiBold con dimensione maggiore di quella dei nomi-mostro, sz>=17) che
    precede verticalmente il nome del mostro nella stessa colonna. Se esiste
    ed è diverso dal nome del mostro, è il sotto-tipo (es. "Banditi" sopra
    "Bandito"/"Capo dei banditi"). Restituisce il titolo o None.
    """
    p = pagina_1b - 1
    if p < 0 or p >= len(doc):
        return None
    page = doc[p]
    frase = riga_tipo_testo[:30]
    # posizione della riga-tipo (per delimitare la ricerca verso l'alto)
    y_tipo = None
    x_tipo = None
    for b in page.get_text('dict')['blocks']:
        for l in b.get('lines', []):
            testo_l = ''.join(s['text'] for s in l['spans']).strip()
            if testo_l.startswith(frase):
                y_tipo = l['spans'][0]['bbox'][1]
                x_tipo = l['spans'][0]['bbox'][0]
                break
        if y_tipo is not None:
            break
    if y_tipo is None:
        return None
    # cerca titoli sz>=17 sopra la riga-tipo, stessa colonna
    candidati = []
    for b in page.get_text('dict')['blocks']:
        for l in b.get('lines', []):
            span_tit = [s for s in l['spans']
                        if s['text'].strip() and round(s['size']) >= 17 and
                        'GillSans-SemiBold' in s['font']]
            if not span_tit:
                continue
            y = span_tit[0]['bbox'][1]
            x = span_tit[0]['bbox'][0]
            if y < y_tipo and abs(x - x_tipo) < 60:
                testo_tit = ''.join(s['text'] for s in span_tit)
                testo_tit = re.sub(r'\s{2,}', ' ', testo_tit).strip()
                if testo_tit:
                    candidati.append((y, testo_tit))
    if not candidati:
        return None
    candidati.sort(key=lambda c: c[0])
    titolo = candidati[-1][1]
    # il titolo-sezione vale come sotto-tipo solo se differisce dal nome
    if titolo.strip().lower() == (nome_mostro or '').strip().lower():
        return None
    return titolo


def parse_mostri(pdf_path, debug=False):
    """Estrae tutte le schede dei mostri dal SRD."""
    print("=== MOSTRI ===")
    doc = fitz.open(pdf_path)
    pag_inizio = trova_pagina_marker(pdf_path, "Mostri A–Z")
    if pag_inizio is None:
        pag_inizio = trova_pagina_marker(pdf_path, "Mostri A-Z") or 293
    pag_fine = len(doc) - 1
    print(f"  Sezione mostri: pagine {pag_inizio+1} → {pag_fine+1}")

    flusso = _flusso_righe(doc, pag_inizio, pag_fine)
    doc2 = doc   # riuso per il parsing coordinate

    risultati = []
    occ_tipo_pagina = {}
    n = len(flusso)
    i = 0
    # Trova gli indici di inizio scheda: riga "Tipo Taglia, allin"
    while i < n:
        r = flusso[i]['testo'].strip()
        m = RE_RIGA_TIPO.match(r) or RE_RIGA_TIPO_INV.match(r)
        m_sciame = None if m else RE_RIGA_TIPO_SCIAME.match(r)
        if not m and not m_sciame:
            i += 1
            continue
        # Riga-tipo che va a capo dentro una parentesi (es. "Celestiale
        # Grande, folletto o immondo (a scelta" + "dell'incantatore),
        # neutrale" della Cavalcatura ultraterrena): senza la riga successiva
        # l'allineamento si perde. r_titolo resta la riga originale, usata per
        # ritrovare il titolo del mostro sulla pagina.
        r_titolo = r
        salto = 0
        if r.count('(') > r.count(')') and i + 1 < n:
            r = r + ' ' + flusso[i + 1]['testo'].strip()
            m = RE_RIGA_TIPO.match(r) or RE_RIGA_TIPO_INV.match(r)
            m_sciame = None if m else RE_RIGA_TIPO_SCIAME.match(r)
            salto = 1

        pagina = flusso[i]['pagina']
        # Tipo / taglia / allineamento / sotto-tipo
        sotto_tipo = None
        componenti_sciame = None
        if m_sciame:
            tipo_cr = 'Sciame'
            taglia = m_sciame.group(1)
            # "di non morti Minuscoli" → componenti; l'allineamento è group(3).
            # I componenti portano il vero tipo di creatura (bestie, non
            # morti): lo sciame è un descrittore, non un tipo a sé.
            componenti_sciame = m_sciame.group(2).strip()
            allin = m_sciame.group(3).strip(' ,')
        elif RE_RIGA_TIPO.match(r):
            tipo_cr = m.group(1)
            taglia = m.group(2)
            # Regola 1 (precedenza): testo tra parentesi nella riga-tipo =
            # sotto-tipo (es. "Immondo Grande (diavolo), ..." → "diavolo").
            if m.group(3):
                sotto_tipo = m.group(3).strip()
            allin = m.group(4).strip(' ,')
        else:
            taglia = m.group(1)
            tipo_cr = m.group(2)
            if m.group(3):
                sotto_tipo = m.group(3).strip()
            allin = m.group(4).strip(' ,')

        # Nome del mostro = titolo sz15 (sotto-categoria) sopra la riga-tipo.
        # Conta quante volte la stessa riga-tipo è già apparsa su questa
        # pagina (righe-tipo identiche per schede diverse, es. i goblin).
        occ_key = (pagina, r_titolo[:30])
        occ_idx = occ_tipo_pagina.get(occ_key, 0)
        occ_tipo_pagina[occ_key] = occ_idx + 1
        nome = _nome_mostro_da_titolo(doc2, pagina, r_titolo, occ_idx) or ''
        if not nome:
            for k in range(i - 1, max(0, i - 4) - 1, -1):
                cand = flusso[k]['testo'].strip()
                if cand and not RE_RIGA_TIPO.match(cand) \
                        and not RE_RIGA_TIPO_INV.match(cand) \
                        and not RE_RIGA_TIPO_SCIAME.match(cand) \
                        and 'Mostri A' not in cand:
                    nome = cand
                    break

        # Raccogli le righe della scheda fino alla prossima riga-tipo
        j = i + 1 + salto
        righe_scheda = []
        while j < n:
            rj = flusso[j]['testo'].strip()
            if RE_RIGA_TIPO.match(rj) or RE_RIGA_TIPO_INV.match(rj) or \
                    RE_RIGA_TIPO_SCIAME.match(rj):
                # potenziale inizio nuova scheda: verifica che sopra ci sia un nome
                prev = flusso[j - 1]['testo'].strip() if j > 0 else ''
                if prev and not re.match(r'^(CA|PF|GS|Velocità|Lingue|Sensi)',
                                         prev):
                    break
            righe_scheda.append(rj)
            j += 1

        # Separazione meta (prima di "Tratti"/"Azioni") vs corpo
        idx_corpo = len(righe_scheda)
        for idx_r, rr in enumerate(righe_scheda):
            if rr in _SEZIONI_MOSTRO:
                idx_corpo = idx_r
                break
        righe_meta = righe_scheda[:idx_corpo]
        righe_corpo = righe_scheda[idx_corpo:]

        meta = _parse_meta_mostro(righe_meta)
        # caratteristiche: dalle righe della scheda stessa. La ricerca per
        # coordinate guarda l'intera colonna, e dove una colonna ha due schede
        # dava alla prima i punteggi della seconda (Arpia, Chimera, ...):
        # resta solo come ripiego.
        caratteristiche = _caratteristiche_da_righe(righe_meta) \
            or _caratteristiche_su_pagine(doc2, pagina, nome)
        # corpo (tratti/azioni/...) via font: dalla pagina del mostro fino
        # alla pagina della prossima riga-tipo (inclusa, per schede a cavallo)
        pag_fine_mostro = flusso[j]['pagina'] if j < n else pagina + 1
        sezioni = _parse_corpo_mostro_font(doc2, pagina, pag_fine_mostro, nome)
        if not sezioni:   # fallback all'euristica testuale
            sezioni = _parse_blocchi_azioni(righe_corpo)

        # Azioni leggendarie: ristruttura in {descrizione, azioni}.
        # La prima voce (senza nome) è il testo introduttivo in corsivo;
        # le successive sono le azioni vere e proprie.
        azioni_legg = sezioni.get('Azioni leggendarie')
        azioni_legg_obj = None
        if azioni_legg:
            descr = None
            azioni_vere = []
            for v in azioni_legg:
                if v.get('nome') is None and descr is None:
                    descr = v.get('testo', '')
                elif v.get('nome'):
                    azioni_vere.append(v)
            azioni_legg_obj = {}
            if descr:
                azioni_legg_obj['descrizione'] = descr
            if azioni_vere:
                azioni_legg_obj['azioni'] = azioni_vere
            if not azioni_legg_obj:
                azioni_legg_obj = None

        # Regola 2 (se la Regola 1 non ha trovato parentesi): un titolo di
        # sezione (font grande, sz>=17) che precede il nome e differisce da
        # esso indica il sotto-tipo (es. "Banditi" sopra "Bandito").
        if not sotto_tipo and nome:
            titolo_sez = _titolo_sezione_mostro(doc2, pagina, nome, r_titolo)
            if titolo_sez:
                sotto_tipo = titolo_sez

        mostro = {
            'tipo': 'mostri',
            'nome': nome,
            'pagina': pagina,
            'tipo-creatura': tipo_cr.capitalize(),
            'componenti-sciame': componenti_sciame,
            'taglia': taglia[:1].upper() + taglia[1:],
            'sotto-tipo': sotto_tipo,
            'allineamento': allin or None,
            **meta,
            'caratteristiche': caratteristiche or None,
            'tratti': sezioni.get('Tratti'),
            'azioni': sezioni.get('Azioni'),
            'azioni-bonus': sezioni.get('Azioni bonus'),
            'reazioni': sezioni.get('Reazioni'),
            'azioni-leggendarie': azioni_legg_obj,
            'documentazione-di-riferimento': 'DND 2024',
        }
        mostro = {k: v for k, v in mostro.items() if v is not None}
        # Per gli statblock INCORPORATI negli oggetti (Avatar della morte,
        # Mosca gigante) il corpo può sconfinare nel testo degli oggetti
        # vicini: tronchiamo azioni/tratti alla prima voce che sembra un
        # effetto di oggetto magico (nome con rarità tra parentesi o voce
        # chiaramente non-mostro).
        if nome in ('Avatar della morte', 'Mosca gigante'):
            def _pulisci(voci):
                if not voci:
                    return voci
                out = []
                for v in voci:
                    nm = (v.get('nome') or '')
                    if re.search(r'\((?:comune|non comune|rara|molto rara|'
                                 r'leggendaria|rarità variabile)\)', nm,
                                 re.IGNORECASE) or \
                            nm.startswith('Copiare una pergamena'):
                        break
                    out.append(v)
                return out or None
            for campo in ('azioni', 'tratti', 'azioni-bonus', 'reazioni'):
                if campo in mostro:
                    pulito = _pulisci(mostro[campo])
                    if pulito:
                        mostro[campo] = pulito
                    else:
                        mostro.pop(campo, None)
        if nome:
            risultati.append(mostro)
            if debug:
                print(f"  [OK] {nome} | {tipo_cr} {taglia} | "
                      f"CA {meta.get('classe-armatura')} "
                      f"PF {meta.get('punti-ferita')} GS {meta.get('grado-sfida')}")
        i = j

    # Statblock di mostri INCORPORATI nella sezione oggetti magici, parsati
    # con confini stretti per evitare bleed (es. "Avatar della morte" del
    # Mazzo delle meraviglie, "Mosca gigante" della Statuina).
    embedded = [
        ('Avatar della morte', 269, 'Medaglione dei pensieri'),
        ('Mosca gigante', 282, 'Stallone di ossidiana'),
    ]
    for nome_emb, pag_emb, stop_emb in embedded:
        try:
            mob = _parse_statblock_embedded_mostro(
                doc2, pag_emb, nome_emb, stop_emb)
            if mob:
                risultati.append(mob)
        except Exception:
            pass

    doc.close()
    # Deduplica
    visti, uniche = set(), []
    for x in risultati:
        k = x['nome'].lower()
        if k not in visti:
            visti.add(k)
            uniche.append(x)
    print(f"  Mostri trovati: {len(uniche)}")
    return uniche


def _parse_statblock_embedded_mostro(doc, pagina_1b, nome, nome_stop):
    """
    Parsa uno statblock di mostro INCORPORATO nella descrizione di un oggetto
    magico (es. "Avatar della morte", "Mosca gigante"), col modello-dati
    completo dei mostri. Il corpo (tratti/azioni) è delimitato da `nome_stop`
    (il testo che segue lo statblock, tipicamente il prossimo oggetto) per
    evitare bleed. Restituisce un dict-mostro o None.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    # flusso ristretto: dalla pagina dello statblock alla successiva
    flusso = _flusso_righe(doc, p0, min(p0 + 1, len(doc) - 1))
    # individua la riga-tipo subito dopo il nome
    i_tipo = None
    for k, r in enumerate(flusso):
        if r['testo'].strip() == nome and k + 1 < len(flusso):
            t_next = flusso[k + 1]['testo'].strip()
            if RE_RIGA_TIPO.match(t_next) or RE_RIGA_TIPO_INV.match(t_next):
                i_tipo = k + 1
                break
    if i_tipo is None:
        return None
    riga_tipo = flusso[i_tipo]['testo'].strip()
    m = RE_RIGA_TIPO.match(riga_tipo) or RE_RIGA_TIPO_INV.match(riga_tipo)
    sotto_tipo = None
    if RE_RIGA_TIPO.match(riga_tipo):
        tipo_cr, taglia = m.group(1), m.group(2)
        if m.group(3):
            sotto_tipo = m.group(3).strip()
        allin = m.group(4).strip(' ,')
    else:
        taglia, tipo_cr = m.group(1), m.group(2)
        if m.group(3):
            sotto_tipo = m.group(3).strip()
        allin = m.group(4).strip(' ,')
    pagina = flusso[i_tipo]['pagina']

    # raccogli le righe-scheda fino a nome_stop o fine flusso
    righe_scheda = []
    j = i_tipo + 1
    while j < len(flusso):
        rj = flusso[j]['testo'].strip()
        if nome_stop and rj.startswith(nome_stop):
            break
        righe_scheda.append(rj)
        j += 1

    idx_corpo = len(righe_scheda)
    for idx_r, rr in enumerate(righe_scheda):
        if rr in _SEZIONI_MOSTRO:
            idx_corpo = idx_r
            break
    righe_meta = righe_scheda[:idx_corpo]
    meta = _parse_meta_mostro(righe_meta)
    caratteristiche = _caratteristiche_da_righe(righe_meta) \
        or _caratteristiche_su_pagine(doc, pagina, nome)
    # corpo via font, bounded alla pagina dello statblock e fermato a nome_stop
    sezioni = _parse_corpo_mostro_font(doc, pagina, pagina, nome)
    if not sezioni:
        sezioni = _parse_blocchi_azioni(righe_scheda[idx_corpo:])

    # tronca tratti/azioni a nome_stop (rimuovi il bleed degli oggetti vicini)
    def _taglia(voci):
        if not voci:
            return None
        out = []
        for v in voci:
            testo = v.get('testo') or ''
            nm = v.get('nome') or ''
            # se il nome-stop appare nel testo, tronca lì
            if nome_stop and nome_stop in testo:
                v = dict(v)
                v['testo'] = testo.split(nome_stop)[0].strip()
            # ferma se l'azione è chiaramente un oggetto magico
            if re.search(r'\((?:comune|non comune|rara|molto rara|'
                         r'leggendaria|rarità variabile)\)', nm, re.IGNORECASE):
                break
            out.append(v)
            if nome_stop and nome_stop in testo:
                break
        return out or None

    azioni = _taglia(sezioni.get('Azioni'))
    tratti = _taglia(sezioni.get('Tratti'))

    mostro = {
        'tipo': 'mostri',
        'nome': nome,
        'pagina': pagina,
        'tipo-creatura': tipo_cr.capitalize(),
        'taglia': taglia[:1].upper() + taglia[1:],
        'sotto-tipo': sotto_tipo,
        'allineamento': allin or None,
        **meta,
        'caratteristiche': caratteristiche or None,
        'tratti': tratti,
        'azioni': azioni,
        'documentazione-di-riferimento': 'DND 2024',
    }
    return {k: v for k, v in mostro.items() if v is not None}


def _caratteristiche_da_righe(righe):
    """
    La griglia delle caratteristiche letta dalle righe di metadati della
    scheda: "For 12 +1", "+1", "Des 13 +1", ... Ogni sigla è seguita da
    punteggio, modificatore e tiro salvezza. Restituisce {} se non le trova
    tutte e sei.
    """
    testo = ' '.join(righe).replace('−', '-').replace('–', '-')
    risultato = {}
    for abbr in _CARATT:
        # il tiro salvezza può mancare del segno (Drago bianco giovane, "Int 6 -2 2": è così anche in inglese)
        m = re.search(r'\b' + abbr + r'\s+(\d+)\s+([+-]\d+)\s+([+-]?\d+)', testo)
        if not m:
            return {}
        risultato[_CARATT_FULL[abbr]] = {
            'punteggio': int(m.group(1)),
            'modificatore': m.group(2),
            'tiro-salvezza': m.group(3),
        }
    return risultato


def _caratteristiche_su_pagine(doc, pagina, nome):
    """
    Cerca la griglia caratteristiche del mostro nelle colonne della pagina
    (e della successiva, se la scheda è a cavallo). Prima prova la colonna
    che contiene sia il nome sia 'MOD'; in fallback accetta qualsiasi
    colonna con una griglia valida e il nome presente nella pagina.
    """
    candidati = []
    for p in (pagina - 1, pagina):  # pagina è 1-based
        if p < 0 or p >= len(doc):
            continue
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        nome_in_pagina = nome and nome.split()[0] in page.get_text("text")
        for rect in (fitz.Rect(0, 0, sep - _GUTTER, h),
                     fitz.Rect(sep + _GUTTER, 0, w, h)):
            testo = page.get_text("text", clip=rect)
            if 'MOD' not in testo:
                continue
            car = _parse_stat_block_caratteristiche(page, rect)
            if not car:
                continue
            nome_in_col = nome and nome.split()[0] in testo
            # priorità: nome nella stessa colonna > nome nella pagina
            priorita = 0 if nome_in_col else (1 if nome_in_pagina else 2)
            candidati.append((priorita, car))
    if candidati:
        candidati.sort(key=lambda c: c[0])
        return candidati[0][1]
    return None


# ============================================================================
# OGGETTI MAGICI
# ============================================================================

_TIPI_OGGETTO = (
    r'Anello|Armatura|Arma|Bacchetta|Bastone|Verga|Pozione|Pergamena|'
    r'Oggetto meraviglioso|Scudo|Amuleto'
)
_RARITA = (
    r'comune|non comune|rar[oa]|molto rar[oa]|leggendari[oa]|artefatto|'
    r'manufatto|rarità variabile|vari[oa]|di rarità vari[oa]|'
    r'rarità vari[oa]'
)
RE_RIGA_RARITA = re.compile(
    r'^(' + _TIPI_OGGETTO + r')\s*(?:\(([^)]*)\))?\s*,\s*'
    r'(' + _RARITA + r')\s*'
    r'(\(([^)]*)\))?'
    # tollera code di rarità multiple in entrambi i generi:
    # "(+1), rara (+2) o molto rara (+3)" / "molto raro" / "leggendaria"
    r'(?:\s*,?\s*(?:o\s+)?'
    r'(?:comune|non comune|rar[oa]|molto rar[oa]|leggendari[oa])'
    r'\s*(?:\([^)]*\))?)*'
    r'\s*$',
    re.IGNORECASE,
)


def _estrai_effetti_oggetto(doc, pagina_1b, nome_oggetto, nome_successivo=None,
                            pagina_fine_1b=None):
    """
    pagina_fine_1b: ultima pagina della sezione degli oggetti; l'ultimo oggetto
    non ha un successivo che fermi la lettura e senza questo limite assorbe
    le voci in grassetto del capitolo seguente.
    Estrae gli "effetti" nominati dalla descrizione di un oggetto magico. Ogni
    effetto ha un nome in grassetto corsivo (Cambria-BoldItalic, sz~10) che
    termina con un punto, seguito dal testo dell'effetto fino al nome
    successivo. Restituisce una lista [{nome, testo}] o [] se non ne trova.
    Legge per font nell'ordine di lettura, dentro le colonne, a partire dal
    nome dell'oggetto fino al prossimo oggetto.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return []
    effetti = []
    nome_corr = None
    buf = []
    iniziato = False
    finito = [False]
    saltata_rarita_propria = [False]

    def _giunta_buf(parti):
        # unisce le righe gestendo la sillabazione: se una riga termina con un
        # soft-hyphen (\xad) o con un trattino, la parola prosegue sulla riga
        # successiva e va unita SENZA spazio.
        out = ''
        for k, parte in enumerate(parti):
            if not out:
                out = parte
                continue
            if out.endswith('\xad') or out.endswith('­'):
                out = out.rstrip('\xad­') + parte.lstrip()
            elif out.endswith('-') and parte[:1].islower():
                out = out[:-1] + parte.lstrip()
            else:
                out += ' ' + parte
        return out

    def chiudi():
        if nome_corr:
            testo = _giunta_buf(buf)
            testo = re.sub(r'\xad', '', testo)
            testo = re.sub(r'\s*\d{1,4}\s+System Reference Document[\d. ]*',
                           ' ', testo)
            testo = re.sub(r'\s*System Reference Document[\d. ]*', ' ', testo)
            testo = re.sub(r'\s{2,}', ' ', testo).strip()
            effetti.append({'nome': nome_corr.rstrip('.').strip(),
                            'testo': testo})

    for p in range(p0, min(p0 + 3, len(doc), pagina_fine_1b or len(doc))):
        if finito[0]:
            break
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        for rect in (fitz.Rect(0, 0, sep - 6, h),
                     fitz.Rect(sep + 6, 0, w, h)):
            d = page.get_text("dict", clip=rect)
            # raccogli tutte le righe con la loro y, poi ordina per leggere
            # nell'ordine verticale corretto (i blocchi non sono garantiti in
            # ordine di lettura)
            righe_ord = []
            for b in d['blocks']:
                for l in b.get('lines', []):
                    spans = [s for s in l['spans'] if s['text'].strip()]
                    if spans:
                        y = min(s['bbox'][1] for s in spans)
                        righe_ord.append((y, spans))
            righe_ord.sort(key=lambda r: r[0])
            for _y, spans in righe_ord:
                riga_txt = _normalizza_testo_mupdf(
                    ''.join(s['text'] for s in spans)).strip()
                # avvio quando incontriamo il nome dell'oggetto
                if not iniziato:
                    if riga_txt.startswith(nome_oggetto):
                        iniziato = True
                    continue
                # STOP PRIORITARIO: nome del prossimo oggetto esplicito
                if nome_successivo and \
                        riga_txt.startswith(nome_successivo):
                    finito[0] = True
                    break
                e_rarita = bool(
                    RE_RIGA_RARITA.match(riga_txt) or
                    re.match(r'^(' + _TIPI_OGGETTO +
                             r')\b.*,\s*(?:' + _RARITA + r')',
                             riga_txt, re.IGNORECASE))
                # la prima riga-rarità dopo il nome è quella DELL'oggetto
                # stesso: la saltiamo senza fermarci
                if e_rarita and not saltata_rarita_propria[0]:
                    saltata_rarita_propria[0] = True
                    continue
                # una successiva riga-rarità = inizio di un altro oggetto
                if e_rarita:
                    finito[0] = True
                    break
                # stop alle intestazioni di tabella (le tabelle non sono
                # effetti): "Piano", "Incantesimo"+"Costo", dadi, "Leva"...
                # Un dado apre una tabella solo se è da solo sulla riga o
                # seguito da un'intestazione ("1d100 Effetto"): una riga di
                # prosa che va a capo su un dado ("il bastone recupera" /
                # "1d12 + 1 cariche.") prosegue l'effetto, e prima lo troncava.
                if re.match(r'^(1d\d+(?:$|\s+[A-ZÀ-Ý])|Piano\b|Leva\b|Carta\b|Illusione\b|'
                            r'Incantesimo$|Costo in)', riga_txt) or \
                        riga_txt in ('Su', 'Giù', 'Piano Esterno'):
                    chiudi()
                    nome_corr = None
                    buf = []
                    continue
                # cerca uno span-nome in grassetto corsivo che termina con
                # un punto (eventualmente unendo span Bold consecutivi)
                bold_spans = []
                rest_spans = []
                in_nome = True
                for s in spans:
                    e_bold = ('BoldItalic' in s['font'] or
                              ('Bold' in s['font'] and
                               'Cambria' in s['font']))
                    if in_nome and e_bold:
                        bold_spans.append(s['text'])
                    else:
                        in_nome = False
                        rest_spans.append(s['text'])
                nome_eff = _normalizza_testo_mupdf(
                    ''.join(bold_spans)).strip()
                # è un nome-effetto valido se: c'è uno span in grassetto a
                # inizio riga, seguito da testo in tondo. Il nome può
                # terminare con punto ("Difesa.") o senza ("Resistenza agli
                # incantesimi"). Deve essere breve e iniziare con maiuscola.
                resto = _normalizza_testo_mupdf(
                    ''.join(rest_spans)).strip()
                e_nome_valido = (
                    bool(bold_spans) and nome_eff and
                    len(nome_eff) < 45 and
                    nome_eff[0].isupper() and
                    # evita falsi positivi: il grassetto non deve essere
                    # tutta la riga (servono testo in tondo dopo) a meno che
                    # non finisca con punto
                    (resto != '' or nome_eff.endswith('.')))
                if e_nome_valido:
                    chiudi()
                    nome_corr = nome_eff
                    buf = []
                    resto = re.sub(r'^[\.\s]+', '', resto).strip()
                    if resto:
                        buf.append(resto)
                elif nome_corr:
                    buf.append(riga_txt)
                if finito[0]:
                    break
            if finito[0]:
                break
    chiudi()
    # filtra: gli "effetti" devono avere testo non vuoto; dedup per nome
    out = []
    visti = set()
    for e in effetti:
        if not e['testo']:
            continue
        chiave = e['nome'].lower()
        if chiave in visti:
            continue
        visti.add(chiave)
        out.append(e)
    return out


def _estrai_tabella_leve_apparatus(doc, pagina_1b):
    """
    Estrae la tabella "Leve dell'apparatus del granchio" (Leva | Su | Giù).
    Le colonne Su e Giù vengono lette separatamente con clip rettangolari, così
    il testo di ogni cella resta nel giusto ordine di lettura. Ogni leva (1-10)
    ha un effetto Su (colonna sinistra) e un effetto Giù (colonna destra).
    Restituisce {intestazioni, righe:[{leva, su, giù}]}.
    """
    for p in range(pagina_1b - 1, min(pagina_1b + 1, len(doc))):
        if p < 0 or p >= len(doc):
            continue
        page = doc[p]
        txt = page.get_text("text")
        if "Leve dell'apparatus del granchio" not in txt:
            continue
        w = page.get_text("words")
        # y dell'intestazione e x dei numeri-leva
        y_header = None
        for word in w:
            if word[4] == 'Leva':
                y_header = word[3]
                break
        if y_header is None:
            continue
        # individua le y dei numeri-leva (1..10) nella colonna sinistra.
        # Possono esserci "10" spuri (numeri di pagina): teniamo solo la prima
        # sequenza crescente 1,2,3,...
        leve_grezze = []
        for word in w:
            if word[1] > y_header and re.match(r'^\d{1,2}$', word[4]) and \
                    word[0] < 110:
                leve_grezze.append((float(word[1]), int(word[4])))
        leve_grezze.sort()
        leve_y = []
        atteso = 1
        for y, num in leve_grezze:
            if num == atteso:
                leve_y.append((y, num))
                atteso += 1
        if len(leve_y) < 2:
            continue
        # confine tra le colonne: l'inizio dell'intestazione "Giù". Le parole
        # si assegnano intere a una colonna in base alla loro x (un taglio
        # con rettangoli fissi spezzava le lettere a cavallo del confine).
        x_giu = next((word[0] for word in w
                      if word[4] == 'Giù' and abs(word[3] - y_header) < 3), None)
        if x_giu is None:
            continue
        x_giu -= 3

        def testo_in(sinistra, y0, y1):
            parole = [word for word in w
                      if y0 <= word[1] < y1 and word[0] >= 95 and
                      (word[0] < x_giu) == sinistra]
            # ordine di lettura: per riga (y arrotondata), poi per x
            parole.sort(key=lambda word: (round(word[1] / 3), word[0]))
            t = ' '.join(word[4] for word in parole)
            t = re.sub(r'\xad\s*', '', t)
            return re.sub(r'\s+', ' ', t).strip()

        # L'ultima leva (10) occupa una sola linea di testo; un cap stretto
        # evita di catturare il testo che segue la tabella.
        y_fondo = leve_y[-1][0] + 16

        righe = []
        for k, (y, num) in enumerate(leve_y):
            y0 = y - 2
            y1 = leve_y[k + 1][0] - 2 if k + 1 < len(leve_y) else y_fondo
            righe.append({'leva': num, 'su': testo_in(True, y0, y1),
                          'giù': testo_in(False, y0, y1)})
        if len(righe) >= 2:
            return {'intestazioni': ['leva', 'su', 'giù'], 'righe': righe}
    return None


def _estrai_tabella_dado_prosa(doc, pagina_1b, nome_oggetto=None,
                               intestazione='Effetto', nome_successivo=None):
    """
    Estrae una tabella a dado a colonna singola dove ogni esito è un blocco di
    prosa multi-riga: "1dN / <intestazione> / <range> / <testo...> / <range> /
    <testo...>". Ancorata al nome dell'oggetto. Restituisce
    {dado, intestazione, righe:[{intervallo, esito}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    base = 0
    if nome_oggetto:
        ip = testo.find(nome_oggetto)
        if ip != -1:
            base = ip
    m = re.search(r'\n(1d\d+)\n' + re.escape(intestazione) + r'\n',
                  testo[base:])
    if not m:
        return None
    dado = m.group(1)
    resto = testo[base + m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    # l'intestazione si ripete quando la tabella va a capo colonna o pagina:
    # non è testo dell'esito
    resto = re.sub(r'\n' + re.escape(dado) + r'\s*\n' + re.escape(intestazione) + r'\s*\n',
                   '\n', '\n' + resto)
    linee = [l.strip() for l in resto.split('\n')]
    RE_RANGE = re.compile(r'^(\d{1,3})(?:[–-](\d{1,3}|00))?$')
    righe = []
    cur_range = None
    buf = []

    def chiudi():
        if cur_range is not None and buf:
            esito = re.sub(r'\xad', '', ' '.join(buf))
            esito = re.sub(r'\s{2,}', ' ', esito).strip()
            righe.append({'intervallo': cur_range, 'esito': esito})

    atteso = 1
    for l in linee:
        if not l:
            continue
        mr = RE_RANGE.match(l)
        # un range valido è quello che continua la sequenza (parte da 'atteso')
        if mr and int(mr.group(1)) == atteso:
            chiudi()
            cur_range = l
            buf = []
            fine = int(mr.group(2)) if mr.group(2) else int(mr.group(1))
            if mr.group(2) == '00':
                fine = 100
            atteso = fine + 1
            continue
        # riga di chiusura tabella (prossimo titolo/effetto in grassetto)
        if cur_range is not None:
            buf.append(l)
    chiudi()
    if len(righe) >= 2:
        return {'dado': dado, 'intestazione': intestazione, 'righe': righe}
    return None


def _estrai_tabella_varianti_gigante(doc, pagina_1b, nome_oggetto,
                                     nome_successivo=None):
    """
    Estrae la tabella delle varianti per tipo di gigante (Cintura/Pozione della
    forza dei giganti): intestazioni "<Oggetto> / For. / Rarità" e righe del
    tipo "<Oggetto> (delle colline) / 21 / Rara". Restituisce
    {intestazioni, righe:[{variante, forza, rarità}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    base = testo.find(nome_oggetto)
    if base == -1:
        return None
    resto = testo[base:]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    # le righe sono: "<nome oggetto> (variante)" + valore Forza + Rarità.
    # uniamo le righe del nome che vanno a capo, poi cerchiamo le triple.
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    # ricompatta il nome+variante: una riga che inizia col nome oggetto e una
    # successiva che contiene "(...)" chiusa
    righe = []
    k = 0
    RARITA_VAL = ('comune', 'non comune', 'rara', 'molto rara', 'leggendaria',
                  'rarità variabile')
    while k < len(linee):
        l = linee[k]
        # cerca una variante tra parentesi (eventualmente su 2 righe)
        if l.startswith(nome_oggetto.split('(')[0].strip()) or \
                l.startswith(nome_oggetto[:20]):
            blocco = l
            kk = k
            # unisci le righe successive finché non si chiude una parentesi
            # (la variante "(...)" può stare sulla riga successiva al nome)
            while ('(' not in blocco or ')' not in blocco) and \
                    kk + 1 < len(linee) and \
                    (linee[kk + 1].startswith('(') or
                     ('(' in blocco and ')' not in blocco)):
                kk += 1
                blocco += ' ' + linee[kk]
            mvar = re.search(r'\(([^)]*)\)', blocco)
            if mvar and kk + 2 < len(linee):
                forza = linee[kk + 1]
                rar = linee[kk + 2]
                if re.match(r'^\d{1,2}$', forza) and \
                        rar.lower() in RARITA_VAL:
                    righe.append({
                        'variante': mvar.group(1).strip(),
                        'forza': int(forza),
                        'rarità': rar,
                    })
                    k = kk + 3
                    continue
        k += 1
    if len(righe) >= 2:
        return {'intestazioni': ['variante', 'forza', 'rarità'],
                'righe': righe}
    return None


def _estrai_tabella_incantesimo_costo(doc, pagina_1b, nome_oggetto=None,
                                      nome_successivo=None):
    """
    Estrae la tabella "Incantesimo | Costo in cariche" presente in molti
    bastoni/bacchette. Gestisce sia il layout a colonna singola sia quello a
    due coppie di colonne affiancate; l'intestazione "Costo in cariche" può
    andare a capo. La ricerca parte DOPO il nome dell'oggetto (se fornito) per
    non catturare la tabella di un oggetto vicino sulla stessa pagina.
    Restituisce {intestazioni, righe:[{incantesimo, costo}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    # ancora la ricerca al nome dell'oggetto, per non prendere la tabella di un
    # oggetto precedente sulla stessa pagina
    base = 0
    if nome_oggetto:
        ip = testo.find('\n' + nome_oggetto + '\n')
        if ip == -1:
            ip = testo.find(nome_oggetto)
        if ip != -1:
            base = ip
    # la tabella deve stare prima dell'oggetto successivo: sulla stessa pagina
    # può esserci quella di un oggetto che viene dopo (il Corno del Valhalla
    # prendeva la tabella del Cubo di forza)
    segmento = testo[base:]
    if nome_successivo:
        fine = segmento.find('\n' + nome_successivo + '\n', 1)
        if fine != -1:
            segmento = segmento[:fine]
    m = re.search(r'\nIncantesimo\nCosto in\s*\n?cariche\n', segmento)
    if not m:
        return None
    resto = testo[base + m.end():]
    # termina alla riga "Ripristinare le cariche" o al prossimo oggetto
    mfine = re.search(r'Ripristinare le cariche|Proprietà|Anatema', resto)
    if mfine:
        resto = resto[:mfine.start()]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    # rimuovi eventuale secondo header ripetuto (layout a coppie)
    resto = re.sub(r'Incantesimo\nCosto in\s*\n?cariche\n', '\n', resto)
    resto = re.sub(r'\bIncantesimo\b', '', resto)
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    # ogni voce: Nome incantesimo (1-2 righe) + costo. Il costo è di norma un
    # intero, ma a volte è testuale ("1 carica per livello ...").
    righe = []
    buf = []
    i = 0

    def _e_prosa(testo):
        # un nome-incantesimo è breve; se il "nome" contiene un punto seguito
        # da spazio e minuscola, è in realtà un EFFETTO in prosa (es. "Forma
        # arborea. Il personaggio...") e segna la fine della tabella.
        return bool(re.search(r'\.\s+[a-zàèéìòù]', testo)) or len(testo) > 60

    while i < len(linee):
        l = linee[i]
        # costo intero isolato
        if re.match(r'^\d{1,2}$', l):
            if buf:
                nome = re.sub(r'\s{2,}', ' ',
                              re.sub(r'\xad', '', ' '.join(buf))).strip()
                if nome and _e_prosa(nome):
                    break   # è un effetto: la tabella è finita
                if nome:
                    righe.append({'incantesimo': nome, 'costo': int(l)})
                buf = []
            i += 1
            continue
        # costo testuale che inizia con "<n> carica/cariche ..."
        mc = re.match(r'^(\d+)\s+caric', l)
        if mc and buf:
            nome = re.sub(r'\s{2,}', ' ',
                          re.sub(r'\xad', '', ' '.join(buf))).strip()
            if nome and _e_prosa(nome):
                break   # è un effetto in prosa, non un incantesimo
            # il costo testuale può continuare su righe seguenti finché non
            # arriva il prossimo nome-incantesimo (riga che non prosegue il
            # costo). Accumuliamo finché la riga sembra continuazione.
            costo_parti = [l]
            j = i + 1
            while j < len(linee):
                nxt = linee[j]
                if re.match(r'^\d{1,2}$', nxt) or \
                        re.match(r'^[A-ZÀ]', nxt):
                    # potrebbe essere il prossimo incantesimo o costo;
                    # interrompi se inizia con maiuscola (nuovo nome) e non è
                    # chiaramente continuazione tra parentesi
                    if nxt.startswith('(') or nxt[0].islower():
                        costo_parti.append(nxt)
                        j += 1
                        continue
                    break
                costo_parti.append(nxt)
                j += 1
            costo_txt = re.sub(r'\s{2,}', ' ',
                               re.sub(r'\xad', '', ' '.join(costo_parti))).strip()
            if nome:
                righe.append({'incantesimo': nome, 'costo': costo_txt})
            buf = []
            i = j
            continue
        buf.append(l)
        i += 1
    if len(righe) >= 2:
        return {'intestazioni': ['incantesimo', 'costo'], 'righe': righe}
    return None


def _estrai_tabella_dado_da_intestazione(doc, pagina_1b, intestazione,
                                         nome_successivo=None):
    """
    Estrae una tabella a dado individuando l'header "1dN <intestazione>"
    (l'intestazione può avere un asterisco/qualificatore). Gestisce sia il
    layout a colonna singola (intervalli sequenziali) sia quello a due colonne
    affiancate. Restituisce {dado, intestazione, righe:[{intervallo, esito}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 3, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    m = re.search(r'\n(1d\d+)\n' + re.escape(intestazione) + r'\*?\n', testo)
    if not m:
        return None
    dado = m.group(1)
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    RE_RANGE = re.compile(r'^(\d{2})(?:[–-](\d{2,3}|00))?$')
    # raccogli coppie (estremo-iniziale, intervallo, esito); salta header
    # ripetuti "1dN"/"intestazione"
    coppie = []
    k = 0
    while k + 1 < len(linee):
        l = linee[k]
        if re.match(r'^1d\d+$', l) or l.rstrip('*') == intestazione:
            k += 1
            continue
        mr = RE_RANGE.match(l)
        if mr and not RE_RANGE.match(linee[k + 1]):
            a = int(mr.group(1))
            inter = mr.group(1) + (f"–{mr.group(2)}" if mr.group(2) else '')
            coppie.append((a, inter,
                           re.sub(r'\xad', '', linee[k + 1]).strip()))
            k += 2
        else:
            if not mr:
                break
            k += 1
    if len(coppie) < 3:
        return None
    coppie.sort(key=lambda c: c[0])
    inizi = [c[0] for c in coppie]
    if inizi != sorted(set(inizi)):
        return None
    righe = [{'intervallo': inter, 'esito': val} for _, inter, val in coppie]
    return {'dado': dado, 'intestazione': intestazione, 'righe': righe}


def _estrai_tabella_mazzo(doc, pagina_1b, nome_successivo=None):
    """
    Estrae la tabella di un mazzo di carte (Mazzo delle meraviglie/illusioni):
    intestazioni "1d100 (Mazzo da N carte)" × 2 + "Carta". Ogni riga è
    [intervallo-mazzo-A] [intervallo-mazzo-B] [nome-carta], dove un intervallo
    può essere "—" se la carta non è in quel mazzo. Restituisce
    {intestazioni, righe:[{carta, <colA>, <colB>}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 3, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    # intestazione: due "1d100 (Mazzo da N carte)" seguite da "Carta"
    m = re.search(r'(1d\d+)\s*\n?\s*\(([^)]*)\)\s*\n\s*(1d\d+)\s*\n?\s*'
                  r'\(([^)]*)\)\s*\nCarta\n', testo)
    if not m:
        return None
    colA = f"{m.group(1)} ({m.group(2).strip()})"
    colB = f"{m.group(3)} ({m.group(4).strip()})"
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    RE_R = re.compile(r'^(\d{2}(?:[–-](?:\d{2,3}|00))?|—)$')
    righe = []
    k = 0
    while k + 2 < len(linee):
        a, b, nm = linee[k], linee[k + 1], linee[k + 2]
        if RE_R.match(a) and RE_R.match(b) and not RE_R.match(nm) and \
                nm[:1].isupper():
            righe.append({
                'carta': nm,
                colA: None if a == '—' else a,
                colB: None if b == '—' else b,
            })
            k += 3
        else:
            # fine tabella (testo non conforme)
            if not RE_R.match(a):
                break
            k += 1
    if len(righe) >= 3:
        return {'intestazioni': ['carta', colA, colB], 'righe': righe}
    return None


def _estrai_tabella_dado_ncol(doc, pagina_1b, nome_successivo=None):
    """
    Tabella a dado a colonna singola con N colonne-valore: ogni riga è
    "intervallo + valore1 + ... + valoreN" (es. Tappeto volante: 1d100 |
    Dimensioni | Capacità di trasporto | Velocità di volo). Le intestazioni
    possono andare a capo. Restituisce {dado, intestazioni, righe:[{intervallo,
    valori:{col:val}}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    m = re.search(r'\n(1d100|1d20|1d12|1d10|1d8|1d6|1d4)\n', testo)
    if not m:
        return None
    dado = m.group(1)
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n')]
    RE_RANGE = re.compile(r'^(\d{2})(?:[–-](\d{2,3}|00))?$')
    intest = []
    i0 = 0
    while i0 < len(linee):
        l = linee[i0]
        if not l:
            i0 += 1
            continue
        if RE_RANGE.match(l):
            break
        nome_col = l
        while i0 + 1 < len(linee) and linee[i0 + 1] and \
                linee[i0 + 1][0].islower():
            nome_col += ' ' + linee[i0 + 1]
            i0 += 1
        intest.append(nome_col.strip())
        i0 += 1
    ncol = len(intest)
    if ncol < 2:
        return None
    righe = []
    atteso = 1
    k = i0
    while k < len(linee):
        l = linee[k]
        if not l:
            k += 1
            continue
        mr = RE_RANGE.match(l)
        if not mr:
            break
        a = int(mr.group(1))
        if a != atteso:
            break
        b = int(mr.group(2)) if mr.group(2) else a
        if mr.group(2) == '00':
            b = 100
        inter = mr.group(1) + (f"–{mr.group(2)}" if mr.group(2) else '')
        valori = []
        kk = k + 1
        while kk < len(linee) and len(valori) < ncol:
            if linee[kk]:
                valori.append(re.sub(r'\xad', '', linee[kk]).strip())
            kk += 1
        if len(valori) < ncol:
            break
        righe.append({'intervallo': inter,
                      'valori': dict(zip(intest, valori))})
        atteso = b + 1
        k = kk
    if len(righe) >= 2:
        return {'dado': dado, 'intestazioni': intest, 'righe': righe}
    return None


def _estrai_statblock_embedded(doc, pagina_1b, nome_mostro,
                               nome_successivo=None):
    """
    Estrae uno statblock di mostro incorporato nella descrizione di un oggetto
    (es. "Mosca gigante" nella Statuina del potere meraviglioso), col modello-
    dati dei mostri. Restituisce None se non trova uno statblock valido.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    idx = testo.find('\n' + nome_mostro + '\n')
    if idx == -1:
        idx = testo.find(nome_mostro + '\n')
        if idx == -1:
            return None
    blocco = testo[idx:]
    if nome_successivo:
        j = blocco.find(nome_successivo, len(nome_mostro))
        if j != -1:
            blocco = blocco[:j]
    linee = [l.strip() for l in blocco.split('\n')]
    RE_TIPO = re.compile(
        r'^(Aberrazione|Bestia|Celestiale|Costrutto|Drago|Elementale|Fata|'
        r'Immondo|Gigante|Umanoide|Melma|Mostruosità|Pianta|Vegetale|'
        r'Morto vivente|Non morto)\s+'
        r'(Minuscol[ao]|Piccol[ao]|Medi[ao]|Grande|Enorme|Mastodontic[ao])'
        r'(?:\s*\(([^)]*)\))?\s*,\s*(.+)$', re.IGNORECASE)
    sb = {'nome': nome_mostro}
    trovato_tipo = False
    for l in linee:
        mt = RE_TIPO.match(l)
        if mt and not trovato_tipo:
            sb['tipo-creatura'] = mt.group(1).capitalize()
            sb['taglia'] = mt.group(2).capitalize()
            sb['allineamento'] = mt.group(4).strip()
            trovato_tipo = True
            continue
        mm = re.match(r'^CA\s+(\d+)', l)
        if mm:
            sb['classe-armatura'] = int(mm.group(1))
        mm = re.match(r'^PF\s+(\d+)\s*(?:\(([^)]*)\))?', l)
        if mm:
            sb['punti-ferita'] = int(mm.group(1))
            if mm.group(2):
                sb['punti-ferita-formula'] = mm.group(2).strip()
        mm = re.match(r'^Iniziativa\s+([+\-−]?\d+)', l)
        if mm:
            sb['iniziativa'] = mm.group(1).replace('−', '-')
        mm = re.match(r'^Velocità\s+(.+)$', l)
        if mm:
            sb['velocità'] = mm.group(1).strip()
        mm = re.match(r'^Sensi\s+(.+)$', l)
        if mm:
            sb['sensi'] = mm.group(1).strip()
        mm = re.match(r'^Lingue\s+(.+)$', l)
        if mm:
            sb['lingue'] = mm.group(1).strip()
        mm = re.match(r'^GS\s+(.+)$', l)
        if mm:
            sb['grado-sfida'] = mm.group(1).strip()
    if not trovato_tipo or 'classe-armatura' not in sb:
        return None
    caratteristiche = {}
    mappa = {'For': 'forza', 'Des': 'destrezza', 'Cos': 'costituzione',
             'Int': 'intelligenza', 'Sag': 'saggezza', 'Car': 'carisma'}
    for l in linee:
        mm = re.match(r'^(For|Des|Cos|Int|Sag|Car)\b\s*(\d+)\s*'
                      r'([+\-−]?\d+)?', l)
        if mm:
            caratteristiche[mappa[mm.group(1)]] = {
                'valore': int(mm.group(2)),
                'modificatore': (mm.group(3) or '').replace('−', '-') or None}
    if caratteristiche:
        sb['caratteristiche'] = caratteristiche
    return sb


def _estrai_tabella_dado(descrizione):
    """
    Estrae da una descrizione una tabella a dado embedded del tipo
    "<1dN> <Intestazione> <range1> <esito1> <range2> <esito2> ...".
    I range hanno forma "01–60", "61", "00", "91–00" (en dash o trattino).
    Restituisce (descrizione_senza_tabella, tabella|None) dove tabella =
    {dado, intestazione, righe:[{intervallo, esito}]}. Se non trova una
    tabella valida, restituisce (descrizione, None).
    """
    if not descrizione:
        return descrizione, None
    # individua l'inizio: un dado seguito da un'intestazione di colonna
    m = re.search(r'\b(1d100|1d20|1d12|1d10|1d8|1d6|1d4|d100|d20)\s+'
                  r'([A-ZÀ][\wàèéìòù]*(?:\s+[a-zàèéìòù][\wàèéìòù]*)?)\s+'
                  r'(?=\d{1,3}\s*[–-]?\s*\d{0,3}\b)', descrizione)
    if not m:
        return descrizione, None
    # guard anti-bleed: la tabella appartiene a questo oggetto solo se il testo
    # che PRECEDE il dado la richiama esplicitamente ("...tabella seguente").
    # Altrimenti il dado appartiene a un oggetto vicino il cui testo è colato
    # in questa descrizione.
    testo_prima = descrizione[:m.start()]
    if not re.search(r'tabella seguente|seguente tabella|tabella di seguito|'
                     r'tabella che segue|consultando la tabella|'
                     r'sulla tabella|nella tabella|tabella sottostante',
                     testo_prima, re.IGNORECASE):
        return descrizione, None
    dado = m.group(1)
    intestazione = m.group(2).strip()
    resto = descrizione[m.end():]
    # Estrai coppie (intervallo, esito). Un intervallo valido è all'inizio di
    # cella ed è del tipo "NN" o "NN–MM" con NN a due cifre (01, 02, 11–20...).
    # Per evitare di scambiare numeri nella prosa ("24 ore") per nuovi
    # intervalli, accettiamo come nuovo intervallo SOLO un numero che continua
    # la sequenza: il suo estremo iniziale deve essere = (estremo finale del
    # precedente + 1). Il primo intervallo deve iniziare con 01 o 00.
    RE_RANGE = re.compile(r'(\d{2})(?:\s*[–-]\s*(\d{2,3}|00))?')
    tokens = list(RE_RANGE.finditer(resto))
    if not tokens:
        return descrizione, None

    def estremi(mm):
        a = int(mm.group(1))
        b = int(mm.group(2)) if mm.group(2) else a
        if mm.group(2) == '00':
            b = 100
        return a, b

    righe = []
    atteso = 1
    ultimo_fine_pos = None
    prev = None
    for k, mm in enumerate(tokens):
        a, b = estremi(mm)
        # il numero deve continuare la sequenza (a == atteso); il primo deve
        # essere 1
        if a != atteso:
            continue
        if prev is not None:
            # chiudi l'esito del precedente
            esito = re.sub(r'\s{2,}', ' ',
                           resto[prev['fine']:mm.start()]).strip()
            righe[-1]['esito'] = esito
        intervallo = f"{mm.group(1)}" + (f"–{mm.group(2)}"
                                         if mm.group(2) else '')
        righe.append({'intervallo': intervallo, 'esito': ''})
        prev = {'fine': mm.end()}
        atteso = b + 1
    if prev is not None and righe:
        esito = re.sub(r'\s{2,}', ' ', resto[prev['fine']:]).strip()
        # taglia eventuale prosa successiva alla tabella (quando l'ultimo
        # intervallo arriva a 100/00 la tabella è completa)
        righe[-1]['esito'] = esito
    # validazione: almeno 2 righe e sequenza che parte da 01
    if len(righe) < 2:
        return descrizione, None
    # la tabella sostituisce la sua porzione nella descrizione
    nuova_descr = descrizione[:m.start()].strip()
    tabella = {
        'dado': dado,
        'intestazione': intestazione,
        'righe': righe,
    }
    return nuova_descr, tabella


def _estrai_tabella_nome_costo(doc, pagina_1b, titolo_tabella,
                               intestazioni, nome_successivo=None):
    """
    Estrae una tabella semplice "Nome | Valore" identificata dal suo titolo
    (es. "Facce del cubo di forza" con colonne Incantesimo | Costo in cariche).
    Le righe sono Nome (1-2 righe) seguito da un valore numerico.
    Restituisce {titolo, intestazioni, righe:[{nome, valore}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    patt = re.escape(titolo_tabella) + r'\n' + \
        r'\n'.join(re.escape(h) for h in intestazioni) + r'\n'
    m = re.search(patt, testo)
    if not m:
        return None
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n')]
    righe = []
    buf = []
    for l in linee:
        if not l:
            continue
        if re.match(r'^\d{1,3}$', l):
            if buf:
                nome = re.sub(r'\s{2,}', ' ',
                              re.sub(r'\xad', '', ' '.join(buf))).strip()
                righe.append({'nome': nome, 'valore': l})
                buf = []
            continue
        # fine tabella: una riga che è chiaramente un titolo-oggetto o rarità
        if RE_RIGA_RARITA.match(l):
            break
        buf.append(l)
    if len(righe) >= 2:
        return {'titolo': titolo_tabella,
                'intestazioni': intestazioni, 'righe': righe}
    return None


def _estrai_sottotabelle_colore(doc, pagina_1b, prefisso_titolo, colori,
                                nome_successivo=None):
    """
    Estrae più sotto-tabelle distinte per colore (es. "Borsa dei trucchi
    grigia/ruggine/marrone"), ciascuna una tabella a dado a due coppie di
    colonne (1d8 Creatura × 2). Restituisce una lista di
    {variante, dado, intestazione, righe:[{intervallo, esito}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    sottotabelle = []
    for ci, colore in enumerate(colori):
        titolo = f"{prefisso_titolo} {colore}"
        idx = testo.find(titolo)
        if idx == -1:
            continue
        # la sotto-tabella va da qui al prossimo colore (o all'oggetto succ.)
        fine = len(testo)
        for altro in colori[ci + 1:]:
            j = testo.find(f"{prefisso_titolo} {altro}", idx + len(titolo))
            if j != -1:
                fine = min(fine, j)
        if nome_successivo:
            j = testo.find(nome_successivo, idx + len(titolo))
            if j != -1:
                fine = min(fine, j)
        blocco = testo[idx + len(titolo):fine]
        # header del dado ripetuto due volte
        m = re.search(r'\n(1d\d+)\n([^\n]{2,30})\n(1d\d+)\n([^\n]{2,30})\n',
                      blocco)
        if not m:
            continue
        dado = m.group(1)
        intestazione = m.group(2).strip()
        linee = [l.strip() for l in blocco[m.end():].split('\n') if l.strip()]
        coppie = []
        k = 0
        while k + 1 < len(linee):
            if re.match(r'^\d{1,3}$', linee[k]) and \
                    not re.match(r'^\d{1,3}$', linee[k + 1]):
                coppie.append((int(linee[k]),
                               re.sub(r'\xad', '', linee[k + 1]).strip()))
                k += 2
            else:
                if not re.match(r'^\d{1,3}$', linee[k]):
                    break
                k += 1
        if len(coppie) < 2:
            continue
        coppie.sort(key=lambda c: c[0])
        righe = [{'intervallo': str(num), 'esito': val}
                 for num, val in coppie]
        sottotabelle.append({
            'variante': colore,
            'dado': dado,
            'intestazione': intestazione,
            'righe': righe,
        })
    return sottotabelle if sottotabelle else None


def _estrai_tabella_dado_coppie_range(doc, pagina_1b, nome_successivo=None):
    """
    Estrae una tabella a dado con DUE coppie di colonne affiancate dove la
    chiave è un INTERVALLO (non un singolo numero), del tipo:
      1d100  Piano Esterno  1d100  Piano Esterno
      01–05  Abisso   52–56  Gehenna
      06–10  Acheronte 57–61 Limbo
      ...
    In ordine lineare appare come: header (dado, col, dado, col), poi
    intervallo, valore, intervallo, valore, ... Ricostruisce le righe ordinate
    per estremo iniziale dell'intervallo. Restituisce {dado, intestazione,
    righe:[{intervallo, esito}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = doc[p0].get_text("text")
    m = re.search(r'\n(1d\d+)\n([^\n]{2,30})\n(1d\d+)\n([^\n]{2,30})\n', testo)
    if not m:
        return None
    dado = m.group(1)
    intestazione = m.group(2).strip()
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    RE_RANGE = re.compile(r'^(\d{2})(?:[–-](\d{2,3}|00))?$')
    coppie = []
    k = 0
    while k + 1 < len(linee):
        mr = RE_RANGE.match(linee[k])
        if mr and not RE_RANGE.match(linee[k + 1]):
            a = int(mr.group(1))
            inter = mr.group(1) + (f"–{mr.group(2)}" if mr.group(2) else '')
            coppie.append((a, inter,
                           re.sub(r'\xad', '', linee[k + 1]).strip()))
            k += 2
        else:
            if not RE_RANGE.match(linee[k]):
                break
            k += 1
    if len(coppie) < 4:
        return None
    coppie.sort(key=lambda c: c[0])
    # validazione: gli estremi iniziali devono essere strettamente crescenti
    inizi = [c[0] for c in coppie]
    if inizi != sorted(set(inizi)):
        return None
    righe = [{'intervallo': inter, 'esito': val} for _, inter, val in coppie]
    return {'dado': dado, 'intestazione': intestazione, 'righe': righe}


def _estrai_tabella_dado_multicol(doc, pagina_1b, nome_successivo=None):
    """
    Estrae una tabella a dado con una colonna-dado e DUE (o più) colonne di
    valori, righe in sequenza per numero. Esempio (Anello di resistenza):
      1d10  Tipo di danno  Gemma
      1  Acido  Perla
      2  Forza  Zaffiro
      ...
    In ordine lineare: "1d10", "<col1>", "<col2>", poi "1","Acido","Perla",
    "2","Forza","Zaffiro"... Restituisce
    {dado, intestazioni:[...], righe:[{intervallo, valori:{col:val}}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    # header: dado + 2 intestazioni di colonna (nessuna delle quali numerica
    # né un dado ripetuto)
    m = re.search(r'\n(1d100|1d20|1d12|1d10|1d8|1d6|1d4)\n'
                  r'([^\n\d]{2,30})\n([^\n\d]{2,30})\n', testo)
    if not m:
        return None
    dado = m.group(1)
    col1 = m.group(2).strip()
    col2 = m.group(3).strip()
    # evita di confondere con la tabella a coppie (dado ripetuto)
    if re.match(r'1d\d+', col1) or re.match(r'1d\d+', col2):
        return None
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    righe = []
    atteso = 1
    k = 0
    while k + 2 < len(linee) + 1:
        if k >= len(linee):
            break
        if re.match(r'^\d{1,3}$', linee[k]) and int(linee[k]) == atteso:
            if k + 2 < len(linee) and \
                    not re.match(r'^\d{1,3}$', linee[k + 1]) and \
                    not re.match(r'^\d{1,3}$', linee[k + 2]):
                righe.append({
                    'intervallo': linee[k],
                    'valori': {
                        col1: re.sub(r'\xad', '', linee[k + 1]).strip(),
                        col2: re.sub(r'\xad', '', linee[k + 2]).strip(),
                    },
                })
                atteso += 1
                k += 3
                continue
        # fine tabella se incontriamo testo non allineato dopo almeno 2 righe
        if righe and not re.match(r'^\d{1,3}$', linee[k]):
            break
        k += 1
    if len(righe) >= 2:
        return {'dado': dado, 'intestazioni': [col1, col2], 'righe': righe}
    return None


def _estrai_tabella_dado_coppie(doc, pagina_1b, nome_successivo=None):
    """
    Estrae una tabella a dado con DUE coppie di colonne affiancate, del tipo:
      1d10  Tipo di danno  1d10  Tipo di danno
      1  Acido   6  Necrotico
      2  Forza   7  Psichico
    In ordine di lettura lineare appare come: header ripetuto, poi i valori a
    bande (1, Acido, 6, Necrotico, 2, Forza, 7, Psichico, ...). Ricostruisce
    le righe ordinate per numero. Restituisce {dado, intestazione, righe}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = doc[p0].get_text("text")
    m = re.search(r'\n(1d\d+)\n([^\n]{2,30})\n(1d\d+)\n([^\n]{2,30})\n', testo)
    if not m:
        return None
    dado = m.group(1)
    intestazione = m.group(2).strip()
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    linee = [l.strip() for l in resto.split('\n') if l.strip()]
    coppie = []
    k = 0
    while k + 1 < len(linee):
        if re.match(r'^\d{1,3}$', linee[k]) and \
                not re.match(r'^\d{1,3}$', linee[k + 1]):
            coppie.append((int(linee[k]), linee[k + 1]))
            k += 2
        else:
            if not re.match(r'^\d{1,3}$', linee[k]):
                break
            k += 1
    if len(coppie) < 4:
        return None
    coppie.sort(key=lambda c: c[0])
    numeri = [c[0] for c in coppie]
    if numeri != list(range(1, len(numeri) + 1)):
        return None
    righe = [{'intervallo': str(num),
              'esito': re.sub(r'\xad', '', val).strip()}
             for num, val in coppie]
    return {'dado': dado, 'intestazione': intestazione, 'righe': righe}


def _estrai_tabella_dado_da_pagine(doc, pagina_1b, nome_oggetto,
                                   nome_successivo=None):
    """
    Estrae una tabella a dado (1d100/1d20/...) leggendo le pagine in ordine
    lineare. I range possono stare su righe proprie ("01", "02–10", ...) e la
    tabella può attraversare più pagine. Si ferma al titolo dell'oggetto
    successivo. Restituisce {dado, intestazione, righe} o None.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    m = re.search(r'\n(1d100|1d20|1d12|1d10|1d8|1d6|1d4)\n([^\n]{2,40})\n',
                  testo)
    if not m:
        return None
    dado = m.group(1)
    intestazione = m.group(2).strip()
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    # l'intestazione si ripete quando la tabella va a capo colonna o pagina:
    # non è testo dell'esito
    resto = re.sub(r'\n' + re.escape(dado) + r'\s*\n' + re.escape(intestazione) + r'\s*\n',
                   '\n', '\n' + resto)
    linee = [l.rstrip() for l in resto.split('\n')]
    RE_RANGE = re.compile(r'^(\d{2})(?:[–-](\d{2,3}|00))?$')
    righe = []
    atteso = 1
    cur = None
    buf = []

    def chiudi_cur():
        if cur is not None:
            esito = re.sub(r'\xad', '', ' '.join(buf))
            esito = re.sub(r'\s{2,}', ' ', esito).strip()
            righe.append({'intervallo': cur, 'esito': esito})

    for l in linee:
        ls = l.strip()
        mr = RE_RANGE.match(ls)
        if mr:
            a = int(mr.group(1))
            b = int(mr.group(2)) if mr.group(2) else a
            if mr.group(2) == '00':
                b = 100
            if a == atteso:
                chiudi_cur()
                cur = mr.group(1) + (f"–{mr.group(2)}" if mr.group(2) else '')
                buf = []
                atteso = b + 1
                continue
        if cur is not None:
            buf.append(ls)
    chiudi_cur()
    if len(righe) >= 2:
        return {'dado': dado, 'intestazione': intestazione, 'righe': righe}
    return None


def _estrai_tabella_piano(doc, pagina_1b, nome_successivo=None):
    """
    Estrae una tabella "Piano | Incantesimi (cariche)" (es. Anello del comando
    degli elementali): righe Acqua/Aria/Fuoco/Terra ciascuna con una lista di
    incantesimi. Restituisce {intestazioni, righe:[{piano, incantesimi}]}.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    m = re.search(r'\nPiano\n(Incantesimi[^\n]*)\n', testo)
    if not m:
        return None
    resto = testo[m.end():]
    if nome_successivo:
        idx = resto.find(nome_successivo)
        if idx != -1:
            resto = resto[:idx]
    PIANI = ['Acqua', 'Aria', 'Fuoco', 'Terra']
    linee = [l.strip() for l in resto.split('\n')]
    righe = []
    cur = None
    buf = []

    def chiudi():
        if cur:
            inc = re.sub(r'\xad', '', ' '.join(buf))
            inc = re.sub(r'\s{2,}', ' ', inc).strip()
            righe.append({'piano': cur, 'incantesimi': inc})

    for l in linee:
        if l in PIANI:
            chiudi()
            cur = l
            buf = []
            continue
        if cur:
            buf.append(l)
    chiudi()
    if len(righe) >= 2:
        return {'intestazioni': ['piano', 'incantesimi'], 'righe': righe}
    return None


# Tabelle degli oggetti magici che il parsing in linea lasciava nel testo
# della descrizione (dove le celle di sole cifre andavano perse). Ognuna è
# descritta da intestazioni e forma della riga, letta dal testo grezzo della
# pagina:
#   dado        dado della prima colonna (la prima cattura della riga è
#               allora l'intervallo)
#   ripetute    2 se la tabella è impaginata a coppie di colonne affiancate
#   riga        regex di una riga, applicata in sequenza al corpo riunito
#   fine_descr  regex del testo che nella descrizione prosegue dopo la
#               tabella (assente: la tabella chiude la descrizione)
_TABELLE_TESTO_OGGETTI = {
    'Anello di stelle cadenti': {
        'intestazioni': ['Numero di sfere', 'Danni da fulmine'], 'ripetute': 2,
        'riga': r'(\d) (\d+d\d+)', 'fine_descr': r'Stelle cadenti\.'},
    'Collana del rosario': {
        'dado': '1d20', 'intestazioni': ['Perla', 'Incantesimo'],
        'riga': r'(\d+(?:–\d+)?) (Perla (?:del|della|dello|dei|delle) [a-zà-ù ]+?) '
                r'([A-ZÀ-Ú].*?)(?= \d+(?:–\d+)? Perla |$)'},
    'Corazza di scaglie di drago': {
        'intestazioni': ['Drago', 'Resistenza'], 'ripetute': 2,
        'riga': r'([A-Z][a-zà-ù]+) ([A-Z][a-zà-ù]+)'},
    'Corno del Valhalla': {
        'dado': '1d100', 'intestazioni': ['Tipo di corno', 'Spiriti', 'Requisiti'],
        'riga': r'(\d\d–\d\d) ([A-Z][a-zà-ù]+) (\d+) (.+?)(?= \d\d–\d\d |$)'},
    'Gemma elementale': {
        'intestazioni': ['Gemma', 'Elementale richiamato'],
        'riga': r"([A-Z][a-zà-ù]+(?: [a-zà-ù]+)?) (Elementale (?:del |della |dell')[a-zà-ù]+)"},
    'Manuale dei golem': {
        'dado': '1d20', 'intestazioni': ['Golem', 'Tempo', 'Costo'],
        'riga': r'(\d+(?:–\d+)?) (Golem di [a-zà-ù]+) (\d+ giorni) ([\d.]+ mo)'},
    'Pergamena magica': {
        'intestazioni': ["Livello dell'incantesimo", 'Rarità', 'CD del tiro salvezza',
                         'Bonus di attacco'],
        'riga': r'(Trucchetto|\d) (Comune|Non comune|Rara|Molto rara|Leggendaria) (\d+) (\+\d+)',
        'fine_descr': r'Copiare una pergamena'},
    'Pozioni di guarigione': {
        'intestazioni': ['Pozione', 'PF recuperati', 'Rarità'],
        'riga': r'(Pozione di guarigione(?: \([a-z]+\))?) (\d+d\d+ \+ \d+) '
                r'(Comune|Non comune|Rara|Molto rara)'},
}


def _estrai_tabella_da_testo(doc, pagina_1b, nome_oggetto, spec, nome_successivo=None):
    """
    Tabella di _TABELLE_TESTO_OGGETTI dal testo grezzo della pagina
    dell'oggetto (e della successiva, se la voce va a capo pagina).
    Restituisce {dado?, intestazioni, righe:[{intervallo?, valori:{...}}]}
    (stessa forma delle tabelle a dado a più colonne) o None.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = ''
    for p in range(p0, min(p0 + 2, len(doc))):
        testo += '\n' + doc[p].get_text("text")
    base = testo.find('\n' + nome_oggetto + '\n')
    base = max(base, 0)
    parole = (spec['intestazioni'] * spec.get('ripetute', 1))
    rx_testa = r'\s+'.join(re.escape(w) for h in parole for w in h.split())
    if spec.get('dado'):
        rx_testa = re.escape(spec['dado']) + r'\s+' + rx_testa
    m = re.search(rx_testa + r'\s+', testo[base:])
    if not m:
        return None
    corpo = testo[base + m.end():]
    if nome_successivo:
        fine = corpo.find('\n' + nome_successivo + '\n')
        if fine != -1:
            corpo = corpo[:fine]
    # piè di pagina tra una pagina e l'altra, sillabazione, a capo
    corpo = re.sub(r'\n?\d{1,4}\s*\nSystem Reference Document[^\n]*|'
                   r'\nSystem Reference Document[^\n]*\n\d{1,4}', '', corpo)
    corpo = re.sub(r'\xad\s*\n?', '', corpo).replace('\xa0', ' ')
    corpo = re.sub(r'\s+', ' ', corpo).strip()
    rx_riga = re.compile(spec['riga'])
    righe, pos = [], 0
    while True:
        mr = rx_riga.match(corpo, pos)
        if not mr:
            break
        celle = [c.strip() for c in mr.groups()]
        riga = {}
        if spec.get('dado'):
            riga['intervallo'] = celle.pop(0)
        riga['valori'] = {h: (int(c) if re.fullmatch(r'\d+', c) else c)
                          for h, c in zip(spec['intestazioni'], celle)}
        righe.append(riga)
        pos = mr.end()
        while pos < len(corpo) and corpo[pos] == ' ':
            pos += 1
    if len(righe) < 2:
        return None
    if spec.get('ripetute', 1) == 2:
        # coppie di colonne affiancate: sinistra, destra, sinistra, ...
        righe = righe[0::2] + righe[1::2]
    tab = {'intestazioni': list(spec['intestazioni']), 'righe': righe}
    if spec.get('dado'):
        tab = {'dado': spec['dado'], **tab}
    return tab


def _togli_tabella_dal_testo(testo, spec):
    """Toglie da una descrizione (o dal testo di un effetto) la tabella
    appiattita: dalle intestazioni fino al testo che prosegue dopo di essa
    (fine_descr), o fino in fondo."""
    if not testo:
        return testo
    testa = ' '.join(spec['intestazioni'][:2])
    if spec.get('dado'):
        testa = spec['dado'] + ' ' + testa
    i = testo.find(testa)
    if i == -1:
        return testo
    resto = ''
    if spec.get('fine_descr'):
        mf = re.search(spec['fine_descr'], testo[i:])
        if mf:
            resto = testo[i + mf.start():]
    return (testo[:i].rstrip() + ' ' + resto).strip()


def _taglia_descr_a_tabella(descrizione, marcatori):
    """Tronca la descrizione al primo marcatore di inizio-tabella trovato."""
    if not descrizione:
        return descrizione
    tagli = [descrizione.find(mk) for mk in marcatori
             if descrizione.find(mk) != -1]
    if tagli:
        return descrizione[:min(tagli)].strip()
    return descrizione


def parse_oggetti(pdf_path, debug=False):
    """
    Estrae gli oggetti magici. Formato voce:
      Nome (riga)
      Tipo, rarità (richiede sintonia ...)
      descrizione...
    """
    print("=== OGGETTI MAGICI ===")
    doc = fitz.open(pdf_path)
    pag_inizio = trova_pagina_marker(pdf_path, "Oggetti magici",
                                     da_pagina=200) or 231
    # gli oggetti magici terminano dove inizia l'introduzione ai Mostri.
    # L'intro inizia con la pagina che contiene "Panoramica della scheda"
    # (titolo della sezione Mostri); gli oggetti finiscono alla pagina prima.
    pag_intro_mostri = trova_pagina_marker(pdf_path, "Panoramica della scheda",
                                           da_pagina=pag_inizio + 1)
    if pag_intro_mostri is None:
        pag_intro_mostri = trova_pagina_marker(pdf_path, "Gestire un mostro",
                                               da_pagina=pag_inizio + 1)
    if pag_intro_mostri is None:
        pag_intro_mostri = trova_pagina_marker(pdf_path, "Mostri A–Z",
                                               da_pagina=pag_inizio + 1)
    pag_fine = (pag_intro_mostri or 289) - 1
    print(f"  Sezione oggetti: pagine {pag_inizio+1} → {pag_fine+1}")

    flusso = _flusso_righe(doc, pag_inizio, pag_fine)
    doc.close()

    risultati = []
    n = len(flusso)
    i = 0

    RE_INIZIO_TIPO = re.compile(r'^(' + _TIPI_OGGETTO + r')\b', re.IGNORECASE)

    def _e_inizio_rarita(linea):
        # riconosce la PRIMA riga di una riga-rarità che va a capo: comincia col
        # tipo-oggetto e termina con virgola, con parentesi aperta non chiusa
        # (condizione di sintonia che prosegue), o con un avverbio/parziale.
        if not RE_INIZIO_TIPO.match(linea):
            return False
        if linea.rstrip().endswith(','):
            return True
        if linea.count('(') > linea.count(')'):
            return True
        if re.search(r'\b(?:' + _RARITA + r')\b', linea, re.IGNORECASE) and \
                not linea.rstrip().endswith(')'):
            return True
        if re.search(r'\b(molto|di|rarità|non)\s*$', linea, re.IGNORECASE):
            return True
        return False

    def _unisci_rarita(idx_base):
        # prova a riconoscere una riga-rarità a partire da idx_base unendo fino
        # a 3 righe; restituisce (match, righe_consumate) o (None, 1).
        base = flusso[idx_base]['testo'].strip()
        mm = RE_RIGA_RARITA.match(base)
        if mm:
            return mm, 1
        if not _e_inizio_rarita(base):
            return None, 1
        for njoin in (1, 2, 3):
            if idx_base + njoin < n:
                unito = base
                for d in range(1, njoin + 1):
                    unito += ' ' + flusso[idx_base + d]['testo'].strip()
                unito = re.sub(r'\s{2,}', ' ', unito).strip()
                if unito.count('(') > unito.count(')'):
                    continue
                mm2 = RE_RIGA_RARITA.match(unito)
                if mm2:
                    return mm2, njoin + 1
        return None, 1

    while i < n:
        r = flusso[i]['testo'].strip()
        m, righe_consumate = _unisci_rarita(i)
        if not m:
            i += 1
            continue
        r = m.string if hasattr(m, 'string') else r

        # Nome = riga precedente (deve sembrare un titolo, non testo). Il nome
        # può andare a capo su due righe (es. "Amuleto anti-individuazione" +
        # "e localizzazione"): in tal caso la riga-candidata inizia in
        # minuscolo o continua il titolo, e va unita a quella precedente.
        nome = ''
        if i > 0:
            cand = flusso[i - 1]['testo'].strip()
            valido = (cand and not cand.endswith(('.', ',', ':', ';'))
                      and not RE_RIGA_RARITA.match(cand)
                      and not _e_inizio_rarita(cand))
            if valido:
                if cand[0].isupper():
                    nome = cand
                elif i > 1:
                    # continuazione: unisci alla riga precedente se questa è un
                    # titolo (maiuscola, non testo/frase)
                    prec = flusso[i - 2]['testo'].strip()
                    if prec and prec[0].isupper() and \
                            not prec.endswith(('.', ',', ':', ';')) and \
                            not RE_RIGA_RARITA.match(prec) and \
                            not _e_inizio_rarita(prec):
                        nome = (prec + ' ' + cand).strip()
        if not nome:
            i += 1
            continue

        tipo_ogg = m.group(1).capitalize()
        sottotipo = (m.group(2) or '').strip() or None
        rarita = m.group(3).lower()
        extra = (m.group(5) or '').strip()
        richiede_sintonia = bool(re.search(r'sintonia', extra, re.IGNORECASE))
        sintonia_dettagli = None
        if richiede_sintonia:
            md = re.search(r'sintonia\s+(.*)', extra, re.IGNORECASE)
            sintonia_dettagli = md.group(1).strip() if md and md.group(1) \
                else None

        pagina = flusso[i]['pagina']

        # Descrizione: dalle righe successive fino al prossimo nome-oggetto
        desc_righe = []
        j = i + righe_consumate
        while j < n:
            rj = flusso[j]['testo'].strip()
            # La tabella "Leve dell'apparatus del granchio" a volte si
            # interlaccia nel flusso interrompendo la descrizione di oggetti
            # vicini (Arco del giuramento/energetico). Se la incontriamo,
            # saltiamo tutte le sue righe e riprendiamo la descrizione dopo.
            if rj.startswith("Leve dell'apparatus"):
                k2 = j + 1
                # la tabella termina alla riga "Lo sportello posteriore si
                # chiude e sigilla l'abitacolo." (ultima cella Giù della
                # leva 10) oppure all'ultima riga-effetto "Lo sportello
                # posteriore si sblocca e si apre."
                while k2 < n:
                    t2 = flusso[k2]['testo'].strip()
                    if t2.startswith('Lo sportello posteriore si sblocca'):
                        k2 += 1
                        break
                    k2 += 1
                j = k2
                continue
            # Il prossimo oggetto è segnalato da una riga-rarità (anche su più
            # righe): il suo nome è la riga immediatamente precedente.
            riga_rar = None
            if j + 1 < n:
                mm_next, _ = _unisci_rarita(j + 1)
                if mm_next:
                    riga_rar = True
            if riga_rar is not None:
                cand_next = rj
                # nome del prossimo oggetto su una riga
                if cand_next and cand_next[0].isupper() \
                        and not cand_next.endswith(('.', ',', ':', ';')):
                    break
                # nome del prossimo oggetto su DUE righe: la riga corrente
                # inizia in minuscolo (continuazione) e la precedente è un
                # titolo. Interrompiamo PRIMA della riga-titolo precedente.
                if cand_next and cand_next[0].islower() and desc_righe:
                    prec = desc_righe[-1].strip()
                    if prec and prec[0].isupper() and \
                            not prec.endswith(('.', ',', ':', ';')) and \
                            not RE_RIGA_RARITA.match(prec) and \
                            not _e_inizio_rarita(prec):
                        desc_righe.pop()   # togli la riga-titolo dalla descr
                        break
            desc_righe.append(rj)
            j += 1

        descrizione = _testo_pulito(desc_righe)
        # La riga della rarità che va a capo prima di "(richiede sintonia)"
        # lascia la parentesi in testa alla descrizione (Difensiva, Martello
        # dei fulmini, Armatura demoniaca): è la sintonia, non descrizione.
        m_sint = re.match(r'^\(richiede sintonia(?:\s+([^)]*))?\)\s*', descrizione)
        if m_sint:
            richiede_sintonia = True
            sintonia_dettagli = sintonia_dettagli or m_sint.group(1) or None
            descrizione = descrizione[m_sint.end():]
        # Tronca eventuali tabelle/sezioni che non appartengono all'oggetto
        for marker in ['Mostri A–Z', 'Mostri A-Z']:
            if marker in descrizione:
                descrizione = descrizione[:descrizione.index(marker)].strip()

        # estrai eventuale tabella embedded a dado (1d100/1d20/1d10/1d8/1d6)
        # nel formato "<dado> <Intestazione> <range> <esito> <range> <esito>..."
        tabella_dado = None
        descrizione, tabella_dado = _estrai_tabella_dado(descrizione)

        ogg = {
            'tipo': 'oggetti',
            'nome': nome,
            'pagina': pagina,
            'tipo-oggetto': tipo_ogg,
            'sottotipo': sottotipo,
            'rarità': rarita,
            'richiede-sintonia': richiede_sintonia,
            'sintonia-dettagli': sintonia_dettagli,
            'descrizione': descrizione,
            'tabella': tabella_dado,
            'documentazione-di-riferimento': 'DND 2024',
        }
        ogg = {k: v for k, v in ogg.items()
               if v is not None and v != '' or k == 'richiede-sintonia'}
        risultati.append(ogg)
        if debug:
            print(f"  [OK] {nome} | {tipo_ogg} {rarita} "
                  f"| sint:{richiede_sintonia}")
        i = j

    # Deduplica
    visti, uniche = set(), []
    for x in risultati:
        k = x['nome'].lower()
        if k not in visti:
            visti.add(k)
            uniche.append(x)

    # Post-processing: tabelle embedded speciali non gestite dal parsing
    # inline (tabelle a dado su righe proprie, a coppie di colonne, per-Piano).
    doc2 = fitz.open(pdf_path)
    for idx_o, o in enumerate(uniche):
        if o.get('tabella'):
            continue
        nome = o['nome']
        pagina = o.get('pagina')
        if not pagina:
            continue
        succ = uniche[idx_o + 1]['nome'] if idx_o + 1 < len(uniche) else None
        descr_o = o.get('descrizione', '')

        # 0) tabelle descritte in _TABELLE_TESTO_OGGETTI
        if nome in _TABELLE_TESTO_OGGETTI:
            spec_t = _TABELLE_TESTO_OGGETTI[nome]
            tab = _estrai_tabella_da_testo(doc2, pagina, nome, spec_t, succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _togli_tabella_dal_testo(descr_o, spec_t)
                continue

        # 1) tabella per-Piano (Anello del comando degli elementali)
        if 'comando degli elementali' in nome.lower():
            tab = _estrai_tabella_piano(doc2, pagina, succ)
            if tab:
                o['tabella'] = {'intestazione': 'Incantesimi per Piano',
                                **tab}
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['Piano Incantesimi (cariche)',
                              'Piano Incantesimi'])
                continue

        # 1b) Cubo di forza: tabella nominata "Facce del cubo di forza"
        #     (Incantesimo | Costo in cariche)
        if nome.lower() == 'cubo di forza':
            tab = _estrai_tabella_nome_costo(
                doc2, pagina, 'Facce del cubo di forza',
                ['Incantesimo', 'Costo in cariche'], succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['Facce del cubo di forza Incantesimo',
                              'Facce del cubo di forza'])
                continue

        # 1c) Borsa dei trucchi: tre sotto-tabelle per colore
        if nome.lower() == 'borsa dei trucchi':
            sotto = _estrai_sottotabelle_colore(
                doc2, pagina, 'Borsa dei trucchi',
                ['grigia', 'ruggine', 'marrone'], succ)
            if sotto:
                o['tabella'] = {'intestazione': 'Creature per colore',
                                'sotto-tabelle': sotto}
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['Borsa dei trucchi grigia',
                              'Borsa dei trucchi ruggine'])
                continue

        # 1e) Statuina del potere meraviglioso: contiene lo statblock di
        #     "Mosca gigante", che viene ora estratto come MOSTRO a sé (vedi
        #     parse_mostri). Qui ripuliamo solo la descrizione, togliendo il
        #     testo dello statblock incorporato.
        if nome.lower() == 'statuina del potere meraviglioso':
            o['descrizione'] = _taglia_descr_a_tabella(
                descr_o, ['Mosca gigante Bestia', 'Mosca gigante'])

        # 1f) Tappeto volante: tabella 1d100 multi-colonna (Dimensioni |
        #     Capacità di trasporto | Velocità di volo).
        # 1m) Bottiglia dell'efreeti: tabella 1d10 con esiti in prosa.
        if nome.lower() == "bottiglia dell'efreeti":
            tab = _estrai_tabella_dado_prosa(doc2, pagina, nome, 'Effetto',
                                             succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['1d10 Effetto', tab['dado'] + ' Effetto'])
                continue

        # 1n) Piuma di Quaal: tabella "1d100 / Piuma / Rarità".
        if nome.lower() == 'piuma di quaal':
            tab = _estrai_tabella_dado_ncol(doc2, pagina, succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['Piume di Quaal 1d100', '1d100 Piuma'])
                continue

        # 1o) Munizione assassina: tabella "1d100 / Tipo di creatura" a
        #     coppie di colonne.
        if nome.lower() == 'munizione assassina':
            tab = _estrai_tabella_dado_coppie_range(doc2, pagina, succ)
            if not tab:
                tab = _estrai_tabella_dado_da_intestazione(
                    doc2, pagina, 'Tipo di creatura', succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['1d100 Tipo di creatura'])
                continue

        # 1l) Cintura/Pozione della forza dei giganti: tabella varianti per
        #     tipo di gigante (variante | Forza | Rarità).
        if nome.lower() in ('cintura della forza dei giganti',
                             'pozione della forza dei giganti'):
            tab = _estrai_tabella_varianti_gigante(doc2, pagina, nome, succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, [nome + ' For. Rarità', nome + ' For',
                              'Cintura For. Rarità', 'Pozione For. Rarità'])
                continue

        if nome.lower() == 'tappeto volante':
            tab = _estrai_tabella_dado_ncol(doc2, pagina, succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, [tab['dado'] + ' ' + tab['intestazioni'][0],
                              tab['dado']])
                continue

        # 1g) Mazzo delle meraviglie: tabella carte con due colonne intervalli.
        if nome.lower() == 'mazzo delle meraviglie':
            tab = _estrai_tabella_mazzo(doc2, pagina, succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['1d100 (Mazzo', 'Carta —', 'Carta'])
                continue

        # 1h) Mazzo delle illusioni: tabella 1d100 "Illusione" (intervallo →
        #     creatura), formato a coppie di colonne.
        if nome.lower() == 'mazzo delle illusioni':
            tab = _estrai_tabella_dado_da_intestazione(
                doc2, pagina, 'Illusione', succ)
            if tab:
                o['tabella'] = tab
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ['1d100 Illusione', 'Illusione*'])
                continue

        # 1j) Apparatus del granchio: tabella "Leve" (Leva | Su | Giù).
        if nome.lower() == 'apparatus del granchio':
            tab = _estrai_tabella_leve_apparatus(doc2, pagina)
            if tab:
                o['tabella'] = {'titolo': "Leve dell'apparatus del granchio",
                                **tab}
                o['descrizione'] = _taglia_descr_a_tabella(
                    descr_o, ["Leve dell'apparatus del granchio Leva",
                              "Leve dell'apparatus del granchio"])
                continue

        # 1k) pulizia bleed: alcuni oggetti vicini all'Apparatus (Arco del
        #     giuramento/energetico) assorbono il testo della tabella delle
        #     leve. Tronchiamo la descrizione ai marcatori della tabella leve
        #     (sia colonna Su sia colonna Giù).
        if re.search(r"Leve dell'apparatus|Le zampe si estendono|Le zampe "
                     r"dell'apparatus|saracinesca dell'oblò|saracinesche degli "
                     r"oblò|chele si ", descr_o):
            descr_pulita = _taglia_descr_a_tabella(
                descr_o, ["Leve dell'apparatus", 'Le zampe si estendono',
                          "Le zampe dell'apparatus",
                          "La saracinesca dell'oblò anteriore si apre",
                          "La saracinesca dell'oblò anteriore si chiude"])
            if descr_pulita and len(descr_pulita) > 50:
                o['descrizione'] = descr_pulita
                descr_o = descr_pulita
            # rimuovi un eventuale frammento residuo della tabella leve in coda
            # (solo se chiaramente testo-leva, per non troncare la prosa)
            descr_corr = o.get('descrizione', descr_o)
            descr_corr = re.sub(
                r'\s+(Giù|Su)\s+(di\s+un\s+pilota|Lo sportello|La saracinesca|'
                r"L'apparatus|Le zampe|Le chele|Le saracinesche|Dalla zona)"
                r'.*$', '', descr_corr).strip()
            # frammento brevissimo "Giù di"/"Su" rimasto isolato in coda
            descr_corr = re.sub(r'\s+(Giù|Su)\s+di\s*$', '', descr_corr).strip()
            descr_corr = re.sub(r'\s+(Giù|Su)\s*$', '', descr_corr).strip()
            o['descrizione'] = descr_corr
            descr_o = descr_corr

        # 1i) Tabella "Incantesimo | Costo in cariche" (molti bastoni/bacchette
        #     che lanciano incantesimi consumando cariche).
        if pagina and 1 <= pagina <= len(doc2):
            tp_inc = doc2[pagina - 1].get_text("text")
            if 'Incantesimo' in tp_inc and 'Costo in' in tp_inc and \
                    re.search(r'seguente tabella|dalla tabella|sulla tabella|'
                              r'nella tabella', descr_o, re.IGNORECASE):
                tab = _estrai_tabella_incantesimo_costo(doc2, pagina, nome,
                                                        succ)
                if tab:
                    o['tabella'] = tab
                    o['descrizione'] = _taglia_descr_a_tabella(
                        descr_o, ['Incantesimo Costo in cariche',
                                  'Incantesimo Costo'])
                    continue

        # 2) tabella a dado. Attribuiamo una tabella SOLO se: (a) la descrizione
        # la richiama con un puntatore GENERICO ("seguente tabella", "sulla
        # tabella"...) — NON un riferimento a una tabella con nome proprio
        # ("tabella Facce del cubo di forza") — e (b) sulla PAGINA dell'oggetto
        # quel riferimento è immediatamente seguito dall'header di tabella.
        # Un riferimento a tabella con nome proprio indica una tabella di
        # formato diverso (non a dado), che non gestiamo qui.
        rif_generico = re.compile(
            r'seguente tabella|tabella seguente|tabella di seguito|'
            r'tabella che segue|consultando la tabella seguente|'
            r'sulla tabella|nella tabella seguente|tabella sottostante|'
            r'tabella corrispondente', re.IGNORECASE)
        # un riferimento "tabella <Maiuscola...>" (nome proprio) NON conta
        rif_nominato = re.search(r'\btabella\s+[A-Z][a-zàèéìòù]+', descr_o)
        richiama = bool(rif_generico.search(descr_o))
        prossima = False
        if richiama and pagina and 1 <= pagina <= len(doc2):
            tp = doc2[pagina - 1].get_text("text")
            for mref in rif_generico.finditer(tp):
                # salta se questo specifico riferimento è nominato
                dopo_imm = tp[mref.end():mref.end() + 25]
                if re.match(r'\s+[A-Z][a-zàèéìòù]+\s+[a-z]', dopo_imm):
                    continue
                dopo = tp[mref.end():mref.end() + 120]
                if re.search(r'1d100|1d20|1d12|1d10|1d8|1d6|1d4|\bPiano\b',
                             dopo):
                    prossima = True
                    break
        if richiama and prossima and re.search(
                r'\b(1d100|1d20|1d12|1d10|1d8|1d6|1d4)\b', descr_o):
            tab = _estrai_tabella_dado_multicol(doc2, pagina, succ)
            if not tab:
                tab = _estrai_tabella_dado_coppie_range(doc2, pagina, succ)
            if not tab:
                tab = _estrai_tabella_dado_coppie(doc2, pagina, succ)
            if not tab:
                tab = _estrai_tabella_dado_da_pagine(doc2, pagina, nome, succ)
            if tab:
                o['tabella'] = tab
                intest = tab.get('intestazione') or \
                    ' '.join(tab.get('intestazioni', []))
                marc = [tab['dado'] + ' ' + intest + ' ' + tab['dado'],
                        tab['dado'] + ' ' + intest, tab['dado']]
                descr_t = _taglia_descr_a_tabella(descr_o, marc)
                # se tagliato a metà frase, estendi fino al punto vicino
                if descr_t and not descr_t.rstrip().endswith(('.', ':')):
                    fine = descr_o.find('.', len(descr_t))
                    if fine != -1 and fine - len(descr_t) < 40:
                        descr_t = descr_o[:fine + 1].strip()
                o['descrizione'] = descr_t

    # Intestazione ripetuta a metà tabella (a capo colonna o pagina): qualunque
    # estrattore l'abbia prodotta, non è testo dell'esito che la precede.
    for o in uniche:
        tab = o.get('tabella')
        if not (isinstance(tab, dict) and tab.get('dado') and tab.get('intestazione')):
            continue
        coda = ' ' + tab['dado'] + ' ' + tab['intestazione']
        for r in tab.get('righe') or []:
            if isinstance(r.get('esito'), str) and r['esito'].endswith(coda):
                r['esito'] = r['esito'][:-len(coda)].rstrip()

    # Estrazione degli "effetti" nominati (testo in grassetto delimitato da
    # punti) per OGNI oggetto, indipendentemente dalla presenza di tabelle.
    NOMI_ESCLUSI_EFFETTI = {'acqua', 'aria', 'fuoco', 'terra', 'incantesimi'}
    for idx_o, o in enumerate(uniche):
        pagina = o.get('pagina')
        if not pagina:
            continue
        succ = uniche[idx_o + 1]['nome'] if idx_o + 1 < len(uniche) else None
        effetti = _estrai_effetti_oggetto(doc2, pagina, o['nome'], succ,
                                          pagina_fine_1b=pag_fine + 1)
        # se l'oggetto ha una tabella per-Piano (elementi), i nomi degli
        # elementi e "Incantesimi" sono righe della tabella, non effetti
        tab = o.get('tabella')
        ha_tab_piano = bool(tab and (
            tab.get('intestazione') == 'Incantesimi per Piano' or
            'Piano' in str(tab.get('intestazione', ''))))
        if ha_tab_piano:
            effetti = [e for e in effetti
                       if e['nome'].lower() not in NOMI_ESCLUSI_EFFETTI]
        if tab and o['nome'] in _TABELLE_TESTO_OGGETTI:
            for e in effetti:
                e['testo'] = _togli_tabella_dal_testo(
                    e['testo'], {**_TABELLE_TESTO_OGGETTI[o['nome']], 'fine_descr': None})
        if effetti:
            o['effetti'] = effetti
    doc2.close()

    # Per le armi magiche (tipo-oggetto "Arma") genera gli attacchi per ogni
    # tipo di arma base ammesso dal sottotipo, con proprietà/maestria relative.
    try:
        armi_base = parse_armi(pdf_path)
        for o in uniche:
            if o.get('tipo-oggetto') == 'Arma' and o.get('sottotipo'):
                att = _attacchi_arma_magica(o['sottotipo'], armi_base)
                if att:
                    o['attacchi'] = att
    except Exception:
        pass

    print(f"  Oggetti trovati: {len(uniche)}")
    return uniche


# ============================================================================
# BUDGET DI PE PER PERSONAGGIO (difficoltà dei combattimenti)
# ============================================================================

def parse_budget_pe(pdf_path, debug=False):
    """
    Tabella "Budget di PE per personaggio" della sezione "Difficoltà dei
    combattimenti": per ogni livello del gruppo (1-20) il budget di PE di un
    personaggio a difficoltà Facile, Media e Difficile.
    Una voce per livello: {tipo: 'budget-pe', livello, facile, media, difficile}.
    La tabella viene accettata solo se completa e coerente (20 livelli in
    sequenza, valori crescenti per difficoltà e per livello); altrimenti non
    restituisce nulla, invece di una tabella parziale.
    """
    print("=== BUDGET DI PE ===")
    doc = fitz.open(pdf_path)
    risultati = []
    for p in range(len(doc)):
        testo = doc[p].get_text("text")
        # l'intestazione della tabella, non il rimando nel testo (che va a capo)
        i = testo.find('Budget di PE per personaggio')
        if i == -1:
            continue
        # la tabella prosegue sulla pagina successiva (livelli 11-20), fino
        # al paragrafo "Fase 3"; via piè di pagina e numeri di pagina
        corpo = testo[i:]
        if 'Fase 3' not in corpo and p + 1 < len(doc):
            corpo += '\n' + doc[p + 1].get_text("text")
        fine = corpo.find('Fase 3')
        corpo = corpo[:fine if fine != -1 else len(corpo)]
        corpo = re.sub(r'System Reference Document[^\n]*', '', corpo)
        corpo = '\n'.join(riga for riga in corpo.split('\n')
                          if riga.strip() not in (str(p + 1), str(p + 2)))
        # celle numeriche, una per riga o separate da spazi ("1.100" = 1100)
        numeri = [int(n.replace('.', '')) for n in
                  re.findall(r'(?<![\d.])\d{1,2}(?:\.\d{3})?(?![\d.])|(?<![\d.])\d{3}(?![\d.])', corpo)]
        righe = [numeri[k:k + 4] for k in range(0, len(numeri) - 3, 4)]
        valide = (len(numeri) == 80 and
                  [r[0] for r in righe] == list(range(1, 21)) and
                  all(r[1] < r[2] < r[3] for r in righe) and
                  all(a[j] <= b[j] for a, b in zip(righe, righe[1:]) for j in (1, 2, 3)))
        if not valide:
            print(f"  ATTENZIONE: tabella a pagina {p + 1} non coerente "
                  f"({len(numeri)} numeri), scartata")
            continue
        for livello, facile, media, difficile in righe:
            risultati.append({
                'tipo': 'budget-pe',
                'livello': livello,
                'facile': facile, 'media': media, 'difficile': difficile,
                'pagina': p + 1,
                'documentazione-di-riferimento': 'DND 2024',
            })
        break
    doc.close()
    print(f"  Livelli trovati: {len(risultati)}")
    return risultati


# ============================================================================
# CLASSI
# ============================================================================

# nome classe -> forma usata in "Tratti del/della/dello <x>"
_CLASSI = {
    'Barbaro': 'del barbaro', 'Bardo': 'del bardo', 'Chierico': 'del chierico',
    'Druido': 'del druido', 'Guerriero': 'del guerriero', 'Ladro': 'del ladro',
    'Mago': 'del mago', 'Monaco': 'del monaco', 'Paladino': 'del paladino',
    'Ranger': 'del ranger', 'Stregone': 'dello stregone', 'Warlock': 'del warlock',
}

# Etichette della tabella "Tratti del <classe>", come regex.
# - "Competenz[ae]": il PDF usa sia il singolare sia il plurale (es.
#   "Competenza nelle armature" ma "Competenze negli strumenti" del Ladro);
#   con il solo singolare l'etichetta plurale non veniva riconosciuta e il
#   suo valore finiva in coda al campo precedente (competenze-armi).
# - Prima lettera maiuscola obbligatoria, resto case-insensitive: le
#   etichette vere sono capitalizzate, mentre le stesse parole compaiono in
#   minuscolo nella prosa (es. "...con la competenza negli strumenti
#   sopraindicata" nell'equipaggiamento del Monaco), stesso principio del fix
#   case-sensitive di _parse_meta_mostro per "Sensi".
_TRATTI_LABELS = [
    (r'C(?i:aratteristiche primarie)', 'caratteristiche-primarie'),
    (r'D(?i:ado vita)', 'dado-vita'),
    (r'C(?i:ompetenz[ae] nei tiri salvezza)', 'competenze-tiri-salvezza'),
    (r'C(?i:ompetenz[ae] nelle abilità)', 'competenze-abilità'),
    (r'C(?i:ompetenz[ae] nelle armi)(?![a-z])', 'competenze-armi'),
    (r'C(?i:ompetenz[ae] nelle armature)', 'competenze-armature'),
    (r'C(?i:ompetenz[ae] negli strumenti)', 'competenze-strumenti'),
    (r'E(?i:quipaggiamento iniziale)', 'equipaggiamento-iniziale'),
]


def _trova_classi_pagine(doc):
    """Restituisce lista (nome_classe, indice_pagina_0based) ordinata."""
    found = []
    for i in range(31, 92):
        txt = doc[i].get_text("text")
        for nome, forma in _CLASSI.items():
            # nome come riga seguita da "Tratti <forma>"
            if re.search(r'(?m)^' + re.escape(nome) + r'\s*\nTratti '
                         + re.escape(forma), txt):
                found.append((nome, i))
    found.sort(key=lambda x: x[1])
    return found


def _raggruppa_righe_parole(page, tol=2):
    """Raggruppa le parole della pagina in righe (per banda y). Restituisce
    lista di (y, [words]) ordinata per y."""
    words = page.get_text("words")
    rows = {}
    for w in words:
        rows.setdefault(round(w[1] / tol) * tol, []).append(w)
    return [(y, sorted(rows[y], key=lambda w: w[0])) for y in sorted(rows)]


def _colonne_tabella_progressione(page, y_header):
    """
    Determina le colonne della tabella progressione. Le prime tre colonne
    (livello, bonus-competenza, privilegi) sono individuate dalle parole-
    chiave "Livello", "competenza", "Privilegi" nella riga header; le colonne
    specifiche di classe (numeriche, es. "Ire", "Danni dell'ira") seguono e
    sono individuate dai blocchi d'intestazione a destra di "Privilegi".
    Restituisce lista ordinata di (nome_colonna, x_inizio).
    """
    righe = _raggruppa_righe_parole(page)
    parole = []
    for y, ws in righe:
        if y_header - 22 <= y <= y_header + 4:
            for w in ws:
                if w[4].strip():
                    parole.append((w[0], w[1], w[4].strip(), w[2]))
    if not parole:
        return []
    # x di riferimento delle 3 colonne fisse
    x_liv = next((p[0] for p in parole if p[2] == 'Livello'), None)
    x_comp = next((p[0] for p in parole
                   if p[2] in ('competenza', 'Bonus')), None)
    x_priv = next((p[0] for p in parole if p[2] == 'Privilegi'), None)
    if x_liv is None or x_priv is None:
        return []
    # le colonne specifiche di classe iniziano dopo "Privilegi di classe":
    # le parole a destra della fine di quell'intestazione, raggruppate in
    # blocchi separati da uno spazio orizzontale. (Una soglia fissa di 120
    # punti scartava la prima colonna degli incantatori completi:
    # "Incanalare divinità", "Forma selvatica", "Dado bardico", "Punti
    # stregoneria".)
    x_fine_priv = max((p[3] for p in parole
                       if x_priv <= p[0] <= x_priv + 60 and p[2] in ('Privilegi', 'di', 'classe')),
                      default=x_priv + 60)
    extra = sorted([p for p in parole if p[0] > x_fine_priv + 8],
                   key=lambda p: p[0])
    # le intestazioni degli slot incantesimo sono cifre singole 1..9 una per
    # colonna: ciascuna cifra è una colonna a sé ("slot-livello-N").
    colonne_extra = []
    cur = []
    for p in extra:
        is_cifra = bool(re.match(r'^[1-9]$', p[2]))
        if is_cifra:
            # ogni cifra è una colonna singola
            if cur:
                colonne_extra.append(cur)
                cur = []
            colonne_extra.append([p])
        else:
            # nuova colonna se la parola inizia oltre la fine del blocco
            # corrente (le parole di una stessa intestazione, su più
            # righe, si sovrappongono in orizzontale)
            if cur and p[0] - max(q[3] for q in cur) > 4:
                colonne_extra.append(cur)
                cur = [p]
            else:
                cur.append(p)
    if cur:
        colonne_extra.append(cur)
    out = [('livello', x_liv)]
    if x_comp is not None:
        out.append(('bonus-competenza', min(x_comp, x_liv + 35)))
    out.append(('privilegi', x_priv))
    for col in colonne_extra:
        col_sorted = sorted(col, key=lambda t: (t[1], t[0]))
        testo = ' '.join(t[2] for t in col_sorted).strip()
        x0 = min(t[0] for t in col)
        # colonna-slot: una singola cifra 1..9
        if re.fullmatch(r'[1-9]', testo):
            out.append((f'slot-livello-{testo}', x0))
            continue
        # scarta i frammenti dell'header-span "Slot incantesimo per livello..."
        if re.search(r'slot|incantesimo|livello|^—', testo, re.IGNORECASE):
            continue
        # scarta colonne spurie generate da parole-ponte dell'header
        # ("di", "per", "del") che non sono vere colonne
        if testo.lower() in ('di', 'per', 'del', 'della', 'e', 'dei', '—', '-'):
            continue
        out.append((_pulisci_nome_colonna(testo), x0))
    out.sort(key=lambda c: c[1])
    return out


def _pulisci_nome_colonna(nome):
    nome = re.sub(r'\s+', ' ', nome).strip()
    # normalizzazioni comuni
    repl = {
        'Livello': 'livello',
        'Bonus competenza': 'bonus-competenza',
        'Bonus di competenza': 'bonus-competenza',
        'Privilegi di classe': 'privilegi',
        'Privilegi di classe del': 'privilegi',
    }
    return repl.get(nome, nome.lower().replace(' ', '-'))


def _parse_tabella_privilegi(page, nome_classe):
    """
    Estrae la tabella dei privilegi per livello come ARRAY DI OGGETTI, uno
    per riga, con chiavi = nomi di colonna (incluse le colonne specifiche di
    classe come "Ire", "Danni dell'ira", "Padronanza d'armi"). I valori sono
    assegnati per posizione x. La colonna "privilegi" resta una lista di nomi.
    """
    righe = _raggruppa_righe_parole(page)
    # trova la riga-header che contiene "Livello" e "Privilegi"
    y_header = None
    for y, ws in righe:
        line = ' '.join(w[4] for w in ws)
        if re.search(r'\bLivello\b', line) and \
                re.search(r'\bPrivilegi\b', line) and \
                re.search(r'competenza', line):
            y_header = y
            break
    if y_header is None:
        return _parse_tabella_privilegi_fallback(page)

    colonne = _colonne_tabella_progressione(page, y_header)
    # Caso speciale Warlock: la tabella ha colonne diverse (Suppliche occulte,
    # Trucchetti, Incantesimi preparati, Slot, Livello di slot) e due colonne
    # "Livello" (livello pg e livello di slot). Usa una mappa fissa di colonne.
    if nome_classe == 'Warlock':
        colonne = [
            ('livello', 68), ('bonus-competenza', 123),
            ('privilegi', 161), ('suppliche-occulte', 315),
            ('trucchetti', 364), ('incantesimi-preparati', 418),
            ('slot', 474), ('livello-di-slot', 520),
        ]
    if len(colonne) < 3:
        return _parse_tabella_privilegi_fallback(page)
    # confini delle colonne: dalla x di inizio della colonna a quella della
    # successiva (la prima parte da 0, l'ultima arriva a +inf)
    nomi_col = [n for n, _ in colonne]
    xs = [x for _, x in colonne]
    limiti = []
    for i in range(len(xs)):
        x0 = 0 if i == 0 else xs[i] - 6
        x1 = 9999 if i == len(xs) - 1 else xs[i + 1] - 6
        limiti.append((x0, x1))
    # indice della colonna privilegi (testuale)
    idx_priv = next((i for i, n in enumerate(nomi_col)
                     if n == 'privilegi'), None)

    progressione = {}
    # Una cella dei privilegi può andare a capo: le righe successive non hanno
    # il livello e stanno tutte dentro la colonna dei privilegi. Si attaccano
    # all'ultimo livello letto (prima andavano perse: "Aumento dei punteggi di"
    # senza "caratteristica", "Metabolismo straordi" senza "nario").
    ultimo_liv, ultima_y = None, None
    grezzi = {}

    def continuazione(y, ws):
        if ultimo_liv is None or idx_priv is None or y - ultima_y > 18:
            return False
        x0, x1 = limiti[idx_priv]
        return all(x0 <= w[0] < x1 for w in ws)

    for y, ws in righe:
        if y <= y_header + 8:
            continue
        # una riga-dati inizia con un livello (1-20) nella prima colonna
        primi = [w for w in ws if limiti[0][0] <= w[0] < limiti[0][1]]
        mliv = re.match(r'^(\d{1,2})$', primi[0][4].strip()) if primi else None
        if not mliv:
            if continuazione(y, ws):
                grezzi[ultimo_liv].append(' '.join(w[4] for w in ws))
                ultima_y = y
            continue
        liv = int(mliv.group(1))
        if liv < 1 or liv > 20:
            continue
        # assegna le parole alle colonne
        celle = {n: [] for n in nomi_col}
        for w in ws:
            for i, (x0, x1) in enumerate(limiti):
                if x0 <= w[0] < x1:
                    celle[nomi_col[i]].append(w[4])
                    break
        riga_obj = {}
        ultimo_liv, ultima_y = liv, y
        if idx_priv is not None:
            grezzi.setdefault(liv, []).append(' '.join(celle[nomi_col[idx_priv]]))
        for i, n in enumerate(nomi_col):
            val = ' '.join(celle[n]).replace('\xad', '').strip()
            val = val.replace('−', '-').replace('–', '-')
            if i == idx_priv:
                # lista di privilegi separati da virgola ("—" = nessuno)
                if val.strip() in ('—', '-', '–', ''):
                    priv = []
                else:
                    priv = [p.strip() for p in re.split(r',\s*', val)
                            if p.strip() and p.strip() not in ('—', '-')]
                riga_obj[n] = priv
            else:
                riga_obj[n] = val
        # accumula (gestisce righe-dati che proseguono il testo privilegi)
        if liv in progressione:
            # append eventuale testo privilegi della riga di continuazione
            if idx_priv is not None and riga_obj.get(nomi_col[idx_priv]):
                progressione[liv][nomi_col[idx_priv]].extend(
                    riga_obj[nomi_col[idx_priv]])
        else:
            progressione[liv] = riga_obj

    # la colonna dei privilegi si ricompone dalle sue righe: una parola
    # spezzata dal trattino morbido si riunisce, le altre righe si accostano
    if idx_priv is not None:
        for liv, pezzi in grezzi.items():
            if liv not in progressione:
                continue
            testo = ''
            for pezzo in pezzi:
                pezzo = pezzo.strip()
                if not pezzo:
                    continue
                if testo.endswith('\xad'):
                    testo = testo[:-1] + pezzo
                else:
                    testo = (testo + ' ' + pezzo).strip()
            testo = testo.replace('\xad', '').replace('−', '-').replace('–', '-').strip()
            if testo in ('—', '-', ''):
                progressione[liv][nomi_col[idx_priv]] = []
            else:
                progressione[liv][nomi_col[idx_priv]] = [
                    p.strip() for p in re.split(r',\s*', testo) if p.strip() and p.strip() not in ('—', '-')]

    # Annida le colonne "slot-livello-N" sotto un parametro PADRE
    # "slot-incantesimo-per-livello" (come nell'intestazione del SRD
    # "Slot incantesimo per livello di incantesimo").
    out = []
    for l in sorted(progressione):
        riga = progressione[l]
        slot = {}
        riga_nuova = {}
        for k, v in riga.items():
            ms = re.match(r'^slot-livello-(\d)$', k)
            if ms:
                slot[k] = v
            else:
                riga_nuova[k] = v
        if slot:
            riga_nuova['slot-incantesimo-per-livello'] = slot
        out.append(riga_nuova)
    return out


def _parse_tabella_privilegi_fallback(page):
    """Vecchia logica testuale, usata se le colonne non sono determinabili."""
    words = page.get_text("words")
    rows = {}
    for w in words:
        rows.setdefault(round(w[1] / 2) * 2, []).append(w)
    progressione = []
    for y in sorted(rows):
        line = ' '.join(w[4] for w in sorted(rows[y], key=lambda w: w[0]))
        line = line.replace('\xad', '')
        m = re.match(r'^(\d{1,2})\s+([+−–-]\d+)\s+(.*)$', line)
        if not m:
            continue
        liv = int(m.group(1))
        if liv < 1 or liv > 20:
            continue
        bonus = m.group(2).replace('−', '-').replace('–', '-')
        resto = m.group(3).strip()
        privilegi_txt = re.sub(r'(\s+(?:\d+|[+−–-]\d+|—)){1,6}\s*$', '',
                               resto).strip()
        privilegi = [p.strip() for p in re.split(r',\s*', privilegi_txt)
                     if p.strip()]
        progressione.append({
            'livello': liv,
            'bonus-competenza': bonus,
            'privilegi': privilegi,
        })
    visti, out = set(), []
    for p in sorted(progressione, key=lambda x: x['livello']):
        if p['livello'] not in visti:
            visti.add(p['livello'])
            out.append(p)
    return out


def _parse_tratti_classe(righe):
    """
    Parsa la tabella "Tratti del <classe>" (coppie etichetta/valore).
    Le etichette possono essere spezzate su più righe.
    """
    testo = ' '.join(righe)
    testo = re.sub(r'\xad', '', testo)
    risultato = {}
    # Posizioni delle etichette nel testo
    posizioni = []
    for label, key in _TRATTI_LABELS:
        m = re.search(label, testo)
        if m:
            posizioni.append((m.start(), m.end(), key, label))
    posizioni.sort()
    for idx, (start, end, key, label) in enumerate(posizioni):
        fine = posizioni[idx + 1][0] if idx + 1 < len(posizioni) else len(testo)
        valore = testo[end:fine].strip(' :;,')
        # Tronca eventuali code che appartengono alle sezioni successive
        # (il campo equipaggiamento-iniziale, essendo l'ultimo, tende ad
        # assorbire "Diventare un...", "Privilegi del...", "Come personaggio").
        for marker in ('Diventare un', 'Diventare uno', 'Privilegi del',
                       'Privilegi dello', 'Privilegi della',
                       'Privilegi di classe', 'Come personaggio',
                       'Lista degli incantesimi'):
            mi = valore.find(marker)
            if mi != -1:
                valore = valore[:mi].strip(' :;,')
        valore = re.sub(r'\s{2,}', ' ', valore).strip()
        if valore:
            risultato[key] = valore
    return risultato


def _parse_descrizioni_privilegi(righe, forma_classe=None):
    """
    Estrae le descrizioni dei privilegi di classe. Ogni privilegio inizia
    con un header "Livello N: Nome" su una riga propria, seguito dal testo.
    Restituisce lista {livello, nome, testo}.

    Se `forma_classe` è fornita (es. "del bardo"), il blocco della tabella di
    progressione ("Privilegi <forma>" + righe-tabella), che il layout a
    colonne può inserire IN MEZZO ai privilegi, viene saltato: dall'inizio
    del titolo-tabella fino al successivo header "Livello N:".
    """
    RE_HEAD = re.compile(r'^Livello\s+(\d+)\s*:\s*(.+)$')
    # titolo della tabella di progressione (sz10)
    titolo_tab = ('privilegi ' + forma_classe).lower() if forma_classe else None
    # inizi alternativi del blocco-tabella: SOLO intestazioni-colonna isolate
    # (riga che contiene esclusivamente l'header), NON frasi che iniziano con
    # la stessa parola (es. "Trucchetti. Il chierico conosce..." è prosa).
    RE_TAB_START = re.compile(
        r'^[—–-]?\s*(?:Slot incantesimo per livello(?:\s+di(?:\s+'
        r'incantesimo)?)?|Bonus di competenza|Dado bardico|Trucchetti|'
        r'Incantesimi preparati|Livello slot|Punti stregoneria|'
        # «Suppliche (occulte)»: colonna della tabella del warlock, che
        # finiva in «può sostituire uno Suppliche occulte dei trucchetti»
        r'Incanalare divinità|Suppliche(?: occulte)?)\s*[—–-]?\s*$', re.IGNORECASE)
    # una riga "prosa" (riprende il testo del privilegio dopo la tabella):
    # deve sembrare una vera frase, non una cella-tabella ("Privilegio della
    # sottoclasse", "Aumento dei punteggi di caratteristica"). Richiediamo
    # che contenga un punto/virgola di frase o una struttura lunga con verbo.
    _CELLE_NOTE = re.compile(
        r'^(?:Privilegio della sottoclasse|Aumento dei punteggi|'
        r'Sottoclasse del|Furia elementale|Dono epico|Arcanum mistico|'
        r'Compagno selvatico|Rinascita selvatica|Druidico)', re.IGNORECASE)

    def e_prosa(s):
        if len(s) < 30:
            return False
        if _CELLE_NOTE.match(s):
            return False
        # sequenza di token-tabella (numeri/trattini/bonus)
        if re.match(r'^(?:[—–\-]|\d+|[+]\d+)(?:\s+(?:[—–\-]|\d+|[+]\d+))+$', s):
            return False
        # vera prosa: contiene punteggiatura di frase o almeno 5 parole
        # con una di servizio (articoli/preposizioni/verbi comuni)
        ha_punteggiatura = bool(re.search(r'[.,;:]', s))
        parole = s.split()
        ha_servizio = bool(re.search(
            r'\b(il|la|lo|i|gli|le|un|una|del|della|che|con|per|gli|'
            r'mostra|sono|può|quando|consente|permette|ottiene)\b',
            s, re.IGNORECASE))
        return (ha_punteggiatura or len(parole) >= 6) and ha_servizio

    voci = []
    corrente = None
    buffer = []
    in_tabella = False
    # blocchi di righe-tabella (dal font) incontrati nel privilegio corrente
    tabelle = []
    prec_tabella = False

    # tabelle lette a parte (_estrai_tabella_forme_bestiali,
    # _estrai_tabella_creazione_slot): il loro testo non serve
    STRUTTURATE = ('Forme bestiali', 'Creazione degli slot incantesimo')

    def tabella_leggibile(testo, blocco):
        """Il testo di una piccola tabella citata nel privilegio («nella
        tabella Interdizione della Natura») e non letta a parte, come prima
        del filtro dei font. Le altre (quella della classe, celle tagliate
        dal confine delle colonne) non tornano."""
        if (len(blocco) > 30 or blocco[0] in STRUTTURATE or
                ('tabella ' + blocco[0]) not in testo):
            return None
        return ' '.join(blocco)

    def flush():
        if corrente is not None:
            testo = _testo_pulito(buffer)
            for blocco in tabelle:
                leggibile = tabella_leggibile(testo, blocco)
                if leggibile:
                    testo = testo.rstrip() + ' ' + leggibile
            # Rimuovi residui di tabella (sequenze di soli numeri/bonus)
            testo = re.sub(r'(?:\s+(?:\d+|[+−–-]\d+|—)){3,}', ' ', testo)
            # Rimuovi frammenti garbled da overlap di colonne-tabella
            testo = re.sub(r'\s+\S*ristica(\s+\S+ristica)+.*$', '', testo)
            mfrag = re.search(
                r'\s+(?:Recuperare energie Padronanza|'
                r'Padronanza d\'armi \w*nergie|'
                r'\w*ristica(?:\s+\w+)*\s+ristica)', testo)
            if mfrag:
                testo = testo[:mfrag.start()]
            testo = re.sub(r'\s{2,}', ' ', testo).strip()
            # rimuovi marcatori di capitolo successivo eventualmente in coda
            testo = re.sub(
                r'\s*(?:Origini dei personaggi|Specie dei personaggi|'
                r'Background dei personaggi).*$', '', testo).strip()
            voci.append({
                'livello': corrente[0],
                'nome': corrente[1],
                'testo': testo,
            })

    for r in righe:
        rs = r.strip()
        # tipo della riga dal font, se noto (solo dalle regioni delle classi)
        tipo = getattr(r, 'tipo', None)
        m = RE_HEAD.match(rs)
        if m:
            in_tabella = False   # un header chiude sempre il blocco-tabella
            flush()
            corrente = (int(m.group(1)), m.group(2).strip())
            buffer = []
            tabelle = []
            prec_tabella = False
            continue
        # celle e intestazioni di tabella (GillSans piccolo): mai testo del
        # privilegio. Un'intestazione su due righe («Incantesimi» /
        # «preparati») non è riconosciuta da RE_TAB_START e finiva nel testo
        # («come Incantesimi preparati indicato»). Si tengono a parte: una
        # piccola tabella citata nel testo torna in forma leggibile (flush).
        if tipo == 'tabella':
            if corrente is not None and not in_tabella:
                if not (tabelle and prec_tabella):
                    tabelle.append([])
                tabelle[-1].append(rs)
            prec_tabella = True
            continue
        prec_tabella = False
        # il titolo spezzato su due righe («Livello 7: Stile di combattimento»
        # / «aggiuntivo»): la seconda riga ha il font del titolo
        if tipo == 'titolo' and corrente is not None and not buffer:
            corrente = (corrente[0], (corrente[1] + ' ' + rs).strip())
            continue
        # inizio blocco-tabella: titolo "Privilegi <forma>" o header-span slot
        # (una riga del corpo non apre una tabella: «...della tabella /
        # Privilegi del barbaro.» è testo)
        if not in_tabella and tipo != 'corpo' and (
                (titolo_tab and rs.lower().startswith(titolo_tab) and
                 len(rs) <= len(titolo_tab) + 3) or
                RE_TAB_START.match(rs)):
            in_tabella = True
            continue
        if in_tabella:
            # nel blocco-tabella: salta le righe-cella (token brevi, numeri,
            # trattini, intestazioni). RIPRENDE il testo del privilegio quando
            # compare una riga di PROSA (il testo continua dopo la tabella);
            # una riga del corpo lo è sempre, anche senza parole di servizio
            # («due tipi di armi a sua scelta in cui ha competenza,»).
            if tipo == 'corpo' or e_prosa(rs):
                in_tabella = False
                if corrente is not None:
                    buffer.append(r)
            continue
        if corrente is not None:
            rs_norm = rs.replace('\xa0', ' ')
            _PREP = ('di', 'del', 'della', 'dei', 'delle', 'degli', 'e',
                     'dello', 'd', 'a', 'da')
            nome_fin = corrente[1].split()[-1].lower() if corrente[1].split() \
                else ''
            primo_tok = rs_norm.split(' ', 1)[0].lower() if rs_norm else ''
            if (not buffer and rs_norm and rs_norm[0].islower() and
                    len(rs_norm) <= 30 and
                    (nome_fin in _PREP or primo_tok in _PREP)):
                corrente = (corrente[0],
                            (corrente[1] + ' ' + rs_norm).strip())
                continue
            buffer.append(r)
    flush()
    return voci


def _rimuovi_blocco_forme_bestiali(testo):
    """
    Rimuove dal testo del privilegio "Forma selvatica" il blocco-tabella
    "Forme bestiali" eventualmente incastonato dal layout a colonne. Il blocco
    è: il titolo "Forme bestiali" seguito dalle intestazioni di colonna
    (Livello/da/druido, Forme/conosciute, GS/max, Velocità/di/volo) e dalle
    celle-dati (cifre, frazioni, Sì/No). NON tocca il riferimento legittimo
    in prosa ("...nella tabella Forme bestiali. Inoltre...").
    """
    # parole-chiave delle intestazioni della tabella
    HDR = re.compile(r'(?:Livello|druido|Forme|conosciute|GS|max|'
                     r'Velocità|volo|da|di)', re.IGNORECASE)
    # cerca le occorrenze di "Forme bestiali" che NON sono seguite da
    # punteggiatura di frase (quelle sono il riferimento legittimo)
    for m in re.finditer(r'Forme bestiali(?![.,;])', testo):
        start = m.start()
        resto = testo[m.end():m.end() + 80]
        # se subito dopo ci sono parole-intestazione, è l'inizio del blocco
        primi = resto.split()[:4]
        if primi and sum(1 for w in primi if HDR.fullmatch(w)) >= 2:
            # estendi la fine del blocco: intestazioni + celle dati
            # (cifre/frazioni/Sì/No, eventualmente con altre parole-header)
            fine = m.end()
            coda = re.compile(
                r'^\s*(?:Livello|da|druido|Forme|conosciute|GS|max|'
                r'Velocità|di|volo|\d+(?:/\d+)?|Sì|Si|No)\b', re.IGNORECASE)
            resto_testo = testo[fine:]
            while True:
                mm = coda.match(resto_testo)
                if not mm:
                    break
                fine += mm.end()
                resto_testo = testo[fine:]
            testo = (testo[:start] + ' ' + testo[fine:]).strip()
            break
    return re.sub(r'\s{2,}', ' ', testo).strip()


def _estrai_tabella_forme_bestiali(doc, pag0, pag1):
    """
    Estrae la tabella "Forme bestiali" del Druido (colonne: Livello, Forme
    da druido conosciute, GS max, Velocità di volo). I valori stanno nella
    colonna destra (x>300) della pagina; le righe-dati hanno 4 valori
    (Livello, num forme, GS come "1/4", "Sì"/"No").

    Robusto rispetto alla versione di PyMuPDF/MuPDF: NON dipende dal titolo
    (che in MuPDF 1.25 risulta fuso con il testo dell'altra colonna), ma
    individua direttamente le righe-dati per il loro pattern molto specifico:
    Livello(int) Forme(int) GS(int|frazione) Sì|No, allineate alla stessa
    colonna x, su livelli crescenti.
    """
    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        words = page.get_text("words")
        rows = {}
        for w in words:
            rows.setdefault(round(w[1] / 2) * 2, []).append(w)
        ys = sorted(rows)
        # cerca le righe-dati ovunque sulla pagina
        candidate = []   # (y, x0, [livello, forme, gs, volo])
        for y in ys:
            ws = sorted(rows[y], key=lambda w: w[0])
            toks = [w[4] for w in ws]
            # trova una sotto-sequenza int int (int|frazione) (Sì|No)
            for i in range(len(toks) - 3):
                a, b, cc, d = toks[i], toks[i + 1], toks[i + 2], toks[i + 3]
                if (re.fullmatch(r'\d+', a) and re.fullmatch(r'\d+', b) and
                        re.fullmatch(r'\d+(?:/\d+)?', cc) and
                        d in ('Sì', 'No', 'Si')):
                    candidate.append((y, ws[i][0],
                                      [a, b, cc, d.replace('Si', 'Sì')]))
                    break
        # raggruppa le candidate per colonna (x simile) e prendi il gruppo che
        # forma una progressione di livelli plausibile (2,4,8 per il druido)
        if not candidate:
            continue
        # cluster per x
        candidate.sort(key=lambda c: c[1])
        gruppi = []
        for c in candidate:
            for g in gruppi:
                if abs(g[0][1] - c[1]) <= 25:
                    g.append(c)
                    break
            else:
                gruppi.append([c])
        for g in gruppi:
            g.sort(key=lambda c: c[0])   # per y
            livelli = [int(c[2][0]) for c in g]
            # la tabella Forme bestiali del druido ha livelli 2,4,8
            if len(g) >= 2 and livelli == sorted(livelli) and \
                    set(livelli) <= {2, 4, 6, 8, 10, 12, 14, 16, 18, 20}:
                righe_dati = [{
                    'livello': c[2][0],
                    'forme-da-druido-conosciute': c[2][1],
                    'gs-max': c[2][2],
                    'velocità-di-volo': c[2][3],
                } for c in g]
                if {2, 4, 8} <= set(livelli) or len(righe_dati) >= 3:
                    return {
                        'nome': 'Forme bestiali',
                        'intestazioni': ['livello',
                                         'forme-da-druido-conosciute',
                                         'gs-max', 'velocità-di-volo'],
                        'righe': righe_dati,
                    }
    return None


def _estrai_tabella_circolo_terra(doc, pag0, pag1):
    """
    Estrae la tabella speciale "Incantesimi del Circolo della Terra" del
    druido, che è organizzata per TIPO DI TERRENO (Terra arida, polare,
    temperata, tropicale), ciascuno con la propria progressione livello→
    incantesimi. Restituisce un dict-tabella con righe raggruppate per terreno:
      {nome, raggruppata-per: 'tipo-terra',
       terreni: [{tipo-terra, incantesimi: [{livello, incantesimi}, ...]}]}
    """
    RE_TERRA = re.compile(r'^Terra\s+(arida|polare|temperata|tropicale)$',
                          re.IGNORECASE)
    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        words = page.get_text("words")
        rows = {}
        for w in words:
            rows.setdefault(round(w[1] / 2) * 2, []).append(w)
        ys = sorted(rows)
        # individua le intestazioni di terreno (x sinistra)
        terreni_y = []
        for y in ys:
            ws = sorted(rows[y], key=lambda w: w[0])
            line = ' '.join(w[4] for w in ws).strip()
            m = RE_TERRA.match(line)
            if m and ws[0][0] < 200:
                terreni_y.append((y, m.group(1).lower()))
        if len(terreni_y) < 2:
            continue
        terreni = []
        for i, (ty, tipo) in enumerate(terreni_y):
            y_fine = terreni_y[i + 1][0] if i + 1 < len(terreni_y) else ty + 130
            incant = []
            for y in ys:
                if y <= ty or y >= y_fine:
                    continue
                ws = [w for w in sorted(rows[y], key=lambda w: w[0])
                      if w[0] < 310]
                toks = [w[4] for w in ws]
                if not toks:
                    continue
                if re.match(r'^[3579]$', toks[0]):
                    testo = ' '.join(toks[1:]).replace('\xad', '').strip()
                    incant.append({'livello': toks[0], 'incantesimi': testo})
                elif incant and ws and ws[0][0] > 110:
                    # continuazione del testo-incantesimi (anche se inizia con
                    # maiuscola, es. "Inaridire", "Tempesta di nevischio")
                    add = ' '.join(toks).replace('\xad', '').strip()
                    if incant[-1]['incantesimi']:
                        incant[-1]['incantesimi'] += ' ' + add
                    else:
                        incant[-1]['incantesimi'] = add
            if incant:
                terreni.append({'tipo-terra': tipo, 'incantesimi': incant})
        if len(terreni) >= 2:
            return {
                'nome': 'Incantesimi del Circolo della Terra',
                'raggruppata-per': 'tipo-terra',
                'terreni': terreni,
            }
    return None


def _estrai_tabella_creazione_slot(doc, pag0, pag1):
    """
    Estrae la tabella "Creazione degli slot incantesimo" dello Stregone
    (3 colonne: Livello slot incantesimo, Costo punti stregoneria,
    Liv. stregone minimo) usando le coordinate. Restituisce un dict-tabella
    nel formato {intestazioni, righe[]}, o None.
    """
    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        words = page.get_text("words")
        rows = {}
        for w in words:
            rows.setdefault(round(w[1] / 2) * 2, []).append(w)
        y_tit = None
        for y in sorted(rows):
            line = ' '.join(w[4] for w in sorted(rows[y], key=lambda w: w[0]))
            if 'Creazione degli slot incantesimo' in line:
                y_tit = y
                break
        if y_tit is None:
            continue
        # le righe-dati sono nella colonna sinistra (x<300) sotto il titolo:
        # tre numeri ai centri x ~98, ~174, ~249
        centri = [(98, 'livello-slot-incantesimo'),
                  (174, 'costo-punti-stregoneria'),
                  (249, 'liv-stregone-minimo')]
        righe_dati = []
        for y in sorted(rows):
            if y <= y_tit:
                continue
            if y > y_tit + 130:
                break
            ws = [w for w in rows[y] if w[0] < 300]
            nums = [w for w in ws if re.match(r'^\d+$', w[4].strip())]
            if len(nums) == 3:
                nums.sort(key=lambda w: w[0])
                righe_dati.append({
                    centri[0][1]: nums[0][4],
                    centri[1][1]: nums[1][4],
                    centri[2][1]: nums[2][4],
                })
        if len(righe_dati) >= 3:
            return {
                'nome': 'Creazione degli slot incantesimo',
                'intestazioni': [c[1] for c in centri],
                'righe': righe_dati,
            }
    return None


def _sezioni_sz14(doc, pag0, pag1):
    """
    Restituisce la sequenza dei section-header sz14 di un intervallo di pagine
    come lista di (testo, pagina_idx, y). Ricompone i titoli spezzati su 2
    righe sz14 contigue (es. "Sottoclasse del...: Dominio" + "della Vita").
    """
    out = []
    for i in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[i]
        for b in page.get_text("dict")['blocks']:
            for l in b.get('lines', []):
                spans = [s for s in l['spans'] if s['text'].strip()]
                head = ''
                for s in spans:
                    if 'GillSans-SemiBold' in s['font'] and \
                            round(s['size']) == 14:
                        head += s['text']
                    else:
                        break
                head = _normalizza_testo_mupdf(head).strip()
                if head:
                    out.append([head, i, l['bbox'][1]])
    return out


# Celle della tabella dei privilegi che nel PDF italiano nominano un
# privilegio in modo diverso dal suo titolo. In inglese cella e titolo
# coincidono ("Stroke of Luck", "Disciplined Survivor"): vale il titolo.
_CELLE_PRIVILEGI_RINOMINATE = {
    ('Ladro', 'Pietra della buona fortuna'): 'Colpo di fortuna',
}


def _ricomponi_titoli_a_capo(progressione, privilegi_desc):
    """
    Un titolo "Livello N: Nome" troppo lungo per la colonna va a capo nel PDF,
    e il flusso a righe lo legge come titolo corto più testo che comincia con
    il resto del nome ("Esperto di sopravvivenza" + "disciplinato La
    disciplina...", esito 90). Il nome intero è nella cella della tabella dei
    privilegi allo stesso livello: se la cella comincia con il titolo e il
    testo comincia con il resto della cella, il resto torna nel nome.
    Restituisce i titoli ricomposti (vecchio, nuovo).
    """
    fatti = []
    celle_per_livello = {}
    for riga in progressione or []:
        celle = riga.get('privilegi')
        if isinstance(celle, list):
            celle_per_livello.setdefault(str(riga.get('livello')), []).extend(celle)
    for p in privilegi_desc or []:
        nome, testo = (p.get('nome') or '').strip(), (p.get('testo') or '').strip()
        for cella in celle_per_livello.get(str(p.get('livello')), []):
            cella = re.sub(r'\s+', ' ', cella).strip()
            if not nome or not cella.lower().startswith(nome.lower() + ' '):
                continue
            resto = cella[len(nome):].strip()
            if testo.lower() == resto.lower() or testo.lower().startswith(resto.lower() + ' '):
                p['nome'] = cella
                p['testo'] = testo[len(resto):].strip()
                fatti.append((nome, cella))
                break
    return fatti


def _riallinea_celle_privilegi(nome_classe, progressione, privilegi_desc):
    """
    Porta le celle della tabella dei privilegi ai titoli dei privilegi:
      - una cella che ne unisce due con "e" ("Recuperare energie e Stile di
        combattimento") si divide, se entrambe le parti sono titoli;
      - le celle di _CELLE_PRIVILEGI_RINOMINATE prendono il nome del titolo.
    Una rinomina prevista che non trova la sua cella ferma il parsing: il
    PDF è cambiato e la tabella va riletta.
    """
    for vecchio, nuovo in _ricomponi_titoli_a_capo(progressione, privilegi_desc):
        print(f'  [titolo a capo] {nome_classe}: {vecchio!r} -> {nuovo!r}')
    titoli = {(p.get('nome') or '').strip().lower() for p in privilegi_desc or []}
    attese = {vecchio: nuovo for (classe, vecchio), nuovo in _CELLE_PRIVILEGI_RINOMINATE.items() if classe == nome_classe}
    fatte = set()
    for riga in progressione or []:
        celle = riga.get('privilegi')
        if not isinstance(celle, list):
            continue
        nuove = []
        for cella in celle:
            if cella in attese:
                fatte.add(cella)
                cella = attese[cella]
            parti = [p.strip() for p in cella.split(' e ')]
            if cella.strip().lower() not in titoli and len(parti) > 1 and all(p.lower() in titoli for p in parti):
                nuove.extend(parti)
            else:
                nuove.append(cella)
        riga['privilegi'] = nuove
    mancanti = sorted(set(attese) - fatte)
    if mancanti:
        raise SystemExit(f'tabella dei privilegi di {nome_classe}: non trovo le celle {mancanti} da riportare al titolo')
    for nuovo in attese.values():
        if nuovo.lower() not in titoli:
            raise SystemExit(f'tabella dei privilegi di {nome_classe}: il titolo {nuovo!r} non è tra i privilegi')


def parse_classi(pdf_path, debug=False):
    """
    Estrae le 12 classi. Per ciascuna separa:
      - i TRATTI di classe (tabella "Tratti del <x>": caratteristiche
        primarie, dado vita, competenze, equipaggiamento);
      - la PROGRESSIONE per livello (tabella "Privilegi del <x>");
      - i PRIVILEGI descritti ("Livello N: Nome");
      - eventuali OPZIONI (metamagia per lo stregone, suppliche occulte per
        il warlock) come modello dati separato.
    """
    print("=== CLASSI ===")
    doc = fitz.open(pdf_path)
    classi_pg = _trova_classi_pagine(doc)
    print(f"  Classi individuate: {len(classi_pg)}")

    risultati = []
    for idx, (nome, pag0) in enumerate(classi_pg):
        pag_fine = (classi_pg[idx + 1][1] - 1
                    if idx + 1 < len(classi_pg) else pag0 + 8)
        forma = _CLASSI[nome]

        # Tabella progressione (caratteristiche per livello)
        progressione = []
        for p in range(pag0, min(pag_fine + 1, len(doc))):
            prog = _parse_tabella_privilegi(doc[p], nome)
            if len(prog) >= 15:
                progressione = prog
                break
            if prog and not progressione:
                progressione = prog

        # Section-header sz14 per delimitare le regioni
        headers = _sezioni_sz14(doc, pag0, pag_fine)
        # individua i confini logici (per nome di header)
        h_priv = next((h for h in headers
                       if h[0].lower().startswith('privilegi di classe')), None)
        h_opz = next((h for h in headers
                      if h[0].lower().startswith('opzioni di')), None)
        h_lista = next((h for h in headers
                        if h[0].lower().startswith('lista degli incantesimi')),
                       None)
        h_sotto = next((h for h in headers
                        if h[0].lower().startswith('sottoclasse')), None)

        # Tratti di classe (tabella "Tratti del <x>") dal flusso testuale
        flusso = _flusso_righe(doc, pag0, pag_fine)
        righe = [f['testo'] for f in flusso]
        tratti_righe = []
        stato = 'pre'
        for r in righe:
            rs = r.strip()
            if stato == 'pre' and rs == f'Tratti {forma}':
                stato = 'tratti'
                continue
            if stato == 'tratti' and rs.startswith(f'Privilegi {forma}'):
                break
            if stato == 'tratti':
                tratti_righe.append(r)
        tratti = _parse_tratti_classe(tratti_righe)

        # Privilegi descritti: dalla sezione "Privilegi di classe" fino al
        # PROSSIMO header sz14 (Opzioni / Lista incantesimi / Sottoclasse).
        privilegi_desc = []
        riquadri_classe = []
        if h_priv:
            fine_priv = _primo_header_dopo(
                headers, h_priv, escludi_prefissi=('privilegi di classe',))
            privilegi_desc = _voci_livello_in_regione(
                doc, h_priv, fine_priv, pag_fine, forma_classe=forma, riquadri_trovati=riquadri_classe)
            for r in riquadri_classe:
                print(f"  [riquadro laterale] {nome}: «{r['titolo_flusso']}» (pagina {r['pagina']}) → descrizione della classe")

        # Riassegnazione di sotto-sezioni sz11 collocate fuori posto dal
        # layout a colonne. Es. nel Mago "Ampliare e sostituire un libro
        # degli incantesimi" appartiene al privilegio di livello 1
        # "Incantesimi" ma nel flusso finisce dopo "Studioso".
        _SOTTOSEZIONI_RIASSEGNA = {
            'Ampliare e sostituire un libro degli incantesimi': 'Incantesimi',
        }
        for marker, dest_nome in _SOTTOSEZIONI_RIASSEGNA.items():
            origine = next((p for p in privilegi_desc
                            if marker.lower() in p['testo'].lower()), None)
            dest = next((p for p in privilegi_desc
                         if p['nome'] == dest_nome), None)
            if origine and dest and origine is not dest:
                idx = origine['testo'].lower().find(marker.lower())
                blocco = origine['testo'][idx:].strip()
                origine['testo'] = origine['testo'][:idx].strip()
                dest['testo'] = (dest['testo'].rstrip() + ' ' + blocco).strip()

        # Druido: tabella "Forme bestiali" → privilegio "Forma selvatica"
        if nome == 'Druido':
            tab_fb = _estrai_tabella_forme_bestiali(doc, pag0, pag_fine)
            fs = next((p for p in privilegi_desc
                       if p['nome'] == 'Forma selvatica'), None)
            if tab_fb and fs:
                fs['tabelle'] = [tab_fb]
                fs['testo'] = _rimuovi_blocco_forme_bestiali(fs['testo'])
            elif debug:
                print(f"    [DEBUG Druido] Forme bestiali trovata: "
                      f"{tab_fb is not None}, privilegio 'Forma selvatica' "
                      f"trovato: {fs is not None} (pag {pag0+1}-{pag_fine+1})")

        # Tabelle embedded specifiche nei privilegi di classe.
        # Stregone: "Creazione degli slot incantesimo" appartiene al
        # privilegio di livello 2 "Fonte di magia".
        if nome == 'Stregone':
            tab_slot = _estrai_tabella_creazione_slot(doc, pag0, pag_fine)
            if tab_slot:
                fm = next((p for p in privilegi_desc
                           if p['nome'] == 'Fonte di magia'), None)
                if fm:
                    fm['tabelle'] = [tab_slot]

        # Opzioni (metamagia / suppliche occulte) come modello separato
        opzioni = None
        if h_opz:
            fine_opz = _primo_header_dopo(headers, h_opz)
            voci_opz = _voci_a_titolo_regione(doc, h_opz, fine_opz, pag_fine)
            if voci_opz:
                # estrai un eventuale "Prerequisito: ..." iniziale come campo
                nomi_opz = sorted((x.get('nome') or '' for x in voci_opz), key=len, reverse=True)
                for v in voci_opz:
                    mp = re.match(
                        r'^\s*Prerequisito\s*:\s*([^.]+?)\s+'
                        r'(?=[A-ZÀ][a-zà])',
                        v.get('testo', ''))
                    if mp:
                        prerequisito = mp.group(1).strip()
                        resto = v['testo'][mp.end():].strip()
                        # "supplica del Patto del tomo": il nome della
                        # supplica richiesta comincia in maiuscolo e la
                        # ricerca qui sopra si fermava prima (esito 73)
                        if re.search(r'\bsupplica(?: del(?:la)?)?$', prerequisito):
                            citata = next((n for n in nomi_opz if n and resto.startswith(n + ' ')), None)
                            if citata is None:
                                raise ValueError(f"supplica {v.get('nome')!r}: il prerequisito cita una supplica che non si trova")
                            prerequisito += ' ' + citata
                            resto = resto[len(citata):].strip()
                        v['prerequisito'] = prerequisito
                        v['testo'] = resto
                opzioni = {
                    'nome-sezione': h_opz[0],
                    'voci': voci_opz,
                }

        _riallinea_celle_privilegi(nome, progressione, privilegi_desc)
        classe = {
            'tipo': 'classi',
            'nome': nome,
            'pagina': pag0 + 1,
            # i riquadri laterali del capitolo della classe (Giuramenti
            # infranti, Ampliare e sostituire un libro degli incantesimi)
            'descrizione': _testo_riquadri(riquadri_classe),
            **tratti,
            'progressione': progressione or None,
            'privilegi': privilegi_desc or None,
            'opzioni': opzioni,
            'documentazione-di-riferimento': 'DND 2024',
        }
        classe = {k: v for k, v in classe.items() if v is not None}
        risultati.append(classe)
        if debug:
            print(f"  [OK] {nome} | tratti:{len(tratti)} "
                  f"liv:{len(progressione)} privilegi:{len(privilegi_desc)}"
                  + (f" opzioni:{len(opzioni['voci'])}" if opzioni else ""))
    doc.close()
    print(f"  Classi trovate: {len(risultati)}")
    return risultati


def _primo_header_dopo(headers, h_corrente, escludi_prefissi=()):
    """Restituisce il primo header sz14 che viene dopo h_corrente (per
    pagina, y), saltando quelli con prefissi in escludi_prefissi."""
    pc, yc = h_corrente[1], h_corrente[2]
    cand = []
    for h in headers:
        if h is h_corrente:
            continue
        if (h[1], h[2]) <= (pc, yc):
            continue
        if any(h[0].lower().startswith(p) for p in escludi_prefissi):
            continue
        cand.append(h)
    cand.sort(key=lambda h: (h[1], h[2]))
    return cand[0] if cand else None


def _chiave_riga(testo):
    """Una riga senza spazi né trattini morbidi: i titoli in maiuscoletto
    del PDF hanno le parole attaccate nella lettura per span."""
    return re.sub(r'[\s\xad-]+', '', testo or '')


def _riquadri_laterali(doc, pag0, pag1):
    """
    I riquadri laterali di un intervallo di pagine (0-based, inclusi): un
    titolo in GillSans-Bold-SC (corpo ~11, con l'eventuale seconda riga più
    piccola) seguito dalle righe in GillSans corpo ~9 della stessa colonna,
    come «Giuramenti infranti» del paladino e «Ampliare e sostituire un libro
    degli incantesimi» del mago. Nella lettura a colonne finivano in mezzo al
    testo dei privilegi (esito 93): sono testo della classe, non di un
    privilegio. Restituisce [{titolo, righe, chiavi}], con le chiavi
    (_chiave_riga) di tutte le righe del riquadro per toglierle dal flusso.
    """
    out = []
    for i in range(pag0, min(pag1 + 1, len(doc))):
        meta = doc[i].rect.width / 2
        pezzi = []
        for b in doc[i].get_text('dict')['blocks']:
            for l in b.get('lines', []):
                sp = [s for s in l['spans'] if s['text'].strip()]
                if sp:
                    pezzi.append((l['bbox'], sp[0]['font'], sp[0]['size'], ''.join(s['text'] for s in sp)))
        # i pezzi sulla stessa riga della stessa colonna diventano una riga
        # sola, come nella lettura a testo («Copiare il libro.» in grassetto
        # e il resto della riga sono due pezzi)
        pezzi.sort(key=lambda r: (r[0][0] >= meta, round(r[0][1]), r[0][0]))
        righe = []
        for p in pezzi:
            u = righe[-1] if righe else None
            if u and (u[0][0] >= meta) == (p[0][0] >= meta) and abs(u[0][1] - p[0][1]) < 2.5:
                righe[-1] = ((u[0][0], u[0][1], max(u[0][2], p[0][2]), max(u[0][3], p[0][3])), u[1], u[2], u[3] + ' ' + p[3])
            else:
                righe.append(p)
        righe.sort(key=lambda r: (r[0][0] >= meta, r[0][1]))
        k = 0
        while k < len(righe):
            bbox, font, size, testo = righe[k]
            if 'Bold-SC' not in font or size < 10.5:
                k += 1
                continue
            titolo, chiavi, corpo = [testo], [_chiave_riga(testo)], []
            x0, y = bbox[0], bbox[3]
            k += 1
            # la seconda riga del titolo (maiuscoletto più piccolo)
            while k < len(righe) and 'Bold-SC' in righe[k][1] and abs(righe[k][0][0] - x0) < 15:
                titolo.append(righe[k][3]); chiavi.append(_chiave_riga(righe[k][3])); y = righe[k][0][3]; k += 1
            while k < len(righe):
                bb, f, s, t = righe[k]
                # testo del riquadro: GillSans di corpo piccolo, anche in grassetto
                # (le etichette dei paragrafi, «Copiare un incantesimo nel libro.»)
                if not (f.startswith('GillSans') and '-SC' not in f and s < 9.6
                        and abs(bb[0] - x0) < 15 and bb[1] - y < 20):
                    break
                corpo.append(_normalizza_testo_mupdf(t)); chiavi.append(_chiave_riga(_normalizza_testo_mupdf(t))); y = bb[3]; k += 1
            if corpo:
                out.append({'titolo': ' '.join(titolo), 'righe': corpo, 'chiavi': chiavi, 'pagina': i + 1})
    return out


def _togli_riquadri(flusso, riquadri):
    """Toglie dal flusso le righe dei riquadri: la sequenza contigua delle
    loro righe (titolo e testo, nell'ordine), non ogni riga con lo stesso
    testo (la seconda riga di un titolo può essere una parola sola).
    Restituisce (flusso, titoli): per ogni riquadro trovato, il titolo con
    gli spazi com'è nel flusso."""
    chiavi = [_chiave_riga(f['testo']) for f in flusso]
    togli, titoli = set(), {}
    for n, r in enumerate(riquadri):
        # il testo del riquadro senza spazi: le righe del flusso che,
        # contigue, lo compongono esattamente (le righe possono spezzarsi
        # in modo diverso nelle due letture)
        intero = ''.join(r['chiavi'])
        titolo = ''.join(r['chiavi'][:len(r['chiavi']) - len(r['righe'])])
        trovato = None
        for i in range(len(chiavi)):
            if i in togli or not chiavi[i] or not intero.startswith(chiavi[i]):
                continue
            acc, j = '', i
            while j < len(chiavi) and intero.startswith(acc + chiavi[j]) and j not in togli:
                acc += chiavi[j]
                j += 1
                if acc == intero:
                    trovato = (i, j)
                    break
            if trovato:
                break
        if trovato:
            i, j = trovato
            togli.update(range(i, j))
            # il titolo: le prime righe del flusso che ne compongono la chiave
            acc, k = '', i
            while k < j and len(acc) < len(titolo):
                acc += chiavi[k]
                k += 1
            titoli[n] = ' '.join(flusso[x]['testo'] for x in range(i, k))
        else:
            raise SystemExit(f"riquadro laterale «{r['titolo']}» (pagina {r['pagina']}): le sue righe non sono contigue nel flusso del testo, va riletto")
    return [f for j, f in enumerate(flusso) if j not in togli], titoli


def _testo_riquadri(riquadri):
    """La descrizione della classe dai suoi riquadri laterali: «Titolo.
    Testo» per ciascuno, con il titolo letto dal flusso (parole separate)."""
    parti = [f"{r.get('titolo_flusso', r['titolo']).strip().rstrip('.')}. {_testo_pulito(r['righe'])}" for r in riquadri]
    return '\n\n'.join(parti) or None


class _Riga(str):
    """Riga del flusso con il tipo dato dal font: 'corpo' (Cambria, il testo
    dei privilegi), 'tabella' (GillSans piccolo: celle e intestazioni delle
    tabelle), 'titolo' (GillSans-SemiBold dei titoli «Livello N: Nome»)."""
    tipo = None


def _tipo_da_font(font, corpo):
    if font.startswith('Cambria'):
        return 'corpo'
    if font.startswith('GillSans-SemiBold') and corpo >= 11.5:
        return 'titolo'
    if font.startswith('GillSans') and corpo < 11.5:
        # celle (9,5), intestazioni (9,2), titoli di tabella (10,5)
        return 'tabella'
    return 'altro'


def _assegna_tipi_per_font(doc, flusso, pag_inizio, pag_fine):
    """Dà a ogni riga del flusso (di _flusso_righe) il tipo letto dal font
    ('corpo', 'tabella', 'titolo', 'altro'), in f['tipo']. Le righe si
    rileggono con lo stesso ritaglio per colonna e gli stessi filtri, quindi
    nello stesso ordine: se i testi coincidono il tipo si assegna per
    posizione, altrimenti per testo (un testo con font diversi resta senza)."""
    lette = []
    for i in range(pag_inizio, min(pag_fine + 1, len(doc))):
        page = doc[i]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        # stesso ritaglio per colonna di _colonne: le celle tagliate dal
        # confine («nanza d'armi») hanno così lo stesso testo del flusso
        for rect in (fitz.Rect(0, 0, sep - _GUTTER, h), fitz.Rect(sep + _GUTTER, 0, w, h)):
            for b in page.get_text('dict', clip=rect)['blocks']:
                for l in b.get('lines', []):
                    testo = _normalizza_testo_mupdf(''.join(s['text'] for s in l['spans']))
                    if not testo or RE_IGNORA.match(testo) or re.match(r'^\d{1,4}$', testo):
                        continue
                    pezzi = [s for s in l['spans'] if s['text'].strip()]
                    # il font del pezzo più lungo della riga
                    maggiore = max(pezzi, key=lambda s: len(s['text'].strip()))
                    lette.append((testo, _tipo_da_font(maggiore['font'], maggiore['size'])))
    if [t for t, _ in lette] == [f['testo'] for f in flusso]:
        for f, (_, tipo) in zip(flusso, lette):
            f['tipo'] = tipo
        return
    per_testo = {}
    for testo, tipo in lette:
        prima = per_testo.get(testo)
        per_testo[testo] = tipo if prima in (None, tipo) else None
    for f in flusso:
        f['tipo'] = per_testo.get(f['testo'])


def _voci_livello_in_regione(doc, h_start, h_end, pag_fine, forma_classe=None, riquadri_trovati=None):
    """
    Estrae le voci "Livello N: Nome" (privilegi) nella regione delimitata
    da h_start (escluso) e h_end (escluso). Restituisce lista
    {livello, nome, testo}. Le righe dei riquadri laterali non entrano nei
    privilegi: se riquadri_trovati è una lista, vi si aggiungono i riquadri
    con il titolo letto dal flusso.
    """
    pag_start = h_start[1]
    pag_end = h_end[1] if h_end else pag_fine
    righe = []
    flusso = _flusso_righe(doc, pag_start, min(pag_end, len(doc) - 1))
    _assegna_tipi_per_font(doc, flusso, pag_start, min(pag_end, len(doc) - 1))
    riquadri = _riquadri_laterali(doc, pag_start, min(pag_end, len(doc) - 1))
    if riquadri:
        flusso, titoli = _togli_riquadri(flusso, riquadri)
        if riquadri_trovati is not None:
            for n, r in enumerate(riquadri):
                r['titolo_flusso'] = titoli.get(n, r['titolo'])
                riquadri_trovati.append(r)
    attivo = False
    nome_end = h_end[0] if h_end else None
    for f in flusso:
        rs = f['testo'].strip()
        if not attivo:
            if rs.startswith(h_start[0][:20]):
                attivo = True
            continue
        # Stop SOLO sul vero titolo di sezione successivo: la riga deve
        # COINCIDERE col titolo (a meno di spazi/punteggiatura), non solo
        # iniziare con le stesse parole (il testo di un privilegio può citare
        # "lista degli incantesimi da druido" senza essere quel titolo).
        if nome_end and not rs.startswith('Livello'):
            a = re.sub(r'[\s:,.]+$', '', rs.lower()).strip()
            b = re.sub(r'[\s:,.]+$', '', nome_end.lower()).strip()
            # accetta anche il titolo seguito dal nome sottoclasse spezzato
            if a == b or (b.startswith('sottoclasse') and a.startswith(b)):
                break
        riga = _Riga(f['testo'])
        riga.tipo = f.get('tipo')
        righe.append(riga)
    return _parse_descrizioni_privilegi(righe, forma_classe=forma_classe)


def _voci_a_titolo_regione(doc, h_start, h_end, pag_fine):
    """Estrae voci {nome, testo} (titoli sz12) nella regione tra due header
    sz14. Usato per le opzioni di classe (metamagia, suppliche occulte)."""
    pag_start = h_start[1] + 1   # 1-based
    pag_end = (h_end[1] if h_end else pag_fine) + 1
    voci = _voci_a_titolo(doc, pag_start, pag_end, size_titolo=12,
                          start_label=h_start[0],
                          stop_labels=[h_end[0]] if h_end else None)
    # rimuovi: l'eco del titolo di sezione, le voci vuote, e i privilegi
    # di classe "Livello N: ..." che NON sono opzioni ma feature finite per
    # errore in questa regione a causa del flusso a colonne.
    return [v for v in voci
            if v['nome'].lower() != h_start[0].lower() and v['testo']
            and not re.match(r'^Livello\s+\d+\s*:', v['nome'])]


# ============================================================================
# SPECIE
# ============================================================================

_SPECIE = ['Dragonide', 'Nano', 'Elfo', 'Gnomo', 'Goliath', 'Halfling',
           'Orco', 'Tiefling', 'Umano']

RE_SP_TIPO = re.compile(r'^Tipo di creatura\s*:\s*(.*)', re.IGNORECASE)
RE_SP_TAGLIA = re.compile(r'^Taglia\s*:\s*(.*)', re.IGNORECASE)
RE_SP_VELOCITA = re.compile(r'^Velocità\s*:\s*(.*)', re.IGNORECASE)


def _ripulisci_tratto_da_tabella(testo, titolo_tab):
    """
    Rimuove dal testo di un tratto di specie il blocco-tabella incastonato dal
    layout a colonne. Il titolo della tabella compare DUE volte: una nella
    prosa legittima ("...dalla tabella Antenati draconici. La tua decisione
    definisce...") e una come intestazione della tabella vera e propria.
    Bisogna tagliare all'ULTIMA occorrenza (quella della tabella), preservando
    la prosa che cita il titolo a metà frase.
    """
    if not testo:
        return testo
    # trova l'ultima occorrenza del titolo seguita da contenuto-tabella
    # (cioè NON seguita da ". " o ", " minuscolo di prosa). Se il titolo
    # compare una sola volta, taglia lì.
    occorrenze = [m.start() for m in re.finditer(re.escape(titolo_tab), testo)]
    if not occorrenze:
        return re.sub(r'\s{2,}', ' ', testo).strip()
    # scegli l'occorrenza-tabella: l'ultima che NON è seguita da prosa
    # (prosa = subito dopo arriva ". " o ", " minuscolo di continuazione)
    taglio = None
    for pos in occorrenze:
        dopo = testo[pos + len(titolo_tab):pos + len(titolo_tab) + 3]
        # se subito dopo c'è ". " o ", " la citazione è in prosa → non tagliare
        if re.match(r'\s*[.,]\s', dopo):
            continue
        taglio = pos
        break
    # se TUTTE le occorrenze sono in prosa (il titolo è solo citato, la tabella
    # non è incastonata nel testo), NON tagliare: il testo è già pulito.
    if taglio is None:
        return re.sub(r'\s{2,}', ' ', testo).strip()
    testo = testo[:taglio].strip()
    return re.sub(r'\s{2,}', ' ', testo).strip()


def _estrai_tabella_antenati_draconici(doc, pag0, pag1):
    """
    Tabella "Antenati draconici" del Dragonide: due coppie affiancate di
    colonne (Drago, Tipo di danni). Restituisce
    {titolo, righe:[{drago, tipo-di-danni}, ...]} con 10 droghi.
    """
    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        words = page.get_text("words")
        rows = {}
        for w in words:
            rows.setdefault(round(w[1] / 2) * 2, []).append(w)
        ys = sorted(rows)
        y_hdr = None
        for y in ys:
            line = ' '.join(w[4] for w in sorted(rows[y], key=lambda w: w[0]))
            # header: "Drago Tipo di danni Drago Tipo di danni"
            if line.strip().startswith('Drago Tipo di danni'):
                y_hdr = y
                break
        if y_hdr is None:
            continue
        coppie = []   # (drago, tipo)
        for y in ys:
            if y <= y_hdr or y > y_hdr + 90:
                continue
            ws = [w for w in sorted(rows[y], key=lambda w: w[0]) if w[0] < 300]
            toks = [w[4] for w in ws]
            xs = [w[0] for w in ws]
            # coppia sinistra: drago@~67, tipo@~110; coppia destra: drago@~189
            sin = [t for t, x in zip(toks, xs) if x < 180]
            des = [t for t, x in zip(toks, xs) if 180 <= x < 300]
            if len(sin) >= 2:
                coppie.append({'drago': sin[0],
                               'tipo-di-danni': ' '.join(sin[1:])})
            if len(des) >= 2:
                coppie.append({'drago': des[0],
                               'tipo-di-danni': ' '.join(des[1:])})
        if len(coppie) >= 4:
            return {'titolo': 'Antenati draconici', 'righe': coppie}
    return None


def _testo_tratto_da_flusso(doc, pag0, pag1, nome_tratto, nome_stop):
    """
    Recupera il testo completo di un tratto di specie dall'ordine di lettura
    lineare (get_text 'text'), da `nome_tratto` fino a `nome_stop`. Usato per
    i tratti che il parser font-based tronca a causa di tabelle interlacciate
    sulla stessa pagina. Rimuove il nome del tratto iniziale e l'eventuale
    blocco-tabella elfica/immonda che si infila.
    """
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text")
        i1 = txt.find(nome_tratto)
        if i1 == -1:
            continue
        i2 = txt.find(nome_stop, i1 + len(nome_tratto))
        blocco = txt[i1:i2] if i2 != -1 else txt[i1:]
        # normalizza sillabazione e a-capo
        b = blocco.replace('\xad\n', '').replace('\xad', '')
        b = b.replace('\xa0', ' ')
        b = re.sub(r'\s*\n\s*', ' ', b)
        b = re.sub(r'\s{2,}', ' ', b).strip()
        # togli il nome-tratto iniziale ("Lignaggio gnomesco. ")
        b = re.sub(r'^' + re.escape(nome_tratto) + r'\s*[.:]?\s*', '', b)
        # rimuovi eventuale blocco-tabella "Lignaggi elfici ... " infilato
        for tit in ('Lignaggi elfici', 'Retaggi immondi', 'Antenati draconici'):
            mt = re.search(re.escape(tit) + r'(?!\s*[.,]\s)', b)
            if mt:
                b = b[:mt.start()].strip()
        return b.strip()
    return None


def _estrai_tabella_lignaggi(doc, pag0, pag1, titolo_atteso, nomi_lignaggio):
    """
    Estrae una tabella di lignaggi/retaggi (Lignaggi elfici, Retaggi immondi)
    con colonne: Nome | Livello 1 | Livello 3 | Livello 5. Restituisce
    {titolo, righe:[{lignaggio, livello-1, livello-3, livello-5}, ...]}.

    Usa get_text("text") (ordine di lettura lineare), molto più affidabile del
    raggruppamento per coordinate per queste tabelle interlacciate. Struttura:
    intestazioni (Lignaggio/Livello 1/3/5), poi per ogni riga: Nome,
    testo-livello-1 (termina con un punto), livello-3, livello-5.
    """
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text")
        idx = txt.find(titolo_atteso + '\n')
        if idx == -1:
            continue
        linee = [l.rstrip() for l in txt[idx:].split('\n')]
        # ricomponi i nomi-lignaggio spezzati su più righe (es. "Elfo dei\n
        # boschi" → "Elfo dei boschi"); \s+ copre sia spazi sia newline
        testo = '\n'.join(linee)
        for nm in nomi_lignaggio:
            if ' ' in nm:
                pat = re.escape(nm).replace(r'\ ', r'\s+')
                testo = re.sub(pat, nm, testo)
        linee = [l for l in testo.split('\n')]

        # individua le righe-nome
        idx_nomi = []
        for i, l in enumerate(linee):
            ls = l.strip()
            if ls in nomi_lignaggio:
                idx_nomi.append((i, ls))
        if len(idx_nomi) < len(nomi_lignaggio):
            continue

        righe = []
        for k, (ri, nm) in enumerate(idx_nomi):
            fine = idx_nomi[k + 1][0] if k + 1 < len(idx_nomi) else None
            # raccogli le righe-contenuto dopo il nome fino al prossimo nome
            corpo = []
            j = ri + 1
            while (fine is None or j < fine) and j < len(linee):
                s = linee[j].strip().replace('\xa0', ' ')
                if s == '':
                    if fine is None:   # fine tabella
                        break
                else:
                    corpo.append(s)
                j += 1
            if not corpo:
                continue
            # livello-1 = tutte le righe fino all'ULTIMA che termina con un
            # punto (gli incantesimi di liv-3/5 non hanno punto finale).
            ultimo_punto = -1
            for ci, s in enumerate(corpo):
                if s.endswith('.'):
                    ultimo_punto = ci
            if ultimo_punto >= 0:
                l1_righe = corpo[:ultimo_punto + 1]
                resto_righe = corpo[ultimo_punto + 1:]
            else:
                l1_righe = corpo
                resto_righe = []
            liv1 = ' '.join(l1_righe).strip()
            # resto_righe = livello-3 + livello-5; livello-5 = ultima riga,
            # livello-3 = il resto (può essere spezzato su più righe)
            if len(resto_righe) >= 2:
                liv5 = resto_righe[-1]
                liv3 = ' '.join(resto_righe[:-1])
            elif len(resto_righe) == 1:
                liv3 = resto_righe[0]
                liv5 = ''
            else:
                liv3 = liv5 = ''
            righe.append({
                'lignaggio': nm,
                'livello-1': re.sub(r'\s{2,}', ' ', liv1).strip(),
                'livello-3': re.sub(r'\s{2,}', ' ', liv3).strip(),
                'livello-5': re.sub(r'\s{2,}', ' ', liv5).strip(),
            })
        if len(righe) >= len(nomi_lignaggio):
            return {'titolo': titolo_atteso, 'righe': righe}
    return None


# incantesimi di 3º e 5º livello delle tabelle Lignaggi elfici e Retaggi
# immondi: ultime celle della tabella quando finisce dentro il testo di un
# altro tratto della stessa pagina
_CELLE_TABELLE_LIGNAGGI = (
    'Luminescenza', 'Oscurità', 'Individuazione del magico', 'Passo velato',
    'Passo veloce', 'Passare senza tracce', 'Raggio di infermità',
    'Blocca persone', 'Vita falsata', 'Raggio di affaticamento',
    'Intimorire infernale',
)


def parse_specie(pdf_path, debug=False):
    """Estrae le specie (Origini dei personaggi) con tratti speciali."""
    print("=== SPECIE ===")
    doc = fitz.open(pdf_path)
    pag_inizio = (trova_pagina_marker(pdf_path, "Origini dei personaggi",
                                      da_pagina=80) or 92)
    pag_fine = (trova_pagina_marker(pdf_path, "Talenti",
                                    da_pagina=pag_inizio + 1) or 98) - 1
    flusso = _flusso_righe(doc, pag_inizio, pag_fine)

    righe = list(flusso)
    n = len(righe)
    # Individua le posizioni (nome, pagina) di ogni specie nel flusso
    posizioni = []
    for i in range(n):
        rs = righe[i]['testo'].strip()
        if rs in _SPECIE and i + 1 < n and \
                RE_SP_TIPO.match(righe[i + 1]['testo'].strip()):
            posizioni.append((i, rs, righe[i]['pagina']))

    risultati = []
    for idx, (i, nome, pagina) in enumerate(posizioni):
        fine = posizioni[idx + 1][0] if idx + 1 < len(posizioni) else n
        # metadati + intro dal flusso testuale
        tipo_cr = taglia = velocita = None
        intro_righe = []
        j = i + 1
        while j < fine:
            t = righe[j]['testo'].strip()
            m = RE_SP_TIPO.match(t)
            if m:
                tipo_cr = m.group(1).strip()
                j += 1
                continue
            m = RE_SP_TAGLIA.match(t)
            if m:
                taglia = m.group(1).strip()
                j += 1
                # la riga della taglia può andare a capo ("Media (...) o
                # Piccola (...), a tua scelta quando scegli la specie" di
                # Umano e Tiefling): prosegue fino alla riga della velocità
                while j < fine and not RE_SP_VELOCITA.match(righe[j]['testo'].strip()) \
                        and not RE_SP_TIPO.match(righe[j]['testo'].strip()) \
                        and len(taglia) < 200:
                    taglia = (taglia + ' ' + righe[j]['testo'].strip()).strip()
                    j += 1
                continue
            m = RE_SP_VELOCITA.match(t)
            if m:
                velocita = m.group(1).strip()
                j += 1
                continue
            # intro = righe prima del primo tratto; ci fermiamo all'intro tipico
            intro_righe.append(righe[j]['testo'])
            if 'tratti' in t.lower() and 'speciali' in t.lower():
                break
            j += 1

        # tratti via font (bold-italic), delimitati dal nome della prossima specie
        prossima = posizioni[idx + 1][1] if idx + 1 < len(posizioni) else None
        pag_voci_fine = (posizioni[idx + 1][2]
                         if idx + 1 < len(posizioni) else pag_fine + 1)
        tratti = _voci_da_font(
            doc, pagina, pag_voci_fine,
            font_heading='BoldItalic',
            start_label=nome,
            stop_labels=([prossima] if prossima else []),
        )
        # ripulisci eventuale intro catturata come tratto senza nome
        tratti = [v for v in tratti if v['nome']]
        # rimuovi le tabelle generiche estratte da _voci_da_font: per le specie
        # usiamo SOLO gli estrattori dedicati (campo 'tabella' singolo).
        for tr in tratti:
            tr.pop('tabelle', None)

        # Tabelle embedded specifiche per specie (pagina è 1-based nel flusso,
        # gli estrattori usano indici 0-based). La tabella può trovarsi anche
        # 1-2 pagine dopo l'inizio della specie, quindi allarghiamo il range.
        tabelle_specie = {}
        p0 = pagina - 1
        p1 = min(pag_voci_fine - 1 + 2, len(doc) - 1)
        if nome == 'Dragonide':
            t = _estrai_tabella_antenati_draconici(doc, p0, p1)
            if t:
                tabelle_specie['Discendenza draconica'] = t
        elif nome == 'Elfo':
            t = _estrai_tabella_lignaggi(
                doc, p0, p1, 'Lignaggi elfici',
                ['Drow', 'Elfo alto', 'Elfo dei boschi'])
            if t:
                tabelle_specie['Lignaggio elfico'] = t
        elif nome == 'Tiefling':
            t = _estrai_tabella_lignaggi(
                doc, p0, p1, 'Retaggi immondi',
                ['Abissale', 'Ctonio', 'Infernale'])
            if t:
                tabelle_specie['Retaggio immondo'] = t

        # aggancia ogni tabella al tratto corrispondente e ripulisci il testo
        for nome_tratto, tab in tabelle_specie.items():
            for tr in tratti:
                if tr['nome'] == nome_tratto:
                    tr['tabella'] = tab
                    # rimuovi dal testo il titolo-tabella e l'eventuale coda
                    tr['testo'] = _ripulisci_tratto_da_tabella(
                        tr['testo'], tab['titolo'])
                    break

        # Pulizia generale: rimuovi dai tratti il bleed di tabelle
        # retaggi/lignaggi/antenati (es. nell'Umano "Versatile" o nel Tiefling
        # "Scurovisione" si infila la tabella della pagina condivisa).
        for tr in tratti:
            # taglia ai titoli-tabella quando NON sono citazione in prosa
            for tit in ('Retaggi immondi', 'Lignaggi elfici',
                        'Antenati draconici', 'Lignaggi gnomeschi'):
                mt = re.search(re.escape(tit) + r'(?!\s*[.,]\s)', tr['testo'])
                if mt:
                    tr['testo'] = tr['testo'][:mt.start()].strip()
            # taglia alle intestazioni di colonna "Livello N Livello M"; se
            # dopo le celle della tabella il testo del tratto riprende (es. la
            # Discendenza gigantica del Goliath: "...cadere prona. Livello 3
            # Livello 5 ... Passo veloce Passare senza tracce Fuoco bruciante
            # (gigante del fuoco)..."), toglie solo il segmento della tabella
            # invece di perdere il resto del tratto (4 doni su 6)
            mt = re.search(r'\s*Livello\s+3\s+Livello\s+5\b', tr['testo'])
            if mt:
                resto = tr['testo'][mt.end():]
                fine_celle = 0
                for cella in _CELLE_TABELLE_LIGNAGGI:
                    for mc in re.finditer(re.escape(cella), resto[:400]):
                        fine_celle = max(fine_celle, mc.end())
                if fine_celle and resto[fine_celle:].strip():
                    tr['testo'] = (tr['testo'][:mt.start()].strip() + ' ' +
                                   resto[fine_celle:].strip())
                else:
                    tr['testo'] = tr['testo'][:mt.start()].strip()
            mt2 = re.search(r'\s*Livello\s+1\s+Livello\s+3\b', tr['testo'])
            if mt2:
                tr['testo'] = tr['testo'][:mt2.start()].strip()
            tr['testo'] = re.sub(r'\s{2,}', ' ', tr['testo']).strip()

        # Gnomo: il tratto "Lignaggio gnomesco" viene troncato dal parser
        # font-based perché la tabella "Lignaggi elfici" (stessa pagina)
        # interrompe il flusso a colonne. Recupera il testo completo
        # dall'ordine di lettura lineare (get_text 'text').
        if nome == 'Gnomo':
            for tr in tratti:
                if tr['nome'] == 'Lignaggio gnomesco':
                    completo = _testo_tratto_da_flusso(
                        doc, p0, p1, 'Lignaggio gnomesco', 'Scurovisione')
                    if completo and len(completo) > len(tr['testo']):
                        tr['testo'] = completo
                    break

        # Orco: la frase sull'uso del tratto (numero di volte pari al bonus di
        # competenza...) compare come riga orfana all'inizio della specie ma
        # appartiene al tratto "Scarica di adrenalina".
        if nome == 'Orco':
            coda = ('Il personaggio può usare questo tratto un numero di '
                    'volte pari al valore del suo bonus di competenza e '
                    'recupera tutti gli utilizzi spesi quando completa un '
                    'riposo breve o lungo.')
            sa = next((t for t in tratti
                       if t['nome'] == 'Scarica di adrenalina'), None)
            if sa and 'riposo breve o lungo' not in sa['testo']:
                sa['testo'] = (sa['testo'].rstrip() + ' ' + coda).strip()

        specie = {
            'tipo': 'specie',
            'nome': nome,
            'pagina': pagina,
            'tipo-creatura': tipo_cr,
            'taglia': taglia,
            'velocità': velocita,
            'descrizione': '',
            'tratti': tratti or None,
            'documentazione-di-riferimento': 'DND 2024',
        }
        # mantieni 'descrizione' anche se vuota (campo previsto dallo schema)
        specie = {k: v for k, v in specie.items()
                  if v is not None or k == 'descrizione'}
        risultati.append(specie)
        if debug:
            print(f"  [OK] {nome} | {tipo_cr} {taglia} "
                  f"| tratti:{len(tratti)}")

    doc.close()
    print(f"  Specie trovate: {len(risultati)}")
    return risultati


# ============================================================================
# LINGUAGGI
# ============================================================================

def parse_linguaggi(pdf_path, debug=False):
    """Estrae le lingue (standard e rare) dalle tabelle del SRD."""
    print("=== LINGUAGGI ===")
    doc = fitz.open(pdf_path)
    risultati = []

    # Cerca la pagina con "Lingue standard" (tabella)
    for p in range(15, 30):
        txt = _normalizza_testo_mupdf(doc[p].get_text("text"))
        if 'Lingue standard' not in txt:
            continue

        # --- Lingue standard ---
        m = re.search(r'Lingue standard\s*\n.*?Lingua\s*\n(.*?)'
                      r'(?=La tabella Lingue rare|Lingue rare)', txt,
                      re.DOTALL)
        if m:
            blocco = m.group(1)
            # le righe alternano "intervallo-dado" e "Lingua"
            for ln in blocco.split('\n'):
                ln = ln.strip()
                if not ln or re.match(r'^[\d–\-—]+$', ln):
                    continue
                if ln.lower() in ('lingua', '1d12'):
                    continue
                risultati.append({
                    'tipo': 'linguaggi',
                    'nome': ln,
                    'categoria': 'standard',
                    'pagina': p + 1,
                    'documentazione-di-riferimento': 'DND 2024',
                })

        # --- Lingue rare --- (tabella su due colonne "Lingua / Lingua",
        # può trovarsi nella pagina successiva)
        for q in (p, p + 1):
            if q >= len(doc):
                continue
            txt2 = _normalizza_testo_mupdf(doc[q].get_text("text"))
            m2 = re.search(
                r'Lingue rare\s*\n((?:\s*Lingua\s*\n)+)(.*?)'
                r'(?=\n\*|\nFase \d|\nPunteggi|$)', txt2, re.DOTALL)
            if not m2:
                continue
            blocco = m2.group(2)
            for ln in blocco.split('\n'):
                ln = ln.strip().rstrip('*').strip()
                if not ln or ln.lower() == 'lingua':
                    continue
                if re.match(r'^[\d–\-—]+$', ln):
                    continue
                # ferma se incontriamo la nota a piè di tabella o altro
                if ln.startswith('*') or ln.lower().startswith('il primordiale'):
                    break
                if any(x['nome'].lower() == ln.lower() for x in risultati):
                    continue
                risultati.append({
                    'tipo': 'linguaggi',
                    'nome': ln,
                    'categoria': 'rara',
                    'pagina': q + 1,
                    'documentazione-di-riferimento': 'DND 2024',
                })
            if any(x['categoria'] == 'rara' for x in risultati):
                break
        break

    doc.close()
    if debug:
        for x in risultati:
            print(f"  [OK] {x['nome']} ({x['categoria']})")
    print(f"  Lingue trovate: {len(risultati)}")
    return risultati


# ============================================================================
# ESTRATTORE DI VOCI BASATO SUI FONT (nome-tratto = span in grassetto-corsivo)
# ============================================================================

def _voci_da_font(doc, pag_inizio_1b, pag_fine_1b, font_heading='BoldItalic',
                  start_label=None, stop_labels=None):
    """
    Estrae voci {nome, testo} leggendo le colonne delle pagine indicate
    (1-based, inclusive) e usando il font per riconoscere i nomi-tratto:
    uno o più span consecutivi nel font `font_heading` (es. 'BoldItalic'),
    seguiti dal testo regolare fino al prossimo nome-tratto.

    Se `start_label` è fornito, l'estrazione comincia dopo quella riga.
    `stop_labels` ferma l'estrazione quando un nome-tratto coincide con
    una di quelle etichette (es. una nuova specie).
    """
    stop_labels = set(s.lower() for s in (stop_labels or []))
    voci = []
    nome_corrente = None
    buffer = []
    iniziato = (start_label is None)

    def flush():
        if nome_corrente is not None:
            # estrai eventuali tabelle embedded dalle righe del tratto
            from srd_preprocessor import _estrai_tabelle_da_righe
            tabelle, idx_tab = _estrai_tabelle_da_righe(buffer)
            if tabelle:
                righe_pulite = [r for k, r in enumerate(buffer)
                                if k not in idx_tab]
            else:
                righe_pulite = buffer
            t = _testo_pulito(righe_pulite)
            t = re.sub(r'\xad', '', t)
            t = re.sub(r'\s{2,}', ' ', t).strip()
            voce = {'nome': nome_corrente, 'testo': t}
            if tabelle:
                voce['tabelle'] = tabelle
            voci.append(voce)

    for p in range(pag_inizio_1b - 1, min(pag_fine_1b, len(doc))):
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        for rect in (fitz.Rect(0, 0, sep - _GUTTER, h),
                     fitz.Rect(sep + _GUTTER, 0, w, h)):
            d = page.get_text("dict", clip=rect)
            for b in d['blocks']:
                for l in b.get('lines', []):
                    spans = [s for s in l['spans'] if s['text'].strip()
                             or s['text'] == ' ']
                    # individua run iniziale di span heading
                    heading = ''
                    k = 0
                    while k < len(spans) and font_heading in spans[k]['font']:
                        heading += spans[k]['text']
                        k += 1
                    resto = ''.join(s['text'] for s in spans[k:])
                    riga_norm = _normalizza_testo_mupdf(
                        (heading + resto)).strip()

                    # Ignora header di pagina ("System Reference Document...")
                    # e numeri di pagina isolati che s'infilano nel testo.
                    if not heading.strip() and (
                            RE_IGNORA.match(riga_norm) or
                            re.match(r'^\d{1,4}$', riga_norm)):
                        continue

                    if not iniziato:
                        if start_label and start_label.lower() in \
                                riga_norm.lower():
                            iniziato = True
                        continue

                    if heading.strip():
                        nome = heading.strip().rstrip('.').strip()
                        if nome.lower() in stop_labels:
                            flush()
                            return voci
                        flush()
                        nome_corrente = nome
                        buffer = [resto] if resto.strip() else []
                    else:
                        # stop anche se una riga normale coincide con un
                        # label di stop (es. il nome della prossima specie,
                        # che è in font diverso dal BoldItalic dei tratti)
                        if riga_norm.lower() in stop_labels:
                            flush()
                            return voci
                        if nome_corrente is not None:
                            buffer.append(riga_norm)
    flush()
    return voci


# ============================================================================
# ESTRATTORE DI VOCI A TITOLO (GillSans-SemiBold di una data dimensione)
# ============================================================================

def _voci_a_titolo(doc, pag_inizio_1b, pag_fine_1b, size_titolo=12,
                   font_titolo='GillSans-SemiBold', start_label=None,
                   stop_labels=None, size_min=None):
    """
    Estrae voci {nome, testo} leggendo le colonne delle pagine indicate
    (1-based, inclusive). Un titolo è un run iniziale di span nel font
    `font_titolo` con dimensione ~`size_titolo` (o >= size_min se fornito);
    il testo regolare che segue (fino al prossimo titolo) è il corpo.

    I titoli che si estendono su più righe (tutte titolo, nessun corpo) vengono
    ricomposti. `start_label`/`stop_labels` delimitano l'intervallo logico.
    """
    stop_labels = set(s.lower() for s in (stop_labels or []))
    voci = []
    nome_corrente = None
    buffer = []
    iniziato = (start_label is None)

    def is_titolo_span(s):
        if font_titolo not in s['font']:
            return False
        sz = round(s['size'])
        if size_min is not None:
            return sz >= size_min
        return sz == size_titolo

    def flush():
        if nome_corrente is not None:
            t = re.sub(r'\xad', '', _testo_pulito(buffer))
            t = re.sub(r'\s{2,}', ' ', t).strip()
            voci.append({'nome': nome_corrente, 'testo': t})

    for p in range(pag_inizio_1b - 1, min(pag_fine_1b, len(doc))):
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        for rect in (fitz.Rect(0, 0, sep - _GUTTER, h),
                     fitz.Rect(sep + _GUTTER, 0, w, h)):
            d = page.get_text("dict", clip=rect)
            for b in d['blocks']:
                for l in b.get('lines', []):
                    spans = [s for s in l['spans'] if s['text'].strip()]
                    if not spans:
                        continue
                    head = ''
                    k = 0
                    while k < len(spans) and is_titolo_span(spans[k]):
                        head += spans[k]['text']
                        k += 1
                    resto = ''.join(s['text'] for s in spans[k:])
                    riga_norm = _normalizza_testo_mupdf(head + resto).strip()

                    # Ignora header di pagina ("System Reference Document...")
                    # e numeri di pagina isolati, che non fanno parte del testo.
                    if RE_IGNORA.match(riga_norm) or \
                            re.match(r'^\d{1,4}$', riga_norm):
                        continue

                    if not iniziato:
                        if start_label and start_label.lower() in \
                                riga_norm.lower():
                            iniziato = True
                        continue

                    if head.strip():
                        head_norm = _normalizza_testo_mupdf(head).strip()
                        # ferma se il titolo coincide con un'etichetta di stop
                        if head_norm.lower() in stop_labels:
                            flush()
                            return voci
                        # continuazione di un titolo spezzato su più righe
                        if (nome_corrente is not None and not buffer and
                                not resto.strip()):
                            nome_corrente = (nome_corrente + ' ' +
                                             head_norm).strip()
                            continue
                        flush()
                        nome_corrente = head_norm
                        buffer = [resto] if resto.strip() else []
                    else:
                        if riga_norm.lower() in stop_labels:
                            flush()
                            return voci
                        if nome_corrente is not None:
                            buffer.append(riga_norm)
    flush()
    return voci


# ============================================================================
# GLOSSARIO → CONDIZIONI + REGOLE
# ============================================================================

# Descrittori del glossario e mappatura a 'tipo'
_DESCRITTORE_RE = re.compile(r'^(.*?)\s*\[([^\]]+)\]\s*$')


_TABELLE_REGOLE = {
    # nome_regola: (titolo_tabella, [intestazioni], n_blocchi, [chiavi_note])
    'Tipi di danno': (
        'Tipi di danno', ['Tipo', 'Esempi'], 1,
        ['Acido', 'Contundente', 'Forza', 'Freddo', 'Fulmine', 'Fuoco',
         'Necrotico', 'Perforante', 'Psichico', 'Radioso', 'Tagliente',
         'Tuono', 'Veleno']),
    'Disidratazione': (
        "Fabbisogno d'acqua giornaliero", ['Taglia', 'Acqua'], 2,
        ['Minuscola', 'Piccola', 'Media', 'Grande', 'Enorme', 'Mastodontica']),
    'Malnutrizione': (
        'Fabbisogno di cibo giornaliero', ['Taglia', 'Cibo'], 2,
        ['Minuscola', 'Piccola', 'Media', 'Grande', 'Enorme', 'Mastodontica']),
    'Capacità di trasporto': (
        'Capacità di trasporto',
        ['Taglia delle creature', 'Trasportare',
         'Trascinare/sollevare/spingere'], 1,
        ['Minuscola', 'Piccola/Media', 'Grande', 'Enorme', 'Mastodontica']),
    'Rompere gli oggetti': (
        'Classe Armatura degli oggetti', ['CA', 'Materiale'], 2,
        ['11', '13', '15', '17', '19', '21', '23']),
}


def _estrai_tabella_regola(doc, pagina_1b, titolo_tabella, intestazioni,
                           n_blocchi=1, chiavi_note=None):
    """
    Estrae una tabella dal glossario delle regole. Le intestazioni sono note;
    se `chiavi_note` è fornita, le righe iniziano esattamente a quelle chiavi
    (modo robusto). Restituisce array di righe-oggetto.
    """
    p0 = pagina_1b - 1
    if p0 < 0 or p0 >= len(doc):
        return None
    testo = doc[p0].get_text("text")
    intest_pat = r'\n'.join(re.escape(h) for h in intestazioni)
    m_anchor = re.search(re.escape(titolo_tabella) + r'\s*\n' + intest_pat,
                         testo)
    if m_anchor:
        resto = testo[m_anchor.end():]
    elif chiavi_note:
        # intestazioni spezzate su più righe: ancora al titolo-tabella e poi
        # salta tutto fino alla prima chiave nota.
        idx_tit = testo.find(titolo_tabella)
        if idx_tit == -1:
            return None
        dopo = testo[idx_tit + len(titolo_tabella):]
        # trova la prima chiave nota
        pos_min = None
        for k in chiavi_note:
            m_k = re.search(r'\n' + re.escape(k) + r'\b', dopo)
            if m_k and (pos_min is None or m_k.start() < pos_min):
                pos_min = m_k.start()
        if pos_min is None:
            return None
        resto = dopo[pos_min:]
    else:
        m_anchor = re.search(r'(?:^|\n)' + intest_pat, testo)
        if not m_anchor:
            return None
        resto = testo[m_anchor.end():]
    righe_txt = [r.strip() for r in resto.split('\n') if r.strip()]

    if chiavi_note:
        return _celle_a_righe_con_chiavi(righe_txt, intestazioni, chiavi_note)
    # senza chiavi note: usa il raggruppamento a blocchi di n colonne
    # (per Rompere gli oggetti: CA numerica + Materiale)
    return _celle_a_righe(righe_txt, intestazioni)


def _celle_a_righe_con_chiavi(righe_txt, intestazioni, chiavi_note):
    """
    Costruisce le righe usando le chiavi note come delimitatori. Tutto ciò che
    sta tra una chiave e la successiva è il valore (concatenato e de-sillabato).
    Si ferma alla prima riga col descrittore "[...]" o quando ha trovato tutte
    le chiavi e incontra testo non pertinente.
    """
    chiavi_set = set(chiavi_note)
    n = len(intestazioni)
    # parole che sono intestazioni ripetute (blocchi affiancati) da ignorare
    parole_intest = set()
    for h in intestazioni:
        parole_intest.add(h.lower())
        for w in re.split(r'[\s/]+', h):
            if w:
                parole_intest.add(w.lower())
    righe = []
    chiave_corr = None
    valore_parti = []
    trovate = set()

    def _chiudi():
        if chiave_corr is not None:
            # rimuovi dalle parti-valore eventuali ripetizioni di intestazione
            parti_pulite = [p for p in valore_parti
                            if p.lower() not in parole_intest]
            val = _giunta_celle(parti_pulite)
            riga = {intestazioni[0]: chiave_corr}
            if n == 2:
                riga[intestazioni[1]] = val
            else:
                # n colonne: il valore contiene n-1 celle separate. Le celle
                # originali sono in parti_pulite (una per riga PDF), quindi le
                # assegniamo in ordine alle colonne 2..n.
                for j in range(1, n):
                    riga[intestazioni[j]] = parti_pulite[j-1].strip() \
                        if (j-1) < len(parti_pulite) else ''
            righe.append(riga)

    for r in righe_txt:
        if re.search(r'\[[^\]]+\]$', r):
            break
        chiave_match = None
        for k in chiavi_note:
            if r == k or r.startswith(k + ' '):
                chiave_match = k
                break
        if chiave_match:
            _chiudi()
            chiave_corr = chiave_match
            trovate.add(chiave_match)
            resto_riga = r[len(chiave_match):].strip()
            valore_parti = [resto_riga] if resto_riga else []
        else:
            if chiave_corr is not None:
                valore_parti.append(r)
    _chiudi()
    # dedup: se una chiave appare più volte (blocchi affiancati) teniamo la
    # prima occorrenza valorizzata
    viste = {}
    finali = []
    for riga in righe:
        k = riga[intestazioni[0]]
        if k not in viste:
            viste[k] = True
            finali.append(riga)
    return finali or None


def _celle_a_righe(celle, intestazioni):
    """
    Raggruppa una lista lineare di celle in righe da len(intestazioni) colonne.
    Gestisce le celle multi-riga unendo le continuazioni: una cella della prima
    colonna è tipicamente breve (una parola/Taglia), mentre le colonne
    descrittive possono andare a capo.
    """
    n = len(intestazioni)
    if n == 2:
        # Scorriamo le celle: ogni volta che troviamo una CHIAVE nota iniziamo
        # una riga nuova; il resto della cella (se presente) e le celle
        # successive non-chiave sono il valore.
        righe = []
        chiave_corr = None
        valore_parti = []

        def _chiudi():
            if chiave_corr is not None:
                righe.append({intestazioni[0]: chiave_corr,
                              intestazioni[1]: _giunta_celle(valore_parti)})

        for cella in celle:
            chiave, primo_val = _split_chiave_valore(cella)
            if chiave:
                _chiudi()
                chiave_corr = chiave
                valore_parti = [primo_val] if primo_val else []
            else:
                if chiave_corr is not None:
                    valore_parti.append(cella)
        _chiudi()
        return righe or None
    else:
        # n colonne: raggruppa in blocchi esatti di n
        righe = []
        for k in range(0, len(celle) - n + 1, n):
            blocco = celle[k:k + n]
            righe.append({intestazioni[j]: blocco[j] for j in range(n)})
        return righe or None


def _split_chiave_valore(riga):
    """
    Se una riga contiene chiave + inizio-valore ("Contundente Oggetti..."),
    separa la chiave (prima parola capitalizzata) dal resto. Altrimenti
    restituisce (riga, '') se è solo una chiave, o ('', riga) se è solo valore.
    """
    r = riga.strip()
    # numerica isolata (CA): chiave pura
    if re.match(r'^\d+$', r):
        return r, ''
    # taglie note (eventualmente con valore dopo)
    TAGLIE = ('Mastodontica', 'Minuscola', 'Piccola/Media', 'Piccola',
              'Media', 'Grande', 'Enorme')
    for t in TAGLIE:
        if r == t:
            return t, ''
        if r.startswith(t + ' '):
            return t, r[len(t):].strip()
    # parola singola capitalizzata = chiave pura
    parole = r.split()
    if len(parole) == 1 and parole[0][:1].isupper():
        return parole[0], ''
    # più parole: se la prima è capitalizzata e senza virgola, è chiave+valore
    if len(parole) > 1 and parole[0][:1].isupper() and ',' not in parole[0]:
        # ma solo se la prima parola è una "chiave" plausibile (tipo di danno)
        TIPI_DANNO = ('Acido', 'Contundente', 'Forza', 'Freddo', 'Fulmine',
                      'Fuoco', 'Necrotico', 'Perforante', 'Psichico',
                      'Radioso', 'Tagliente', 'Tuono', 'Veleno')
        if parole[0] in TIPI_DANNO:
            return parole[0], ' '.join(parole[1:])
        return r, ''
    return '', r


def _e_chiave_tabella(cella):
    """Euristica: una 'chiave' di prima colonna è breve (1-2 parole, no virgole
    iniziali) e tipicamente capitalizzata o numerica."""
    c = cella.strip()
    if re.match(r'^\d', c):           # numerica (es. CA "11")
        return True
    # taglie note
    if c in ('Minuscola', 'Piccola', 'Media', 'Grande', 'Enorme',
             'Mastodontica', 'Piccola/Media'):
        return True
    # parola singola capitalizzata corta (tipo di danno)
    if len(c.split()) == 1 and c[:1].isupper() and ',' not in c:
        return True
    return False


def _giunta_celle(parti):
    """Unisce celle multi-riga gestendo la sillabazione."""
    out = ''
    for p in parti:
        if not out:
            out = p
        elif out.endswith('\xad') or out.endswith('­'):
            out = out.rstrip('\xad­') + p
        elif out.endswith('-'):
            out = out[:-1] + p
        else:
            out += ' ' + p
    return re.sub(r'\s{2,}', ' ', out).strip()


def _parse_glossario(pdf_path, debug=False):
    """
    Estrae tutte le voci del Glossario delle regole (pag ~202-219) e le
    suddivide per descrittore: quelle [condizione] diventano 'condizioni',
    tutte le altre (azione, atteggiamento, pericolo, area di effetto e voci
    senza descrittore) diventano 'regole'.
    Restituisce (condizioni, regole).
    """
    doc = fitz.open(pdf_path)
    pag_inizio = (trova_pagina_marker(pdf_path, "Glossario delle regole",
                                      da_pagina=190) or 201)
    # fine: prima di "Strumenti di gioco"
    pag_fine = (trova_pagina_marker(pdf_path, "Strumenti di gioco",
                                    da_pagina=pag_inizio + 1) or 220) - 1

    voci = _voci_a_titolo(doc, pag_inizio + 1, pag_fine + 1, size_titolo=12,
                          stop_labels=['Strumenti di gioco'])
    doc.close()

    condizioni, regole = [], []
    for v in voci:
        nome = v['nome']
        descr = None
        m = _DESCRITTORE_RE.match(nome)
        if m:
            nome_pulito = m.group(1).strip()
            descr = m.group(2).strip().lower()
        else:
            nome_pulito = nome.strip()
        # scarta intestazioni di servizio
        if nome_pulito.lower() in ('convenzioni del glossario',
                                   'definizione delle regole',
                                   'glossario delle regole'):
            continue
        if descr == 'condizione':
            condizioni.append({
                'tipo': 'condizioni',
                'nome': nome_pulito,
                'descrizione': v['testo'],
                'documentazione-di-riferimento': 'DND 2024',
            })
        else:
            regola = {
                'tipo': 'regole',
                'nome': nome_pulito,
                'categoria': descr,   # azione/atteggiamento/pericolo/area...
                'descrizione': v['testo'],
                'documentazione-di-riferimento': 'DND 2024',
            }
            # estrai eventuale tabella strutturata (Tipi di danno, ecc.)
            cfg = _TABELLE_REGOLE.get(nome_pulito)
            if cfg:
                titolo_tab, intest, n_blocchi, chiavi_note = cfg
                try:
                    doc_t = fitz.open(pdf_path)
                    pag_v = v.get('pagina')
                    tab = None
                    for pg in ([pag_v] if pag_v else []) + \
                            list(range(pag_inizio + 1, pag_fine + 2)):
                        tab = _estrai_tabella_regola(doc_t, pg, titolo_tab,
                                                     intest, n_blocchi,
                                                     chiavi_note)
                        if tab:
                            break
                    doc_t.close()
                    if tab:
                        regola['tabelle'] = [tab]
                        regola['descrizione'] = _taglia_testo_tabella_regola(
                            regola['descrizione'], titolo_tab, intest)
                except Exception:
                    pass
            regola = {k: val for k, val in regola.items() if val is not None}
            regole.append(regola)

    return condizioni, regole


def _taglia_testo_tabella_regola(descr, titolo_tab, intestazioni):
    """
    Rimuove dalla descrizione il blocco-dati tabellare appiattito in coda,
    mantenendo la prosa (incluso il riferimento "...come indicato nella tabella
    'X'."). Il blocco-dati inizia alla ripetizione del titolo-tabella seguito
    dalle intestazioni, o alla prima intestazione isolata in coda.
    """
    # cerca il punto in cui inizia il blocco-dati: tipicamente la SECONDA
    # occorrenza del titolo-tabella (la prima è il riferimento testuale).
    occ = [m.start() for m in re.finditer(re.escape(titolo_tab), descr)]
    if len(occ) >= 2:
        taglio = occ[-1]
        # estendi all'indietro fino alla fine della frase precedente
        prima = descr[:taglio].rstrip()
        return prima
    # se il titolo appare una volta sola ma la coda contiene la prima
    # intestazione seguita da dati, taglia lì
    if intestazioni:
        m = re.search(r'\b' + re.escape(intestazioni[0]) + r'\b', descr)
        if m and m.start() > len(descr) * 0.4:
            return descr[:m.start()].rstrip()
    return descr


def parse_condizioni(pdf_path, debug=False):
    print("=== CONDIZIONI ===")
    condizioni, _ = _parse_glossario(pdf_path, debug)
    if debug:
        for c in condizioni:
            print(f"  [OK] {c['nome']}")
    print(f"  Condizioni trovate: {len(condizioni)}")
    return condizioni


def parse_regole(pdf_path, debug=False):
    print("=== REGOLE ===")
    _, regole = _parse_glossario(pdf_path, debug)
    if debug:
        for r in regole[:20]:
            print(f"  [OK] {r['nome']} ({r.get('categoria','-')})")
    print(f"  Regole trovate: {len(regole)}")
    return regole


# ============================================================================
# MAESTRIE (proprietà di padronanza delle armi)
# ============================================================================

def parse_maestrie(pdf_path, debug=False):
    """
    Estrae le proprietà di padronanza delle armi ("Proprietà di padronanza",
    pag ~102-103). Ogni maestria ha nome (titolo sz12) e descrizione.
    """
    print("=== MAESTRIE ===")
    doc = fitz.open(pdf_path)
    pag_inizio = (trova_pagina_marker(pdf_path, "Proprietà di padronanza",
                                      da_pagina=95) or 101)
    pag_fine = (trova_pagina_marker(pdf_path, "Armature",
                                    da_pagina=pag_inizio + 1) or 104) - 1

    voci = _voci_a_titolo(doc, pag_inizio + 1, pag_fine + 1, size_titolo=12,
                          start_label="Proprietà di padronanza",
                          stop_labels=['Armature',
                                       'Competenza nelle armature'])
    doc.close()

    risultati = []
    for v in voci:
        if v['nome'].lower() in ('proprietà di padronanza',
                                 'proprieta di padronanza'):
            continue
        testo = v['testo']
        # Per alcune maestrie (es. Vessazione) il PDF inserisce, IN MEZZO al
        # testo, la grande tabella delle armi ("Armi Nome Danni Proprietà ...
        # Spada lunga 1d8 taglienti Versatile (1d10)"), dopo la quale il testo
        # del tratto PROSEGUE ("al prossimo tiro per colpire ..."). Dobbiamo
        # ESCINDERE il blocco-tabella e ricongiungere il testo prima/dopo.
        m_inizio = re.search(r'\bArmi\s+Nome\s+Danni\s+Proprietà\b', testo)
        if m_inizio:
            coda = testo[m_inizio.end():]
            # la coda della tabella termina all'ultima cella-proprietà; la
            # ripresa del testo del tratto è la prima frase in minuscolo o che
            # non sembra una riga-arma. Cerchiamo la ripresa nota.
            m_ripresa = re.search(
                r'(?:Versatile \(1d10\)|Spada lunga[^.]*?)\s+'
                r'(al\s+prossimo\b.*)', coda, re.DOTALL)
            if not m_ripresa:
                # fallback: cerca una frase che inizia con minuscola dopo
                # almeno 100 caratteri di tabella
                m_ripresa = re.search(r'\b([a-zàèéìòù][^.]{20,}\.)\s*$',
                                      coda)
            ripresa = ''
            if m_ripresa:
                ripresa = (m_ripresa.group(1)
                           if m_ripresa.lastindex else m_ripresa.group(0))
                ripresa = ripresa.strip()
            testo = (testo[:m_inizio.start()].strip()
                     + (' ' + ripresa if ripresa else '')).strip()
            # dopo la coda può seguire una SECONDA tabella
            # ("Padronanza Peso Costo ..."): la rimuoviamo.
            m_tab2 = re.search(r'\bPadronanza\s+Peso\s+Costo\b', testo)
            if m_tab2:
                testo = testo[:m_tab2.start()].strip()
        else:
            # altre maestrie potrebbero comunque agganciare una tabella in coda
            m2 = re.search(r'\bArmi\s+da\s+mischia\b', testo)
            if m2:
                testo = testo[:m2.start()].strip()
        risultati.append({
            'tipo': 'maestrie',
            'nome': v['nome'],
            'descrizione': testo,
            'documentazione-di-riferimento': 'DND 2024',
        })
        if debug:
            print(f"  [OK] {v['nome']}")
    print(f"  Maestrie trovate: {len(risultati)}")
    return risultati


# ============================================================================
# TALENTI
# ============================================================================

# riga sotto il nome: "Talento <Categoria> (prerequisito: ...)"
RE_TALENTO_META = re.compile(
    r'^Talento\s+(.*?)(?:\s*\(prerequisito\s*:\s*(.*?)\))?\s*$',
    re.IGNORECASE,
)
_CATEGORIE_TALENTO = ('Talenti Origini', 'Talenti Generali',
                      'Talenti Stile di combattimento', 'Talenti Dono epico')


# etichette in grassetto corsivo che non sono benefici: le voci della
# sezione introduttiva "Elementi di un talento" e il marcatore "Ripetibile."
_ETICHETTE_NON_BENEFICI = {'Categoria.', 'Prerequisito.', 'Beneficio.',
                           'Ripetibile.'}


def _nomi_grassetto_corsivo(doc, pag0, pag1):
    """Nomi in Cambria-BoldItalic (i nomi dei benefici dei talenti, es.
    "Competenza in iniziativa.") nelle pagine indicate (0-based inclusive).
    Uno span che non termina col punto continua nel successivo (nome su due
    righe)."""
    nomi, corrente = [], ''
    for p in range(pag0, min(pag1 + 1, len(doc))):
        for b in doc[p].get_text('dict')['blocks']:
            for l in b.get('lines', []):
                for s in l['spans']:
                    t = _normalizza_testo_mupdf(s['text']).strip()
                    if 'BoldItalic' not in s['font'] or not t:
                        if corrente:
                            corrente = ''
                        continue
                    corrente = (corrente + ' ' + t).strip() if corrente else t
                    if corrente.endswith('.'):
                        nome = re.sub(r'\s+', ' ', corrente.replace('\xad', ''))
                        if nome not in _ETICHETTE_NON_BENEFICI:
                            nomi.append(nome)
                        corrente = ''
    return nomi


def _benefici_talento(testo, nomi_benefici):
    """
    Divide la descrizione di un talento nei suoi benefici usando i nomi in
    grassetto corsivo letti dal PDF ("Il personaggio ottiene i seguenti
    benefici. Competenza in iniziativa. Quando tiri... Scambio di
    iniziativa. Subito dopo..."). "Ripetibile." chiude l'ultimo beneficio
    ma non è un beneficio. Talenti senza nomi in grassetto (un solo effetto,
    es. Aggressore selvaggio) → [].
    """
    trovati = []
    for nome in dict.fromkeys(nomi_benefici):
        i = testo.find(nome)
        if i != -1:
            trovati.append((i, nome))
    if not trovati:
        return []
    trovati.sort()
    fine_testo = testo.find('Ripetibile.')
    benefici = []
    for k, (i, nome) in enumerate(trovati):
        fine = trovati[k + 1][0] if k + 1 < len(trovati) else len(testo)
        if fine_testo != -1 and i < fine_testo < fine:
            fine = fine_testo
        corpo = testo[i + len(nome):fine].strip()
        benefici.append({'nome': nome.rstrip('.'), 'testo': corpo})
    return benefici


def parse_talenti(pdf_path, debug=False):
    """
    Estrae i talenti (pag ~98-100). Ogni talento ha nome (titolo sz12),
    una riga meta "Talento <categoria> (prerequisito: ...)" e una descrizione.
    """
    print("=== TALENTI ===")
    doc = fitz.open(pdf_path)
    pag_inizio = (trova_pagina_marker(pdf_path, "Descrizioni dei talenti",
                                      da_pagina=90) or 97)
    pag_fine = (trova_pagina_marker(pdf_path, "Equipaggiamento",
                                    da_pagina=pag_inizio + 1) or 101) - 1

    voci = _voci_a_titolo(doc, pag_inizio + 1, pag_fine + 1, size_titolo=12,
                          stop_labels=['Equipaggiamento', 'Monete'])
    nomi_benefici = _nomi_grassetto_corsivo(doc, pag_inizio, pag_fine)
    doc.close()

    SKIP = {'descrizioni dei talenti', 'elementi di un talento'}
    risultati = []
    categoria_corrente = None
    for v in voci:
        nome = v['nome'].strip()
        low = nome.lower()
        # header di categoria (non sono talenti)
        if nome in _CATEGORIE_TALENTO:
            categoria_corrente = nome.replace('Talenti ', '')
            continue
        if low in SKIP:
            continue

        testo = v['testo'].strip()
        categoria = categoria_corrente
        prerequisito = None
        # La descrizione inizia con la riga meta "Talento <Categoria>
        # (prerequisito: ...)". La categoria è una di quelle note; estraiamo
        # categoria e prerequisito e rimuoviamo l'intera meta dal testo.
        if re.match(r'^Talento\b', testo, re.IGNORECASE):
            mcat = re.match(
                r'^Talento\s+(Origini|Generale|Generali|'
                r'Stile di combattimento|Dono epico)\b',
                testo, re.IGNORECASE)
            if mcat:
                categoria = mcat.group(1)
            mprq = re.match(
                r'^Talento\s+.*?\(prerequisito\s*:\s*(.+?)\)\s*',
                testo, re.IGNORECASE)
            if mprq:
                prerequisito = mprq.group(1).strip()
                testo = testo[mprq.end():].strip()
            elif mcat:
                # nessun prerequisito: rimuovi "Talento <Categoria>" iniziale
                mtail = re.match(
                    r'^Talento\s+(?:Origini|Generale|Generali|'
                    r'Stile di combattimento|Dono epico)\b\.?\s*',
                    testo, re.IGNORECASE)
                if mtail:
                    testo = testo[mtail.end():].strip()

        # Il titolo della categoria successiva ("Talenti Generali", "Talenti
        # Dono epico") a volte non viene riconosciuto come voce a sé e
        # finisce in coda alla descrizione dell'ultimo talento della
        # categoria precedente (es. Iniziato alla magia, Tiro).
        for cat in _CATEGORIE_TALENTO:
            if testo.endswith(cat):
                testo = testo[:-len(cat)].rstrip()
                break

        talento = {
            'tipo': 'talenti',
            'nome': nome,
            'categoria': categoria,
            'prerequisito': prerequisito,
            'descrizione': testo,
            'benefici': _benefici_talento(testo, nomi_benefici) or None,
            'documentazione-di-riferimento': 'DND 2024',
        }
        talento = {k: val for k, val in talento.items() if val is not None}
        risultati.append(talento)
        if debug:
            print(f"  [OK] {nome} | cat:{categoria} | "
                  f"prereq:{prerequisito or '-'}")
    print(f"  Talenti trovati: {len(risultati)}")
    return risultati


# ============================================================================
# SOTTOCLASSI
# ============================================================================

# nome classe -> forma "del/della/dello <x>" usata in "Sottoclasse del <x>"
_FORMA_CLASSE = {
    'barbaro': 'del barbaro', 'bardo': 'del bardo', 'chierico': 'del chierico',
    'druido': 'del druido', 'guerriero': 'del guerriero', 'ladro': 'del ladro',
    'mago': 'del mago', 'monaco': 'del monaco', 'paladino': 'del paladino',
    'ranger': 'del ranger', 'stregone': 'dello stregone',
    'warlock': 'del warlock',
}

RE_SOTTOCLASSE = re.compile(
    r'^Sottoclasse\s+(del|della|dello)\s+(\w+)\s*:\s*(.*)$', re.IGNORECASE)


_NOMI_CLASSE = {'Barbaro', 'Bardo', 'Chierico', 'Druido', 'Guerriero',
                'Ladro', 'Mago', 'Monaco', 'Paladino', 'Ranger',
                'Stregone', 'Warlock'}


def _ricomponi_nomi_privilegi_sottoclasse(privilegi, nome_sc):
    """
    Ricompone i nomi dei privilegi di sottoclasse troncati. In particolare
    "Incantesimi del/della <sottoclasse>" può essere spezzato (es.
    "Incantesimi del Dominio della" → "...della Vita"). Se il nome termina
    con una preposizione e la sottoclasse lo completa, lo ricostruiamo.
    """
    for p in privilegi:
        nome = p['nome']
        # nome che termina con preposizione → completa con la coda del
        # nome-sottoclasse
        if re.search(r'\b(del|della|dello|dei|degli|delle|di)$', nome,
                     re.IGNORECASE) and nome_sc:
            # trova la parola mancante: la parte di nome_sc non ancora presente
            parole_sc = nome_sc.split()
            for k in range(len(parole_sc)):
                coda = ' '.join(parole_sc[k:])
                if nome.lower().endswith(parole_sc[k - 1].lower()) if k > 0 \
                        else False:
                    pass
            # euristica semplice: aggiungi l'ultima parola del nome-sottoclasse
            ultima = parole_sc[-1]
            if not nome.lower().endswith(ultima.lower()):
                p['nome'] = (nome + ' ' + ultima).strip()


def _estrai_tabelle_sottoclasse(doc, pag0, pag1):
    """
    Estrae le tabelle di sottoclasse "Incantesimi del/della/<agg> <X>"
    (Livello → Incantesimi). Strategia robusta: cerca CLUSTER di righe-dati
    (cifra-livello nella colonna sinistra + testo) e li associa al titolo
    "Incantesimi ..." più vicino sopra di essi (anche se il titolo è su una
    riga fusa con altro testo per via del layout a colonne).
    Restituisce {nome_tabella: {nome,intestazioni,righe}}.
    """
    out = {}
    titolo_pendente = None   # (nome, x) trascinato dalla pagina precedente
    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        words = page.get_text("words")
        rows = {}
        for w in words:
            rows.setdefault(round(w[1] / 2) * 2, []).append(w)
        ys = sorted(rows)

        # 1) trova i possibili titoli "Incantesimi ..." (anche fusi con prosa),
        #    con la loro x
        titoli = []   # (y, x, nome)
        _NOMI_TAB = re.compile(
            r'^(Incantesimi (?:del|della|dello|di) [A-ZÀ][\w\']+'
            r'(?: [A-ZÀ\w\']+){0,3}|Incantesimi (?:draconici|immondi))',
            )
        for y in ys:
            ws = sorted(rows[y], key=lambda w: w[0])
            line = ' '.join(w[4] for w in ws).strip()
            # salta le righe-header di feature ("Livello N: ...")
            if re.match(r'^Livello\s+\d+\s*:', line):
                continue
            m = _NOMI_TAB.match(line)
            if not m:
                continue
            nome = m.group(1).strip()
            # scarta se la parte iniziale è palesemente prosa discorsiva
            resto = line[m.end():].strip()
            if re.match(r'^(?:è|sono|gli|che|gli incantesimi|, gli)\b', resto,
                        re.IGNORECASE):
                # è una frase tipo "Incantesimi del X, gli incantesimi..." →
                # comunque un titolo valido se seguito da dati; teniamolo
                pass
            titoli.append((y, ws[0][0], nome))

        # 2) trova i cluster di righe-dati (cifra-livello + testo) per colonna.
        #    Le righe si leggono dentro la metà pagina della tabella: prima
        #    una riga alla stessa altezza nell'altra colonna finiva nella
        #    cella ("Libertà di movimento, Livello 20: Nube sacra"), e la
        #    seconda riga di una cella che va a capo ("Comando, mani
        #    brucianti," / "raggio rovente, suggestione") andava persa: alle
        #    sottoclassi mancavano 11 incantesimi su 40.
        meta = page.rect.width / 2
        dati = []   # (y, x0, livello, testo)
        for lato in (0, 1):
            righe_lato = {}
            for y in ys:
                ws = sorted((w for w in rows[y] if (w[0] >= meta) == bool(lato)),
                            key=lambda w: w[0])
                if ws:
                    righe_lato[y] = ws
            ys_lato = sorted(righe_lato)
            for k, y in enumerate(ys_lato):
                ws = righe_lato[y]
                toks = [w[4] for w in ws]
                if not (toks and re.match(r'^\d{1,2}$', toks[0]) and len(toks) > 1):
                    continue
                # il secondo token deve essere il nome di un incantesimo, con
                # la maiuscola: non un altro numero (righe di progressione di
                # classe) né prosa che inizia con una cifra ("9 metri da sé")
                if not re.match(r'^[A-ZÀ-Ý]', toks[1]):
                    continue
                testo = ' '.join(toks[1:])
                x_testo, y_prec = ws[1][0], y
                # righe di continuazione: subito sotto, allineate al testo
                # della cella, senza livello
                for y2 in ys_lato[k + 1:]:
                    ws2 = righe_lato[y2]
                    riga2 = ' '.join(w[4] for w in ws2)
                    if y2 - y_prec > 16 or abs(ws2[0][0] - x_testo) > 4 \
                            or re.match(r'^(\d{1,2}\b|Livello\s+\d+)', riga2):
                        break
                    # una cella continua solo se è rimasta aperta (virgola) o
                    # se la riga nuova inizia in minuscolo
                    if not (testo.rstrip().endswith(',') or riga2[:1].islower()):
                        break
                    testo += ' ' + riga2
                    y_prec = y2
                dati.append((y, ws[0][0], toks[0], testo.replace('\xad', '')))

        # se un titolo pendente è stato trascinato dalla pagina precedente,
        # cerca i suoi dati in cima a questa pagina (cluster ad alta y)
        if titolo_pendente is not None and dati:
            tnome, tx = titolo_pendente
            cluster = sorted([d for d in dati if d[0] < 250],
                             key=lambda d: d[0])
            righe_dati = [{'livello': liv, 'incantesimi': txt}
                          for (dy, dx, liv, txt) in cluster]
            if len(righe_dati) >= 2 and tnome not in out:
                out[tnome] = {
                    'nome': tnome,
                    'intestazioni': ['livello', 'incantesimi'],
                    'righe': righe_dati,
                }
            titolo_pendente = None

        if not titoli and not dati:
            continue

        # 3) raggruppa i dati in cluster contigui (per y) e assegna al titolo
        #    "Incantesimi ..." più vicino sopra il cluster, nella stessa x
        usati = set()
        for ty, tx, tnome in titoli:
            # righe-dati che iniziano sotto il titolo e nella stessa colonna
            cluster = [d for d in dati
                       if d[0] > ty and abs(d[1] - tx) <= 60
                       and d[0] - ty < 250 and d[0] not in usati]
            cluster.sort(key=lambda d: d[0])
            righe_dati = []
            for (dy, dx, liv, txt) in cluster:
                righe_dati.append({'livello': liv, 'incantesimi': txt})
                usati.add(dy)
            if len(righe_dati) >= 2 and tnome not in out:
                out[tnome] = {
                    'nome': tnome,
                    'intestazioni': ['livello', 'incantesimi'],
                    'righe': righe_dati,
                }
            elif not righe_dati and ty > max(ys) - 180 and tnome not in out:
                # titolo in fondo pagina senza dati → trascina alla prossima
                titolo_pendente = (tnome, tx)
    return out


def _ripulisci_testo_da_tabella_sottoclasse(privilegio):
    """
    Rimuove dal testo di un privilegio di sottoclasse il blocco-tabella
    incantesimi (già estratto nel campo 'tabelle'): tronca il testo alla
    PRIMA occorrenza del titolo-tabella ripetuto o delle sue intestazioni di
    colonna ("Livello da <classe>", "Incantesimi preparati"), oltre a
    rimuovere i nomi-incantesimo della tabella eventualmente concatenati.
    """
    testo = privilegio.get('testo', '')
    tab = privilegio['tabelle'][0]
    nome_tab = tab.get('nome', '')
    # 0) rimuovi la coda del titolo spezzato se ripetuta a inizio testo
    #    (es. nome "Incantesimi del Circolo della Terra" + testo "Terra Al
    #    termine..." → "Al termine..."; idem "Vita La connessione...")
    nome_priv = privilegio.get('nome', '')
    if nome_priv:
        ultima = nome_priv.split()[-1]
        if re.match(r'^' + re.escape(ultima) + r'\s+[A-ZÀ]', testo):
            testo = testo[len(ultima):].lstrip()
    # 1) tronca al titolo-tabella RIPETUTO (la seconda occorrenza del nome)
    if nome_tab:
        # cerca la seconda occorrenza (la prima è nel testo descrittivo)
        prima = testo.find(nome_tab)
        if prima != -1:
            seconda = testo.find(nome_tab, prima + len(nome_tab))
            taglio = seconda if seconda != -1 else None
            # se il nome è troncato (es. "...della" senza "Vita"), prova col
            # nome senza ultima parola
            if taglio is None:
                base = ' '.join(nome_tab.split()[:-1])
                if base:
                    prima_b = testo.find(base)
                    if prima_b != -1:
                        seconda_b = testo.find(base, prima_b + len(base))
                        if seconda_b != -1:
                            taglio = seconda_b
            if taglio is not None:
                testo = testo[:taglio].strip()
    # 2) tronca a intestazioni di colonna note se ancora presenti
    for marker in ('Livello da chierico', 'Livello da druido',
                   'Livello da paladino', 'Livello da stregone',
                   'Livello da warlock', 'Livello Incantesimi',
                   'Incantesimi preparati Aiuto', 'Tipo di terra',
                   'Terra arida', 'Terra polare', 'Terra temperata',
                   'Terra tropicale'):
        mi = testo.find(marker)
        if mi != -1:
            testo = testo[:mi].strip()
    privilegio['testo'] = re.sub(r'\s{2,}', ' ', testo).strip()


def _nome_combacia_tabella(nome_privilegio, nome_tabella):
    """Vero se il nome del privilegio corrisponde al titolo della tabella
    (confronto tollerante a troncamenti/preposizioni finali)."""
    a = re.sub(r'\s+', ' ', nome_privilegio.lower()).strip()
    b = re.sub(r'\s+', ' ', nome_tabella.lower()).strip()
    if a == b:
        return True
    # tollera il troncamento: il nome privilegio è prefisso del titolo tabella
    # (a meno della preposizione finale)
    a2 = re.sub(r'\b(del|della|dello|dei|degli|delle|di)$', '', a).strip()
    b2 = re.sub(r'\b(del|della|dello|dei|degli|delle|di)$', '', b).strip()
    return bool(a2 and (a2 == b2 or b2.startswith(a2) or a2.startswith(b2)))


def _motto_corsivo(doc, pag0, testo):
    """Il più lungo blocco di righe consecutive in corsivo (non grassetto)
    della pagina con cui il testo inizia; None se il testo non inizia con un
    blocco corsivo."""
    blocchi, corrente = [], []
    for b in doc[pag0].get_text('dict')['blocks']:
        for l in b.get('lines', []):
            for s in l['spans']:
                t = _normalizza_testo_mupdf(s['text']).strip()
                if not t:
                    continue
                if 'Italic' in s['font'] and 'Bold' not in s['font']:
                    corrente.append(t)
                elif corrente:
                    blocchi.append(corrente)
                    corrente = []
    if corrente:
        blocchi.append(corrente)
    migliore = None
    for bl in blocchi:
        motto = _testo_pulito(bl)
        if motto and testo.startswith(motto) and not motto.endswith('.') \
                and (migliore is None or len(motto) > len(migliore)):
            migliore = motto
    return migliore


def parse_sottoclassi(pdf_path, debug=False):
    """
    Estrae le sottoclassi (una per classe, pag ~32-92). Ogni sottoclasse ha
    titolo "Sottoclasse del <classe>: <Nome>" e privilegi "Livello N: Nome".
    """
    print("=== SOTTOCLASSI ===")
    doc = fitz.open(pdf_path)

    # Individua i titoli delle sottoclassi tramite font (GillSans-SemiBold sz14)
    titoli = []   # (pagina_idx, classe, nome_sottoclasse, riga_completa)
    for i in range(31, 92):
        page = doc[i]
        # ricostruisci le righe-titolo sz14
        for b in page.get_text("dict")['blocks']:
            for l in b.get('lines', []):
                spans = [s for s in l['spans'] if s['text'].strip()]
                head = ''
                for s in spans:
                    if 'GillSans-SemiBold' in s['font'] and \
                            round(s['size']) >= 14:
                        head += s['text']
                    else:
                        break
                head = _normalizza_testo_mupdf(head).strip()
                m = RE_SOTTOCLASSE.match(head)
                if m:
                    classe = m.group(2).lower()
                    nome_sc = m.group(3).strip()
                    titoli.append([i, classe, nome_sc, l['bbox'][1]])

    # Ricompone i titoli spezzati su due righe: il nome della sottoclasse
    # può iniziare o continuare sulla riga sz14 immediatamente successiva
    # (stessa pagina, poco sotto). Due casi:
    #  - nome_sc vuoto ("Sottoclasse del barbaro:") → il nome è la riga sotto
    #    (es. "Cammino del berserker"), accetta qualsiasi continuazione;
    #  - nome_sc presente ma spezzato ("...: Dominio" + "della Vita") → accetta
    #    solo continuazioni che iniziano con preposizione o minuscola.
    for idx, t in enumerate(titoli):
        pag_idx, classe, nome_sc, y_titolo = t
        page = doc[pag_idx]
        solo_preposizione = bool(nome_sc)
        cont = _continuazione_titolo_sz14(page, y_titolo,
                                          solo_preposizione=solo_preposizione)
        if cont:
            if nome_sc:
                t[2] = (nome_sc + ' ' + cont).strip()
            else:
                t[2] = cont
    titoli = [[t[0], t[1], t[2]] for t in titoli]

    # Mappa delle pagine di inizio classe per delimitare le sottoclassi:
    # i privilegi di una sottoclasse terminano all'inizio della classe
    # successiva (header "Privilegi di classe del <x>" o "Diventare un <x>").
    classi_pg = _trova_classi_pagine(doc)  # [(nome, pag0), ...]

    risultati = []
    for idx, (pag0, classe, nome_sc) in enumerate(titoli):
        # fine: prossima sottoclasse, oppure ultima pagina disponibile
        pag_fine = titoli[idx + 1][0] if idx + 1 < len(titoli) else pag0 + 5
        flusso = _flusso_righe(doc, pag0, min(pag_fine, len(doc) - 1))
        _assegna_tipi_per_font(doc, flusso, pag0, min(pag_fine, len(doc) - 1))
        righe = []
        for f in flusso:
            riga = _Riga(f['testo'])
            riga.tipo = f.get('tipo')
            righe.append(riga)

        privilegi_righe = []
        attivo = False
        for r in righe:
            rs = r.strip()
            if not attivo:
                if RE_SOTTOCLASSE.match(rs):
                    attivo = True
                elif nome_sc and rs.startswith(nome_sc[:18]) \
                        and 'Sottoclasse' not in rs:
                    attivo = True
                else:
                    continue
                # non aggiungere la riga-titolo
                if RE_SOTTOCLASSE.match(rs) or (nome_sc and
                                                rs.startswith(nome_sc[:18])):
                    continue
            # STOP: inizio della classe successiva o nuova sottoclasse.
            # La classe successiva inizia con il suo NOME su riga propria,
            # seguito da "Tratti del <classe>"; quindi fermarsi anche su
            # questi marcatori (oltre a "Privilegi di classe", "Diventare un",
            # ecc.).
            if attivo and privilegi_righe and (
                    RE_SOTTOCLASSE.match(rs) or
                    rs in _NOMI_CLASSE or
                    re.match(r'^Tratti (del|della|dello)\s', rs) or
                    rs.startswith('Privilegi di classe del') or
                    rs.startswith('Privilegi di classe dello') or
                    rs.startswith('Privilegi di classe della') or
                    re.match(r'^Diventare un', rs) or
                    rs.startswith('Lista degli incantesimi') or
                    rs.startswith('Opzioni di') or
                    # marcatori di capitolo successivo (Origini/Specie/Talenti)
                    rs.startswith('Origini dei personaggi') or
                    rs.startswith('Specie dei personaggi') or
                    rs.startswith('Background dei personaggi') or
                    rs.startswith('Descrizioni delle specie') or
                    rs.startswith('Elementi di una specie')):
                break
            privilegi_righe.append(r)

        privilegi = _parse_descrizioni_privilegi(privilegi_righe)

        # Descrizione: il paragrafo introduttivo prima del primo privilegio
        # ("L'ira dei barbari che percorrono il Cammino del berserker...").
        # Le righe che sono solo la continuazione del titolo (es. "Cammino del
        # berserker" sotto "Sottoclasse del barbaro:") non ne fanno parte.
        intro = []
        for r in privilegi_righe:
            rs = r.strip()
            if re.match(r'^Livello\s+\d+\s*:', rs):
                break
            if not intro and nome_sc and rs and rs in nome_sc:
                continue
            intro.append(r)
        descrizione_sc = _testo_pulito(intro) if intro else None
        # il motto in corsivo che apre la sezione ("Incanala l'ira in furia
        # violenta") non ha punteggiatura finale nel PDF: va separato dalla
        # prima frase, riconoscendolo dal font
        if descrizione_sc:
            motto = _motto_corsivo(doc, pag0, descrizione_sc)
            if motto:
                descrizione_sc = motto + '. ' + descrizione_sc[len(motto):].lstrip()

        # Ricompone i nomi dei privilegi spezzati su due righe (es.
        # "Incantesimi del Dominio della" + "Vita") e attacca le tabelle
        # incantesimi di sottoclasse.
        _ricomponi_nomi_privilegi_sottoclasse(privilegi, nome_sc)
        tabelle_sc = _estrai_tabelle_sottoclasse(doc, pag0, pag_fine)
        for nome_tab, tab in tabelle_sc.items():
            # aggancia ogni tabella al privilegio il cui nome combacia
            for p in privilegi:
                if _nome_combacia_tabella(p['nome'], nome_tab):
                    p.setdefault('tabelle', []).append(tab)
                    break

        # Caso speciale: Circolo della Terra (tabella per tipo di terreno)
        if nome_sc and 'Circolo della Terra' in nome_sc:
            tab_ct = _estrai_tabella_circolo_terra(doc, pag0, pag_fine)
            if tab_ct:
                for p in privilegi:
                    if p['nome'].startswith('Incantesimi del Circolo') and \
                            not p.get('tabelle'):
                        p.setdefault('tabelle', []).append(tab_ct)
                        break

        # Pulizia: per i privilegi con tabella estratta, rimuovi dal testo il
        # blocco-tabella (titolo ripetuto + righe), che è già in 'tabelle'.
        for p in privilegi:
            if p.get('tabelle'):
                _ripulisci_testo_da_tabella_sottoclasse(p)

        sc = {
            'tipo': 'sottoclassi',
            'nome': nome_sc or f"Sottoclasse {classe}",
            'classe': classe,
            'pagina': pag0 + 1,
            'descrizione': descrizione_sc or None,
            'privilegi': privilegi or None,
            'documentazione-di-riferimento': 'DND 2024',
        }
        sc = {k: v for k, v in sc.items() if v is not None}
        risultati.append(sc)
        if debug:
            print(f"  [OK] {sc['nome']} ({classe}) | "
                  f"privilegi:{len(privilegi)}")
    doc.close()
    print(f"  Sottoclassi trovate: {len(risultati)}")
    return risultati


def _continuazione_titolo_sz14(page, y_titolo, tol=22, solo_preposizione=True):
    """
    Cerca una riga-titolo sz14 immediatamente sotto y_titolo (entro `tol`
    punti) che NON sia l'inizio di un'altra sezione. È la continuazione/inizio
    del nome della sottoclasse (es. "della Vita" sotto "...: Dominio", oppure
    "Cammino del berserker" sotto "Sottoclasse del barbaro:").
    Se `solo_preposizione` è True accetta solo continuazioni che iniziano con
    una preposizione o in minuscolo; altrimenti accetta qualsiasi titolo.
    """
    SKIP_PREFIX = ('Sottoclasse', 'Diventare', 'Privilegi', 'Lista',
                   'Tratti')
    best = None
    best_dy = tol + 1
    for b in page.get_text("dict")['blocks']:
        for l in b.get('lines', []):
            spans = [s for s in l['spans'] if s['text'].strip()]
            head = ''
            for s in spans:
                if 'GillSans-SemiBold' in s['font'] and round(s['size']) >= 14:
                    head += s['text']
                else:
                    break
            head = _normalizza_testo_mupdf(head).strip()
            if not head:
                continue
            dy = l['bbox'][1] - y_titolo
            if 0 < dy <= tol and dy < best_dy:
                if any(head.startswith(p) for p in SKIP_PREFIX):
                    continue
                if solo_preposizione and not (
                        re.match(r'^(della|del|dello|dei|delle|di|degli)\b',
                                 head, re.IGNORECASE) or head[0].islower()):
                    continue
                best = head
                best_dy = dy
    return best


def _prossimo_titolo_sz14(page, dopo=None):
    """Restituisce il primo titolo sz14 della pagina che non contiene `dopo`."""
    visto_dopo = (dopo is None)
    for b in page.get_text("dict")['blocks']:
        for l in b.get('lines', []):
            spans = [s for s in l['spans'] if s['text'].strip()]
            head = ''
            for s in spans:
                if 'GillSans-SemiBold' in s['font'] and round(s['size']) >= 14:
                    head += s['text']
                else:
                    break
            head = _normalizza_testo_mupdf(head).strip()
            if not head:
                continue
            if not visto_dopo:
                if dopo in head:
                    visto_dopo = True
                continue
            if 'Sottoclasse' not in head and not head.startswith('Diventare'):
                return head
    return None


# ============================================================================
# BACKGROUND (regole di creazione background — il SRD 2024 non elenca
# background con nome proprio, ma fornisce le regole per crearli)
# ============================================================================

_BG_FIELDS = [
    ('punteggi di caratteristica', 'punteggi-caratteristica'),
    ('talento', 'talento'),
    ('competenze nelle abilità', 'competenze-abilità'),
    ('competenza negli strumenti', 'competenza-strumenti'),
    ('equipaggiamento', 'equipaggiamento'),
]
_BG_NOMI = ('Accolito', 'Criminale', 'Sapiente', 'Soldato')


def parse_background(pdf_path, debug=False):
    """
    Estrae i background con nome proprio (Accolito, Criminale, Sapiente,
    Soldato) dalla sezione "Descrizioni dei background" (pag ~93). Ogni
    background ha i campi: punteggi di caratteristica, talento, competenze
    nelle abilità, competenza negli strumenti, equipaggiamento.
    """
    print("=== BACKGROUND ===")
    doc = fitz.open(pdf_path)
    pag = (trova_pagina_marker(pdf_path, "Descrizioni dei background",
                               da_pagina=85) or 92)
    # i 4 background stanno tutti nella stessa pagina/colonne
    flusso = _flusso_righe(doc, pag, pag + 1)
    doc.close()

    righe = [f['testo'] for f in flusso]
    # Il capitolo successivo ("Specie dei personaggi") segna la fine della
    # sezione background: tronchiamo lì per non far sbordare l'ultimo
    # background (Soldato) nel testo delle specie.
    for k_stop, r in enumerate(righe):
        if r.strip().startswith('Specie dei personaggi'):
            righe = righe[:k_stop]
            break
    n = len(righe)
    # posizioni dei nomi background
    posizioni = [k for k in range(n) if righe[k].strip() in _BG_NOMI]
    risultati = []
    for idx, k in enumerate(posizioni):
        nome = righe[k].strip()
        fine = posizioni[idx + 1] if idx + 1 < len(posizioni) else n
        blocco = _testo_pulito(righe[k + 1:fine])
        blocco = re.sub(r'\xad', '', blocco)
        blocco = re.sub(r'\s{2,}', ' ', blocco).strip()

        # estrai i campi (label: valore) usando le posizioni dei label
        campi = {}
        poslabel = []
        for lab, key in _BG_FIELDS:
            m = re.search(r'\b' + re.escape(lab) + r'\s*:\s*', blocco,
                          re.IGNORECASE)
            if m:
                poslabel.append((m.start(), m.end(), key, lab))
        poslabel.sort()
        for p_idx, (s0, e0, key, lab) in enumerate(poslabel):
            s1 = poslabel[p_idx + 1][0] if p_idx + 1 < len(poslabel) else len(blocco)
            campi[key] = blocco[e0:s1].strip(' ;,')

        bg = {
            'tipo': 'background',
            'nome': nome,
            'pagina': pag + 1,
            **campi,
            'documentazione-di-riferimento': 'DND 2024',
        }
        risultati.append(bg)
        if debug:
            print(f"  [OK] {nome} | campi: {list(campi.keys())}")
    print(f"  Background trovati: {len(risultati)}")
    return risultati


# ============================================================================
# ARMI (tabella "Armi": danni, proprietà, maestria, peso, costo)
# ============================================================================

# Confini x delle colonne (validi per la tabella armi pag ~103-104)
_ARMI_COLONNE = [
    ('nome', 0, 138),
    ('danni', 138, 210),
    ('proprietà', 210, 404),
    ('maestria', 404, 478),
    ('peso', 478, 518),
    ('costo', 518, 9999),
]
_ARMI_CATEGORIE = ('Armi da mischia semplici', 'Armi a distanza semplici',
                   'Armi da mischia da guerra', 'Armi a distanza da guerra')
_RE_DANNI = re.compile(r'^\d+d\d+|^\d+\s')


def _righe_tabella_due_coppie(doc, pag0, pag1, x_split=300):
    """
    Estrae righe da una tabella a DUE coppie di colonne affiancate (come
    "Equipaggiamento d'avventura": a sinistra Nome/Peso/Costo, a destra
    Nome/Peso/Costo). Restituisce una lista di (nome, peso, costo) leggendo
    prima la coppia sinistra e poi la destra per ogni banda y.
    Riconosce il costo come "<numero> <mo|ma|mr|mp|me>" e il peso come
    "<numero> kg".
    """
    RE_COSTO = re.compile(r'^\d[\d.,]*$')
    VALUTE = {'mo', 'ma', 'mr', 'mp', 'me'}
    risultati = []
    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        words = page.get_text("words")
        rows = {}
        for w in words:
            rows.setdefault(round(w[1] / 2) * 2, []).append(w)
        for y in sorted(rows):
            ws = sorted(rows[y], key=lambda w: w[0])
            for lato in ('sx', 'dx'):
                if lato == 'sx':
                    gruppo = [w for w in ws if w[0] < x_split]
                else:
                    gruppo = [w for w in ws if w[0] >= x_split]
                if not gruppo:
                    continue
                toks = [w[4] for w in gruppo]
                # serve almeno una valuta per essere una riga-oggetto
                if not any(t in VALUTE for t in toks):
                    continue
                # costo = "<num> <valuta>" alla fine
                costo = ''
                peso = ''
                idx_val = None
                for k in range(len(toks) - 1, 0, -1):
                    if toks[k] in VALUTE and RE_COSTO.match(toks[k - 1]):
                        costo = toks[k - 1] + ' ' + toks[k]
                        idx_val = k - 1
                        break
                if idx_val is None:
                    continue
                # peso = "<num> kg" prima del costo
                idx_peso = None
                for k in range(idx_val - 1, 0, -1):
                    if toks[k] == 'kg' and RE_COSTO.match(toks[k - 1]):
                        peso = toks[k - 1] + ' kg'
                        idx_peso = k - 1
                        break
                fine_nome = idx_peso if idx_peso is not None else idx_val
                nome = ' '.join(toks[:fine_nome]).strip(' —')
                nome = re.sub(r'\s{2,}', ' ', nome).strip()
                if nome and not RE_COSTO.match(nome):
                    risultati.append({
                        'nome': nome,
                        'peso': peso or None,
                        'costo': costo or None,
                    })
    return risultati


def _descrizioni_equipaggiamento(doc, pag0, pag1):
    """
    Estrae le descrizioni testuali degli oggetti d'avventura. Ogni descrizione
    ha un titolo "Nome (costo)" in GillSans-SemiBold sz12 (stesso font dei
    titoli incantesimo), seguito dal testo fino al titolo successivo.
    Restituisce un dict {nome_normalizzato: {descrizione, tabella}}.
    """
    descr = {}
    titolo_corrente = None
    nome_corrente = None
    buffer = []
    # nomi delle tabelle-variante da intercettare nel flusso
    RE_TAB_VAR = re.compile(r'^(Focus arcani|Focus druidici|Simboli sacri)$')

    def chiudi():
        if nome_corrente:
            testo = _testo_pulito(buffer)
            testo = re.sub(r'\xad', '', testo)
            # rimuovi footer SRD e numero di pagina
            testo = re.sub(r'\s*\d{1,4}\s+System Reference Document[\d. ]*',
                           ' ', testo)
            testo = re.sub(r'\s*System Reference Document[\d. ]*\s*\d{0,4}',
                           ' ', testo)
            testo = re.sub(r'\s*System Reference Document[\d. ]*', ' ', testo)
            testo = re.sub(r'\s{2,}', ' ', testo).strip()
            # rimuovi eventuale coda di titolo-sezione che si infila
            testo = re.sub(r"\s*Equipaggiamento d'avventura\s*$", '', testo)
            testo = re.sub(r'\s*(Strumenti|Cavalcature e veicoli|Armature)\s*$',
                           '', testo).strip()
            descr[nome_corrente] = {'descrizione': testo}

    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        for rect in (fitz.Rect(0, 0, sep - 6, h),
                     fitz.Rect(sep + 6, 0, w, h)):
            d = page.get_text("dict", clip=rect)
            for b in d['blocks']:
                for l in b.get('lines', []):
                    spans = [s for s in l['spans'] if s['text'].strip()]
                    if not spans:
                        continue
                    riga = _normalizza_testo_mupdf(
                        ''.join(s['text'] for s in spans)).strip()
                    # testatina e numero di pagina sono righe a sé: si
                    # saltano qui. Ripulirli dal testo già unito si portava
                    # via anche il numero che li segue ("10 ampolle di olio"
                    # della dotazione da studioso a inizio pagina, esito 73)
                    if re.fullmatch(r'(\d{1,3}\s*)?System Reference Document 5\.2\.1(\s*\d{1,3})?', riga) \
                            or riga == str(p + 1):
                        continue
                    # è un titolo-oggetto? (sz12 GillSans-SemiBold con "(...)")
                    e_titolo = (
                        any(round(s['size']) == 12 and
                            'GillSans-SemiBold' in s['font'] for s in spans) and
                        re.search(r'\([^)]*\)\s*$', riga))
                    if e_titolo:
                        # i titoli "(variabile)" sono strumenti (gestiti
                        # altrove), non equipaggiamento d'avventura: salta
                        if re.search(r'\(\s*variabile\s*\)\s*$', riga):
                            chiudi()
                            nome_corrente = None
                            buffer = []
                            continue
                        chiudi()
                        # nome senza la parte "(costo)"
                        nome_corrente = re.sub(r'\s*\([^)]*\)\s*$', '',
                                               riga).strip()
                        # rimuovi prefissi di intestazione-tabella che possono
                        # essersi attaccati al titolo (es. "Oggetto Peso Costo
                        # Fuoco dell'alchimista" → "Fuoco dell'alchimista")
                        nome_corrente = re.sub(
                            r'^(Oggetto|Peso|Costo|Focus|Simbolo|Tipo|'
                            r'Quantità|Conservazione|Capacità(?:\s+di)?'
                            r'(?:\s+trasporto)?)\s+', '', nome_corrente)
                        nome_corrente = re.sub(
                            r'^(Oggetto|Peso|Costo|Focus|Simbolo|Tipo|'
                            r'Quantità|Conservazione)\s+', '', nome_corrente)
                        nome_corrente = re.sub(
                            r'^(Oggetto|Peso|Costo)\s+', '',
                            nome_corrente).strip()
                        titolo_corrente = riga
                        buffer = []
                        continue
                    # fine della sezione descrizioni: nuovo titolo sz18/14
                    if any(round(s['size']) >= 14 and 'GillSans' in s['font']
                           for s in spans) and len(riga) < 40 and \
                            not re.search(r'\(', riga):
                        # potrebbe essere l'inizio di un'altra sezione
                        if riga in ('Cavalcature e veicoli', 'Vitto e alloggio',
                                    'Strumenti'):
                            chiudi()
                            nome_corrente = None
                            buffer = []
                            continue
                    # intestazione di tabella riassuntiva o variante: sospende
                    # l'accumulo della descrizione corrente (le righe-tabella
                    # non fanno parte della descrizione). Riprenderà al
                    # prossimo titolo-oggetto.
                    if riga in ('Oggetto', 'Focus', 'Simbolo', 'Tipo') or \
                            RE_TAB_VAR.match(riga):
                        # chiudi la descrizione corrente e smetti di accumulare
                        chiudi()
                        # mantieni nome_corrente=None così le righe-tabella
                        # successive vengono ignorate finché non arriva un
                        # nuovo titolo-oggetto
                        nome_corrente = None
                        buffer = []
                        continue
                    if nome_corrente:
                        buffer.append(riga)
    chiudi()
    return descr


def _tabelle_varianti_equip(doc, pag0, pag1):
    """
    Estrae le tabelle di varianti degli oggetti d'avventura (Focus arcani,
    Focus druidici, Simboli sacri): colonne Nome | Peso | Costo.
    Restituisce {nome_tabella: {titolo, righe:[{nome,peso,costo}]}}.
    Usa get_text('text') (ordine lineare) per robustezza.
    """
    TABELLE = {
        'Focus arcani': 'Focus arcano',
        'Focus druidici': 'Focus druidico',
        'Simboli sacri': 'Simbolo sacro',
    }
    risultato = {}
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text")
        for tab_nome, oggetto in TABELLE.items():
            idx = txt.find(tab_nome + '\n')
            if idx == -1:
                continue
            blocco = txt[idx:]
            linee = [l.strip() for l in blocco.split('\n')]
            # salta intestazioni: tab_nome, col1, Peso, Costo
            # trova "Peso" e "Costo" come header
            try:
                i_costo = linee.index('Costo')
            except ValueError:
                continue
            righe = []
            j = i_costo + 1
            # ogni voce: Nome (1-2 righe) + Peso ("X kg" o "—") + Costo
            buf_nome = []
            while j < len(linee):
                s = linee[j]
                if not s:
                    j += 1
                    continue
                # fine tabella: titolo oggetto successivo con un COSTO tra
                # parentesi (es. "Spago (1 ma)"). NON fermarsi sui nomi-
                # variante che contengono parentesi descrittive (es.
                # "Reliquiario (tenuto in mano)").
                if re.search(r'\(\s*[\d.,]+\s*(mo|ma|mr|mp|me)\s*\)\s*$', s) \
                        or re.search(r'\(\s*variabile\s*\)\s*$', s) \
                        or s in TABELLE:
                    break
                m_peso = re.match(r'^([\d.,]+)\s*kg$', s)
                e_peso_vuoto = (s == '—')
                if (m_peso or e_peso_vuoto) and buf_nome:
                    peso = None if e_peso_vuoto else s
                    # il costo è la riga successiva non vuota
                    k = j + 1
                    while k < len(linee) and not linee[k].strip():
                        k += 1
                    costo = linee[k] if k < len(linee) else ''
                    if re.match(r'^[\d.,]+\s*(mo|ma|mr|mp|me)$', costo):
                        righe.append({
                            'nome': re.sub(r'\s{2,}', ' ',
                                           ' '.join(buf_nome)
                                           .replace('\xa0', ' ')).strip(),
                            'peso': peso,
                            'costo': costo,
                        })
                        buf_nome = []
                        j = k + 1
                        continue
                buf_nome.append(s)
                j += 1
            if righe:
                risultato[oggetto] = {'titolo': tab_nome, 'righe': righe}
    return risultato


def _righe_equip_avventura(doc, pag0, pag1):
    """
    Estrae la tabella riassuntiva "Equipaggiamento d'avventura" (Oggetto |
    Peso | Costo) usando get_text('text') in ordine lineare, molto più
    affidabile delle coordinate per i nomi che vanno a capo. Gestisce le due
    colonne-coppia perché in ordine di lettura le voci si alternano comunque
    come blocchi Nome/Peso/Costo.
    """
    RE_PESO = re.compile(r'^[\d.,]+\s*kg(\s*\(pieno\))?$')
    RE_COSTO = re.compile(r'^[\d.,]+\s*(mo|ma|mr|mp|me)$')
    risultati = []
    visti = set()
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text")
        # considera tutte le occorrenze di blocchi "Oggetto\nPeso\nCosto"
        for mt in re.finditer(r'Oggetto\nPeso\nCosto\n', txt):
            blocco = txt[mt.end():]
            linee = [l.strip().replace('\xa0', ' ')
                     for l in blocco.split('\n')]
            buf = []
            i = 0
            while i < len(linee):
                s = linee[i]
                if not s:
                    i += 1
                    continue
                # fine tabella: SOLO un titolo-descrizione "Nome (costo)" dove
                # le parentesi contengono un costo (es. "Spago (1 ma)"); NON
                # le righe-tabella con parentesi descrittive ("Pergamena magica
                # (livello 1)", "(pieno)", "(trucchetto)").
                if re.search(r'\(\s*[\d.,]+\s*(mo|ma|mr|mp|me)[^)]*\)\s*$', s):
                    break
                # peso (eventualmente su 2 righe: "2,5 kg" + "(pieno)")
                peso = None
                costo = None
                # oggetti con "Variabile/Variabile" (es. Focus arcano): hanno
                # una tabella di varianti, niente peso/costo numerico
                if s == 'Variabile' and buf:
                    k = i + 1
                    while k < len(linee) and not linee[k].strip():
                        k += 1
                    if k < len(linee) and linee[k] == 'Variabile':
                        nome = re.sub(r'\s{2,}', ' ', ' '.join(buf)).strip()
                        if nome and nome not in visti:
                            visti.add(nome)
                            risultati.append({
                                'nome': nome, 'peso': None, 'costo': None,
                            })
                        buf = []
                        i = k + 1
                        continue
                if RE_PESO.match(s) or s == '—':
                    if buf:
                        peso = None if s == '—' else s
                        # costo successivo
                        k = i + 1
                        while k < len(linee) and not linee[k].strip():
                            k += 1
                        # gestisci "(pieno)" su riga separata
                        if k < len(linee) and linee[k].strip() == '(pieno)':
                            peso = (peso or '') + ' (pieno)'
                            k += 1
                            while k < len(linee) and not linee[k].strip():
                                k += 1
                        if k < len(linee) and RE_COSTO.match(linee[k]):
                            costo = linee[k]
                            nome = re.sub(r'\s{2,}', ' ',
                                          ' '.join(buf)).strip()
                            if nome and nome not in visti:
                                visti.add(nome)
                                risultati.append({
                                    'nome': nome, 'peso': peso, 'costo': costo,
                                })
                            buf = []
                            i = k + 1
                            continue
                    # peso senza nome accumulato: ignora
                    i += 1
                    continue
                buf.append(s)
                i += 1
            # un solo blocco "Oggetto/Peso/Costo" per pagina di norma basta
            break
    return risultati


def _tabella_munizioni(doc, pag0, pag1):
    """
    Estrae la tabella Munizioni (Tipo | Quantità | Conservazione | Peso |
    Costo), che ha un formato diverso dal resto dell'equipaggiamento.
    Restituisce una lista di dict con i campi citati.
    """
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text")
        idx = txt.find('Munizioni\nTipo')
        if idx == -1:
            continue
        blocco = txt[idx:]
        linee = [l.strip().replace('\xa0', ' ') for l in blocco.split('\n')]
        # trova l'header Costo, poi leggi le righe
        try:
            i0 = linee.index('Costo')
        except ValueError:
            continue
        RE_PESO = re.compile(r'^[\d.,]+\s*kg$')
        RE_COSTO = re.compile(r'^[\d.,]+\s*(mo|ma|mr|mp|me)$')
        RE_QTA = re.compile(r'^\d+$')
        righe = []
        buf = []
        j = i0 + 1
        while j < len(linee):
            s = linee[j]
            if not s:
                j += 1
                continue
            # fine tabella: titolo oggetto con costo "(...)"
            if re.search(r'\(\s*[\d.,]+\s*(mo|ma|mr|mp|me)\s*\)\s*$', s):
                break
            # una riga-munizione termina con peso+costo: cerchiamo la sequenza
            # Tipo(1-3 righe) Quantità Conservazione Peso Costo
            if RE_QTA.match(s):
                # s = quantità; le righe precedenti accumulate = tipo
                tipo = re.sub(r'\s{2,}', ' ', ' '.join(buf)).strip()
                buf = []
                qta = s
                # conservazione
                k = j + 1
                cons = linee[k] if k < len(linee) else ''
                # peso
                peso = linee[k + 1] if k + 1 < len(linee) else ''
                costo = linee[k + 2] if k + 2 < len(linee) else ''
                if RE_PESO.match(peso) and RE_COSTO.match(costo):
                    righe.append({
                        'nome': tipo,
                        'quantità': qta,
                        'conservazione': cons,
                        'peso': peso,
                        'costo': costo,
                    })
                    j = k + 3
                    continue
            buf.append(s)
            j += 1
        if righe:
            return righe
    return []


def _tabella_lineare_costo(doc, pag0, pag1, titolo, intestazioni,
                           tipo_oggetto, col_media='peso'):
    """
    Estrae una tabella mondana in ordine di lettura lineare. `intestazioni` è
    la sequenza attesa dopo il titolo (es. ['Oggetto','Peso','Costo'] oppure
    ['Oggetto','Capacità di trasporto','Costo'] o ['Servizio','Costo']).
    Ogni riga è Nome (1-3 righe) + [valore-medio] + Costo. Il costo può essere
    composto (es. "2 mo al giorno", "2 mr per 1,5 km").
    Restituisce una lista di dict {nome, <col_media>?, costo}.
    """
    RE_COSTO = re.compile(r'^[\d.,]+\s*(mo|ma|mr|mp|me)(\s+\w[\w\s.,/]*)?$')
    RE_PESO = re.compile(r'^[\d.,]+\s*kg(\s*\(pieno\))?$')
    due_col = (len(intestazioni) == 2)   # solo Nome + Costo
    # genitori noti che hanno sotto-tipi (es. "Sella" → Da galoppo/Esotica/...)
    GENITORI = {'Sella'}
    SUBTIPI = {'Da galoppo', 'Esotica', 'Militare'}
    _genitore_corrente = {'v': None}
    risultati = []
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text").replace('\xa0', ' ')
        # cerca la sequenza delle SOLE intestazioni-colonna (il titolo-sezione
        # può essere separato da testo descrittivo). Le intestazioni possono
        # andare a capo, quindi confrontiamo riga per riga.
        linee_tutte = [l.strip() for l in txt.split('\n')]
        # cerca la sequenza di intestazioni, consentendo che OGNI intestazione
        # occupi 1 o 2 righe consecutive (es. "Capacità di" + "trasporto")
        start = None
        for qi in range(len(linee_tutte)):
            pos = qi
            ok = True
            for h in intestazioni:
                h_norm = h.replace(' ', '')
                if pos < len(linee_tutte) and \
                        linee_tutte[pos].replace(' ', '') == h_norm:
                    pos += 1
                elif pos + 1 < len(linee_tutte) and \
                        (linee_tutte[pos] + linee_tutte[pos + 1]).replace(
                            ' ', '') == h_norm:
                    pos += 2
                else:
                    ok = False
                    break
            if ok:
                start = pos
                break
        if start is None:
            continue
        linee = linee_tutte[start:]
        buf = []
        i = 0
        while i < len(linee):
            s = linee[i]
            if not s:
                i += 1
                continue
            # fine tabella: titolo-oggetto descrittivo "Nome (costo)" in cui le
            # parentesi contengono un COSTO (es. "Spago (1 ma)"); NON i nomi
            # che hanno parentesi descrittive (es. "Birra (boccale)").
            if re.search(r'\(\s*[\d.,]+\s*(mo|ma|mr|mp|me)[^)]*\)\s*$', s) \
                    or re.search(r'\(\s*variabile\s*\)\s*$', s):
                break
            # fine tabella: nuova intestazione di sezione nota
            if s in ('Servizi', 'Veicoli grandi', 'Incantesimi',
                     'Spese dello stile di vita', 'Cavalcature e veicoli',
                     'Vitto e alloggio'):
                break
            e_costo = RE_COSTO.match(s)
            e_peso = RE_PESO.match(s) or s == '—'
            if due_col and e_costo and buf:
                nome = re.sub(r'\s{2,}', ' ', ' '.join(buf)).strip()
                risultati.append({'nome': nome, 'costo': s})
                buf = []
                i += 1
                continue
            if not due_col and e_peso and buf:
                valore_medio = None if s == '—' else s
                k = i + 1
                while k < len(linee) and not linee[k].strip():
                    k += 1
                if k < len(linee) and linee[k] == '(pieno)':
                    valore_medio = (valore_medio or '') + ' (pieno)'
                    k += 1
                    while k < len(linee) and not linee[k].strip():
                        k += 1
                if k < len(linee) and RE_COSTO.match(linee[k]):
                    nome = re.sub(r'\s{2,}', ' ', ' '.join(buf)).strip()
                    # gestione genitore "Sella" con sotto-tipi
                    if nome in GENITORI:
                        # "Sella" ha il primo sotto-tipo sulla stessa riga del
                        # nome: lo trattiamo come prefisso per le righe seguenti
                        nome_g = nome
                        nome = nome  # la riga "Sella Da galoppo" arriva unita
                    if nome.startswith('Sella ') and nome != 'Sella':
                        sub = nome[len('Sella '):]
                        nome = f"Sella ({sub})"
                        _genitore_corrente['v'] = 'Sella'
                    elif nome in SUBTIPI and _genitore_corrente.get('v'):
                        nome = f"{_genitore_corrente['v']} ({nome})"
                    else:
                        _genitore_corrente['v'] = None
                    risultati.append({
                        'nome': nome,
                        col_media: valore_medio,
                        'costo': linee[k],
                    })
                    buf = []
                    i = k + 1
                    continue
            buf.append(s)
            i += 1
        if risultati:
            break
    return risultati


def _strumenti_artigiano(doc, pag0, pag1):
    """
    Estrae gli strumenti (da artigiano e altri) che hanno formato descrittivo:
    titolo "Nome (costo)" seguito da righe "Caratteristica:", "Peso:",
    "Utilizzo:". Restituisce lista di dict con quei campi.
    """
    risultati = []
    nome = None
    costo = None
    caratteristica = peso = utilizzo = creazione = None
    buf_utilizzo = []
    buf_creazione = []
    buf_varianti = []
    campo_attivo = None   # 'utilizzo' | 'creazione' | 'varianti'
    in_sezione = False

    def _parse_varianti(testo):
        # "Cornamusa (30 mo, 3 kg), tamburo (6 mo, 1,5 kg), ..."
        righe = []
        for m in re.finditer(r'([A-Za-zàèéìòù'
                             r'\' ]+?)\s*\(([^)]*)\)', testo):
            nm = m.group(1).strip(' ,;').strip()
            dett = m.group(2)
            # dentro le parentesi: costo e peso
            mc = re.search(r'([\d.,]+\s*(?:mo|ma|mr|mp|me))', dett)
            mp = re.search(r'([\d.,]+\s*kg)', dett)
            if nm:
                righe.append({
                    'nome': nm[0].upper() + nm[1:] if nm else nm,
                    'costo': mc.group(1) if mc else None,
                    'peso': mp.group(1) if mp else None,
                })
        return righe

    def _dehyph(t):
        if not t:
            return t
        # unisci sillabazione: "com­ ponenti" / "com­\nponenti" / "com­ponenti"
        t = re.sub(r'\xad\s*', '', t)
        return re.sub(r'\s{2,}', ' ', t).strip()

    def chiudi():
        if nome:
            voce = {
                'nome': _dehyph(nome), 'costo': costo,
                'caratteristica': caratteristica, 'peso': peso,
                'utilizzo': _dehyph(' '.join(buf_utilizzo)) or utilizzo,
            }
            crea = _dehyph(' '.join(buf_creazione))
            if crea:
                voce['creazione'] = crea
            var_txt = _dehyph(' '.join(buf_varianti))
            if var_txt:
                righe_var = _parse_varianti(var_txt)
                if righe_var:
                    voce['tabella-varianti'] = {
                        'titolo': 'Varianti', 'righe': righe_var}
            risultati.append(voce)

    for p in range(pag0, min(pag1 + 1, len(doc))):
        page = doc[p]
        w, h = page.rect.width, page.rect.height
        sep = w / 2
        for rect in (fitz.Rect(0, 0, sep - 6, h),
                     fitz.Rect(sep + 6, 0, w, h)):
            d = page.get_text("dict", clip=rect)
            for b in d['blocks']:
                for l in b.get('lines', []):
                    spans = [s for s in l['spans'] if s['text'].strip()]
                    if not spans:
                        continue
                    riga = _normalizza_testo_mupdf(
                        ''.join(s['text'] for s in spans)).strip()
                    if riga in ('Strumenti da artigiano', 'Altri strumenti'):
                        in_sezione = True
                        continue
                    if riga in ('Equipaggiamento', "Equipaggiamento "
                                "d'avventura", 'Cavalcature e veicoli'):
                        chiudi()
                        nome = None
                        in_sezione = False
                        continue
                    if not in_sezione:
                        continue
                    e_titolo = (
                        any(round(s['size']) == 12 and
                            'GillSans-SemiBold' in s['font'] for s in spans)
                        and re.search(r'\([^)]*\)\s*$', riga))
                    if e_titolo:
                        chiudi()
                        nome = re.sub(r'\s*\(([^)]*)\)\s*$', '', riga).strip()
                        mcosto = re.search(r'\(([^)]*)\)\s*$', riga)
                        costo = mcosto.group(1) if mcosto else None
                        caratteristica = peso = utilizzo = creazione = None
                        buf_utilizzo = []
                        buf_creazione = []
                        buf_varianti = []
                        campo_attivo = None
                        continue
                    if nome:
                        mc = re.match(r'^Caratteristica:\s*(.+)$', riga)
                        mp = re.match(r'^Peso:\s*(.+)$', riga)
                        mu = re.match(r'^Utilizzo:\s*(.+)$', riga)
                        mcr = re.match(r'^Creazione:\s*(.+)$', riga)
                        mv = re.match(r'^Varianti:\s*(.+)$', riga)
                        if mc:
                            caratteristica = mc.group(1).strip()
                            campo_attivo = None
                        elif mp:
                            peso = mp.group(1).strip()
                            campo_attivo = None
                        elif mu:
                            buf_utilizzo = [mu.group(1).strip()]
                            campo_attivo = 'utilizzo'
                        elif mcr:
                            buf_creazione = [mcr.group(1).strip()]
                            campo_attivo = 'creazione'
                        elif mv:
                            buf_varianti = [mv.group(1).strip()]
                            campo_attivo = 'varianti'
                        elif campo_attivo == 'utilizzo':
                            buf_utilizzo.append(riga)
                        elif campo_attivo == 'creazione':
                            buf_creazione.append(riga)
                        elif campo_attivo == 'varianti':
                            buf_varianti.append(riga)
    chiudi()
    return risultati


def _tabella_vitto(doc, pag0, pag1):
    """
    Estrae la tabella "Vitto e alloggio" gestendo l'annidamento: alcune voci
    (Locanda, Pasto, Vino) non hanno un costo diretto ma sotto-livelli di
    qualità (Squallido, Povero, Modesto, ...). Restituisce voci con nome
    composto "Genitore — Livello" quando annidate.
    """
    RE_COSTO = re.compile(r'^[\d.,]+\s*(mo|ma|mr|mp|me)(\s+.+)?$')
    LIVELLI = {'Squallido', 'Povero', 'Modesto', 'Agiato', 'Ricco',
               'Aristocratico', 'Comune', 'Pregiato', 'Miserabile'}
    risultati = []
    visti = set()
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text").replace('\xa0', ' ')
        if 'Vitto e alloggio' not in txt:
            continue
        # raccogli tutte le coppie nome→costo da TUTTI i blocchi Oggetto/Costo
        linee = [l.strip() for l in txt.split('\n')]
        i = 0
        genitore = None
        in_tab = False
        buf = []
        while i < len(linee):
            s = linee[i]
            if s == 'Oggetto' and i + 1 < len(linee) and \
                    linee[i + 1] == 'Costo':
                in_tab = True
                i += 2
                buf = []
                continue
            if not in_tab:
                i += 1
                continue
            if not s:
                i += 1
                continue
            # fine tabella: testo descrittivo (Gregari, Incantesimi, ...)
            if s in ('Gregari', 'Incantesimi', 'Servizio', 'Servizi'):
                break
            if RE_COSTO.match(s):
                nome_voce = re.sub(r'\s{2,}', ' ', ' '.join(buf)).strip()
                buf = []
                if nome_voce in LIVELLI and genitore:
                    nome_full = f"{genitore} ({nome_voce})"
                elif nome_voce in LIVELLI:
                    nome_full = nome_voce
                else:
                    nome_full = nome_voce
                if nome_full and nome_full not in visti:
                    visti.add(nome_full)
                    risultati.append({'nome': nome_full, 'costo': s})
                i += 1
                continue
            # riga senza costo: potrebbe essere un genitore (Locanda, Pasto,
            # Vino) seguito da livelli, oppure parte di un nome multi-riga
            # guarda avanti: se la prossima riga utile è un LIVELLO, è genitore
            j = i + 1
            while j < len(linee) and not linee[j].strip():
                j += 1
            nxt = linee[j] if j < len(linee) else ''
            # accumula il nome corrente
            buf.append(s)
            nome_acc = re.sub(r'\s{2,}', ' ', ' '.join(buf)).strip()
            if nxt in LIVELLI:
                genitore = nome_acc
                buf = []
            i += 1
        if risultati:
            break
    return risultati


def parse_equipaggiamento(pdf_path, debug=False):
    """
    Estrae l'equipaggiamento mondano (non magico): equipaggiamento
    d'avventura, con nome/peso/costo. Le altre tabelle (armature normali,
    strumenti, cavalcature, veicoli, vitto e alloggio) sono gestite da
    estrattori dedicati quando il layout lo consente.
    """
    print("=== EQUIPAGGIAMENTO ===")
    doc = fitz.open(pdf_path)
    risultati = []

    # Equipaggiamento d'avventura: titolo a pag 108 (idx 107), tabella a due
    # coppie di colonne che prosegue fino a ~pag 112. Cerchiamo il titolo
    # "Equipaggiamento d'avventura" a partire dalla zona corretta del manuale.
    p_inizio = None
    for p in range(104, min(114, len(doc))):
        if "Equipaggiamento" in doc[p].get_text("text") and \
                "d'avventura" in doc[p].get_text("text"):
            p_inizio = p
            break
    if p_inizio is None:
        p_inizio = 107
    avventura = _righe_equip_avventura(doc, p_inizio, p_inizio + 5)

    # descrizioni testuali + tabelle di varianti (Focus arcani, ecc.)
    descrizioni = _descrizioni_equipaggiamento(doc, p_inizio, p_inizio + 6)
    varianti = _tabelle_varianti_equip(doc, p_inizio, p_inizio + 6)
    munizioni = _tabella_munizioni(doc, p_inizio, p_inizio + 6)

    # nomi delle munizioni (per escluderli dalle righe sporche della tabella
    # a due coppie, che le interlaccia male)
    nomi_muniz = set()
    for mu in munizioni:
        nomi_muniz.add(mu['nome'])

    def e_riga_munizione_sporca(nome):
        # righe come "Aghi 50 Borsa", "Frecce 20 Faretra", "Proiettili, 10
        # Borsa", "Quadrelli 20 Custodia" prodotte male dall'estrattore a
        # coppie
        return bool(re.search(r'\b\d+\s+(Borsa|Faretra|Custodia)\b', nome)) \
            or nome in nomi_muniz

    def norm(s):
        return re.sub(r'\s+', ' ', s).strip().lower()

    # alias per incongruenze del SRD: nella tabella "Campanella", nella
    # descrizione "Campana" (stesso oggetto)
    ALIAS_DESCR = {'campana': 'campanella'}
    # e all'opposto: nella tabella "Acciarino e pietra focaia" e "Veleno,
    # base", nella descrizione, nelle dotazioni e negli strumenti "Acciarino
    # con pietra focaia" e "Veleno base": vale il nome del testo, la riga di
    # tabella dà peso e costo (esito 73; prima erano due oggetti ciascuno)
    ALIAS_TABELLA = {'acciarino e pietra focaia': 'Acciarino con pietra focaia',
                     'veleno, base': 'Veleno base'}
    # una riga a inizio colonna può portarsi dietro l'intestazione della
    # tabella ("Oggetto Peso Costo Fuoco dell'alchimista"): si toglie
    # l'intestazione e la riga resta (prima si scartava, e il fuoco
    # dell'alchimista restava senza peso e costo)
    for r in avventura:
        r['nome'] = re.sub(r'^Oggetto\s+Peso\s+Costo\s+(?=\S)', '', r['nome'])
        r['nome'] = ALIAS_TABELLA.get(norm(r['nome']), r['nome'])

    descr_norm = {}
    for k, v in descrizioni.items():
        nk = norm(k)
        nk = ALIAS_DESCR.get(nk, nk)
        descr_norm[nk] = v

    def e_nome_junk(nome):
        # scarta nomi residui di intestazione-tabella
        return bool(re.match(r'^(Oggetto|Peso|Costo)\b', nome)) and \
            ('Peso' in nome and 'Costo' in nome)

    def tipo_per_nome(nome):
        # alcuni oggetti nella tabella d'avventura sono in realtà di altra
        # categoria (es. le pozioni)
        if re.match(r'^Pozione\b', nome):
            return 'Pozione'
        return "Equipaggiamento d'avventura"

    visti = set()
    for r in avventura:
        if r['nome'] in visti or e_riga_munizione_sporca(r['nome']) or \
                e_nome_junk(r['nome']):
            continue
        visti.add(r['nome'])
        voce = {
            'tipo': 'oggetti',
            'nome': r['nome'],
            'tipo-oggetto': tipo_per_nome(r['nome']),
            'peso': r['peso'],
            'costo': r['costo'],
            'documentazione-di-riferimento': 'DND 2024',
        }
        # aggancia descrizione (match sul nome normalizzato, con alias)
        dd = descr_norm.get(norm(r['nome']))
        if dd:
            voce['descrizione'] = dd['descrizione']
        # aggancia tabella di varianti se presente per questo oggetto
        if r['nome'] in varianti:
            voce['tabella-varianti'] = varianti[r['nome']]
        risultati.append(voce)

    # aggiungi eventuali oggetti che hanno SOLO descrizione (non in tabella
    # riassuntiva, es. quelli con costo "variabile")
    nomi_tab = {norm(r['nome']) for r in avventura}
    nomi_tab |= {ALIAS_DESCR.get(n, n) for n in nomi_tab}
    for nome_d, dd in descrizioni.items():
        nd = ALIAS_DESCR.get(norm(nome_d), norm(nome_d))
        if nd not in nomi_tab and nome_d not in visti and \
                not e_nome_junk(nome_d):
            voce = {
                'tipo': 'oggetti',
                'nome': nome_d,
                'tipo-oggetto': tipo_per_nome(nome_d),
                'descrizione': dd['descrizione'],
                'documentazione-di-riferimento': 'DND 2024',
            }
            if nome_d in varianti:
                voce['tabella-varianti'] = varianti[nome_d]
            risultati.append(voce)
            visti.add(nome_d)

    print(f"  Equipaggiamento d'avventura: {len(risultati)}")

    # Munizioni (tabella dedicata: Tipo/Quantità/Conservazione/Peso/Costo)
    for mu in munizioni:
        risultati.append({
            'tipo': 'oggetti',
            'nome': mu['nome'],
            'tipo-oggetto': 'Munizioni',
            'quantità': mu['quantità'],
            'conservazione': mu['conservazione'],
            'peso': mu['peso'],
            'costo': mu['costo'],
            'documentazione-di-riferimento': 'DND 2024',
        })
    print(f"  Munizioni: {len(munizioni)}")

    # Armature normali (pag 104): tabella a colonne Nome | CA | Forza |
    # Furtività | Peso | Costo.
    armature = _righe_tabella_armature(doc)
    for r in armature:
        risultati.append({
            'tipo': 'oggetti',
            'nome': r['nome'],
            'tipo-oggetto': 'Armatura (non magica)',
            'categoria': r.get('categoria'),
            'classe-armatura': r.get('ca'),
            'forza-richiesta': r.get('forza'),
            'furtività': r.get('furtivita'),
            'peso': r.get('peso'),
            'costo': r.get('costo'),
            'documentazione-di-riferimento': 'DND 2024',
        })
    print(f"  Armature: {len(armature)}")

    # Strumenti da artigiano e altri strumenti (pag 105-107): formato
    # descrittivo (Caratteristica/Peso/Utilizzo).
    strumenti = _strumenti_artigiano(doc, 104, 107)
    for r in strumenti:
        voce = {
            'tipo': 'oggetti',
            'nome': r['nome'],
            'tipo-oggetto': 'Strumento',
            'costo': r.get('costo'),
            'caratteristica': r.get('caratteristica'),
            'peso': r.get('peso'),
            'utilizzo': r.get('utilizzo'),
            'documentazione-di-riferimento': 'DND 2024',
        }
        if r.get('creazione'):
            voce['creazione'] = r['creazione']
        if r.get('tabella-varianti'):
            voce['tabella-varianti'] = r['tabella-varianti']
        risultati.append(voce)
    print(f"  Strumenti: {len(strumenti)}")

    # Cavalcature e altri animali (pag 113): Oggetto | Capacità | Costo
    cavalcature = _tabella_lineare_costo(
        doc, 111, 114, 'Cavalcature e altri animali',
        ['Oggetto', 'Capacità di trasporto', 'Costo'],
        'Cavalcatura', col_media='capacità-di-trasporto')
    for r in cavalcature:
        risultati.append({
            'tipo': 'oggetti', 'nome': r['nome'],
            'tipo-oggetto': 'Cavalcatura',
            'capacità-di-trasporto': r.get('capacità-di-trasporto'),
            'costo': r.get('costo'),
            'documentazione-di-riferimento': 'DND 2024',
        })
    print(f"  Cavalcature: {len(cavalcature)}")

    # Finimenti e veicoli da tiro (pag 114): Oggetto | Peso | Costo
    finimenti = _tabella_lineare_costo(
        doc, 112, 115, 'Finimenti e veicoli da tiro',
        ['Oggetto', 'Peso', 'Costo'], 'Veicolo da tiro', col_media='peso')
    for r in finimenti:
        risultati.append({
            'tipo': 'oggetti', 'nome': r['nome'],
            'tipo-oggetto': 'veicolo',
            'peso': r.get('peso'), 'costo': r.get('costo'),
            'documentazione-di-riferimento': 'DND 2024',
        })
    print(f"  Finimenti e veicoli da tiro: {len(finimenti)}")

    # Veicoli aerei e imbarcazioni (pag 114): tabella complessa con tutte le
    # statistiche.
    veicoli = _tabella_veicoli_grandi(doc, 113, 115)
    for r in veicoli:
        voce = {
            'tipo': 'oggetti', 'nome': r['nome'],
            'tipo-oggetto': 'Veicolo aereo o imbarcazione',
            'velocità': r.get('velocità'),
            'equipaggio': r.get('equipaggio'),
            'passeggeri': r.get('passeggeri'),
            'carico-tonnellate': r.get('carico-tonnellate'),
            'classe-armatura': r.get('classe-armatura'),
            'punti-ferita': r.get('punti-ferita'),
            'soglia-di-danno': r.get('soglia-di-danno'),
            'costo': r.get('costo'),
            'documentazione-di-riferimento': 'DND 2024',
        }
        risultati.append(voce)
    print(f"  Veicoli grandi: {len(veicoli)}")

    # Vitto e alloggio (pag 115): Oggetto | Costo, con annidamento qualità
    vitto = _tabella_vitto(doc, 114, 116)
    for r in vitto:
        risultati.append({
            'tipo': 'oggetti', 'nome': r['nome'],
            'tipo-oggetto': 'Vitto e alloggio',
            'costo': r.get('costo'),
            'documentazione-di-riferimento': 'DND 2024',
        })
    print(f"  Vitto e alloggio: {len(vitto)}")

    # Servizi (pag 115): Servizio | Costo
    servizi = _tabella_lineare_costo(
        doc, 114, 116, 'Servizi', ['Servizio', 'Costo'], 'Servizio')
    for r in servizi:
        risultati.append({
            'tipo': 'oggetti', 'nome': r['nome'],
            'tipo-oggetto': 'Servizio',
            'costo': r.get('costo'),
            'documentazione-di-riferimento': 'DND 2024',
        })
    print(f"  Servizi: {len(servizi)}")

    # Dedup cross-categoria: se un nome compare sia come "Strumento" sia come
    # "Equipaggiamento d'avventura", tieni solo la voce Strumento (più completa).
    nomi_strumenti = {x['nome'] for x in risultati
                      if x.get('tipo-oggetto') == 'Strumento'}
    risultati = [x for x in risultati
                 if not (x.get('tipo-oggetto') == "Equipaggiamento d'avventura"
                         and x['nome'] in nomi_strumenti)]

    return risultati


def _tabella_veicoli_grandi(doc, pag0, pag1):
    """
    Estrae la tabella "Veicoli aerei e imbarcazioni" con colonne: Nave |
    Velocità | Equipaggio | Passeggeri | Carico (tonnellate) | CA | PF |
    Soglia di danno | Costo. Restituisce dict con tutti i campi.
    """
    RE_COSTO = re.compile(r'^[\d.,]+\s*(mo|ma|mr|mp|me)$')
    risultati = []
    for p in range(pag0, min(pag1 + 1, len(doc))):
        txt = doc[p].get_text("text").replace('\xa0', ' ')
        m = re.search(r'Nave\nVelocità\nEquipaggio\nPasseggeri\n', txt)
        if not m:
            continue
        # salta le 9 intestazioni (Carico (tonnellate) e Soglia di danno
        # possono andare a capo)
        linee = [l.strip() for l in txt[m.start():].split('\n')]
        # trova l'indice dopo "Costo"
        try:
            i0 = linee.index('Costo')
        except ValueError:
            continue
        # ogni riga-veicolo: Nome (1-2 righe) + 8 valori che terminano col
        # costo. Raccogliamo finché non troviamo un costo, poi suddividiamo.
        i = i0 + 1
        buf = []
        while i < len(linee):
            s = linee[i]
            if not s:
                i += 1
                continue
            if s in ('Velocità', 'Soglia di danno', 'Trasporto') or \
                    s.startswith('Una nave') or s.startswith('Veicoli'):
                # testo descrittivo / fine
                if buf and not any(RE_COSTO.match(x) for x in buf):
                    break
            buf.append(s)
            if RE_COSTO.match(s):
                # la riga è completa: gli ultimi 8 token sono i valori
                # (velocità, equipaggio, passeggeri, carico, CA, PF, soglia,
                # costo); il resto è il nome
                if len(buf) >= 9:
                    valori = buf[-8:]
                    nome = re.sub(r'\s{2,}', ' ',
                                  ' '.join(buf[:-8])).strip()
                    risultati.append({
                        'nome': nome,
                        'velocità': valori[0],
                        'equipaggio': valori[1],
                        'passeggeri': valori[2],
                        'carico-tonnellate': valori[3],
                        'classe-armatura': valori[4],
                        'punti-ferita': valori[5],
                        'soglia-di-danno': None if valori[6] == '—'
                        else valori[6],
                        'costo': valori[7],
                    })
                buf = []
            i += 1
        if risultati:
            break
    return risultati


def _righe_tabella_armature(doc):
    """
    Estrae le armature normali dalla tabella di pag 104 usando get_text('text')
    (ordine di lettura lineare), molto più affidabile delle coordinate.
    Struttura per ogni riga: Nome (1-2 righe) / CA / Forza / Furtività / Peso /
    Costo. Le intestazioni "Armatura leggera|media|pesante (...)" definiscono
    la categoria.
    """
    risultati = []
    page = doc[103]
    txt = page.get_text("text")
    i1 = txt.find('Armatura leggera')
    if i1 == -1:
        return risultati
    # la tabella finisce all'inizio del testo descrittivo dopo "Scudo"
    i2 = txt.find('Se il personaggio indossa', i1)
    blocco = txt[i1:i2] if i2 != -1 else txt[i1:i1 + 1600]
    linee = [l.strip().replace('\xa0', ' ') for l in blocco.split('\n')]
    linee = [l for l in linee if l]

    RE_CAT = re.compile(r'^Armatura\s+(legger[ao]|medi[ao]|pesante)\b',
                        re.IGNORECASE)
    RE_CA = re.compile(r'^\d{1,2}(\s*\+\s*modificatore di Des'
                       r'(\s*\(max \d+\))?)?$|^\+\d$')
    RE_PESO = re.compile(r'^[\d.,]+\s*kg$')
    RE_COSTO = re.compile(r'^[\d.,]+\s*(mo|ma|mr|mp|me)$')
    RE_PESO_COSTO = re.compile(r'^([\d.,]+\s*kg)\s+([\d.,]+\s*'
                               r'(?:mo|ma|mr|mp|me))$')
    RE_FORZA = re.compile(r'^For\s*\d+$')
    # intestazione di sezione che NON è un'armatura ("Scudo (azione di...)")
    RE_HDR_SCUDO = re.compile(r'^Scudo\s*\(azione', re.IGNORECASE)

    categoria = None
    i = 0
    n = len(linee)
    while i < n:
        s = linee[i]
        mcat = RE_CAT.match(s)
        if mcat:
            categoria = mcat.group(1).lower()
            i += 1
            continue
        # salta l'intestazione "Scudo (azione di Utilizzo...)"
        if RE_HDR_SCUDO.match(s):
            i += 1
            continue
        # inizio riga-armatura: la riga corrente NON è un valore
        if RE_CA.match(s) or RE_PESO.match(s) or RE_COSTO.match(s) or \
                RE_PESO_COSTO.match(s) or RE_FORZA.match(s) or \
                s in ('—', 'Svantaggio'):
            i += 1
            continue
        # raccogli il nome (può essere su 2 righe) finché non troviamo la CA
        nome_parti = [s]
        j = i + 1
        while j < n and not RE_CA.match(linee[j]):
            if RE_CAT.match(linee[j]) or RE_PESO.match(linee[j]) or \
                    RE_COSTO.match(linee[j]) or RE_PESO_COSTO.match(linee[j]) \
                    or RE_HDR_SCUDO.match(linee[j]):
                break
            nome_parti.append(linee[j])
            j += 1
        if j >= n or not RE_CA.match(linee[j]):
            i += 1
            continue
        nome = re.sub(r'\s{2,}', ' ', ' '.join(nome_parti)).strip()
        ca = linee[j]
        # dopo la CA: Forza, Furtività, Peso, Costo (alcuni "—"); il peso e il
        # costo possono stare sulla STESSA riga ("32,5 kg 1.500 mo")
        forza = furtivita = peso = costo = None
        k = j + 1
        seq = []
        while k < n and len(seq) < 5:
            v = linee[k]
            if RE_CAT.match(v) or RE_HDR_SCUDO.match(v):
                break
            e_valore = (RE_PESO.match(v) or RE_COSTO.match(v) or
                        RE_PESO_COSTO.match(v) or v in ('—', 'Svantaggio') or
                        RE_FORZA.match(v))
            if not e_valore:
                break   # raggiunto il nome della prossima armatura
            seq.append(v)
            k += 1
            if RE_COSTO.match(v) or RE_PESO_COSTO.match(v):
                break
        for v in seq:
            if RE_FORZA.match(v):
                forza = v
            elif v == 'Svantaggio':
                furtivita = 'Svantaggio'
            elif RE_PESO_COSTO.match(v):
                mm = RE_PESO_COSTO.match(v)
                peso = mm.group(1)
                costo = mm.group(2)
            elif RE_PESO.match(v):
                peso = v
            elif RE_COSTO.match(v):
                costo = v
        cat_riga = categoria
        if nome == 'Scudo':
            cat_riga = 'scudo'
        risultati.append({
            'nome': nome, 'categoria': cat_riga, 'ca': ca,
            'forza': forza, 'furtivita': furtivita,
            'peso': peso, 'costo': costo,
        })
        i = k
    return risultati


def _attacchi_arma_magica(sottotipo, armi_base):
    """
    Per un'arma magica il cui `sottotipo` elenca le armi base ammesse
    (es. "falcione, scimitarra, spada lunga o spadone" oppure "qualsiasi arma
    semplice o da guerra"), genera un array di attacchi: una voce per ciascuna
    arma base ammessa, con il nome dell'arma, le sue proprietà/maestria e gli
    attacchi calcolati (danno, caratteristica, mani). `armi_base` è la lista
    restituita da parse_armi. Restituisce la lista o None.
    """
    if not sottotipo or not armi_base:
        return None
    st = sottotipo.lower().strip()

    # indice per nome (minuscolo, singolare e con piccole varianti)
    per_nome = {}
    for a in armi_base:
        per_nome[a['nome'].lower()] = a

    selezionate = []
    if 'qualsiasi' in st or 'tutte' in st:
        # filtra per categoria: semplice/da guerra, mischia/a distanza
        vuoi_semplici = 'sempl' in st
        vuoi_guerra = 'guerra' in st
        vuoi_mischia = 'mischia' in st
        vuoi_distanza = 'distanza' in st
        for a in armi_base:
            cat = (a.get('categoria-arma') or '').lower()
            ok = True
            if (vuoi_semplici or vuoi_guerra):
                ok = ((vuoi_semplici and 'sempl' in cat) or
                      (vuoi_guerra and 'guerra' in cat))
            if ok and (vuoi_mischia or vuoi_distanza):
                ok = ((vuoi_mischia and 'mischia' in cat) or
                      (vuoi_distanza and 'distanza' in cat))
            if ok:
                selezionate.append(a)
    else:
        # lista esplicita di nomi separati da virgola/"o"
        nomi = re.split(r',|\bo\b|\be\b', st)
        for nm in nomi:
            nm = nm.strip()
            if not nm:
                continue
            if nm in per_nome:
                selezionate.append(per_nome[nm])
            else:
                # prova un match parziale (es. "spada lunga")
                for chiave, a in per_nome.items():
                    if chiave == nm or chiave.startswith(nm):
                        selezionate.append(a)
                        break

    out = []
    visti = set()
    for a in selezionate:
        if a['nome'] in visti:
            continue
        visti.add(a['nome'])
        att = _calcola_attacchi(a.get('danni', ''), a.get('proprietà', ''),
                                a.get('categoria-arma', ''))
        voce = {'arma': a['nome'], 'attacchi': att}
        if a.get('proprietà'):
            voce['proprietà'] = a['proprietà']
        if a.get('maestria'):
            voce['maestria'] = a['maestria']
        out.append(voce)
    return out or None


def _calcola_attacchi(danni, proprieta, categoria=''):
    """
    Calcola l'array 'attacchi' di un'arma a partire dal danno e dalle proprietà.
    Ogni attacco ha: danno (es. "1d8 taglienti"), caratteristica (Forza/
    Destrezza) e mani (1 o 2). Se l'arma è Versatile, vengono creati due
    attacchi (a una mano e a due mani, con danni diversi). La caratteristica è
    Destrezza per le armi Accurate (finesse) o per le armi a distanza, Forza
    altrimenti; per le armi da lancio resta la caratteristica dell'arma base.
    """
    danni = (danni or '').strip()
    prop = (proprieta or '').strip()
    prop_l = prop.lower()
    cat_l = (categoria or '').lower()

    # caratteristica
    e_distanza = 'distanza' in cat_l or 'a distanza' in cat_l
    e_accurata = 'accurat' in prop_l   # finesse
    if e_accurata:
        caratteristica = 'Destrezza o Forza'
    elif e_distanza:
        caratteristica = 'Destrezza'
    else:
        caratteristica = 'Forza'

    # mani
    e_due_mani = bool(re.search(r'\ba due mani\b|\bdue mani\b', prop_l))
    e_versatile = 'versatile' in prop_l

    attacchi = []
    # danno base (a una mano, o l'unico se non versatile/due mani)
    if danni:
        mani_base = 2 if e_due_mani else 1
        attacchi.append({
            'danno': danni,
            'caratteristica': caratteristica,
            'mani': mani_base,
        })
    # versatile: secondo attacco a due mani col danno tra parentesi
    if e_versatile:
        mver = re.search(r'versatile\s*\(([^)]*)\)', prop_l)
        if mver:
            # mantieni il tipo di danno dell'arma base
            tipo_danno = re.sub(r'^\s*\dd\d+\s*', '', danni).strip()
            dado_ver = mver.group(1).strip()
            danno_ver = f"{dado_ver} {tipo_danno}".strip()
            attacchi.append({
                'danno': danno_ver,
                'caratteristica': caratteristica,
                'mani': 2,
            })
    return attacchi


def _righe_tabella_armi(doc, pag0, pag1):
    """
    Legge la tabella armi sulle pagine indicate (0-based) raggruppando le
    parole per riga (banda y) e per colonna (bucket x). Restituisce una
    lista di (categoria, {colonna: testo}) nell'ordine del documento,
    ricomponendo le celle che proseguono su righe successive (wrapping).
    """
    out = []
    categoria = None
    for pidx in range(pag0, pag1 + 1):
        page = doc[pidx]
        w = page.rect.width
        # la tabella usa l'intera larghezza pagina (non due colonne)
        words = [wd for wd in page.get_text("words")]
        # raggruppa per banda y
        rows = {}
        for wd in words:
            rows.setdefault(round(wd[1] / 2) * 2, []).append(wd)

        in_tabella = False
        ultima_arma = None
        for y in sorted(rows):
            ws = sorted(rows[y], key=lambda wd: wd[0])
            linea = ' '.join(wd[4] for wd in ws).strip()
            if not linea:
                continue
            # header tabella → entra in modalità tabella
            if 'Nome' in linea and 'Danni' in linea and 'Padronanza' in linea:
                in_tabella = True
                continue
            if not in_tabella:
                continue
            # uscita: inizio sezione "Armature" (anche se la riga inizia con
            # altro testo ma contiene parole tipiche della sezione armature)
            if linea.startswith('Armature') or \
                    re.match(r'^(Armatura|Categorie di armature)', linea):
                in_tabella = False
                ultima_arma = None
                continue
            # heuristica anti-bleed: testo discorsivo della sezione Armature
            # ("indossare", "togliere", "illustrato", "occorre per"...) NON è
            # una riga-arma né una continuazione valida
            if re.search(r'\b(indossare|togliere|illustrato|determina quanto|'
                         r'come illustrato|occorre per)\b', linea,
                         re.IGNORECASE):
                in_tabella = False
                ultima_arma = None
                continue
            # salta header/numeri di pagina che spezzano la tabella
            if RE_IGNORA.match(linea) or 'System Reference' in linea or \
                    re.match(r'^\d{1,4}\s+System Reference', linea):
                continue
            # categoria
            if linea in _ARMI_CATEGORIE:
                categoria = linea
                ultima_arma = None
                continue
            if re.match(r'^\d{1,4}$', linea):   # numero pagina
                continue

            # assegna ogni parola alla colonna in base alla x
            celle = {k: [] for k, _, _ in _ARMI_COLONNE}
            for wd in ws:
                x = wd[0]
                for k, x0, x1 in _ARMI_COLONNE:
                    if x0 <= x < x1:
                        celle[k].append(wd[4])
                        break
            cella = {k: ' '.join(v).strip() for k, v in celle.items()}

            # riga-arma vera: ha un valore in 'danni' (es. "1d6" o "1")
            ha_danni = bool(_RE_DANNI.match(cella.get('danni', '')))
            ha_nome = bool(cella.get('nome'))
            if ha_danni and ha_nome:
                out.append([categoria, cella])
                ultima_arma = out[-1][1]
            elif ultima_arma is not None:
                # riga di continuazione (wrapping di proprietà/maestria/nome)
                for k, _, _ in _ARMI_COLONNE:
                    if cella.get(k):
                        ultima_arma[k] = (ultima_arma[k] + ' ' +
                                          cella[k]).strip()
    return out


def parse_armi(pdf_path, debug=False):
    """
    Estrae le armi dalla tabella "Armi" (pag ~103-104) come oggetti con
    parametri: danni, proprietà, maestria, peso, costo, categoria.
    Restituisce entità di tipo 'oggetti' con 'tipo-oggetto'='Arma'.
    """
    print("=== ARMI ===")
    doc = fitz.open(pdf_path)
    pag0 = (trova_pagina_marker(pdf_path, "Proprietà di padronanza",
                                da_pagina=95) or 101)
    # la tabella armi inizia subito dopo le maestrie e continua fino ad
    # "Armature"
    pag1 = (trova_pagina_marker(pdf_path, "Armature", da_pagina=pag0 + 1)
            or 104)
    righe = _righe_tabella_armi(doc, pag0, pag1)
    doc.close()

    risultati = []
    visti = set()
    for categoria, c in righe:
        nome = _normalizza_testo_mupdf(c.get('nome', '')).strip()
        # rimuovi residui di header di pagina dalle celle
        for k in list(c.keys()):
            c[k] = re.sub(r'\s*\d{2,3}\s*System Reference Document[\d. ]*',
                          ' ', c[k])
            c[k] = re.sub(r'\s*Document\s+5\.2\.1\s*', ' ', c[k])
            c[k] = re.sub(r'\s*System Reference\s*', ' ', c[k])
            c[k] = re.sub(r'\s{2,}', ' ', c[k]).strip()
        nome = re.sub(r'\s*\d{2,3}\b.*$', '', nome).strip()
        nome = _normalizza_testo_mupdf(nome).strip()
        if not nome:
            continue
        chiave = (nome.lower(), c.get('danni', '').strip())
        if chiave in visti:
            continue
        visti.add(chiave)

        maestria = c.get('maestria', '').strip() or None
        if maestria:
            # normalizza alle forme canoniche delle maestrie
            _norm_m = {
                'colpo di striscio': 'Colpo di striscio',
                'doppio fendente': 'Doppio fendente',
                'fiaccare': 'Fiaccare', 'graffio': 'Graffio',
                'lentezza': 'Lentezza', 'rovesciamento': 'Rovesciamento',
                'spinta': 'Spinta', 'vessazione': 'Vessazione',
            }
            maestria = _norm_m.get(maestria.lower(), maestria)
        arma = {
            'tipo': 'oggetti',
            'nome': nome,
            'tipo-oggetto': 'Arma',
            'categoria-arma': categoria,
            'danni': c.get('danni', '').strip() or None,
            'proprietà': c.get('proprietà', '').strip() or None,
            'maestria': maestria,
            'attacchi': _calcola_attacchi(c.get('danni', ''),
                                          c.get('proprietà', ''), categoria),
            'peso': c.get('peso', '').strip() or None,
            'costo': c.get('costo', '').strip() or None,
            'documentazione-di-riferimento': 'DND 2024',
        }
        arma = {k: v for k, v in arma.items()
                if v is not None and v != []}
        risultati.append(arma)
        if debug:
            print(f"  [OK] {nome} | {arma.get('danni')} | "
                  f"maestria:{maestria} | peso:{arma.get('peso')} | "
                  f"{arma.get('costo')}")
    print(f"  Armi trovate: {len(risultati)}")
    return risultati


# ============================================================================
# MULTICLASSE
# ============================================================================

_CARATTERISTICHE_PDF = ('Forza', 'Destrezza', 'Costituzione', 'Intelligenza', 'Saggezza', 'Carisma')


def parse_multiclasse(pdf_path, debug=False):
    """
    Estrae ciò che l'SRD dice del multiclasse (sezione "Multiclasse" del
    capitolo sulla creazione del personaggio e frase "Come personaggio
    multiclasse" di ogni classe) in un'unica entità di tipo "multiclasse":

      - classi: nome della classe -> ciò che si ottiene prendendola come
        seconda classe ("Dado Vita, competenza nelle armi da guerra e negli
        scudi.");
      - livelli-interi, livelli-meta: le classi i cui livelli contano per
        intero o per metà nel calcolo degli slot;
      - magia-del-patto: la classe i cui slot restano a parte;
      - slot: la tabella "Incantatore multiclasse", una riga per livello.

    Se una di queste parti non si trova il parsing si ferma: sono forme fisse
    del testo, e un PDF diverso va riletto, non interpretato.
    """
    doc = fitz.open(pdf_path)

    def pulito(s):
        return re.sub(r'\s+', ' ', s.replace('\xad\n', '').replace('\xad', ''))

    pagine = [pulito(p.get_text()) for p in doc]
    tutto = ' '.join(pagine)

    classi = {}
    for m in re.finditer(
            r'Come personaggio multi ?classe • Ottiene (?:i seguenti tratti (?:della|dalla) tabella Tratti d\w+ (\w+): (.+?\.)'
            r'|il (?:tratto )?Dado Vita dalla tabella Tratti d\w+ (\w+)\.) • Ottiene i privilegi di 1º livello', tutto):
        nome = (m.group(1) or m.group(3)).capitalize()
        classi[nome] = m.group(2) or 'Dado Vita.'

    def nomi(elenco):
        return [n.strip().capitalize() for n in re.split(r',\s*|\s+e\s+(?:del\s+)?', elenco) if n.strip()]

    m_liv = re.search(r'Tutti i suoi livelli nelle classi del (.+?) • Metà dei suoi livelli \(arrotondati per eccesso\) '
                      r'nelle classi del (.+?) Cercherà', tutto)
    m_patto = re.search(r'privilegio Magia del patto della classe (\w+)', tutto)
    m_slot = re.search(r'Incantatore multiclasse: slot incantesimo per livello di incantesimo Livello 1 2 3 4 5 6 7 8 9 '
                       r'((?:\d{1,2}(?: (?:\d|—)){9} ?){20})', tutto)
    mancanti = [cosa for cosa, trovato in (('le frasi "Come personaggio multiclasse"', len(classi) >= 12),
                                           ('la regola sugli slot', m_liv), ('la Magia del patto', m_patto),
                                           ('la tabella Incantatore multiclasse', m_slot)) if not trovato]
    if mancanti:
        raise SystemExit('multiclasse: nel PDF non si trovano ' + ', '.join(mancanti))
    celle = m_slot.group(1).split()
    slot = []
    for i in range(20):
        riga = celle[i * 10:i * 10 + 10]
        if int(riga[0]) != i + 1:
            raise SystemExit(f'multiclasse: la tabella degli slot non ha il livello {i + 1} al suo posto')
        slot.append([int(c) for c in riga[1:] if c != '—'])
    pagina = next((i + 1 for i, s in enumerate(pagine) if 'Multiclasse' in s and 'Prerequisiti' in s), None)
    entita = {
        'tipo': 'multiclasse', 'nome': 'Multiclasse', 'pagina': pagina,
        'classi': classi,
        'livelli-interi': nomi(m_liv.group(1)), 'livelli-meta': nomi(m_liv.group(2)),
        'magia-del-patto': m_patto.group(1).capitalize(),
        'slot': slot,
        'documentazione-di-riferimento': 'DND 2024',
    }
    if debug:
        print(f"[DEBUG] multiclasse: {len(classi)} classi, interi {entita['livelli-interi']}, metà {entita['livelli-meta']}")
    print(f"Multiclasse: {len(classi)} classi, tabella degli slot di {len(slot)} livelli")
    return [entita]
