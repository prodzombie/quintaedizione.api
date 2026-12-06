# Piano di aggiornamento: frontend e dati di supporto

Stato: **approvato nelle linee generali l'11/10/2026. Fase 1 conclusa l'11/10/2026** (sezione "Limiti noti / TODO" del README riscritta, registro `docs/esiti-modello-dati.md` aperto con 18 esiti); **Fase 2 conclusa l'11/10/2026** (effetti delle 17 condizioni, con quattro estensioni dello swagger); **Fase 3 conclusa l'11/10/2026** (budget di PE, calcolo della difficoltà e pagina `/app/incontri`; il salvataggio degli incontri è arrivato con la fase 4); **Fase 4 conclusa l'11/10/2026** (archivio dei contenuti degli utenti con pubblicazione approvata, incontri salvati, servizio PDF open source provato sulla scheda ufficiale; i componenti htmx comuni sono arrivati con la fase 5); **Fase 5 conclusa il 12/10/2026** (mazzi di incantesimi in quattro passi, incantesimi disponibili per classe e livello, carte in PDF con sintesi curate, incantesimi e mazzi come contenuti degli utenti); **Fase 6 avviata il 12/10/2026, a tappe**: concluse la tappa 1 (motore dei moduli generati dallo swagger, creazione dell'incantesimo) la tappa 2 (swagger degli oggetti riscritto sulla forma reale, sintonia, creazione dell'oggetto) e la tappa 3 (creazione del mostro, mostri degli utenti negli incontri); restano sottoclasse e classe. La fase 7 non è avviata.
Ogni fase parte solo dopo conferma esplicita; le modifiche fuori dal perimetro di una fase vanno proposte prima di essere fatte.

## Obiettivo

Portare il frontend di test (htmx, `/app/*`) da strumento di prova delle API a quattro strumenti di gioco costruiti sulle strutture dello swagger:

1. scelta dei mostri per difficoltà dell'incontro;
2. deck di carte degli incantesimi;
3. creazione guidata di oggetto, mostro, sottoclasse, classe;
4. scheda del personaggio con PDF della scheda ufficiale D&D 5e 2024 compilata.

Prima servono due lavori sui dati (limitazioni, condizioni) e una fase di fondamenta.

## Punto di partenza (verificato sul codice)

| Aspetto | Stato attuale |
|---|---|
| API | sola lettura: 12 domini in GET, `POST /ricerca`, `GET /ricerca/suggerimenti`. Nessun endpoint di scrittura |
| Contenuti degli utenti | nessuna tabella; `db/seed/custom/` è un segnaposto |
| Frontend | 9 template in `web/templates/`, logica tutta in `internal/webui/transports/http.go` (33 KB) |
| Condizioni | 15, con sola descrizione; `Condizione.effetto[]` esiste nello swagger ma è vuoto |
| Regola degli incontri | nel PDF (tabella "Budget di PE per personaggio"), non trovata tra le regole strutturate; i mostri hanno già grado sfida e PE |
| Contenuto disponibile | SRD: 12 classi, 12 sottoclassi, 9 specie, 4 background, 17 talenti, 339 incantesimi, 336 mostri, 513 oggetti |
| Scheda ufficiale | `assets/scheda_personaggio/dnd_5e_2024/Scheda Personaggio 2024 Editabile.pdf`: modulo compilabile, 2 pagine, 410 campi (259 di testo, di cui 10 multilinea; 151 caselle). I nomi dei campi sono generati (`text_409knzd`, `checkbox_15ydbd`): non dicono a cosa servono |
| PDF in Go | `unipdf` è tra le dipendenze ma è a licenza commerciale: **non va usata** |

## Decisioni prese

| # | Decisione |
|---|---|
| 1 | La scheda è quella ufficiale compilabile fornita in `assets/scheda_personaggio/dnd_5e_2024`. Quando lo spazio non basta si aggiungono pagine supplementari; il dettaglio degli incantesimi si scarica come carte |
| 2 | Solo librerie PDF open source |
| 3 | I contenuti creati nascono privati; l'utente può chiederne la pubblicazione, che richiede l'approvazione dell'admin |
| 4 | Prima versione della scheda: classe singola. Il multiclasse va nel backlog |
| 5 | Ordine delle fasi come sotto |

## Ordine delle fasi

| Fase | Contenuto | Dipende da |
|---|---|---|
| 1 | Limitazioni rielencate | — |
| 2 | Effetti delle condizioni | — |
| 3 | Incontri: difficoltà e scelta dei mostri | — |
| 4 | Fondamenta: contenuti utente, frontend a moduli, PDF | — |
| 5 | Deck di incantesimi | 4 |
| 6 | Creazione guidata | 4 |
| 7 | Scheda del personaggio e PDF | 2, 4, 5, 6 |

---

## Fase 1 — Limitazioni rielencate

La sezione "Limiti noti / TODO" del README è in parte superata (dice ancora che `effetto-incantesimo` è sempre vuoto; descrive le chiavi degli oggetti com'erano prima dell'11/10/2026).

**Lavoro:** riscriverla da zero, verificando ogni voce sui dati e sul codice attuali, in cinque gruppi:

- **Contratto:** `proprietà` degli oggetti (contenitore in Go, sotto-tipo diretto nello swagger); enum dell'equipaggiamento senza tipo Go; pochi vincoli `CHECK`.
- **Copertura dei parser:** incantesimi strutturati 142 su 339; tratti 156 su 365; oggetti magici con effetti 170 su 293; attacchi, effetti e cure dentro i tratti dei mostri; incantesimi dei mostri in formato libero; multiattacco 176 su 181.
- **Dati non rappresentabili nello schema:** armi accurate ("Destrezza o Forza"), tetto alla Destrezza delle armature, Scudo come bonus, Cerbottana, Circolo della Terra, recupero parziale delle risorse a riposo breve, variante del talento di background.
- **Estrazione dal PDF:** refusi in tabelle esistenti (Apparatus del granchio, Cappello dei molti incantesimi), descrizioni delle sottoclassi mai estratte, 10 incantesimi di sottoclasse scartati, dipendenza da PyMuPDF 1.27.2.3.
- **Funzionali:** ricerca "leggera" senza sotto-tabelle, nessuna scrittura, quota consumata dai suggerimenti.

**Consegna:** per ogni voce impatto, causa, cosa servirebbe per chiuderla. Le voci già risolte vanno tolte, non barrate.

## Fase 2 — Effetti delle condizioni

**Lavoro:** popolare `Condizione.effetto[]` per le 15 condizioni con una tabella curata e verificata sul testo (come `_tratti_curati`): sono poche e brevi, un parser non conviene.

**Estensioni dello swagger da decidere all'avvio** (tre casi che oggi lo schema non esprime):

1. modificatori che riguardano chi attacca la creatura (Prono, Invisibile, Accecato, Trattenuto): "i tiri per colpire contro di lei hanno vantaggio";
2. fallimento automatico dei tiri salvezza su Forza e Destrezza (Paralizzato, Pietrificato, Privo di sensi, Stordito);
3. condizioni che ne includono un'altra (Paralizzato, Stordito, Privo di sensi includono Incapacitato).

"Indebolimento" è a livelli cumulativi: va modellato a parte.

**Verifica:** ogni condizione letta a fronte del testo; `GET /condizioni/{id}` conforme con prova negativa del validatore; la chiave `condizioni.effetto` sparisce dagli avvisi di `valida_seed.py`.

## Fase 3 — Incontri

**Dati:** estrarre dal PDF la tabella "Budget di PE per personaggio" (livelli 1–20, tre difficoltà) come dato strutturato, con verifica riga per riga.

**Backend:** endpoint di calcolo (nuovo nello swagger): party di *n* membri con i rispettivi livelli → budget di PE per difficoltà; dato un elenco di mostri, PE totali e difficoltà risultante.

**Frontend, nuova sezione `/app/incontri`:**

1. componi il party (numero di membri, livello di ciascuno);
2. vedi il budget per le tre difficoltà;
3. filtri i mostri (grado sfida, tipo, taglia) con quelli che rientrano nel budget residuo in evidenza;
4. aggiungi o togli mostri con budget consumato e difficoltà aggiornati a ogni modifica.

Il salvataggio dell'incontro arriva dopo la fase 4.

**Verifica:** i tre esempi di calcolo del testo SRD (4 personaggi al 1º livello, 5 al 3º, 6 al 15º) riprodotti come test.

## Fase 4 — Fondamenta

**Contenuti degli utenti**

- Tabelle con proprietario e stato di pubblicazione: `privato` → `in attesa` → `pubblico` oppure `rifiutato`.
- Endpoint di scrittura nello swagger (creazione, modifica, cancellazione, richiesta di pubblicazione), con scope dedicato.
- Coda di approvazione in `/app/admin`, accanto alle richieste di registrazione.
- I contenuti pubblici compaiono nei GET esistenti e nella ricerca, distinti dall'SRD tramite `documentazione-di-riferimento`; quelli privati solo al proprietario.
- Il seed SRD non li tocca: `prepara_ricarica.py` deve escludere le nuove tabelle.

**Frontend a moduli:** dividere `http.go` in un file per sezione prima di aggiungerne quattro; componenti htmx comuni (selettore con ricerca, elenco riordinabile, procedura a passi).

**PDF, solo librerie open source** (proposta, da confermare all'avvio):

- `pdfcpu` (Apache-2.0) per compilare i campi del modulo e unire documenti;
- `go-pdf/fpdf` (MIT) per disegnare pagine nuove (carte, pagine supplementari);
- rimozione di `unipdf` dalle dipendenze, dopo aver controllato dove è usata.

**Verifica:** permessi provati con due utenti e un admin; ricarica del seed SRD che lascia intatti i contenuti degli utenti.

**Com'è andata (11/10/2026)**, con le scelte fatte all'avvio:

- **Archivio separato**, non contenuti mescolati ai domini: una sola tabella `contenuti_utente` (tipo, proprietario, stato, `dati` jsonb) e gli endpoint `/rest/contenuti`. I GET dei domini e la ricerca restano il solo SRD; i contenuti si distinguono con `documentazione-di-riferimento: "Contenuto utente"`. Questo sostituisce il quarto punto dell'elenco qui sopra.
- **Nessuno scope dedicato**: qualunque account approvato crea contenuti; lo scope `admin` serve solo per decidere e per la coda.
- **Primo tipo: `incontro`** (schema `IncontroSalvato`), salvato e riaperto da `/app/incontri`. Ogni fase successiva aggiunge il suo tipo registrandolo in `contenuti.Registro` (schema dello swagger + controllo aggiuntivo): deck nella fase 5, classe, sottoclasse, mostro e oggetto nella 6, personaggio nella 7.
- **PDF**: `internal/pdf` con `pdfcpu` e `go-pdf/fpdf`; `unipdf` tolta (non era usata). La scheda ufficiale ha 410 campi (259 di testo, 151 caselle) con identificativi numerici: la scheda di prova, con ogni campo compilato con il proprio identificativo, si rigenera con `PROVA_PDF_DIR=<cartella> go test ./internal/pdf/` ed è la mappa da cui partire nella fase 7.
- **`http.go` diviso** in un file per sezione.
- **Componenti htmx comuni** (selettore con ricerca, elenco riordinabile, procedura a passi, archivio dei contenuti): fatti il 12/10/2026 con la fase 5, in `internal/webui/transports/componenti.go` e `web/templates/componenti.html`; li usa `/app/deck`.
- Esiti registrati: 29 chiuso, 32, 33 e 34 nuovi.

## Fase 5 — Deck di incantesimi

- **Modello `Deck`:** nome, elenco ordinato di incantesimi, proprietario, stato di pubblicazione.
- **Sezione `/app/deck`:** ricerca con i filtri esistenti (classe, livello, scuola), aggiungi e togli, riordino, salvataggio.
- **PDF delle carte:** formato da gioco (63 × 88 mm), 9 per pagina A4 con segni di taglio. Fronte con nome, livello e scuola, tempo di lancio, gittata, componenti, durata, testo; il testo che non entra prosegue su una seconda carta numerata.
- Lo stesso generatore serve alla scheda del personaggio (decisione 1).

**Verifica:** deck con gli incantesimi più lunghi del catalogo, nessun testo troncato.

**Com'è andata (12/10/2026)**, con le scelte fatte all'avvio:

- **Procedura a passi**, non una pagina di ricerca: 1) classi del personaggio (anche multiclasse), livelli, sottoclassi e fonti; 2) incantesimi possibili divisi per livello, con descrizione al clic; 3) ordine; 4) salvataggio e PDF. Il modello `Deck` salva anche le classi.
- **Incantesimi possibili**: regola degli slot dell'SRD per ogni classe, più la casella "mostra anche i livelli superiori"; la sottoclasse, se indicata, aggiunge i suoi incantesimi sempre preparati, già nel mazzo. Calcolo sul server: `POST /rest/incantesimi/disponibili`.
- **Fonti**: documento di riferimento e incantesimi degli utenti, pubblici e propri. Per questo l'archivio accetta ora il tipo `incantesimo`, creato per ora solo via API: **il modulo guidato per crearlo si aggiunge alla fase 6**.
- **Una carta per incantesimo**, solo fronte: niente seconda carta numerata. Il carattere si riduce fino a 6 punti; i 41 incantesimi che non entrano hanno una sintesi scritta a mano (`assets/srd/sintesi_incantesimi.json`), dichiarata sulla carta. **Le sintesi vanno rilette.**
- **PDF senza stato**: `POST /rest/incantesimi/carte` riceve gli id e restituisce il documento, anche per un mazzo non salvato; lo riuserà la scheda del personaggio (decisione 1).
- Esiti registrati: 36–40 nuovi; il 32 ha un primo rimedio per i mazzi.

