#!/usr/bin/env python3
"""Confronto tra il testo italiano e quello inglese dell'SRD, fuori dagli incantesimi.

Estende scripts/confronta_it_en.py (che copre gli incantesimi) a:

  - mostri: abbinati per grado di sfida e per i numeri della scheda (CA, punti
    ferita, punteggi di caratteristica); si confrontano i campi della scheda
    uno per uno e poi dadi, distanze, numeri, tiri salvezza, condizioni e tipi
    di danno dei testi;
  - oggetti magici: abbinati per tipo, rarità, sintonia e somiglianza;
  - privilegi di classe e di sottoclasse: abbinati per classe e livello;
  - talenti: abbinati per categoria;
  - specie: abbinate per nome;
  - condizioni: abbinate per nome;
  - armi e armature: le righe delle tabelle, sui numeri (danni, gittata, CA,
    forza, peso, costo) e sulla maestria;
  - equipaggiamento d'avventura e strumenti: costo, peso, CD e testo;
  - cavalcature, veicoli, imbarcazioni, vitto e alloggio, servizi: i numeri
    delle righe di tabella;
  - background: caratteristiche, abilità e numeri del testo;
  - opzioni di Metamagia e Suppliche occulte: abbinate per somiglianza;
  - lingue: nome e categoria;
  - glossario delle regole: abbinato per somiglianza.

Le unità si convertono come nell'SRD italiano: 1 libbra = 0,5 kg, 1 piede =
0,3 m, 1 miglio orario = 1,5 km/h.

Non corregge nulla: stampa le differenze, che vanno lette una per una sui due
testi. Con l'opzione "testi" come quarto argomento scrive anche i due testi di
ogni coppia segnalata.

Uso:
    python scripts/confronta_it_en_sezioni.py [estratto.json] [pdf-inglese] [file-di-uscita] [testi]
"""
import collections
import json
import re
import sys

import fitz

import confronta_it_en as C

ESTRATTO = sys.argv[1] if len(sys.argv) > 1 else 'db/seed/.generated/output_completo.json'
PDF_EN = sys.argv[2] if len(sys.argv) > 2 else 'assets/srd/srd-5e-2024-ENG.pdf'
USCITA = sys.argv[3] if len(sys.argv) > 3 else None
CON_TESTI = len(sys.argv) > 4 and sys.argv[4] == 'testi'

TIPI_CREATURA = {'Aberration': 'Aberrazione', 'Beast': 'Bestia', 'Celestial': 'Celestiale', 'Construct': 'Costrutto', 'Dragon': 'Drago',
                 'Elemental': 'Elementale', 'Fey': 'Folletto', 'Fiend': 'Immondo', 'Giant': 'Gigante', 'Humanoid': 'Umanoide',
                 'Monstrosity': 'Mostruosità', 'Ooze': 'Melma', 'Plant': 'Vegetale', 'Undead': 'Non morto'}
TAGLIE = {'Tiny': 'Minuscola', 'Small': 'Piccola', 'Medium': 'Media', 'Large': 'Grande', 'Huge': 'Enorme', 'Gargantuan': 'Mastodontica'}
# i tipi di danno in italiano sono declinati ("1 danno perforante", "5 danni perforanti"): si confronta la radice
DANNI = {'Acid': 'acido', 'Bludgeoning': 'contundent', 'Cold': 'freddo', 'Fire': 'fuoco', 'Force': 'forza', 'Lightning': 'fulmine',
         'Necrotic': 'necrotic', 'Piercing': 'perforant', 'Poison': 'veleno', 'Psychic': 'psichic', 'Radiant': 'radios',
         'Slashing': 'taglient', 'Thunder': 'tuono'}
CARATTERISTICHE_BREVI = {'Str': 'forza', 'Dex': 'destrezza', 'Con': 'costituzione', 'Int': 'intelligenza', 'Wis': 'saggezza', 'Cha': 'carisma'}
CLASSI = {'Barbarian': 'barbaro', 'Bard': 'bardo', 'Cleric': 'chierico', 'Druid': 'druido', 'Fighter': 'guerriero', 'Monk': 'monaco',
          'Paladin': 'paladino', 'Ranger': 'ranger', 'Rogue': 'ladro', 'Sorcerer': 'stregone', 'Warlock': 'warlock', 'Wizard': 'mago'}
SPECIE = {'Dragonborn': 'Dragonide', 'Dwarf': 'Nano', 'Elf': 'Elfo', 'Gnome': 'Gnomo', 'Goliath': 'Goliath', 'Halfling': 'Halfling',
          'Orc': 'Orco', 'Tiefling': 'Tiefling', 'Human': 'Umano'}
CATEGORIE_TALENTI = {'Origin': 'Origini', 'General': 'Generale', 'Fighting Style': 'Stile di combattimento', 'Epic Boon': 'Dono epico'}
CONDIZIONI_NOMI = {'Blinded': 'Accecato', 'Charmed': 'Affascinato', 'Deafened': 'Assordato', 'Exhaustion': 'Indebolimento',
                   'Frightened': 'Spaventato', 'Grappled': 'Afferrato', 'Incapacitated': 'Incapacitato', 'Invisible': 'Invisibile',
                   'Paralyzed': 'Paralizzato', 'Petrified': 'Pietrificato', 'Poisoned': 'Avvelenato', 'Prone': 'Prono',
                   'Restrained': 'Trattenuto', 'Stunned': 'Stordito', 'Unconscious': 'Privo di sensi'}
TIPI_OGGETTO = {'Armor': 'Armatura', 'Weapon': 'Arma', 'Wondrous Item': 'Oggetto meraviglioso', 'Potion': 'Pozione', 'Ring': 'Anello',
                'Rod': 'Verga', 'Scroll': 'Pergamena', 'Staff': 'Bastone', 'Wand': 'Bacchetta'}
# la rarità in italiano è declinata ("raro", "rara"): si confronta senza l'ultima lettera
RARITA = {'Common': 'comun', 'Uncommon': 'non comun', 'Rare': 'rar', 'Very Rare': 'molto rar', 'Legendary': 'leggendari',
          'Artifact': 'manufatt', 'Rarity Varies': 'rarità variabil'}


def testo_inglese(percorso):
    doc = fitz.open(percorso)
    testo = '\n'.join(p.get_text() for p in doc)
    testo = testo.replace('­\n', '').replace('­', '').replace('’', "'").replace('−', '-').replace('\t', ' ')
    # "20+ feet" è una distanza come "20 feet"
    testo = re.sub(r'(\d)\+\s+(feet|ft\b)', r'\1 \2', testo)
    testo = re.sub(r'\n?\d{1,3}\s*\n?System Reference Document 5\.2\.1\s*\n?|\n?System Reference Document 5\.2\.1\s*\n?\d{1,3}\s*\n', '\n', testo)
    return re.sub(r'[ ]+\n', '\n', testo)


def corpo(testo):
    """Un blocco di testo inglese su una riga, con le parole spezzate dal trattino riunite."""
    return re.sub(r'([a-z])- ([a-z])', r'\1\2', C.pulito(testo))


def valori(x):
    """Tutti i testi di una voce dell'estratto, in ordine."""
    if isinstance(x, dict):
        return ' '.join(valori(v) for k, v in x.items() if k not in ('tipo', 'pagina', 'documentazione-di-riferimento') and not k.startswith('_'))
    if isinstance(x, list):
        return ' '.join(valori(v) for v in x)
    return '' if x is None or isinstance(x, bool) else str(x)


def tipi_di_danno(testo, inglese):
    """I tipi di danno accanto a un tiro di danni: "6 (1d12) Acid damage", "6 (1d12) danni da acido"."""
    out = collections.Counter()
    if inglese:
        for tipo in re.findall(r'\d\)? (' + '|'.join(DANNI) + r') damage', testo):
            out[DANNI[tipo]] += 1
    else:
        for tipo in re.findall(r'\d\)? dann[oi] (?:da |dal |di )?(' + '|'.join(DANNI.values()) + r')', testo):
            out[tipo] += 1
    return out


