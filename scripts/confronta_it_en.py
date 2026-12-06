#!/usr/bin/env python3
"""Confronto tra il testo italiano e quello inglese degli incantesimi dell'SRD.

Il PDF italiano ha errori che l'estrazione non può vedere (un tiro salvezza
sbagliato, una condizione al posto di un'altra): si trovano solo confrontando
con l'inglese. Questo script abbina ogni incantesimo dell'estratto italiano al
suo testo inglese e segnala dove i due non dicono le stesse cose misurabili:

  - i dadi (8d6, 1d4 + 1);
  - le distanze, convertite (1 piede = 0,3 metri, come fa la traduzione);
  - gli altri numeri;
  - le caratteristiche dei tiri salvezza e le condizioni citate.

Non corregge nulla: stampa le differenze, che vanno lette una per una sui due
testi. Una differenza non è per forza un errore (la traduzione a volte scrive
un numero a parole, o arrotonda una distanza).

Uso:
    python scripts/confronta_it_en.py [estratto.json] [pdf-inglese] [file-di-uscita]
"""
import collections
import json
import re
import sys

import fitz

sys.stdout.reconfigure(encoding='utf-8')

ESTRATTO = sys.argv[1] if len(sys.argv) > 1 else 'db/seed/.generated/output_completo.json'
PDF_EN = sys.argv[2] if len(sys.argv) > 2 else 'assets/srd/srd-5e-2024-ENG.pdf'
USCITA = sys.argv[3] if len(sys.argv) > 3 else None

SCUOLE = {'Abjuration': 'Abiurazione', 'Conjuration': 'Evocazione', 'Divination': 'Divinazione', 'Enchantment': 'Ammaliamento',
          'Evocation': 'Invocazione', 'Illusion': 'Illusionismo', 'Necromancy': 'Necromanzia', 'Transmutation': 'Trasmutazione'}
# l'estratto riporta le scuole come le scrive il PDF italiano, refusi compresi: il seed le normalizza
SCUOLE_ESTRATTO = {'Incantamento': 'Ammaliamento', 'Necromamzia': 'Necromanzia', 'Transmutazione': 'Trasmutazione'}
CARATTERISTICHE = {'Strength': 'Forza', 'Dexterity': 'Destrezza', 'Constitution': 'Costituzione', 'Intelligence': 'Intelligenza',
                   'Wisdom': 'Saggezza', 'Charisma': 'Carisma'}
# le condizioni: in italiano la radice, perché il testo le declina ("accecata", "spaventati")
CONDIZIONI = {'Blinded': 'accecat', 'Charmed': 'affascinat', 'Deafened': 'assordat', 'Frightened': 'spaventat', 'Grappled': 'afferrat',
              'Incapacitated': 'incapacitat', 'Invisible': 'invisibil', 'Paralyzed': 'paralizzat', 'Petrified': 'pietrificat',
              'Poisoned': 'avvelenat', 'Prone': 'pron', 'Restrained': 'trattenut', 'Stunned': 'stordit', 'Unconscious': 'priv[oaie] di sensi',
              'Exhaustion': 'indeboliment'}
NUMERI_A_PAROLE_IT = {'un': 1, 'una': 1, 'uno': 1, 'due': 2, 'tre': 3, 'quattro': 4, 'cinque': 5, 'sei': 6, 'sette': 7, 'otto': 8, 'nove': 9, 'dieci': 10, 'dodici': 12}
NUMERI_A_PAROLE_EN = {'one': 1, 'two': 2, 'three': 3, 'four': 4, 'five': 5, 'six': 6, 'seven': 7, 'eight': 8, 'nine': 9, 'ten': 10, 'twelve': 12}


def pulito(s):
    return re.sub(r'\s+', ' ', s.replace('­\n', '').replace('­', '').replace('’', "'").replace('−', '-').replace('–', '-'))


def incantesimi_inglesi(percorso):
    """Gli incantesimi del PDF inglese: nome, livello, scuola e testo."""
    doc = fitz.open(percorso)
    testo = '\n'.join(p.get_text() for p in doc)
    testo = testo.replace('­\n', '').replace('­', '').replace('’', "'")
    # il pie' di pagina ("152 System Reference Document 5.2.1") non fa parte del testo
    testo = re.sub(r'\n?\d{1,3}\s*\n?System Reference Document 5\.2\.1\s*\n?|\n?System Reference Document 5\.2\.1\s*\n?\d{1,3}\s*\n', '\n', testo)
    intestazione = re.compile(r'\n([A-Z][^\n]{1,60})\n(?:Level (\d) (' + '|'.join(SCUOLE) + r')|(' + '|'.join(SCUOLE) + r') Cantrip) \(')
    trovati = list(intestazione.finditer(testo))
    out = []
    for i, m in enumerate(trovati):
        fine = trovati[i + 1].start() if i + 1 < len(trovati) else min(len(testo), m.end() + 6000)
        corpo = re.sub(r'([a-z])- ([a-z])', r'\1\2', pulito(testo[m.end():fine]))
        out.append({'nome': m.group(1).strip(), 'livello': int(m.group(2) or 0), 'scuola': SCUOLE[m.group(3) or m.group(4)], 'testo': corpo})
    return out


