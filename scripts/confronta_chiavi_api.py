"""Confronto tra le chiavi JSON delle risposte di dettaglio e le proprietà dello swagger.

Il validatore delle risposte (log "[swagger-compliance]") ignora le chiavi che
lo swagger non dichiara: sotto una chiave non dichiarata il contenuto non viene
controllato e le violazioni restano a zero. Questo script legge il dettaglio
di tutte le voci di ogni dominio e riporta:
  - le chiavi restituite ma non dichiarate nello schema della risposta;
  - le proprietà dichiarate ma mai valorizzate in nessuna risposta, confrontate
    con l'elenco che lo swagger dichiara (estensione x-non-valorizzato-da-srd
    sugli schemi): quelle mai valorizzate e non annotate, e quelle annotate
    che invece hanno un valore.

Uso (server avviato, client OAuth2 con scope di lettura):
    set CLIENT_ID=...          (PowerShell: $env:CLIENT_ID = "...")
    set CLIENT_SECRET=...
    python scripts/confronta_chiavi_api.py http://localhost:8083 [swagger.yaml] [uscita.txt]

Richiede PyYAML. Consuma una chiamata /rest per voce (circa 1.500): usare un
client con quota adeguata, meglio su un database di prova.
Esito registrato in docs/esiti-modello-dati.md."""
import json, os, sys, urllib.error, urllib.parse, urllib.request
from collections import Counter, defaultdict
import yaml
sys.stdout.reconfigure(encoding='utf-8')
RADICE = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
if len(sys.argv) < 2 or not os.environ.get('CLIENT_ID') or not os.environ.get('CLIENT_SECRET'):
    sys.exit(__doc__)
BASE = sys.argv[1].rstrip('/')
SPEC = sys.argv[2] if len(sys.argv) > 2 else os.path.join(RADICE, 'internal', 'middleware', 'Dnd_swagger_v1.yaml')
OUT = sys.argv[3] if len(sys.argv) > 3 else 'confronto_chiavi.txt'
spec = yaml.safe_load(open(SPEC, encoding='utf-8'))
req = urllib.request.Request(BASE + '/oauth2/token', data=urllib.parse.urlencode(
    {'grant_type': 'client_credentials', 'client_id': os.environ['CLIENT_ID'],
     'client_secret': os.environ['CLIENT_SECRET']}).encode(),
    headers={'Content-Type': 'application/x-www-form-urlencoded'})
tok = json.load(urllib.request.urlopen(req))['access_token']


def get(p):
    r = urllib.request.Request(BASE + p, headers={'Authorization': 'Bearer ' + tok})
    try:
        with urllib.request.urlopen(r) as resp:
            return resp.status, json.load(resp)
    except urllib.error.HTTPError as e:
        return e.code, None


def ref(s):
    nome = None
    while isinstance(s, dict) and '$ref' in s:
        nome = s['$ref'].split('/')[-1]
        s = spec['components']['schemas'][nome]
    return s, nome


def rami(s, nome=None, visti=None):
    """Tutti i rami oggetto/array a cui uno schema può ridursi (allOf fusi, oneOf/anyOf in alternativa)."""
    s, n = ref(s)
    nome = n or nome
    if not isinstance(s, dict):
        return []
    out = []
    if 'allOf' in s:
        props, add, items, nomi = {}, None, None, [nome] if nome else []
        for parte in s['allOf'] + [{k: v for k, v in s.items() if k != 'allOf'}]:
            for r, rn in rami(parte, None):
                props.update(r.get('properties') or {})
                add = r.get('additionalProperties', add)
                items = r.get('items', items)
                if rn:
                    nomi.append(rn)
        out.append(({'properties': props, 'additionalProperties': add, 'items': items}, '+'.join(dict.fromkeys(nomi)) or None))
        return out
    for chiave in ('oneOf', 'anyOf'):
        if chiave in s:
            for parte in s[chiave]:
                out += rami(parte, None)
            return out
    return [(s, nome)]


non_dichiarate = defaultdict(Counter)     # schema → chiave → occorrenze
esempio = {}
presenti = defaultdict(Counter)           # schema → proprietà → occorrenze
istanze = Counter()
dichiarate = {}


def visita(valore, schema, dove, nome=None):
    alternative = rami(schema, nome)
    if isinstance(valore, list):
        for r, rn in alternative:
            if r.get('items') is not None:
                for v in valore:
                    visita(v, r['items'], dove, None)
                return
        return
    if not isinstance(valore, dict):
        return
    ogg = [(r, rn) for r, rn in alternative if r.get('properties') or isinstance(r.get('additionalProperties'), dict)]
    if not ogg:
        return
    # il ramo con meno chiavi non dichiarate; a parità, quello che ne dichiara di più
    def punteggio(x):
        props = set(x[0].get('properties') or {})
        return (-len(set(valore) - props), len(props & set(valore)))
    r, rn = max(ogg, key=punteggio)
    props = r.get('properties') or {}
    etichetta = rn or '(schema anonimo)'
    istanze[etichetta] += 1
    dichiarate.setdefault(etichetta, set()).update(props)
    extra = r.get('additionalProperties')
    for k, v in valore.items():
        if k in props:
            if v not in (None, '', [], {}):
                presenti[etichetta][k] += 1
            visita(v, props[k], dove)
        elif isinstance(extra, dict):
            visita(v, extra, dove)
        elif extra is True or (not props):
            pass
        else:
            non_dichiarate[etichetta][k] += 1
            esempio.setdefault((etichetta, k), dove)