def firma(testo, inglese):
    # la gittata "80/320 ft." e "24/96 m" sono due distanze
    if inglese:
        testo = re.sub(r'(\d+)/(\d+) (ft\b|feet)', r'\1 \3 \2 \3', testo)
    else:
        testo = re.sub(r'(\d+(?:,\d+)?)/(\d+(?:,\d+)?) (m\b|metri)', r'\1 \3 \2 \3', testo)
    f = C.firma(testo, inglese)
    f['danni'] = tipi_di_danno(testo, inglese)
    # nelle schede i tiri salvezza sono scritti "Constitution Saving Throw" e "Tiro salvezza su Costituzione"
    tiri = collections.Counter()
    for en, it in C.CARATTERISTICHE.items():
        n = len(re.findall((en + r' saving throws?') if inglese else (r'tir[oi] salvezza (?:su|di|con) ' + it), testo, flags=re.I))
        if n:
            tiri[it] = n
    f['caratteristiche'] = tiri
    f['lunghezza'] = len(testo)
    f['parole'] = parole(testo, inglese)
    return f


# Parole di gioco che si riconoscono in entrambe le lingue: servono solo ad
# abbinare le voci che hanno pochi numeri (in italiano la radice).
PAROLE = {'Strength': 'forza', 'Dexterity': 'destrezza', 'Constitution': 'costituzione', 'Intelligence': 'intelligenza',
          'Wisdom': 'saggezza', 'Charisma': 'carisma', 'Acid': 'acido', 'Bludgeoning': 'contundent', 'Cold': 'freddo',
          'Fire': 'fuoco', 'Force': 'forza', 'Lightning': 'fulmin', 'Necrotic': 'necrotic', 'Piercing': 'perforant',
          'Poison': 'velen', 'Psychic': 'psichic', 'Radiant': 'radios', 'Slashing': 'taglient', 'Thunder': 'tuono',
          'charge': 'caric', 'dawn': 'alba', 'Bonus Action': 'azione bonus', 'Reaction': 'reazione', 'Magic action': 'azione di magia',
          'Advantage': 'vantaggio', 'Disadvantage': 'svantaggio', 'Concentration': 'concentrazione', 'Speed': 'velocità',
          'Hit Point': 'punt[oi] ferita', 'Temporary': 'temporane', 'Darkvision': 'scurovisione', 'Fly': 'volo', 'Swim': 'nuoto',
          'Climb': 'scalata', 'Initiative': 'iniziativa', 'Armor Class': 'classe armatura', 'Resistance': 'resistenza',
          'Immunity': 'immunità', 'Vulnerability': 'vulnerabilità', 'curse': 'maledi', 'Long Rest': 'riposo lungo',
          'Short Rest': 'riposo breve', 'spell slot': 'slot incantesimo', 'cantrip': 'trucchett', 'Proficiency': 'competenz',
          'Heroic Inspiration': 'ispirazione eroica', 'Perception': 'percezione', 'Stealth': 'furtività', 'Athletics': 'atletica',
          'Acrobatics': 'acrobazia', 'Arcana': 'arcano', 'Deception': 'inganno', 'Insight': 'intuizione', 'Intimidation': 'intimidire',
          'Investigation': 'indagare', 'Medicine': 'medicina', 'Nature': 'natura', 'Persuasion': 'persuasione', 'Religion': 'religione',
          'Survival': 'sopravvivenza', 'History': 'storia', 'Performance': 'intrattenere', 'Dragon': 'dragh?[oi]', 'Undead': 'non mort',
          'Fiend': 'immond', 'Elemental': 'elemental', 'Giant': 'gigant', 'Humanoid': 'umanoid', 'Construct': 'costrutt',
          'Celestial': 'celestial', 'Beast': 'besti', 'Plant': 'vegetal', 'Fey': 'follett', 'teleport': 'teletrasport',
          'Ethereal': 'etere', 'Astral': 'astral', 'gem': 'gemm', 'feather': 'pium', 'boots': 'stivali', 'cloak': 'mantell',
          'ring': 'anell', 'helm': 'elmo', 'shield': 'scudo', 'arrow': 'frecc', 'sword': 'spad', 'hammer': 'martell', 'staff': 'baston',
          'wand': 'bacchett', 'rod': 'verg', 'potion': 'pozion', 'oil': 'olio', 'water': 'acqu', 'wish': 'desiderio', 'luck': 'fortun',
          'breath': 'respir', 'weight': 'pes', 'rope': 'cord', 'horn': 'corn', 'mirror': 'specchi', 'eyes': 'occhi', 'spider': 'ragn',
          'd20 Test': 'prov[ae] con d20', 'Critical Hit': 'colpo critico', 'language': 'lingu', 'invisible': 'invisibil',
          'Unarmed Strike': 'colp[oi] senz', 'Rage': 'ira', 'Bardic': 'bardic', 'Channel Divinity': 'incanalare divinità',
          'Wild Shape': 'forma selvatica', 'Second Wind': 'recuperare energie', 'Focus Point': 'punt[oi] concentrazione',
          'Lay On Hands': 'imposizione delle mani', 'Sneak Attack': 'attacco furtivo', 'Sorcery Point': 'punt[oi] stregoneria',
          'Invocation': 'supplic', 'spellbook': 'libro degli incantesimi', 'Favored Enemy': 'nemico prescelto', 'Smite': 'punizione'}


def parole(testo, inglese):
    basso = testo.lower()
    return {en for en, it in PAROLE.items() if re.search(r'\b' + (re.escape(en.lower()) if inglese else it), basso)}


def differenze(it, en):
    out = C.differenze(it, en)
    if it['danni'] != en['danni']:
        out.append(('tipi di danno', dict(it['danni'] - en['danni']), dict(en['danni'] - it['danni'])))
    return out


def somiglianza(a, b):
    """La somiglianza degli incantesimi, più i tipi di danno e la lunghezza (l'italiano è un po' più lungo)."""
    punti = C.somiglianza(a, b)
    comuni, tutti = sum((a['danni'] & b['danni']).values()), sum((a['danni'] | b['danni']).values())
    punti += 2 * (comuni / tutti if tutti else 0.5)
    rapporto = a['lunghezza'] / max(1, b['lunghezza'])
    punti += 2 * max(0.0, 1 - abs(rapporto - 1.12) / 0.5)
    insieme = a['parole'] | b['parole']
    punti += 8 * (len(a['parole'] & b['parole']) / len(insieme) if insieme else 0.5)
    return punti


def abbina(italiani, inglesi, punteggio):
    """Abbinamento a punti: la coppia migliore per prima. punteggio() dà None se la coppia non è ammessa."""
    candidati = []
    for j, it in enumerate(italiani):
        for i, en in enumerate(inglesi):
            p = punteggio(it, en)
            if p is not None:
                candidati.append((p, j, i))
    coppie, presi, usati = [], set(), set()
    for p, j, i in sorted(candidati, reverse=True):
        if j in presi or i in usati:
            continue
        presi.add(j)
        usati.add(i)
        coppie.append((italiani[j], inglesi[i], p))
    return coppie, [it for j, it in enumerate(italiani) if j not in presi], [en for i, en in enumerate(inglesi) if i not in usati]


# ---------------------------------------------------------------- mostri