## Fase 6 — Creazione guidata

Procedure a passi che producono gli schemi dello swagger, validate prima del salvataggio. Ordine dal più semplice al più vincolato:

0. **Incantesimo:** il tipo di contenuto esiste dalla fase 5 (schema `DatiIncantesimo`), manca solo il modulo; è il più semplice e fa da prova per il costruttore di effetti.
1. **Oggetto:** tipo, rarità, sintonia, cariche, effetti, tabella (`TabellaOggetto`).
2. **Mostro:** statistiche, difese, tratti, attacchi con effetti al colpo, multiattacco, risorse; grado sfida e PE.
3. **Sottoclasse:** classe di appartenenza, privilegi per livello, incantesimi sempre preparati, risorse.
4. **Classe:** dado vita, competenze, progressione, risorse per livello, equipaggiamento iniziale, privilegi.

**Componente comune, il più delicato:** il costruttore di effetti e modificatori (27 tipi di modificatore, durata, condizione di applicazione, consumo di risorsa). Si parte dai tipi più usati nel catalogo e si aggiungono gli altri per frequenza.

**Verifica:** per ogni procedura, una voce dell'SRD ricreata a mano deve risultare uguale a quella del catalogo.

**Scelte fatte all'avvio (12/10/2026):**

- **A tappe, con una sosta dopo ognuna**: 1) costruttore di effetti e incantesimo; 2) oggetto; 3) mostro; 4) sottoclasse e classe.
- **Tutti i 29 tipi di modificatore guidati**, non solo i più usati. Per questo i moduli non sono scritti a mano: li genera un motore dallo schema dello swagger (`modulo_schema.go`), e ogni procedura decide solo quali proprietà stanno in quale passo (`moduliCreazione` in `creazione.go`).
- **Prima dell'oggetto si chiudono gli esiti 1, 3, 7 e 31** con la regola "vince Go": lo swagger di `Oggetto` va riscritto perché descriva ciò che l'API restituisce, altrimenti il modulo produrrebbe oggetti diversi da quelli del catalogo.
- **Uso delle creazioni**: i mostri degli utenti entrano in `/app/incontri` (come gli incantesimi nei mazzi); oggetti, classi e sottoclassi restano nell'archivio fino alla scheda del personaggio.