def schema_risposta(percorso):
    return spec['paths'][percorso]['get']['responses']['200']['content']['application/json']['schema']


def ids(lista_path):
    out, offset = [], 0
    while True:
        st, lista = get(f'{lista_path}?$limit=100&$offset={offset}')
        if st != 200:
            return out
        elenco = next(v for v in lista.values() if isinstance(v, list))
        out += [x['id'] for x in elenco]
        if len(elenco) < 100:
            return out
        offset += 100


DOMINI = [('incantesimi', '/incantesimi/{id-incantesimo}'), ('mostri', '/mostri/{id-mostro}'),
          ('oggetti', '/oggetti/{id-oggetto}'), ('maestrie', '/maestrie/{id-maestria}'),
          ('classi', '/classi/{id-classe}'), ('talenti', '/talenti/{id-talento}'), ('specie', '/specie/{id-specie}'),
          ('background', '/background/{id-background}'), ('regole', '/regole/{id-regola}'),
          ('condizioni', '/condizioni/{id-condizione}'), ('linguaggi', '/linguaggi/{id-linguaggio}')]
conteggi = {}
for dominio, percorso in DOMINI:
    sch = schema_risposta(percorso)
    elenco = ids('/rest/' + dominio)
    conteggi[dominio] = len(elenco)
    for i in elenco:
        st, x = get(f'/rest/{dominio}/' + urllib.parse.quote(i))
        if st == 200:
            visita(x, sch, f'{dominio}/{i}')
        else:
            print('ERRORE', dominio, i, st)
    if dominio == 'classi':
        sch_s = schema_risposta('/classi/{id-classe}/sotto-classi/{id-sotto-classe}')
        n = 0
        for c in elenco:
            st, lista = get(f'/rest/classi/{urllib.parse.quote(c)}/sotto-classi?$limit=100')
            for sc in (next((v for v in (lista or {}).values() if isinstance(v, list)), []) if st == 200 else []):
                st2, x = get(f'/rest/classi/{urllib.parse.quote(c)}/sotto-classi/' + urllib.parse.quote(sc['id']))
                if st2 == 200:
                    n += 1
                    visita(x, sch_s, f'classi/{c}/sotto-classi/{sc["id"]}')
        conteggi['sottoclassi'] = n
da_annotare = smentite = 0
with open(OUT, 'w', encoding='utf-8') as f:
    f.write(f'voci lette: {conteggi}\n\n=== CHIAVI RESTITUITE MA NON DICHIARATE NELLO SWAGGER ===\n')
    for sch in sorted(non_dichiarate):
        for k, n in non_dichiarate[sch].most_common():
            f.write(f'{sch:45} {k:38} x{n:<6} es. {esempio[(sch, k)]}\n')
    annotate = {n: set(s.get('x-non-valorizzato-da-srd') or []) for n, s in spec['components']['schemas'].items()
                if isinstance(s, dict)}
    f.write('\n=== MAI VALORIZZATE E NON ANNOTATE con x-non-valorizzato-da-srd (schemi incontrati almeno 5 volte) ===\n')
    for sch in sorted(dichiarate):
        if istanze[sch] < 5:
            continue
        # uno schema composto con allOf è etichettato "A+B": valgono le annotazioni di tutte le parti
        note = set().union(*(annotate.get(n, set()) for n in sch.split('+')))
        mai = sorted(p for p in dichiarate[sch] if presenti[sch][p] == 0 and p not in note)
        if mai:
            da_annotare += len(mai)
            f.write(f'{sch:45} (x{istanze[sch]}) {", ".join(mai)}\n')
    f.write('\n=== ANNOTATE con x-non-valorizzato-da-srd MA VALORIZZATE ===\n')
    for sch in sorted(annotate):
        visti = [e for e in presenti if sch in e.split('+')]
        valorizzate = sorted(p for p in annotate[sch] if any(presenti[e][p] > 0 for e in visti))
        if valorizzate:
            smentite += len(valorizzate)
            f.write(f'{sch:45} {", ".join(valorizzate)}\n')
    f.write('\n=== ANNOTATE (riepilogo) ===\n')
    for sch in sorted(annotate):
        if annotate[sch]:
            f.write(f'{sch:45} (x{istanze[sch]}) {", ".join(sorted(annotate[sch]))}\n')
print('voci lette:', conteggi)
print('schemi con chiavi non dichiarate:', len(non_dichiarate), '| chiavi:', sum(len(v) for v in non_dichiarate.values()))
print('mai valorizzate e non annotate:', da_annotare, '| annotate ma valorizzate:', smentite)
print('dettaglio in', OUT)