def gittata_it(e):
    """La gittata dell'estratto italiano: metri, oppure una parola."""
    g = e.get('gittata')
    if isinstance(g, dict):
        if isinstance(g.get('distanza-massima'), (int, float)):
            return float(g['distanza-massima'])
        testo = str(g.get('distanza') or '').lower()
        m = re.search(r'(\d+(?:,\d+)?)\s*chilometr', testo)
        if m:
            return float(m.group(1).replace(',', '.')) * 1000
        return {'sé stessi': 'se', 'tocco': 'tocco'}.get(testo, testo)
    return str(g or '').lower()


def gittata_en(testo):
    """La gittata del testo inglese, in metri come la traduce l'italiano (1 piede = 0,3 m, 1 miglio = 1,5 km)."""
    m = re.search(r'Range: (Self|Touch|Sight|Unlimited|Special|(\d[\d,]*) (feet|foot|miles?))', testo)
    if not m:
        return None
    if m.group(2):
        return float(m.group(2).replace(',', '')) * (1500 if m.group(3).startswith('mile') else 0.3)
    return {'Self': 'se', 'Touch': 'tocco', 'Sight': 'vista', 'Unlimited': 'illimitata', 'Special': 'speciale'}[m.group(1)]


def gittate_uguali(a, b):
    if isinstance(a, float) and isinstance(b, float):
        return abs(a - b) <= max(0.06, 0.07 * b)
    return a == b or (isinstance(a, str) and isinstance(b, str) and a[:4] == b[:4])


def dadi(testo):
    return collections.Counter(re.sub(r'\s+', '', d).lower() for d in re.findall(r'\b\d+d\d+(?:\s*[+-]\s*\d+)?', testo))


def senza_dadi(testo):
    return re.sub(r'\b\d+d\d+(?:\s*[+-]\s*\d+)?', ' ', testo)


def distanze_it(testo):
    """Le distanze in metri (anche cm e km), come numeri."""
    out = collections.Counter()
    for n, unita in re.findall(r'(\d+(?:[.,]\d+)?)\s*(km|chilometr\w+|cm|centimetr\w+|m\b|metr\w+)', testo):
        v = float(n.replace('.', '').replace(',', '.')) if ',' in n or not re.fullmatch(r'\d{1,3}\.\d{3}', n) else float(n.replace('.', ''))
        v *= 1000 if unita.startswith(('km', 'chilo')) else 0.01 if unita.startswith(('cm', 'centi')) else 1
        out[round(v, 2)] += 1
    return out


def distanze_en(testo):
    """Le distanze in piedi, pollici e miglia, convertite come nella traduzione."""
    out = collections.Counter()
    for n, unita in re.findall(r'(\d+(?:,\d{3})*(?:\.\d+)?)[\s-]*(feet|foot|ft\b|miles?|inch(?:es)?)', testo):
        v = float(n.replace(',', ''))
        v = v * 1500 if unita.startswith('mile') else v * 0.025 if unita.startswith('inch') else v * 0.3
        out[round(v, 2)] += 1
    return out


def altri_numeri(testo, lingua):
    """I numeri che non sono dadi né distanze, compresi quelli scritti a parole fino a dodici."""
    t = senza_dadi(testo)
    if lingua == 'it':
        t = re.sub(r'\d+(?:[.,]\d+)?\s*(?:km|chilometr\w+|cm|centimetr\w+|m\b|metr\w+|kg|chil\w+|litr\w+)', ' ', t)
        parole = NUMERI_A_PAROLE_IT
    else:
        t = re.sub(r'\d+(?:,\d{3})*(?:\.\d+)?[\s-]*(?:feet|foot|ft\b|miles?|inch(?:es)?|pounds?|gallons?)', ' ', t)
        parole = NUMERI_A_PAROLE_EN
    out = collections.Counter(int(n.replace('.', '').replace(',', '')) for n in re.findall(r'(?<![\w.,])\d{1,3}(?:[.,]\d{3})*(?![\w.,]\d)', t))
    return out, collections.Counter(parole[w] for w in re.findall(r'\b[a-z]+\b', t.lower()) if w in parole)