**Tappa 1, com'è andata (12/10/2026):** `/app/crea/incantesimo` in quattro passi (dati di base, testo, effetti, controllo e salvataggio); si parte da zero, da un contenuto salvato o da una voce del catalogo. La verifica è fatta su tutti i 339 incantesimi: ognuno esce dal modulo identico. Per aggiungere un modulo basta una voce in `moduliCreazione` con lo schema e i passi, più le etichette e i valori fissi dei nuovi schemi; serve che lo schema dei dati esista senza identificativo e documento (come `DatiIncantesimo`). Esiti: 41 e 42.

**Tappa 2, com'è andata (12/10/2026):** chiusi gli esiti 1, 3, 7 e 31 riscrivendo lo swagger degli oggetti sulla forma che l'API restituisce (0 chiavi non dichiarate); aggiunto `richiede-sintonia` (scelta dell'utente: la sintonia senza prerequisito andava persa); `/app/crea/oggetto` in cinque passi sullo schema `DatiOggetto`, nuovo tipo di contenuto `oggetto`. Verifica su tutti i 527 oggetti: escono dal modulo identici. La validazione ora vera ha trovato 69 oggetti di tipo Arma o Armatura (armi e armature magiche, munizioni) con un blocco vuoto: l'utente ha scelto di lasciarle (esito 43). Esiti nuovi: 43, 44, 45; chiuso anche il 41.

**Tappa 3, com'è andata (12/10/2026):** `/app/crea/mostro` in sette passi sullo schema `DatiMostro`, nuovo tipo di contenuto `mostro`. I mostri degli utenti entrano negli incontri: `POST /rest/incontri/calcolo` li accetta per id, `GET /rest/incontri/mostri?fonte=utenti` li elenca, `/app/incontri` ha la scelta della fonte. Verifica su tutti i 336 mostri: escono dal modulo identici e validi. Esiti nuovi: 46, 47.

**Tappa 4, sottoclasse, com'è andata (13/10/2026):** scelte all'avvio: prima la sottoclasse e poi una sosta; la classe madre è una classe del catalogo o di un utente; il blocco "per livello" diventa uno schema comune a classi e sottoclassi; gli id interni si generano al salvataggio. `/app/crea/sottoclasse` in tre passi sullo schema `DatiSottoClasse`, nuovo tipo di contenuto `sottoclasse`. Verifica su tutte le 12 sottoclassi: escono dal modulo identiche e valide. Esiti nuovi: 50, 51, 52, 53.

**Tappa 4, classe, com'è andata (13/10/2026):** prima sono stati chiusi gli esiti della sottoclasse (50, 51, 52, 53). `/app/crea/classe` in cinque passi sullo schema `DatiClasse`, nuovo tipo di contenuto `classe`; una sottoclasse può appartenere a una classe di un utente. Verifica su tutte le 12 classi (240 livelli): escono dal modulo identiche e valide. Esiti nuovi: 54, 55, 56. **La fase 6 è conclusa.**

## Fase 7 — Scheda del personaggio e PDF

**Modello `Personaggio`** (nuovo nello swagger): scelte dell'utente (classe e livello, sottoclasse, specie e lignaggio, background, punteggi, scelte dei tratti, competenze, equipaggiamento, incantesimi) separate dai valori calcolati.

**Motore di calcolo:** applica alla scheda ciò che è già strutturato: modificatori di tratti, specie, talenti e oggetti; risorse per livello; competenze; CA; tiri salvezza e abilità; punti ferita; slot; attacchi delle armi impugnate. I tratti rimasti solo testo finiscono in scheda come testo: la qualità della scheda dipende dalla copertura della fase 1.

**Procedura guidata `/app/personaggi`:** classe e livello → origine (background, specie) → punteggi → scelte dei tratti → equipaggiamento → incantesimi → riepilogo.

**PDF**

- **Mappa dei campi:** i 410 campi hanno nomi generati, quindi va costruita una volta la corrispondenza campo → significato (per posizione nella pagina, poi controllata a mano con una scheda di prova in cui ogni campo contiene il proprio nome). È il primo lavoro della fase.
- **Compilazione** dei campi della scheda ufficiale.
- **Pagine supplementari** quando lo spazio non basta (privilegi, tratti, equipaggiamento, incantesimi oltre le righe disponibili): stesso formato, generate e accodate, con un rimando nel campo pieno.
- **Carte degli incantesimi** del personaggio scaricabili a parte, con il generatore della fase 5.

**Verifica:** un personaggio per ognuna delle 12 classi ai livelli 1, 5 e 20, ricalcolato a mano sui valori principali; PDF aperto in almeno due lettori.

**Scelte fatte all'avvio (13/10/2026):**

- **A tappe, con una sosta dopo ognuna**: 1) mappa dei campi del PDF e compilazione di prova; 2) modello `Personaggio` e motore di calcolo via API; 3) procedura guidata `/app/personaggi`; 4) PDF completo con pagine supplementari e carte.
- **Prima della scheda si chiude l'esito 43**: le armi e le armature magiche rimandano per id al loro oggetto base, altrimenti la scheda non potrebbe calcolarne attacco e classe armatura.
- **Punteggi di caratteristica: tutti e tre i metodi**: serie standard, acquisto a punti con il controllo del costo, inserimento libero dei valori tirati. La scheda salva i punteggi e il metodo.
- **Punti ferita fissi, con il tiro del dado nella pagina**: di norma il valore fisso dell'SRD. In più la procedura deve offrire il lancio del dado vita: tira, somma il modificatore di Costituzione e gli altri bonus dati da tratti e talenti, mostra il totale e chiede se tenerlo o ritirare.