def mostri_inglesi(testo):
    intestazione = re.compile(r'\n([^\n]+)\n((?:' + '|'.join(TAGLIE) + r')[^\n]*)\nAC (\d+)')
    trovati = list(intestazione.finditer(testo))
    out = []
    for n, m in enumerate(trovati):
        fine = trovati[n + 1].start() if n + 1 < len(trovati) else min(len(testo), m.end() + 8000)
        blocco = corpo(testo[m.start():fine])
        e = {'nome': m.group(1).strip(), 'riga': m.group(2).strip(), 'ca': int(m.group(3)), 'testo': blocco}
        pf = re.search(r'\bHP (\d+)(?: \(([^)]+)\))?', blocco)
        e['pf'], e['pf-formula'] = (int(pf.group(1)), (pf.group(2) or '').replace(' ', '')) if pf else (None, '')
        ini = re.search(r'Initiative ([+-]\d+) \((\d+)\)', blocco)
        e['iniziativa'] = f'{ini.group(1)} ({ini.group(2)})' if ini else ''
        e['caratteristiche'] = {}
        for breve, nome in CARATTERISTICHE_BREVI.items():
            c = re.search(breve + r' (\d+) ([+-]\d+) ([+-]?\d+)', blocco)
            if c:
                e['caratteristiche'][nome] = (int(c.group(1)), c.group(2), c.group(3))
        # di norma "CR 2 (XP 450; PB +2)", in alcune schede "CR 2 (450 XP; PB +2)"
        blocco_gs = re.sub(r'\((\d[\d,]*) XP', r'(XP \1', blocco)
        gs = re.search(r'\bCR ([\d/]+|None) \(XP ([\d,]+)(?:, or ([\d,]+) in lair)?(?:; PB ([^)]+))?\)', blocco_gs)
        e['gs'], e['pe'], e['pe-tana'], e['bc'] = (gs.group(1), gs.group(2).replace(',', ''), (gs.group(3) or '').replace(',', ''), gs.group(4) or '') if gs else ('', '', '', '')
        vel = re.search(r'\bSpeed ([^\n]*?)(?= MOD SAVE| Str \d)', blocco)
        e['velocita'] = sorted(round(float(v) * 0.3, 1) for v in re.findall(r'(\d+) ft', vel.group(1))) if vel else []
        e['tipo-creatura'] = next((it for en, it in TIPI_CREATURA.items() if re.search(r'\b' + en + r'\b', e['riga'])), '')
        e['taglie'] = sorted(it for en, it in TAGLIE.items() if re.search(r'\b' + en + r'\b', e['riga'].split(',')[0]))
        e['firma'] = firma(blocco, True)
        out.append(e)
    return out


def scheda_it(e):
    car = {}
    for nome, c in (e.get('caratteristiche') or {}).items():
        car[nome] = (c.get('punteggio'), str(c.get('modificatore')).replace('−', '-'), str(c.get('tiro-salvezza')).replace('−', '-'))
    pe = re.sub(r'\D', '', str(e.get('punti-esperienza') or '').split(',')[0].split(' o ')[0])
    tana = re.search(r'o ([\d.]+) nella tana', str(e.get('punti-esperienza') or ''))
    return {'ca': e.get('classe-armatura'), 'pf': e.get('punti-ferita'), 'pf-formula': str(e.get('punti-ferita-formula') or '').replace(' ', '').replace('−', '-'),
            'iniziativa': str(e.get('iniziativa') or '').replace('−', '-').replace('–', '-'), 'caratteristiche': car,
            'gs': 'None' if str(e.get('grado-sfida')).lower() == 'nessuno' else str(e.get('grado-sfida')),
            'pe': pe or ('0' if str(e.get('grado-sfida')).lower() == 'nessuno' else ''), 'pe-tana': tana.group(1).replace('.', '') if tana else '', 'bc': str(e.get('bonus-competenza') or ''),
            'velocita': sorted(round(float(v.replace(',', '.')), 1) for v in re.findall(r'(\d+(?:,\d+)?) m', str(e.get('velocità') or ''))),
            'tipo-creatura': str(e.get('tipo-creatura') or ''),             # la taglia è declinata ("Medio", "Media"): si confronta la radice
            'taglie': sorted(t for t in TAGLIE.values() if t.lower()[:-1] in str(e.get('taglia') or '').lower())}