def condizioni_citate(testo, inglese):
    out = collections.Counter()
    for en, it in CONDIZIONI.items():
        modello = r'\b' + en + r'\b' if inglese else r'\b' + it + r'[oaie]?\b'
        n = len(re.findall(modello, testo, flags=0 if inglese else re.I))
        if n:
            out[en] = n
    return out


def tiri_salvezza(testo, inglese):
    """Le caratteristiche dei tiri salvezza: "Dexterity saving throw", "tiro salvezza su Destrezza"
    ("forza" da sola è anche un tipo di danno, quindi conta solo accanto al tiro)."""
    out = collections.Counter()
    for en, it in CARATTERISTICHE.items():
        modello = (en + r' saving throws?') if inglese else (r'tir[oi] salvezza (?:su|di|con) ' + it)
        n = len(re.findall(modello, testo))
        if n:
            out[it] = n
    return out


def firma(testo, inglese):
    """Ciò che dei due testi si può confrontare."""
    numeri, a_parole = altri_numeri(testo, 'en' if inglese else 'it')
    return {'dadi': dadi(testo), 'distanze': distanze_en(testo) if inglese else distanze_it(testo), 'numeri': numeri, 'a-parole': a_parole,
            'caratteristiche': tiri_salvezza(testo, inglese), 'condizioni': condizioni_citate(testo, inglese)}


def somiglianza(a, b):
    """Quanto due firme si somigliano: i dadi contano di più, poi distanze e numeri."""
    punti = 0.0
    for chiave, peso in (('dadi', 3), ('distanze', 2), ('numeri', 1), ('caratteristiche', 2), ('condizioni', 2)):
        comuni = sum((a[chiave] & b[chiave]).values())
        tutti = sum((a[chiave] | b[chiave]).values())
        punti += peso * (comuni / tutti if tutti else 0.5)
    return punti


def differenze(it, en):
    out = []
    if it['dadi'] != en['dadi']:
        out.append(('dadi', dict(it['dadi'] - en['dadi']), dict(en['dadi'] - it['dadi'])))
    # le distanze: la traduzione arrotonda a multipli di 1,5 m, il confronto tollera un decimo
    solo_it, solo_en = it['distanze'] - en['distanze'], en['distanze'] - it['distanze']
    for v in list(solo_it):
        vicino = next((w for w in solo_en if abs(w - v) <= max(0.1, 0.02 * v)), None)
        if vicino is not None:
            n = min(solo_it[v], solo_en[vicino])
            solo_it[v] -= n
            solo_en[vicino] -= n
    solo_it, solo_en = +solo_it, +solo_en
    if solo_it or solo_en:
        out.append(('distanze (m)', dict(solo_it), dict(solo_en)))
    # i numeri: quelli in cifre di una lingua possono essere a parole nell'altra
    solo_it = (it['numeri'] - en['numeri']) - en['a-parole']
    solo_en = (en['numeri'] - it['numeri']) - it['a-parole']
    if solo_it or solo_en:
        out.append(('numeri', dict(solo_it), dict(solo_en)))
    for chiave in ('caratteristiche', 'condizioni'):
        if set(it[chiave]) != set(en[chiave]):
            out.append((chiave, sorted(set(it[chiave]) - set(en[chiave])), sorted(set(en[chiave]) - set(it[chiave]))))
    return out