**Tappa 1, com'è andata (13/10/2026):** la mappa dei 410 campi è in `internal/scheda/campi.go`: ogni campo del modulo, che ha un nome generato, ha una chiave che dice che cosa contiene (`abilita-furtivita`, `slot-3-speso-2`, `incantesimo-12-gittata`). È ricavata dalla posizione dei campi e dalle etichette stampate accanto, e controllata su una scheda di prova in cui ogni campo riporta la propria chiave. `scheda.Compila` scrive i valori per chiave e rifiuta le chiavi che la scheda non ha. La scheda ha posto per 6 armi, 30 incantesimi, 3 oggetti in sintonia, 22 caselle di slot: oltre servono le pagine supplementari della tappa 4.

**Tappa 2, com'è andata (13/10/2026):** schema `Personaggio` (le scelte) e `SchedaPersonaggio` (ciò che ne deriva), `POST /rest/personaggi/calcolo`, tipo di contenuto `personaggio`; il motore è in `internal/personaggi` e legge il catalogo nella forma dell'API. 36 schede uguali al ricalcolo con le formule dell'SRD. La misura: al 20º livello il 47% dei privilegi di classe è solo testo, e solo 18 modificatori su 37 entrano in un valore. Esiti nuovi: 57, 58, 59, 60.