def confronta_mostri(estratto, testo_en, righe):
    italiani = [e for e in estratto if e.get('tipo') == 'mostri']
    inglesi = mostri_inglesi(testo_en)
    for it in italiani:
        it['_scheda'] = scheda_it(it)
        # punti esperienza e bonus di competenza stanno già in grado-sfida-dettagli
        it['_testo'] = C.pulito(valori({k: v for k, v in it.items() if k not in ('punti-esperienza', 'bonus-competenza')}))
        it['_firma'] = firma(it['_testo'], False)

    def punteggio(it, en):
        s = it['_scheda']
        uguali = (s['ca'] == en['ca']) + (s['pf'] == en['pf']) + (s['gs'] == en['gs']) + (s['tipo-creatura'] == en['tipo-creatura'])
        uguali += sum(1 for nome, c in s['caratteristiche'].items() if en['caratteristiche'].get(nome, (None,))[0] == c[0])
        if uguali < 6:
            return None
        return uguali * 3 + somiglianza(it['_firma'], en['firma'])

    coppie, senza_it, senza_en = abbina(italiani, inglesi, punteggio)
    print(f'mostri: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinati {len(coppie)} | senza abbinamento: italiani {[e["nome"] for e in senza_it][:10]} inglesi {[e["nome"] for e in senza_en][:10]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, _ in sorted(coppie, key=lambda c: c[0]['nome']):
        s, diff = it['_scheda'], []
        if len(en['testo']) > 1.6 * len(it['_testo']) + 300:
            # l'ultima scheda di una sezione si porta dietro il testo che la segue: si taglia sulla lunghezza dell'italiano
            en = dict(en, testo=en['testo'][:int(1.15 * len(it['_testo']))])
            en['firma'] = firma(en['testo'], True)
            diff.append(('blocco inglese tagliato', len(it['_testo']), len(en['testo'])))
        for campo in ('ca', 'pf', 'pf-formula', 'iniziativa', 'gs', 'pe', 'pe-tana', 'velocita', 'tipo-creatura', 'taglie'):
            if campo == 'pf-formula' and not (s[campo] and re.fullmatch(r'[\dd+-]+', s[campo])) and not en[campo]:
                continue
            if s[campo] == en[campo] or (campo == 'tipo-creatura' and s[campo] == 'Sciame'):
                continue
            # "Medium or Small": l'estratto tiene solo la prima taglia (esito 69 del registro)
            if campo == 'taglie' and len(s[campo]) == 1 and len(en[campo]) == 2 and s[campo][0] in en[campo]:
                continue
            diff.append((campo, s[campo], en[campo]))
        for nome in CARATTERISTICHE_BREVI.values():
            if s['caratteristiche'].get(nome) != en['caratteristiche'].get(nome):
                diff.append((nome, s['caratteristiche'].get(nome), en['caratteristiche'].get(nome)))
        diff += differenze(it['_firma'], en['firma'])
        if diff:
            segnalati += 1
            scrivi(righe, f"{it['nome']}  <->  {en['nome']}", diff, per_tipo, it['_testo'], en['testo'])
    print(f'  mostri con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# ---------------------------------------------------------------- oggetti magici

def oggetti_inglesi(testo):
    tipi, rarita = '|'.join(TIPI_OGGETTO), 'Very Rare|Uncommon|Common|Rare|Legendary|Artifact|Rarity Varies'
    coda = r'(' + rarita + r')\b((?:[^\n]|\n(?=[a-z(])){0,80}))\n'
    # la riga del tipo sta su una riga, oppure va a capo dentro la parentesi o subito dopo
    su_una_riga = re.compile(r'\n([^\n]{2,60})\n((' + tipi + r')\b[^\n]*?, ' + coda)
    a_capo = re.compile(r'\n([^\n]{2,60})\n((' + tipi + r') \((?:[^\n)]*\n[^\n)]*\), |[^\n)]*\),\n)' + coda)
    trovati = sorted(list(su_una_riga.finditer(testo)) + list(a_capo.finditer(testo)), key=lambda m: m.start())
    out = []
    for n, m in enumerate(trovati):
        fine = trovati[n + 1].start() if n + 1 < len(trovati) else min(len(testo), m.end() + 5000)
        blocco = corpo(testo[m.end():fine])
        out.append({'nome': m.group(1).strip(), 'tipo-oggetto': TIPI_OGGETTO[m.group(3)], 'rarita': RARITA[m.group(4)],
                    'sintonia': 'Requires' in m.group(2), 'testo': blocco, 'firma': firma(blocco, True)})
    return out


def confronta_oggetti(estratto, testo_en, righe):
    italiani = [e for e in estratto if e.get('tipo') == 'oggetti' and e.get('rarità')]
    inglesi = oggetti_inglesi(testo_en)
    for it in italiani:
        # gli effetti ripetono la descrizione, tranne quelli che nel PDF seguono una tabella
        descrizione = str(it.get('descrizione') or '')
        dopo = [f"{ef.get('nome') or ''}. {ef.get('testo')}" for ef in it.get('effetti') or [] if ef.get('testo') and ef['testo'][:60] not in descrizione]
        it['_testo'] = C.pulito(valori({k: v for k, v in it.items() if k in ('descrizione', 'tabella', 'tabella-varianti')}) + ' ' + ' '.join(dopo))
        it['_firma'] = firma(it['_testo'], False)

    def punteggio(it, en):
        punti = somiglianza(it['_firma'], en['firma'])
        punti += 2 if str(it.get('tipo-oggetto') or '').lower().startswith(en['tipo-oggetto'].lower()) else 0
        punti += 2 if str(it.get('rarità') or '').lower()[:-1] == en['rarita'] else 0
        punti += 2 if bool(it.get('richiede-sintonia')) == en['sintonia'] else 0
        return punti

    coppie, senza_it, senza_en = abbina(italiani, inglesi, punteggio)
    print(f'oggetti magici: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinati {len(coppie)} | senza abbinamento: italiani {[e["nome"] for e in senza_it][:12]} inglesi {[e["nome"] for e in senza_en][:12]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, punti in sorted(coppie, key=lambda c: c[0]['nome']):
        diff = []
        if not str(it.get('tipo-oggetto') or '').lower().startswith(en['tipo-oggetto'].lower()):
            diff.append(('tipo di oggetto', it.get('tipo-oggetto'), en['tipo-oggetto']))
        if str(it.get('rarità') or '').lower()[:-1] != en['rarita']:
            diff.append(('rarità', it.get('rarità'), en['rarita']))
        if bool(it.get('richiede-sintonia')) != en['sintonia']:
            diff.append(('sintonia', bool(it.get('richiede-sintonia')), en['sintonia']))
        diff += differenze(it['_firma'], en['firma'])
        if diff:
            segnalati += 1
            scrivi(righe, f"{it['nome']}  <->  {en['nome']}  (somiglianza {punti:.1f})", diff, per_tipo, it['_testo'], en['testo'])
    print(f'  oggetti magici con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# ---------------------------------------------------------------- privilegi di classe e di sottoclasse

def privilegi_inglesi(testo):
    """I privilegi "Level N: Nome", con la classe della sezione in cui stanno."""
    sezioni = [(m.start(), CLASSI[m.group(1)]) for m in re.finditer(r'\nCore (' + '|'.join(CLASSI) + r') Traits\n', testo)]
    confine = re.compile(r'\nLevel (\d+): ([^\n]+)\n|\n(?:' + '|'.join(CLASSI) + r') Subclass:|\n(?:' + '|'.join(CLASSI) + r') Spell List\n|\nCore (?:' + '|'.join(CLASSI) + r') Traits\n')
    confini = list(confine.finditer(testo))
    out = []
    for n, m in enumerate(confini):
        if not m.group(1):
            continue
        classe = next((c for inizio, c in reversed(sezioni) if inizio < m.start()), None)
        if classe is None:
            continue
        fine = confini[n + 1].start() if n + 1 < len(confini) else m.end() + 3000
        blocco = corpo(testo[m.end():min(fine, m.end() + 9000)])
        out.append({'nome': m.group(2).strip(), 'classe': classe, 'livello': int(m.group(1)), 'testo': blocco, 'firma': firma(blocco, True)})
    return out


def confronta_privilegi(estratto, testo_en, righe):
    italiani = []
    for e in estratto:
        if e.get('tipo') not in ('classi', 'sottoclassi'):
            continue
        classe = (e.get('classe') or e.get('nome')).lower()
        for p in e.get('privilegi') or []:
            t = C.pulito(valori({k: v for k, v in p.items() if k not in ('nome', 'livello')}))
            italiani.append({'nome': f"{e['nome']}: {p.get('nome')}", 'classe': classe, 'livello': int(p.get('livello') or 0), '_testo': t, '_firma': firma(t, False)})
    inglesi = privilegi_inglesi(testo_en)

    def punteggio(it, en):
        if it['classe'] != en['classe'] or it['livello'] != en['livello']:
            return None
        return somiglianza(it['_firma'], en['firma'])

    coppie, senza_it, senza_en = abbina(italiani, inglesi, punteggio)
    print(f'privilegi: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinati {len(coppie)} | senza abbinamento: italiani {[e["nome"] for e in senza_it][:12]} inglesi {[(e["classe"], e["livello"], e["nome"]) for e in senza_en][:12]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, punti in sorted(coppie, key=lambda c: (c[0]['classe'], c[0]['livello'], c[0]['nome'])):
        diff = differenze(it['_firma'], en['firma'])
        if diff:
            segnalati += 1
            scrivi(righe, f"{it['nome']} ({it['livello']}º)  <->  {en['nome']}  (somiglianza {punti:.1f})", diff, per_tipo, it['_testo'], en['testo'])
    print(f'  privilegi con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# ---------------------------------------------------------------- talenti, specie, condizioni

def confronta_talenti(estratto, testo_en, righe):
    italiani = [e for e in estratto if e.get('tipo') == 'talenti']
    intestazione = re.compile(r'\n([^\n.]{2,50})\n(' + '|'.join(CATEGORIE_TALENTI) + r') Feat\b[^\n]*\n')
    trovati = list(intestazione.finditer(testo_en))
    inglesi = []
    for n, m in enumerate(trovati):
        fine = min(trovati[n + 1].start() if n + 1 < len(trovati) else len(testo_en), m.end() + 2500)
        blocco = corpo(testo_en[m.end():fine])
        inglesi.append({'nome': m.group(1).strip(), 'categoria': CATEGORIE_TALENTI[m.group(2)], 'testo': blocco, 'firma': firma(blocco, True)})
    for it in italiani:
        it['_testo'] = C.pulito(valori({k: v for k, v in it.items() if k not in ('nome', 'categoria')}))
        it['_firma'] = firma(it['_testo'], False)
    coppie, senza_it, senza_en = abbina(italiani, inglesi, lambda it, en: somiglianza(it['_firma'], en['firma']) if it.get('categoria') == en['categoria'] else None)
    print(f'talenti: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinati {len(coppie)} | senza abbinamento: italiani {[e["nome"] for e in senza_it]} inglesi {[e["nome"] for e in senza_en]}')
    per_tipo = collections.Counter()
    for it, en, punti in coppie:
        # i talenti sono pochi: si scrivono tutti, con o senza differenze
        scrivi(righe, f"{it['nome']}  <->  {en['nome']}", differenze(it['_firma'], en['firma']), per_tipo, it['_testo'], en['testo'], sempre=True)


def confronta_specie(estratto, testo_en, righe):
    italiani = {e['nome']: e for e in estratto if e.get('tipo') == 'specie'}
    trovati = list(re.finditer(r'\n(' + '|'.join(SPECIE) + r')\nCreature Type: ', testo_en))
    print(f'specie: {len(italiani)} in italiano, {len(trovati)} in inglese')
    per_tipo = collections.Counter()
    for n, m in enumerate(trovati):
        fine = min(trovati[n + 1].start() if n + 1 < len(trovati) else len(testo_en), m.end() + 6000)
        blocco = corpo(testo_en[m.end() - len('Creature Type: '):fine])
        it = italiani[SPECIE[m.group(1)]]
        t = C.pulito(valori(it))
        scrivi(righe, f"{it['nome']}  <->  {m.group(1)}", differenze(firma(t, False), firma(blocco, True)), per_tipo, t, blocco, sempre=True)


def confronta_condizioni(estratto, testo_en, righe):
    italiani = {e['nome']: e for e in estratto if e.get('tipo') == 'condizioni'}
    trovati = list(re.finditer(r'\n(' + '|'.join(CONDIZIONI_NOMI) + r') \[Condition\]\n', testo_en))
    print(f'condizioni: {len(italiani)} in italiano, {len(trovati)} in inglese')
    per_tipo = collections.Counter()
    for m in trovati:
        # la voce del glossario finisce al titolo della voce successiva: una riga breve senza punto
        resto = testo_en[m.end():m.end() + 3500]
        fine = re.search(r'\n[A-Z][A-Za-z\' /-]{2,40}(?: \[[A-Za-z ]+\])?\n(?=[A-Z])', resto)
        # la tabella dell'indebolimento e le voci con un elenco hanno righe brevi: si tiene il testo fino al titolo
        blocco = corpo(resto[:fine.start()] if fine else resto)
        it = italiani[CONDIZIONI_NOMI[m.group(1)]]
        t = C.pulito(valori(it))
        scrivi(righe, f"{it['nome']}  <->  {m.group(1)}", differenze(firma(t, False), firma(blocco, True)), per_tipo, t, blocco, sempre=True)


# ---------------------------------------------------------------- esito 73: le sezioni che il confronto non copriva
#
# Equipaggiamento non magico, background, opzioni di Metamagia e Suppliche
# occulte, lingue, glossario delle regole. Le tabelle dell'equipaggiamento si
# confrontano sui numeri (costo, peso, danni, gittata, CA...) con le unità
# convertite come fa l'SRD italiano: 1 libbra = 0,5 kg, 1 piede = 0,3 m,
# 1 miglio orario = 1,5 km/h; i nomi non si traducono, le voci si abbinano sui
# numeri e sul testo.

MONETE = {'mr': 'CP', 'ma': 'SP', 'me': 'EP', 'mo': 'GP', 'mp': 'PP'}
MAESTRIE = {'Cleave': 'Doppio fendente', 'Graze': 'Colpo di striscio', 'Nick': 'Graffio', 'Push': 'Spinta', 'Sap': 'Fiaccare',
            'Slow': 'Lentezza', 'Topple': 'Rovesciamento', 'Vex': 'Vessazione'}
PROPRIETA_ARMI = {'Ammunition': 'munizioni', 'Finesse': 'accurata', 'Heavy': 'pesante', 'Light': 'leggera', 'Loading': 'ricarica',
                  'Reach': 'portata', 'Thrown': 'lancio', 'Two-Handed': 'due mani', 'Versatile': 'versatile'}
LINGUE = {'Common': 'Comune', 'Common Sign Language': 'Lingua dei segni comune', 'Draconic': 'Draconico', 'Dwarvish': 'Nanico',
          'Elvish': 'Elfico', 'Giant': 'Gigante', 'Gnomish': 'Gnomesco', 'Goblin': 'Goblin', 'Halfling': 'Halfling', 'Orc': 'Orchesco',
          'Abyssal': 'Abissale', 'Celestial': 'Celestiale', 'Deep Speech': 'Gergo delle profondità', 'Druidic': 'Druidico',
          'Infernal': 'Infernale', 'Primordial': 'Primordiale', 'Sylvan': 'Silvano', "Thieves' Cant": 'Gergo ladresco',
          'Undercommon': 'Sottocomune'}
BACKGROUND = {'Acolyte': 'Accolito', 'Criminal': 'Criminale', 'Sage': 'Sapiente', 'Soldier': 'Soldato'}
ABILITA = {en: it for en, it in PAROLE.items() if en in ('Perception', 'Stealth', 'Athletics', 'Acrobatics', 'Arcana', 'Deception', 'Insight',
                                                         'Intimidation', 'Investigation', 'Medicine', 'Nature', 'Persuasion', 'Religion',
                                                         'Survival', 'History', 'Performance')}
ABILITA['Sleight of Hand'] = 'rapidità di mano'
ABILITA['Animal Handling'] = 'addestrare animali'


def numero(s):
    """'1,5' '1.000' '1/2' '½' '2½' → float."""
    s = s.strip().replace('½', '.5').replace('¼', '.25')
    if '/' in s:
        a, b = s.split('/')
        return float(a) / float(b)
    if re.fullmatch(r'\d{1,3}(\.\d{3})+', s):          # migliaia all'italiana
        s = s.replace('.', '')
    s = s.replace(',', '.') if re.fullmatch(r'\d+,\d+', s) else s.replace(',', '')
    if s.startswith('.'):
        s = '0' + s
    return float(s)


def costo_it(s):
    m = re.search(r'([\d.,]+) (mr|ma|me|mo|mp)\b', str(s or ''))
    return f'{numero(m.group(1)):g} {MONETE[m.group(2)]}' if m else ''


def costo_en(s):
    m = re.search(r'([\d,]+) (CP|SP|EP|GP|PP)\b', s or '')
    return f'{numero(m.group(1).replace(",", "")):g} {m.group(2)}' if m else ''


def libbre_it(s):
    """Un peso o una capacità in kg dell'SRD italiano, in libbre (×2)."""
    m = re.search(r'([\d.,/]+) kg', str(s or ''))
    return numero(m.group(1)) * 2 if m else None


def libbre_en(s):
    m = re.search(r'([\d.,/½]+) lb', s or '')
    return numero(m.group(1).replace(',', '')) if m else None


def regione(testo, inizio, fine, da=0):
    i = testo.index(inizio, da)
    return testo[i:testo.index(fine, i + len(inizio))]


def scrivi_diff(righe, titolo, diff, per_tipo, testo_it='', testo_en=''):
    if diff:
        scrivi(righe, titolo, diff, per_tipo, testo_it, testo_en)
    return bool(diff)


# --- armi

def armi_inglesi(testo):
    blocco = regione(testo, '\nWeapons\nName\nDamage\nProperties\nMastery\nWeight\nCost\n', '\nArmor\n')
    righe = [r.strip() for r in blocco.split('\n') if r.strip()]
    out, i = [], 0
    while i < len(righe) - 2:
        if re.fullmatch(r'(\d+d\d+|1) [A-Z][a-z]+', righe[i + 1]) and not righe[i].endswith('Weapons'):
            nome, danno, j, prop = righe[i], righe[i + 1], i + 2, []
            while j < len(righe) and righe[j] not in MAESTRIE:
                prop.append(righe[j])
                j += 1
            if j + 2 < len(righe) + 1:
                out.append({'nome': nome, 'danno': danno, 'proprietà': ' '.join(prop), 'maestria': righe[j],
                            'peso': libbre_en(righe[j + 1]), 'costo': costo_en(righe[j + 2])})
            i = j + 3
        else:
            i += 1
    return out


def scheda_arma_en(a):
    dado, tipo = a['danno'].split(' ', 1)
    gittata = re.search(r'Range (\d+)/(\d+)', a['proprietà'])
    return {'dado': dado, 'tipo': DANNI.get(tipo, tipo), 'proprietà': sorted(it for en, it in PROPRIETA_ARMI.items() if re.search(r'\b' + en + r'\b', a['proprietà'])),
            'gittata': (round(int(gittata.group(1)) * 0.3, 1), round(int(gittata.group(2)) * 0.3, 1)) if gittata else None,
            'versatile': (re.search(r'Versatile \((\d+d\d+)\)', a['proprietà']) or [None, None])[1],
            'peso': a['peso'], 'costo': a['costo']}


def scheda_arma_it(a):
    dado, _, tipo = str(a.get('danni') or '').partition(' ')
    prop = str(a.get('proprietà') or '').lower()
    gittata = re.search(r'gittata ([\d,]+)/([\d,]+)', prop)
    return {'dado': dado, 'tipo': next((r for r in DANNI.values() if tipo.lower().startswith(r)), tipo),
            'proprietà': sorted(it for it in PROPRIETA_ARMI.values() if re.search(r'\b' + it, prop)),
            'gittata': (numero(gittata.group(1)), numero(gittata.group(2))) if gittata else None,
            'versatile': (re.search(r'versatile \((\d+d\d+)\)', prop) or [None, None])[1],
            'peso': libbre_it(a.get('peso')), 'costo': costo_it(a.get('costo'))}


def confronta_armi(estratto, testo_en, righe):
    italiani = [e for e in estratto if e.get('tipo') == 'oggetti' and e.get('tipo-oggetto') == 'Arma' and not e.get('rarità')]
    inglesi = armi_inglesi(testo_en)
    for it in italiani:
        it['_s'] = scheda_arma_it(it)
    for en in inglesi:
        en['_s'] = scheda_arma_en(en)

    def punteggio(it, en):
        a, b = it['_s'], en['_s']
        return sum(a[k] == b[k] for k in a) + (3 if a['dado'] == b['dado'] and a['tipo'] == b['tipo'] else 0) + (MAESTRIE[en['maestria']] == it.get('maestria'))

    coppie, senza_it, senza_en = abbina(italiani, inglesi, punteggio)
    print(f'armi: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinate {len(coppie)} | senza abbinamento: {[e["nome"] for e in senza_it]} {[e["nome"] for e in senza_en]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, _ in sorted(coppie, key=lambda c: c[0]['nome']):
        diff = [(k, it['_s'][k], en['_s'][k]) for k in it['_s'] if it['_s'][k] != en['_s'][k]]
        if MAESTRIE[en['maestria']] != it.get('maestria'):
            diff.append(('maestria', it.get('maestria'), en['maestria']))
        segnalati += scrivi_diff(righe, f"{it['nome']}  <->  {en['nome']}", diff, per_tipo, json.dumps({k: it.get(k) for k in ('danni', 'proprietà', 'maestria', 'peso', 'costo')}, ensure_ascii=False), json.dumps({k: en[k] for k in ('danno', 'proprietà', 'maestria', 'peso', 'costo')}))
    print(f'  armi con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# --- armature

def armature_inglesi(testo):
    blocco = regione(testo, '\nArmor\nArmor Class (AC)\nStrength\nStealth\nWeight\nCost\n', '\nTools\n')
    righe = [r.strip() for r in blocco.split('\n') if r.strip()]
    out = []
    for i in range(len(righe) - 5):
        if re.fullmatch(r'\d+( \+ Dex modifier( \(max 2\))?)?|\+2', righe[i + 1]) and re.search(r'GP$', righe[i + 5]):
            out.append({'nome': righe[i], 'ca': righe[i + 1], 'forza': righe[i + 2], 'furtività': righe[i + 3],
                        'peso': libbre_en(righe[i + 4]), 'costo': costo_en(righe[i + 5])})
    return out


def scheda_armatura_en(a):
    ca = re.findall(r'\d+', a['ca'])
    return {'ca': ca[0] if ca else '', 'des': 'Dex' in a['ca'], 'max': 'max 2' in a['ca'], 'forza': ''.join(re.findall(r'\d+', a['forza'])),
            'svantaggio': a['furtività'] == 'Disadvantage', 'peso': a['peso'], 'costo': a['costo']}


def scheda_armatura_it(a):
    ca = str(a.get('classe-armatura') or '')
    return {'ca': (re.findall(r'\d+', ca) or [''])[0], 'des': 'Des' in ca, 'max': 'max 2' in ca, 'forza': ''.join(re.findall(r'\d+', str(a.get('forza-richiesta') or ''))),
            'svantaggio': str(a.get('furtività') or '').lower().startswith('svantaggio'), 'peso': libbre_it(a.get('peso')), 'costo': costo_it(a.get('costo'))}


def confronta_armature(estratto, testo_en, righe):
    italiani = [e for e in estratto if e.get('tipo') == 'oggetti' and e.get('tipo-oggetto') == 'Armatura (non magica)']
    inglesi = armature_inglesi(testo_en)
    for it in italiani:
        it['_s'] = scheda_armatura_it(it)
    for en in inglesi:
        en['_s'] = scheda_armatura_en(en)
    coppie, senza_it, senza_en = abbina(italiani, inglesi, lambda it, en: sum(it['_s'][k] == en['_s'][k] for k in it['_s']))
    print(f'armature: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinate {len(coppie)} | senza abbinamento: {[e["nome"] for e in senza_it]} {[e["nome"] for e in senza_en]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, _ in sorted(coppie, key=lambda c: c[0]['nome']):
        diff = [(k, it['_s'][k], en['_s'][k]) for k in it['_s'] if it['_s'][k] != en['_s'][k]]
        segnalati += scrivi_diff(righe, f"{it['nome']}  <->  {en['nome']}", diff, per_tipo)
    print(f'  armature con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# --- equipaggiamento d'avventura e strumenti: voci "Nome (costo)" con il testo

def voci_con_costo(blocco):
    """Le voci "Nome (25 GP)" seguite dal loro testo."""
    trovati = list(re.finditer(r'\n([A-Z][^\n()]{1,45}) \(((?:[\d,]+ (?:CP|SP|EP|GP|PP))|Varies)\)\n', blocco))
    out = []
    for n, m in enumerate(trovati):
        fine = trovati[n + 1].start() if n + 1 < len(trovati) else min(len(blocco), m.end() + 1500)
        out.append({'nome': m.group(1).strip(), 'costo': costo_en(m.group(2)), 'testo': corpo(blocco[m.end():fine])})
    return out


def pesi_da_tabella(blocco):
    """Dalle tabelle "Item | Weight | Cost": nome → (peso, costo)."""
    righe = [r.strip() for r in blocco.split('\n') if r.strip()]
    out = {}
    for i in range(len(righe) - 2):
        if re.fullmatch(r'[\d.,/½]+ lb\.|—|Varies', righe[i + 1]) and re.fullmatch(r'[\d,]+ (CP|SP|EP|GP|PP)|Varies', righe[i + 2]):
            out.setdefault(righe[i], (libbre_en(righe[i + 1]), costo_en(righe[i + 2])))
    return out


def confronta_equipaggiamento(estratto, testo_en, righe):
    blocco = regione(testo_en, '\nAdventuring Gear\nThe Adventuring Gear table', '\nMounts and Vehicles\n')
    inglesi, pesi = voci_con_costo(blocco), pesi_da_tabella(blocco)
    for en in inglesi:
        en['peso'] = pesi.get(en['nome'], (None, ''))[0]
        en['firma'] = firma(en['testo'], True)
    italiani = [e for e in estratto if e.get('tipo') == 'oggetti' and e.get('tipo-oggetto') in ("Equipaggiamento d'avventura", 'Pozione') and not e.get('rarità')]
    for it in italiani:
        it['_testo'] = C.pulito(str(it.get('descrizione') or ''))
        it['_firma'] = firma(it['_testo'], False)
        it['_costo'], it['_peso'] = costo_it(it.get('costo')), libbre_it(it.get('peso'))

    def punteggio(it, en):
        return somiglianza(it['_firma'], en['firma']) + 6 * (it['_costo'] == en['costo']) + 3 * (it['_peso'] == en['peso'])

    coppie, senza_it, senza_en = abbina(italiani, inglesi, punteggio)
    print(f"equipaggiamento d'avventura: {len(italiani)} in italiano, {len(inglesi)} voci in inglese ({len(pesi)} righe di tabella) | abbinati {len(coppie)} | senza abbinamento: italiani {[e['nome'] for e in senza_it]} inglesi {[e['nome'] for e in senza_en]}")
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, punti in sorted(coppie, key=lambda c: c[0]['nome']):
        diff = []
        if it['_costo'] != en['costo']:
            diff.append(('costo', it.get('costo'), en['costo']))
        if en['peso'] is not None and it['_peso'] != en['peso']:
            diff.append(('peso (libbre)', it.get('peso'), en['peso']))
        diff += differenze(it['_firma'], en['firma'])
        segnalati += scrivi_diff(righe, f"{it['nome']}  <->  {en['nome']}  (somiglianza {punti:.1f})", diff, per_tipo, it['_testo'], en['testo'])
    print(f"  voci con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}")


def confronta_strumenti(estratto, testo_en, righe):
    blocco = regione(testo_en, "\nArtisan's Tools\nArtisan's Tools are", '\nAdventuring Gear\n')
    inglesi = voci_con_costo(blocco)
    for en in inglesi:
        t = en['testo']
        en['caratteristica'] = (re.search(r'Ability: (\w+)', t) or [None, ''])[1]
        en['peso'] = libbre_en((re.search(r'Weight: ([^ ]+ lb)', t) or [None, ''])[1])
        en['cd'] = sorted(int(x) for x in re.findall(r'DC (\d+)', t))
        craft = re.search(r'Craft: (.*?)(?: Variants:|$)', t)
        en['creazione'] = len([x for x in re.split(r',| and ', craft.group(1)) if x.strip()]) if craft else 0
    italiani = [e for e in estratto if e.get('tipo') == 'oggetti' and e.get('tipo-oggetto') == 'Strumento']
    for it in italiani:
        car = str(it.get('caratteristica') or '').lower()
        it['_s'] = {'costo': costo_it(it.get('costo')), 'caratteristica': next((en for en, i in C.CARATTERISTICHE.items() if i.lower() == car), car),
                    'peso': libbre_it(it.get('peso')), 'cd': sorted(int(x) for x in re.findall(r'CD (\d+)', str(it.get('utilizzo') or ''))),
                    'creazione': len([x for x in re.split(r',| e ', str(it.get('creazione') or '')) if x.strip()])}

    def scheda_en(en):
        return {'costo': en['costo'], 'caratteristica': en['caratteristica'], 'peso': en['peso'], 'cd': en['cd'], 'creazione': en['creazione']}

    coppie, senza_it, senza_en = abbina(italiani, inglesi, lambda it, en: sum(it['_s'][k] == scheda_en(en)[k] for k in it['_s']))
    print(f'strumenti: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinati {len(coppie)} | senza abbinamento: {[e["nome"] for e in senza_it]} {[e["nome"] for e in senza_en]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, _ in sorted(coppie, key=lambda c: c[0]['nome']):
        s = scheda_en(en)
        diff = [(k, it['_s'][k], s[k]) for k in s if it['_s'][k] != s[k]]
        segnalati += scrivi_diff(righe, f"{it['nome']}  <->  {en['nome']}", diff, per_tipo, json.dumps({k: it.get(k) for k in ('costo', 'caratteristica', 'peso', 'utilizzo', 'creazione')}, ensure_ascii=False), en['testo'])
    print(f'  strumenti con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# --- cavalcature, veicoli, imbarcazioni, vitto e alloggio, servizi: righe di tabella confrontate sui numeri

def righe_di_tabella(blocco):
    """Ogni riga: un nome seguito dai suoi valori (numeri, "—", costi)."""
    valore = re.compile(r'(?:[\d.,/½]+(?: (?:lb\.|mph|CP|SP|EP|GP|PP)(?: per day)?)?|—|Free)')
    righe = [r.strip() for r in blocco.split('\n') if r.strip()]
    out, nome, valori, gruppo = [], None, [], None
    for r in righe:
        if valore.fullmatch(r):
            valori.append(r)
            continue
        if nome and valori:
            out.append({'nome': nome, 'gruppo': gruppo, 'valori': valori})
        elif nome and not valori:
            gruppo = nome            # "Saddle" → "Exotic", "Military"...
        nome, valori = r, []
    if nome and valori:
        out.append({'nome': nome, 'gruppo': gruppo, 'valori': valori})
    return out


def numeri_en(valori):
    out = collections.Counter()
    for v in valori:
        if v == '—':
            continue
        c = costo_en(v)
        if c:
            out[c] += 1
        elif v.endswith('lb.'):
            out[f'{libbre_en(v):g} lb'] += 1
        elif v.endswith('mph'):
            out[f'{numero(v.split()[0]):g} mph'] += 1
        else:
            out[f'{numero(v):g}'] += 1
    return out


def numeri_it(e):
    out = collections.Counter()
    for k, v in e.items():
        if k in ('tipo', 'nome', 'tipo-oggetto', 'documentazione-di-riferimento', 'pagina', 'descrizione') or v in (None, '', '—'):
            continue
        v = str(v)
        if costo_it(v):
            out[costo_it(v)] += 1
        elif 'kg' in v:
            out[f'{libbre_it(v):g} lb'] += 1
        elif 'km/h' in v:
            out[f'{numero(v.split()[0]) / 1.5:g} mph'] += 1
        elif re.fullmatch(r'[\d.,/½]+', v):
            out[f'{numero(v):g}'] += 1
    return out


def confronta_tabelle_equipaggiamento(estratto, testo_en, righe):
    blocco = regione(testo_en, '\nMounts and Other Animals\nItem\nCarrying Capacity\nCost\n', '\nHirelings\n')
    blocco += regione(testo_en, '\nFood, Drink, and Lodging\nItem\nCost\n', '\nAirborne and Waterborne Vehicles\n')
    blocco += '\n' + regione(testo_en, '\nHirelings\n', '\nSpellcasting\n')
    inglesi = righe_di_tabella(blocco)
    # le munizioni hanno una cella di testo (il contenitore) in mezzo ai numeri
    for m in re.finditer(r'\n(Arrows|Bolts|Bullets, Firearm|Bullets, Sling|Needles)\n(\d+)\n(\w+)\n([^\n]+ lb\.)\n([^\n]+)(?=\n)', testo_en):
        inglesi.append({'nome': m.group(1), 'gruppo': 'Ammunition (' + m.group(3) + ')', 'valori': [m.group(2), m.group(4), m.group(5)]})
    for en in inglesi:
        en['numeri'] = numeri_en(en['valori'])
    tipi = ('Cavalcatura', 'veicolo', 'Veicolo aereo o imbarcazione', 'Vitto e alloggio', 'Servizio', 'Munizioni')
    italiani = [e for e in estratto if e.get('tipo') == 'oggetti' and e.get('tipo-oggetto') in tipi]
    for it in italiani:
        it['_numeri'] = numeri_it(it)

    def punteggio(it, en):
        comuni = sum((it['_numeri'] & en['numeri']).values())
        return comuni if comuni else None

    coppie, senza_it, senza_en = abbina(italiani, inglesi, punteggio)
    print(f'cavalcature, veicoli, vitto, servizi, munizioni: {len(italiani)} in italiano, {len(inglesi)} righe in inglese | abbinati {len(coppie)} | senza abbinamento: italiani {[e["nome"] for e in senza_it]} inglesi {[(e["gruppo"], e["nome"]) for e in senza_en][:30]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, _ in sorted(coppie, key=lambda c: (c[0]['tipo-oggetto'], c[0]['nome'])):
        if it['_numeri'] != en['numeri']:
            segnalati += scrivi_diff(righe, f"{it['nome']} ({it['tipo-oggetto']})  <->  {en['gruppo'] + ' ' if en['gruppo'] else ''}{en['nome']}",
                                     [('numeri', dict(it['_numeri'] - en['numeri']), dict(en['numeri'] - it['_numeri']))], per_tipo,
                                     json.dumps({k: v for k, v in it.items() if not k.startswith('_') and k not in ('tipo', 'documentazione-di-riferimento')}, ensure_ascii=False), ' | '.join(en['valori']))
    print(f'  righe con almeno una differenza: {segnalati} su {len(coppie)}')


# --- background

def confronta_background(estratto, testo_en, righe):
    italiani = {e['nome']: e for e in estratto if e.get('tipo') == 'background'}
    blocco = regione(testo_en, '\nBackground Descriptions\n', '\nCharacter Species\n')
    trovati = list(re.finditer(r'\n(' + '|'.join(BACKGROUND) + r')\nAbility Scores: ', blocco))
    print(f'background: {len(italiani)} in italiano, {len(trovati)} in inglese')
    per_tipo = collections.Counter()
    for n, m in enumerate(trovati):
        en = corpo(blocco[m.end() - len('Ability Scores: '):trovati[n + 1].start() if n + 1 < len(trovati) else len(blocco)])
        it = italiani[BACKGROUND[m.group(1)]]
        t = C.pulito(valori({k: v for k, v in it.items() if k != 'nome'}))
        diff = []
        car_en = sorted(C.CARATTERISTICHE[c].lower() for c in re.findall(r'(' + '|'.join(C.CARATTERISTICHE) + r')', en.split('Feat:')[0]))
        car_it = sorted(c.strip().lower() for c in str(it.get('punteggi-caratteristica') or '').split(','))
        if car_en != car_it:
            diff.append(('caratteristiche', car_it, car_en))
        ab_en = sorted(ABILITA[a] for a in ABILITA if a in en.split('Skill Proficiencies:')[1].split('Tool')[0])
        ab_it = sorted(ABILITA[a] for a in ABILITA if re.search(ABILITA[a], str(it.get('competenze-abilità') or '').lower()))
        if ab_en != ab_it:
            diff.append(('abilità', ab_it, ab_en))
        diff += differenze(firma(t, False), firma(en, True))
        scrivi(righe, f"{it['nome']}  <->  {m.group(1)}", diff, per_tipo, t, en, sempre=True)


# --- opzioni di Metamagia e Suppliche occulte

def opzioni_inglesi(testo, inizio, fine, primo):
    """Le voci di una sezione di opzioni: titoli brevi in maiuscolo, a partire dal primo noto."""
    blocco = regione(testo, inizio, fine)
    blocco = blocco[blocco.index('\n' + primo + '\n'):]
    righe = blocco.split('\n')
    titolo = re.compile(r"[A-Z][A-Za-z'-]*(?: (?:of|the|and|to|with|a|an|on|in|[A-Z][A-Za-z'-]*))*")
    voci, corrente = [], None
    for k, r in enumerate(righe):
        r = r.strip()
        succ = righe[k + 1].strip() if k + 1 < len(righe) else ''
        prec = righe[k - 1].strip() if k else ''
        nuovo = titolo.fullmatch(r) and len(r) <= 40 and (not prec or prec[-1:] in '.)”"' or k == 1) and succ[:1].isupper()
        if nuovo or (k == 1 and r):
            corrente = {'nome': r, 'righe': []}
            voci.append(corrente)
        elif corrente is not None:
            corrente['righe'].append(r)
    for v in voci:
        v['testo'] = corpo('\n'.join(v['righe']))
        v['firma'] = firma(v['testo'], True)
    return voci


def confronta_opzioni(estratto, testo_en, righe):
    sezioni = (('Stregone', 'Metamagia', '\nMetamagic Options\n', '\nSorcerer Spell List\n', 'Careful Spell'),
               ('Warlock', 'Suppliche occulte', '\nEldritch Invocation Options\n', '\nWarlock Spell List\n', 'Agonizing Blast'))
    for classe, nome, inizio, fine, primo in sezioni:
        e = next(e for e in estratto if e.get('tipo') == 'classi' and e['nome'] == classe)
        opz = e.get('opzioni') or {}
        voci = opz.get('voci') if isinstance(opz, dict) else [v for o in opz for v in o.get('voci', [])]
        italiani = [{'nome': v['nome'], '_testo': C.pulito(' '.join(str(v.get(k) or '') for k in ('prerequisito', 'testo')))} for v in voci or []]
        for it in italiani:
            it['_firma'] = firma(it['_testo'], False)
        inglesi = opzioni_inglesi(testo_en, inizio, fine, '\n'.join([primo]))
        coppie, senza_it, senza_en = abbina(italiani, inglesi, lambda it, en: somiglianza(it['_firma'], en['firma']))
        print(f'{nome}: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinate {len(coppie)} | senza abbinamento: {[x["nome"] for x in senza_it]} {[x["nome"] for x in senza_en]}')
        per_tipo, segnalati = collections.Counter(), 0
        for it, en, punti in sorted(coppie, key=lambda c: c[0]['nome']):
            segnalati += scrivi_diff(righe, f"{nome}: {it['nome']}  <->  {en['nome']}  (somiglianza {punti:.1f})", differenze(it['_firma'], en['firma']), per_tipo, it['_testo'], en['testo'])
        print(f'  con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


# --- lingue

def confronta_lingue(estratto, testo_en, righe):
    italiani = {e['nome']: e.get('categoria') for e in estratto if e.get('tipo') == 'linguaggi'}
    standard = regione(testo_en, '\nStandard Languages\n1d12\n', '\nRare Languages\n')
    rare = regione(testo_en, '\nRare Languages\nLanguage\nLanguage\n', '\n*Primordial')
    inglesi = {}
    for r in standard.split('\n'):
        if r.strip() in LINGUE:
            inglesi[r.strip()] = 'standard'
    for r in rare.split('\n'):
        r = r.strip().rstrip('*')
        if r in LINGUE:
            inglesi[r] = 'rara'
    sconosciute = [r.strip() for r in (standard + rare).split('\n') if re.fullmatch(r"[A-Z][A-Za-z' ]+\*?", r.strip()) and r.strip().rstrip('*') not in LINGUE and r.strip() not in ('Language', 'Standard Languages', 'Rare Languages')]
    print(f'lingue: {len(italiani)} in italiano, {len(inglesi)} in inglese | inglesi senza traduzione nota: {sconosciute}')
    per_tipo = collections.Counter()
    diff = []
    for en, cat in inglesi.items():
        if italiani.get(LINGUE[en]) != cat:
            diff.append((en, italiani.get(LINGUE[en]), cat))
    for it in italiani:
        if it not in {LINGUE[en] for en in inglesi}:
            diff.append((it, italiani[it], 'assente'))
    scrivi(righe, 'lingue', diff, per_tipo, '', '', sempre=False)
    print(f'  differenze: {len(diff)}')


# --- glossario delle regole

def glossario_inglese(testo):
    blocco = regione(testo, '\nRules Definitions\nHere are definitions of various rules.\n', '\nGameplay Toolbox\n')
    righe = blocco.split('\n')[2:]
    titolo = re.compile(r"[A-Z][A-Za-z'’-]*(?:,? (?:of|the|and|a|an|or|to|on|with|[A-Z0-9][A-Za-z'’-]*))*(?: \[[A-Za-z ]+\])?")
    voci, corrente = [], None
    for k, r in enumerate(righe):
        r = r.strip()
        prec = righe[k - 1].strip() if k else '.'
        succ = righe[k + 1].strip() if k + 1 < len(righe) else ''
        if titolo.fullmatch(r) and len(r) <= 45 and (prec[-1:] in '.)”"' or not prec) and (succ[:1].isupper() or succ[:1] in '“"'):
            corrente = {'nome': re.sub(r' \[.*\]$', '', r), 'righe': []}
            voci.append(corrente)
        elif corrente is not None:
            corrente['righe'].append(r)
    for v in voci:
        v['testo'] = corpo('\n'.join(v['righe']))
        v['firma'] = firma(v['testo'], True)
    return voci


def confronta_regole(estratto, testo_en, righe):
    italiani = [e for e in estratto if e.get('tipo') == 'regole']
    for it in italiani:
        it['_testo'] = C.pulito(valori({k: v for k, v in it.items() if k != 'nome'}))
        it['_firma'] = firma(it['_testo'], False)
    # le condizioni del glossario inglese in italiano sono un capitolo a sé (confronta_condizioni)
    inglesi = [en for en in glossario_inglese(testo_en) if en['nome'] not in CONDIZIONI_NOMI]
    coppie, senza_it, senza_en = abbina(italiani, inglesi, lambda it, en: somiglianza(it['_firma'], en['firma']))
    print(f'glossario: {len(italiani)} in italiano, {len(inglesi)} in inglese | abbinate {len(coppie)} | senza abbinamento: italiani {[e["nome"] for e in senza_it]} inglesi {[e["nome"] for e in senza_en][:40]}')
    per_tipo, segnalati = collections.Counter(), 0
    for it, en, punti in sorted(coppie, key=lambda c: c[0]['nome']):
        segnalati += scrivi_diff(righe, f"{it['nome']}  <->  {en['nome']}  (somiglianza {punti:.1f})", differenze(it['_firma'], en['firma']), per_tipo, it['_testo'], en['testo'])
    print(f'  voci con almeno una differenza: {segnalati} su {len(coppie)} | per tipo: {dict(per_tipo)}')


def scrivi(righe, titolo, diff, per_tipo, testo_it, testo_en, sempre=False):
    righe.append(f'\n{titolo}')
    for cosa, solo_it, solo_en in diff:
        per_tipo[cosa] += 1
        righe.append(f'    {cosa}: solo in italiano {solo_it} | solo in inglese {solo_en}')
    if CON_TESTI or sempre:
        righe.append(f'    IT: {testo_it}')
        righe.append(f'    EN: {testo_en}')


def main():
    estratto = json.load(open(ESTRATTO, encoding='utf-8'))['entita']
    testo_en = testo_inglese(PDF_EN)
    righe = []
    for titolo, funzione in (('MOSTRI', confronta_mostri), ('OGGETTI MAGICI', confronta_oggetti), ('PRIVILEGI', confronta_privilegi),
                             ('TALENTI', confronta_talenti), ('SPECIE', confronta_specie), ('CONDIZIONI', confronta_condizioni),
                             ('ARMI', confronta_armi), ('ARMATURE', confronta_armature), ("EQUIPAGGIAMENTO D'AVVENTURA", confronta_equipaggiamento),
                             ('STRUMENTI', confronta_strumenti), ('CAVALCATURE, VEICOLI, VITTO E SERVIZI', confronta_tabelle_equipaggiamento),
                             ('BACKGROUND', confronta_background), ('METAMAGIA E SUPPLICHE OCCULTE', confronta_opzioni),
                             ('LINGUE', confronta_lingue), ('GLOSSARIO DELLE REGOLE', confronta_regole)):
        righe.append(f'\n\n######## {titolo}')
        funzione(estratto, testo_en, righe)
    testo = '\n'.join(righe)
    if USCITA:
        open(USCITA, 'w', encoding='utf-8').write(testo + '\n')
        print('dettaglio in', USCITA)
    else:
        print(testo)


if __name__ == '__main__':
    main()