def main():
    estratto = json.load(open(ESTRATTO, encoding='utf-8'))
    italiani = [e for e in estratto['entita'] if e.get('tipo') == 'incantesimi']
    inglesi = incantesimi_inglesi(PDF_EN)
    print(f'incantesimi: {len(italiani)} in italiano, {len(inglesi)} in inglese')

    def testo_it(e):
        parti = [str(e.get(k) or '') for k in ('tempo-di-lancio', 'componenti-materiali', 'durata', 'descrizione', 'effetti-avanzati')]
        # la gittata è già strutturata: torna a essere "36 m" per il confronto
        gittata = e.get('gittata')
        if isinstance(gittata, dict) and gittata.get('distanza-massima') not in (None, 0):
            parti.append(f"{str(gittata['distanza-massima']).replace('.', ',')} {gittata.get('unità-di-misura') or 'm'}")
        elif gittata:
            parti.append(str(gittata))
        for t in e.get('tabelle') or []:
            parti.append(json.dumps(t, ensure_ascii=False))
        return pulito(' '.join(parti))

    # abbinamento: stesso livello e stessa scuola, poi il testo più somigliante
    gruppi = collections.defaultdict(list)
    for i, en in enumerate(inglesi):
        en['firma'] = firma(en['testo'], True)
        en['gittata'] = gittata_en(en['testo'])
        gruppi[(en['livello'], en['scuola'])].append(i)
    coppie, usati = [], set()
    candidati = []
    for j, it in enumerate(italiani):
        it['_testo'] = testo_it(it)
        it['_firma'] = firma(it['_testo'], False)
        livello = int(it.get('livello') or 0)
        for i in gruppi.get((livello, SCUOLE_ESTRATTO.get(it.get('scuola-di-magia'), it.get('scuola-di-magia'))), []):
            # la gittata, la concentrazione e il rituale distinguono incantesimi dai numeri simili
            punti = somiglianza(it['_firma'], inglesi[i]['firma'])
            punti += 3 if gittate_uguali(gittata_it(it), inglesi[i]['gittata']) else 0
            punti += 1 if (str(it.get('concentrazione')) == 'True') == ('Duration: Concentration' in inglesi[i]['testo']) else 0
            punti += 1 if (str(it.get('rituale')) == 'True') == bool(re.search(r'Casting Time: [^:]*or Ritual', inglesi[i]['testo'][:200])) else 0
            candidati.append((punti, j, i))
    presi = set()
    for punti, j, i in sorted(candidati, reverse=True):
        if j in presi or i in usati:
            continue
        presi.add(j)
        usati.add(i)
        coppie.append((j, i, punti))
    senza = [italiani[j]['nome'] for j in range(len(italiani)) if j not in presi]
    if senza:
        # dove i due testi non concordano su livello o scuola l'abbinamento non riesce: sono casi da guardare
        it_per = collections.Counter((int(e.get('livello') or 0), SCUOLE_ESTRATTO.get(e.get('scuola-di-magia'), e.get('scuola-di-magia'))) for e in italiani)
        en_per = collections.Counter((e['livello'], e['scuola']) for e in inglesi)
        diversi = {k: (it_per[k], en_per[k]) for k in set(it_per) | set(en_per) if it_per[k] != en_per[k]}
        print('gruppi (livello, scuola) con un numero diverso di incantesimi (italiano, inglese):', dict(sorted(diversi.items(), key=str)))
    print(f'abbinati: {len(coppie)} | italiani senza abbinamento: {len(senza)} {senza[:8]}')

    righe, con_differenze = [], 0
    per_tipo = collections.Counter()
    for j, i, punti in sorted(coppie, key=lambda c: italiani[c[0]]['nome']):
        diff = differenze(italiani[j]['_firma'], inglesi[i]['firma'])
        it, en = italiani[j], inglesi[i]
        # i tre controlli mirati: gittata, livello da cui parte il potenziamento, concentrazione e rituale
        if not gittate_uguali(gittata_it(it), en['gittata']):
            diff.append(('gittata', gittata_it(it), en['gittata']))
        livelli_it = re.findall(r'superiore al (\d)', str(it.get('effetti-avanzati') or ''))
        livelli_en = re.findall(r'(?:spell slot level|slot level|slot levels) above (\d)', en['testo'])
        if livelli_it != livelli_en:
            diff.append(('slot di livello superiore al', livelli_it, livelli_en))
        conc = (str(it.get('concentrazione')) == 'True', 'Duration: Concentration' in en['testo'])
        rit = (str(it.get('rituale')) == 'True', bool(re.search(r'Casting Time: [^:]*or Ritual', en['testo'][:200])))
        if conc[0] != conc[1]:
            diff.append(('concentrazione', conc[0], conc[1]))
        if rit[0] != rit[1]:
            diff.append(('rituale', rit[0], rit[1]))
        if not diff:
            continue
        con_differenze += 1
        righe.append(f"\n{italiani[j]['nome']}  <->  {inglesi[i]['nome']}   (livello {inglesi[i]['livello']}, {inglesi[i]['scuola']}, somiglianza {punti:.1f})")
        for cosa, solo_it, solo_en in diff:
            per_tipo[cosa] += 1
            righe.append(f'    {cosa}: solo in italiano {solo_it} | solo in inglese {solo_en}')
    print(f'incantesimi con almeno una differenza: {con_differenze} su {len(coppie)} | per tipo: {dict(per_tipo)}')
    testo = '\n'.join(righe)
    if USCITA:
        open(USCITA, 'w', encoding='utf-8').write(testo + '\n')
        print('dettaglio in', USCITA)
    else:
        print(testo)


if __name__ == '__main__':
    main()