**Tappa 3, com'è andata (13/10/2026):** `/app/personaggi` in sette passi, con il lancio del dado vita (tieni o ritira), la ricerca di oggetti e incantesimi e la scheda calcolata all'ultimo passo; i personaggi stanno nell'archivio dei contenuti. Esiti nuovi: 61, 62. **Resta la tappa 4** (PDF, pagine supplementari, carte): all'avvio va deciso il formato, scheda custom disegnata dal codice oppure quella tradotta già mappata.

**Multiclasse (13/10/2026), chiesto dall'utente prima della tappa 4:** un personaggio ha un elenco di classi (la prima è quella iniziale), dal 2º livello e a ogni livello si può salire in una classe diversa. Le regole dell'SRD che mancavano sono ora nel catalogo (caratteristica da incantatore, progressione degli slot, competenze da multiclasse, tabella "Incantatore multiclasse"). La scheda ha gli incantesimi divisi per classe con gli slot in comune e dichiara i privilegi che si sovrappongono. Scelte dell'utente: dati nel catalogo e non solo nel motore; elenco di classi con il livello; sovrapposizioni secondo l'SRD, dichiarate; prerequisiti come avviso. Esito 57 chiuso, esiti nuovi 63 e 64. La decisione 4 del piano (classe singola) è superata.

---

## I moduli come banco di prova del modello dati

I nuovi moduli sono i primi consumatori veri delle strutture dello swagger: oltre a consegnare la funzione, ogni fase deve dire **se il modello dati regge, dove può essere migliorato e quali bug emergono**. Le verifiche delle singole fasi controllano che la funzione funzioni; questa sezione dice cosa ogni modulo mette alla prova del modello.

### Cosa mette alla prova ogni modulo

| Fase | Parte del modello sotto esame | Domanda a cui deve rispondere | Come si misura |
|---|---|---|---|
| 2 Condizioni | `Effetto`, `Modificatore`, `Durata` | Lo schema esprime tutti gli effetti delle 15 condizioni senza ricorrere al testo? | Condizioni interamente strutturate su 15; elenco dei casi che hanno richiesto un'estensione |
| 3 Incontri | Grado sfida, PE, tipo e taglia dei mostri | I 336 mostri hanno i dati per essere filtrati e sommati senza eccezioni? | Mostri senza PE, con grado sfida non numerico o con tipo/taglia fuori enum |
| 5 Deck | Campi degli incantesimi: tempo di lancio, gittata, area, componenti, `durata-dettaglio`, livelli superiori | Una carta si compone dai soli campi strutturati, senza rileggere la descrizione? | Incantesimi con un campo della carta vuoto, incoerente o solo testuale, su 339 |
| 6 Creazione guidata | Gli schemi di scrittura: `Oggetto`, `Mostro`, `Sottoclasse`, `Classe`, `Tratto`, `Attacco`, `Effetto`, `Risorsa`, `TabellaOggetto` | Gli schemi si riescono a compilare a mano? Quali campi sono ambigui, ridondanti, mancanti o mai usati? | Una voce dell'SRD per tipo ricreata con la procedura e confrontata campo per campo con il catalogo: ogni differenza è un esito |
| 7 Scheda | Modificatori, risorse, scelte, competenze, slot, equipaggiamento | Una scheda si calcola dai dati strutturati, senza leggere il testo dei tratti? | Per classe e livello: valori della scheda calcolati su valori totali; elenco dei tratti che hanno contribuito solo come testo |
| 4 Fondamenta | Identificativi, `documentazione-di-riferimento`, riferimenti tra domini | Un contenuto creato da un utente convive con l'SRD in ricerca, riferimenti e ricarica del seed? | Collisioni di id, riferimenti rotti dopo una ricarica, voci private visibili ad altri |

La scheda del personaggio è la prova più severa: ogni valore che non si riesce a calcolare indica un tratto rimasto solo testo (limite di copertura, fase 1) oppure una struttura insufficiente (limite dello schema).

### Controlli trasversali, da ripetere in ogni fase

- **Chiavi JSON:** i nomi serializzati da Go coincidono con quelli dello swagger per ogni struttura usata dal modulo. Con chiavi diverse il validatore non controlla il contenuto e riporta comunque zero violazioni (è successo con gli oggetti fino all'11/10/2026).
- **Prova negativa:** per ogni schema nuovo o toccato, un valore alterato a mano nel database di prova deve produrre una violazione nel log.
- **Riferimenti:** ogni id restituito a un modulo (`id-incantesimo`, `id-oggetto`, `id-mostro`, `id-risorsa`) risponde 200 sul proprio endpoint.
- **Copertura intera:** i controlli si fanno su tutte le voci del dominio, non su un campione.
- **Andata e ritorno:** ciò che una procedura guidata salva, riletto dall'API, è uguale a ciò che è stato inserito.

### Registro degli esiti

Ogni cosa che un modulo non riesce a ottenere dal modello va registrata, non aggirata nel codice del frontend. Tre categorie:

| Categoria | Significato | Esempio |
|---|---|---|
| **Bug nei dati** | Lo schema basta, il valore è sbagliato o assente | Un mostro senza PE; un incantesimo con durata incoerente tra testo e struttura |
| **Limite dello schema** | Il dato esiste nel sorgente ma lo schema non lo sa esprimere | Il tetto alla Destrezza delle armature; un modificatore che riguarda chi attacca |
| **Miglioramento** | Funziona, ma è scomodo o ambiguo per chi consuma l'API | Due campi che dicono la stessa cosa; un campo che obbliga a interpretare del testo |

Per ogni esito: modulo che l'ha trovato, voce o schema coinvolto, quante voci tocca, proposta di correzione. Il registro si tiene in `docs/esiti-modello-dati.md`, creato all'avvio della prima fase.

**Regola:** un esito non si corregge mentre si costruisce il modulo. Si registra, si propone la correzione e si aspetta la conferma, perché quasi sempre tocca swagger, Go, database e seed insieme.

### Consegna di ogni fase

Oltre alla funzione, ogni fase chiude con:

1. la misura della tabella sopra, con i numeri;
2. gli esiti aggiunti al registro, per categoria;
3. le voci della sezione "Limiti noti" del README da aggiornare di conseguenza.

A fine piano il registro è l'elenco di cosa cambiare nel modello dati, separato dalle funzioni consegnate.

---

## Backlog

- Salvataggio e condivisione degli incontri.
- Avanzamento di livello guidato di un personaggio esistente.
- Creazione guidata di specie, background, talenti, incantesimi.
- Allineamento di `proprietà` degli oggetti tra Go e swagger.
- Ripulitura dei refusi di estrazione nelle tabelle esistenti.

## Da decidere all'avvio delle singole fasi

| Fase | Decisione |
|---|---|
| 2 | Come estendere lo swagger per i tre casi non esprimibili delle condizioni |
| 4 | Conferma delle due librerie PDF; contenuti pubblici visibili a tutti i consumatori dell'API o solo nel frontend |
| 5 | Formato delle carte (da gioco o tarocco), fronte soltanto o fronte e retro |
| 6 | Un mostro creato può partire come copia modificabile di uno dell'SRD |
| 7 | Metodo dei punteggi (serie standard, acquisto a punti, tiro dei dadi); punti ferita fissi o tirati |
