# Piano delle evolutive dello Studio

Questo documento pianifica le prossime evolutive dello Studio (`apps/studio`), chieste il 22/11/2026. Tutti gli strumenti si basano sulle API di quintaedizione.api: leggono il catalogo con `GET /rest/...` e salvano nell'archivio dei contenuti degli utenti con `/rest/contenuti`.

Ogni fase indica:
- cosa esiste già;
- cosa cambia nell'API e cosa nello Studio;
- le prove previste;
- le decisioni da prendere prima di partire.

Le dimensioni (S, M, L) sono una stima relativa dell'impegno.

## L'obiettivo: mettere alla prova le API

Questi strumenti non sono solo applicazioni: servono a verificare che le API coprano tutto ciò che serve e siano complete dal punto di vista del design. Per questo, in ogni fase:

- **Lo strumento passa dall'API anche quando sarebbe più comodo farne a meno.** Dati, calcoli e validazione si chiedono all'API; nello Studio restano solo la presentazione e ciò che riguarda le carte (immagini, stile).
- **Ogni lacuna diventa un esito.** Quando qualcosa non si può rappresentare con lo schema o non si può ottenere da un endpoint, si registra in `docs/esiti-modello-dati.md` con il caso concreto che l'ha fatta emergere. Questo vale per una meccanica, un riferimento o un calcolo che manca, e anche per un errore di validazione poco chiaro. Si decide poi se chiuderlo subito o più avanti.
- **Le meccaniche fuori dallo standard vanno rese possibili.** Le prove usano anche contenuti volutamente insoliti (una classe con una risorsa nuova, un mostro con tre fasi, un kaiju generato) per vedere dove il modello si ferma.
- **Si chiude con una tabella di copertura.** Ogni fase termina con l'elenco di endpoint e schemi esercitati, e degli esiti aperti o chiusi.

## Il punto di partenza

| Cosa | Dove | Stato |
|---|---|---|
| Classi e sottoclassi del catalogo | `GET /rest/classi`, `/rest/classi/{id}/sotto-classi` | ci sono |
| Classi e sottoclassi degli utenti | `/rest/contenuti`, tipi `classe` (DatiClasse) e `sottoclasse` (DatiSottoClasse) | ci sono, validate sullo swagger |
| Moduli di creazione | webui `/app/crea/classe`, `/app/crea/sottoclasse` (moduli generati dallo schema) | ci sono, fuori dallo Studio |
| Calcolo del personaggio | `POST /rest/personaggi/calcolo` (Personaggio → SchedaPersonaggio), da 1 a 6 classi | c'è, con il multiclasse |
| Personaggi salvati | `/rest/contenuti`, tipo `personaggio` | c'è |
| Editor delle schede | Studio, strumento `schede` | impagina la scheda grafica «per principianti» a testo libero, non legge l'API |
| Carte mostro e kaiju | Studio, strumento `mostri`; `DatiMostro.kaiju` | ci sono, una sola faccia di statistiche |
| Tracciatore di iniziativa | Studio, strumento `iniziativa` | c'è, gestisce i kaiju |
| Catalogo dei mostri | `GET /rest/mostri` (filtri per nome, tipo, GS) | 336 mostri su 28 GS distinti; niente habitat nel modello |

## Ordine proposto

1. **Classi e sottoclassi** nello Studio (M).
2. **Personaggi e PNG** nello Studio (L).
3. **Multiclasse sulla scheda del giocatore** (M), che dipende dalla fase 2.
4. **Mostri a più fasi** (L): API, carte mostro e tracciatore.
5. **Generatore di mostri** (L): habitat come entità (catalogo e habitat degli utenti) e nel modello dei mostri, endpoint delle statistiche e della stima del GS, nuovo strumento.
5b. **Scheda da stampare dal personaggio** (L), prima della fase 6 per decisione dell'utente (25/11/2026): sintesi dei privilegi nel database (scritte dal progetto per il catalogo, rilette dall'utente; obbligatorie per le classi degli utenti), guide delle classi nello Studio (riquadro speciale, turno, turno tipo, promemoria, fuori dal combattimento), colpo senz'armi, oggetti in uso spuntabili anche dalla scheda, risorse e privilegi che crescono su più righe e pagine. Fatto il monaco; poi una classe alla volta, e specie, lignaggi e talenti.
6. **Accesso e amministrazione nello Studio** (L): login e registrazione con la scelta degli strumenti e l'approvazione dell'admin, e una pagina di amministrazione che prende il posto di `/app/admin`, in una parte dedicata dello Studio (aggiunta il 24/11/2026).
7. **Eliminazione della webui `/app`** (M): lo Studio diventa l'unica interfaccia (aggiunta il 24/11/2026).
8. **README di integrazione** per le applicazioni che usano l'API (S). Si scrive dopo la 7, così documenta l'accesso dallo Studio e un'API senza webui.
9. **Moduli guidati per effetti, cure, attacchi e incantesimi** (L): oggi in Classi, Sottoclassi e Privilegi si scrivono in JSON (aggiunta il 25/11/2026, voce 5 delle segnalazioni).
10. **Alternativa agli iframe dello Studio** (M): sicurezza e struttura del guscio (aggiunta il 25/11/2026, voce 10 delle segnalazioni).

Le fasi 1-3 sono una catena: la classe serve al personaggio, il personaggio alla scheda. La 4 e la 5 sono indipendenti dalle prime, e la 5 si appoggia sulla 4 per proporre mostri a più fasi (boss, kaiju). Anche la 6-8 sono una catena: la webui si toglie solo quando lo Studio ne ha preso le funzioni che non aveva, e il README descrive il risultato. La 9 e la 10 vengono dopo, per decisione dell'utente; la 9 riprende il motore dei moduli della webui, che la fase 7 conserva per questo.

I punti rimasti aperti, che non bloccano le fasi, sono in fondo («Punti aperti»).

---

## Fase 1 · Classi e sottoclassi (M) — fatta il 23/11/2026

Strumenti `classi` (con i suggerimenti sul livello dei privilegi) e `privilegi` dello Studio; esiti 78 e 79 chiusi, 80 aperto. La misura è in `docs/esiti-modello-dati.md` («Studio, fase 1»).

**Obiettivo:** creare e modificare nello Studio una classe o una sottoclasse, partendo da zero o da una del catalogo, e salvarla come contenuto dell'utente.

**API:** nessuna modifica prevista. Lo schema DatiClasse esiste con progressione, privilegi per livello, competenze, multiclasse, lista di incantesimi e opzioni di classe; lo stesso vale per DatiSottoClasse.

**Studio:** nuovo strumento `classi` (gruppo «Creazione»).
- **Elenco a sinistra:** classi e sottoclassi del catalogo e dell'utente (`GET /rest/contenuti?tipo=classe|sottoclasse&ambito=miei`).
- **«Parti da…»:** copia una classe del catalogo come base, come fanno le carte con «dal catalogo».
- **Moduli per sezione:**
  - identità;
  - dado vita e caratteristica principale;
  - competenze e multiclasse;
  - tabella di progressione (livello, privilegi, colonne della classe come «ira» o «punti stregoneria»);
  - privilegi, ciascuno con il suo tratto;
  - incantesimi e slot;
  - opzioni di classe.
- **Sottoclasse:** si sceglie la classe a cui appartiene (del catalogo o dell'utente) e la sottoclasse elenca i suoi privilegi per livello.
- **Database:** la stessa sezione delle carte mostro (salva, errori dello schema, pubblicazione, approvazione).
- **Carte dei privilegi di classe** (erano già «in programma»): ogni privilegio può diventare una carta fronte-retro con `fronteretro.js`, esportabile in PDF.

- **Meccaniche personalizzate** (deciso il 22/11/2026). Una classe nuova può avere meccaniche diverse da quelle standard, quindi i moduli guidati per le parti comuni si affiancano a sezioni aperte:
  - **risorse proprie:** nome, massimo per livello, ricarica (con riposo breve, lungo, a tiro di dado), come «ira» o «punti stregoneria» ma inventate;
  - **colonne libere** della tabella di progressione (per esempio «dadi di energia: d4 → d10»);
  - **privilegi con struttura completa:** tipo di azione, consumo di una risorsa, effetti, scelte, modificatori;
  - **testo libero** per la parte che lo schema non esprime.

  Ogni volta che una meccanica finisce nel testo libero perché lo schema non ha un modo strutturato di dirla, è un esito da registrare. Le prove includono una classe inventata apposta per questo.

**Prove:**
- classe nuova salvata e riletta;
- sottoclasse legata a una classe dell'utente;
- una classe con una risorsa e una colonna inventate, usata poi nel calcolo di un personaggio (fase 2);
- errore di schema mostrato all'utente;
- carte dei privilegi esportate.

## Fase 2 · Personaggi e PNG (L) — fatta il 23/11/2026

Strumento `personaggi` dello Studio (sette passi, scheda calcolata a destra, bozze e database; i talenti non ripetibili già presi non si offrono di nuovo) e personaggi dell'API nel tracciatore; esiti 81 e 82 aperti. La misura è in `docs/esiti-modello-dati.md` («Studio, fase 2»). Il «PNG come mostro» resta per la fase 5.

Dopo la prova dell'utente (23/11/2026): strumento Sottoclassi a sé; dado vita, tiri automatici e privilegi ottenuti nel personaggio; doni epici solo dal loro livello; esiti 81 e 83 chiusi, 84 aperto; scheda dello strumento Schede generata dal personaggio e collegata nei due sensi (valori calcolati bloccati nella scheda, campi descrittivi allineati al salvataggio).

**Obiettivo:** costruire un personaggio passo per passo con le regole 2024 e vederne subito la scheda calcolata dall'API.

**API:** il calcolo e il salvataggio ci sono già. Per i PNG si aggiunge `ruolo` (`giocatore` | `png`) al modello `Personaggio` (deciso il 22/11/2026), più `note-png` per i PNG (ruolo nella trama, atteggiamento). Oggi `Personaggio` ha `additionalProperties: false`, quindi senza questa modifica non si può segnare un PNG. `SchedaPersonaggio` riporta il ruolo, e `GET /rest/contenuti` filtra per ruolo.

**Studio:** nuovo strumento `personaggi`.
- **Passi:**
  1. classe (catalogo e classi dell'utente della fase 1);
  2. specie e lignaggio;
  3. background con gli aumenti;
  4. punteggi (serie standard, acquisto a punti, tiro);
  5. abilità e talenti, con le scelte proposte da `SchedaPersonaggio.scelte` e `talenti-spettanti`;
  6. equipaggiamento di partenza;
  7. incantesimi.
- **Scheda calcolata:** a destra, aggiornata a ogni cambio con `POST /rest/personaggi/calcolo`. Gli `avvisi` dell'API compaiono accanto al passo che li causa.
- **PNG:** lo stesso percorso con `ruolo: png`.
  - In alternativa, «PNG come mostro»: si apre il generatore (fase 5) o una carta mostro, per i PNG con un blocco statistiche.
  - Il tracciatore li accetta in entrambi i casi: come personaggio dalla scheda, o come mostro dalla carta.
- **Database:** salva o aggiorna il contenuto `personaggio`, come nelle carte.
- **Tracciatore:** aggiungere all'incontro anche i personaggi salvati nell'API, non solo le schede locali.

**Prove:**
- un personaggio per ogni metodo di punteggi;
- talenti e scelte con le risposte;
- avvisi dell'API mostrati;
- un PNG salvato e aggiunto al tracciatore.

**Come si costruisce:** si riusa la logica della pagina `/app/personaggi` della webui e si rifà l'interfaccia con quella dello Studio. Il calcolo resta sempre all'API.

## Fase 3 · Multiclasse sulla scheda del giocatore (M) — fatta il 23/11/2026

«Sali di livello» in Personaggi e PNG (continuare una classe o prenderne una nuova, prerequisiti controllati prima, sottoclasse segnalata al suo livello, tiro del dado vita, privilegi nuovi); scheda multiclasse nella scheda collegata (intestazione con i livelli, dadi vita per tipo, slot condivisi e del patto, CD e attacco per classe, privilegi per classe e sottoclasse); «Da un personaggio» nello strumento Schede. L'«import che chiede cosa sovrascrivere» è diventato il collegamento: i valori calcolati si riscrivono, i testi a mano restano. Esito 85 aperto. La misura è in `docs/esiti-modello-dati.md` («Studio, fase 3»).

**Obiettivo:** la scheda grafica dello Studio mostra correttamente un personaggio multiclasse e si può «salire di livello» scegliendo la classe.

**API:** il calcolo con più classi c'è già (`Personaggio.classi`, competenze ridotte per le classi prese dopo la prima, slot da incantatore multiclasse, `regola-multiclasse` dei privilegi). Da verificare durante la fase: che `SchedaPersonaggio` dia tutto ciò che serve alla scheda, cioè dadi vita per classe, privilegi raggruppati per classe e slot condivisi. Se manca qualcosa, diventa un esito in `docs/esiti-modello-dati.md`.

**Studio:**
- **Strumento `personaggi`:** pulsante «Sali di livello». Si sceglie se continuare una classe o prenderne una nuova. I prerequisiti di multiclasse (punteggi minimi) vengono controllati prima della scelta, e la sottoclasse si chiede al livello giusto.
- **Strumento `schede`:** «Importa da un personaggio», che riempie le sezioni della scheda grafica dalla SchedaPersonaggio.
  - intestazione «Guerriero 3 / Mago 2»;
  - dadi vita per classe (d10 ×3, d6 ×2);
  - slot della tabella dell'incantatore multiclasse;
  - privilegi sotto il nome della classe;
  - CD e attacco degli incantesimi per ogni classe incantatrice.
- **Testo libero:** le parti a testo libero della scheda restano modificabili; un nuovo import chiede cosa sovrascrivere.

**Prove:**
- guerriero 3 / mago 2: slot, dadi vita, competenze ridotte;
- un incantatore con due classi incantatrici;
- import ripetuto senza perdere le note a mano.

## Fase 4 · Mostri a più fasi (L) — fatta il 23/11/2026

`DatiMostro.fasi` nell'API (schemi `FaseMostro`, `InnescoFaseMostro`, controlli e id dai nomi); carte mostro a fasi con le loro carte, illustrazione e colori; tracciatore con passaggio a qualsiasi fase, avanti e indietro, e automatico alla fase dopo (PF a 0, soglia, comportamento del kaiju), annullabile. Sui PF, decisione dell'utente del 24/11/2026 (sostituisce quella del 22/11): ogni fase ha i suoi punti ferita, da impostare quando si crea il mostro, e nel tracciatore una sua riserva; l'innesco dice quando la fase di solito comincia, ma il master la cambia a piacere. La misura è in `docs/esiti-modello-dati.md` («Studio, fase 4»).

**Obiettivo:** un mostro può avere più fasi (per esempio la forma di drago dell'onryō o la Forma d'acqua di Bakuryō). Ogni fase ha la sua immagine, statistiche, tratti, attacchi, azioni e azioni leggendarie.

**API:** nuova proprietà `fasi` di DatiMostro.
- Ogni fase ha `nome`, `innesco` e i campi del mostro che cambiano: CA, PF, velocità, caratteristiche, difese, sensi, tratti, attacchi, azioni, azioni leggendarie e risorse. Ciò che non è indicato resta quello della fase 1.
- **Inneschi:** «PF a 0», «PF sotto una soglia», «comportamento di un kaiju» (per id) o «a scelta del master».
- **Controlli:** nomi unici, riferimenti ai comportamenti esistenti, id assegnati dai nomi come per i kaiju.
- **Altro:** test, CHANGELOG, e annotazione `x-non-valorizzato-da-srd` (nell'SRD non ci sono mostri a fasi).

**Studio · carte mostro:**
- **Schede di fase** («Fase 1», «Fase 2», «+ Fase») sopra i moduli: la fase 1 è il mostro di base, le altre mostrano solo i campi cambiati, con «come nella fase 1» per quelli ereditati.
- **Immagine e colori per fase:** l'illustrazione è propria di ogni fase.
- **Esportazione:** fronte e retro per ogni fase, nell'ordine fase 1 fronte/retro, fase 2 fronte/retro; i retro lunghi continuano su più carte come oggi.
- **Database:** le fasi vanno nel contenuto, l'immagine resta nella carta.

**Studio · tracciatore:**
- pulsante «Passa alla fase 2», e passaggio automatico quando scatta l'innesco (PF a 0, comportamento del kaiju);
- al cambio di fase attacchi, tratti, CA e risorse diventano quelli della fase; **i PF continuano** (deciso il 22/11/2026). Se la fase definisce PF massimi diversi, cambia solo il massimo e i PF attuali restano quelli che erano;
- tutto nel diario, e si può annullare.

**Prove:**
- onryō con la forma di drago come fase 2;
- passaggio automatico a PF 0;
- kaiju con fase legata alla furia;
- esportazione PDF con due fasi;
- salvataggio nel database con la validazione dell'API (anche un caso negativo).

## Fase 5 · Generatore di mostri (L) — fatta il 24/11/2026

Habitat come entità (catalogo dalla migrazione, habitat degli utenti come contenuti, `DatiMostro.habitat` controllato, filtri); `GET /mostri/statistiche` e `POST /mostri/stima-gs` (taratura: scarto medio 0,80 gradini, 92% entro due); strumento Generatore; habitat e stima del GS nella carta mostro. Su richiesta dell'utente: il profilo degli habitat ha anche i tratti tipici, e nel generatore i tratti si scelgono tra quelli proposti (habitat e tipo), si prendono dal catalogo o si scrivono; l'utente crea habitat nuovi con il loro profilo sia dal generatore sia dalla carta. La misura è in `docs/esiti-modello-dati.md` («Studio, fase 5»).

**Obiettivo:** dall'habitat, dal tipo, dal tier, dal GS e dai ruoli, il generatore propone un mostro completo che si apre come carta mostro da rifinire.

**I dati da cui parte:** la DMG 2024 e l'SRD 5.2 non hanno più la tabella «statistiche per GS» della DMG 2014. Il generatore la ricava quindi dal catalogo dell'API: per ogni GS (ed eventualmente per tipo di creatura) le mediane e gli intervalli dei mostri dell'SRD. Così resta basato sulle API, e migliora da solo se il catalogo cresce.

**API:** nuovo endpoint `GET /rest/mostri/statistiche?grado-sfida=&tipo-creatura=`, calcolato sul database e in cache. Per ogni GS restituisce:
- CA, PF, bonus per colpire, CD, danni medi a round, bonus di competenza;
- tiri salvezza con competenza più frequenti;
- sensi, velocità, resistenze, immunità e condizioni frequenti;
- tratti e azioni ricorrenti per tipo di creatura, con link al mostro di esempio;
- numero di mostri su cui si basa la statistica.

**Habitat nel modello dati** (deciso il 22/11/2026: è un dato base del mostro, anche se l'SRD non lo prevede).
- **L'habitat diventa un'entità**, perché l'utente deve poter aggiungere habitat nuovi (deciso il 22/11/2026).
  - **Catalogo:** `GET /rest/habitat` e `GET /rest/habitat/{id}` con gli habitat standard del Manuale dei mostri 2024: artico, costa, deserto, foresta, prateria, colline, montagna, palude, sottosuolo, sottomarino, urbano, planare, qualsiasi. Non vengono dall'SRD, quindi hanno un documento di riferimento proprio e sono caricati da una migrazione, non dal seed.
  - **Habitat degli utenti:** nuovo tipo di contenuto `habitat` in `/rest/contenuti`, con lo stesso ciclo di pubblicazione degli altri contenuti.
  - **Schema `Habitat`:** nome, descrizione, piano di esistenza (per i planari), e un profilo di suggerimenti per il generatore: velocità e sensi tipici, tipi di danno e condizioni frequenti, tipi di creatura frequenti. Così anche il profilo sta nell'API, non nello Studio.
- **Nel mostro:** nuova proprietà `habitat` di DatiMostro, un elenco di riferimenti `{ id-habitat, nome }`, perché un mostro può vivere in più habitat. L'id può essere del catalogo o di un habitat dell'utente visibile a chi salva, come già accade per le classi degli utenti negli incantesimi. Il controllo dei contenuti verifica che l'habitat esista.
- **Filtro** `habitat` in `GET /rest/mostri` e `GET /rest/incontri/mostri`.
- **I mostri del catalogo** restano senza habitat finché non decidiamo come valorizzarli, perché l'SRD non lo dà. La proprietà è annotata con `x-non-valorizzato-da-srd`.
- **Nello Studio:** un selettore degli habitat nell'editor delle carte mostro e nel generatore, con «Nuovo habitat», che crea il contenuto e lo seleziona subito.

**Stima del GS nell'API, modificabile dall'utente** (deciso il 22/11/2026).
- Nuovo endpoint `POST /rest/mostri/stima-gs`: riceve un mostro (DatiMostro) e restituisce il GS stimato, i PE, il GS difensivo e quello offensivo, e il motivo di ogni passaggio (PF effettivi, CA, danni a round, bonus per colpire o CD), con le statistiche del catalogo come riferimento. Lo usano il generatore e l'editor delle carte mostro.
- L'API non sovrascrive mai `grado-sfida`: il valore resta quello scelto dall'utente. Lo Studio mostra la stima accanto al campo, con «Usa la stima», e avvisa quando il GS scelto se ne discosta molto.

**Studio:** nuovo strumento `generatore` (gruppo «Creazione»).
- **Ingressi:**
  - **Habitat:** uno o più, del catalogo o creati dall'utente. Il generatore usa il profilo dell'habitat preso dall'API: velocità (nuoto, scalata, scavo), sensi, resistenze e tipi di danno, tipi di creatura frequenti.
  - **Tipo di creatura:** i 14 dello swagger.
  - **Tier**, che cambia la struttura del mostro:
    - **sciame:** tratti da sciame, PF divisi, danni dimezzati sotto metà PF;
    - **gregario:** un solo PF o PF bassi, usato in gruppo;
    - **base;**
    - **evoluto:** +1 o 2 privilegi, un'azione bonus;
    - **boss:** resistenze e azioni leggendarie, eventuale seconda fase (fase 4);
    - **kaiju:** blocco `kaiju` con le statistiche consigliate per il gruppo, aree vulnerabili e comportamenti di partenza.
  - **GS:** si può anche ricavare dal gruppo (livello medio e numero di PG) e dalla difficoltà voluta, con `POST /rest/incontri/budget-pe`.
  - **Ruoli,** anche combinati: tank, dps, support, healer, buffer, debuffer.
- **Cosa fanno i ruoli:**
  - **tank:** più CA e PF, meno danni; una reazione di protezione; tratti di provocazione.
  - **dps:** più danni e bonus per colpire, meno CA; multiattacco.
  - **healer:** azione di cura sugli alleati, con dadi presi dalle cure del catalogo.
  - **buffer:** azione bonus che dà vantaggio o PF temporanei agli alleati.
  - **debuffer:** attacchi con TS e condizioni (spaventato, prono, trattenuto, avvelenato) e CD dalla statistica.
  - **support:** buffer e debuffer leggeri, aura.

  I ruoli spostano i valori attorno alla mediana del GS, in modo che il GS stimato resti quello chiesto.
- **Uscita:**
  - una proposta con il motivo di ogni valore (per esempio «CA 15: mediana GS 5 = 15, tank +1, dps −1»);
  - attacchi con i danni a round della statistica, tratti e azioni suggeriti con link a mostri del catalogo simili;
  - il **GS stimato** dall'API (`POST /rest/mostri/stima-gs`) con i PE. L'utente può tenerlo o scrivere il proprio.
- **Azioni:** «Rigenera» per una parte sola (attacchi, tratti…), «Apri come carta mostro» (passa allo strumento `mostri` con la carta pronta da salvare) e «Aggiungi all'incontro».

**Prove:**
- per alcuni GS la proposta ha valori dentro l'intervallo del catalogo;
- **taratura:** su tutti i mostri dell'SRD, quanto la stima si discosta dal GS vero. Lo scarto è un risultato da riportare, utile anche per giudicare il design dell'endpoint;
- un GS scelto a mano resta quello salvato, e la stima resta solo un suggerimento;
- un habitat nuovo creato dallo Studio, usato da un mostro e ritrovato con il filtro;
- un mostro con un habitat che non esiste, rifiutato dall'API;
- ogni ruolo cambia i valori nel verso atteso;
- un kaiju generato si apre nell'editor, si salva nel database e funziona nel tracciatore.

## Fase 6 · Accesso e amministrazione nello Studio (L)

**Obiettivo:** lo Studio ha una parte dedicata all'accesso e all'amministrazione, con le funzioni che oggi stanno solo nella webui. Decisioni dell'utente del 24/11/2026: chi si registra sceglie i singoli strumenti a cui abbonarsi (per esempio solo Forme selvatiche); l'account resta in attesa finché un admin non lo approva; per ora niente pagamenti.

**Cosa esiste già:**
- nell'API, utenti, sessioni e richieste di registrazione con approvazione (`internal/webauth`, `/auth/registrati`, `/auth/login`, `/auth/logout`), più le utenze tecniche e il registro delle chiamate;
- nella webui, `/app/admin` (utenti e utenze tecniche: revoca, riattiva, nuove credenziali; richieste da approvare o rifiutare; contenuti in attesa; registro delle chiamate), `/app/login`, `/app/registrati`, `/app/cambia-password`;
- nello Studio, i piani (`piani.json`, `STUDIO_PIANO`) applicati a tutta l'app, con una sola utenza tecnica; l'approvazione dei contenuti nella carta mostro.

**Cosa cambia:**
1. **Login e registrazione nello Studio:** pagine di accesso, registrazione con la scelta degli strumenti, uscita, cambio password; gli utenti sono quelli dell'API, non un archivio nuovo dello Studio. Ogni utente vede solo gli strumenti approvati (oggi il piano vale per tutti).
2. **Strumenti per utente:** dove l'API conserva gli strumenti chiesti e quelli approvati, e come lo Studio li legge. Da decidere all'avvio: se i piani di `piani.json` restano come scorciatoie per scegliere più strumenti insieme.
3. **Pagina di amministrazione nello Studio** (visibile solo agli admin), con tutto ciò che fa oggi `/app/admin`: richieste di registrazione con gli strumenti chiesti (approva, rifiuta, cambia gli strumenti), utenti e utenze tecniche (revoca, riattiva, nuove credenziali), contenuti in attesa di pubblicazione, registro delle chiamate.
4. **Le chiamate all'API per conto dell'utente:** oggi lo Studio usa un'unica utenza tecnica, quindi i contenuti risultano suoi. Da decidere all'avvio come lo Studio chiama per conto di chi ha fatto l'accesso (proprietario dei contenuti e quote).

**Prove:** registrazione con alcuni strumenti, accesso rifiutato prima dell'approvazione, approvazione dalla pagina di amministrazione, strumenti visibili solo quelli approvati, revoca; tutto con utenti di prova creati e poi revocati.

**Decisioni da prendere prima di partire:** i punti 2 e 4; se la ricerca globale della webui (`/app/ricerca`) va portata nello Studio.

**Stato (5/12/2026): fatta.** Scelte dell'utente:
- token dell'utente;
- strumenti nell'API, con i piani come scorciatoie;
- contenuti esistenti all'admin;
- ricerca globale come strumento dello Studio.

Cosa è stato fatto:
- **API:**
  - grant `password` di `/oauth2/token`, solo per i client con lo scope `prima-parte`, e rinnovo del token dell'utente con le credenziali dello Studio;
  - colonne `utenti.strumenti_richiesti` e `strumenti_approvati` (migrazione `2026-12-05_utenti_strumenti.sql`, applicata);
  - endpoint REST (`internal/amministrazione`) descritti nello swagger: `GET /rest/io`, `POST /rest/io/password`, `POST /rest/registrazioni` (scope `prima-parte`), `/rest/admin/utenti`, `/client`, `/tier`, `/registro` (scope `admin`). La password provvisoria e il client_secret si restituiscono una volta all'admin, oltre che per email.
- **Studio** (`apps/condiviso/accesso.go`):
  - pagine `/accesso`, `/registrati` (strumenti e piani come scorciatoie) e `/password` (obbligatoria con la password provvisoria);
  - sessione sul server con un cookie HttpOnly;
  - un router per utente con il suo token e i suoi strumenti, quindi archivio, contenuti e quote dell'utente;
  - strumenti Amministrazione (solo admin) e Ricerca;
  - `STUDIO_ACCESSO=tecnico` per lavorare come prima.
- **Strumento** `cmd/amministra`: applica SQL, dà lo scope `prima-parte`, elenca gli admin, trasferisce i contenuti di un client a un utente.
- **Dati:**
  - all'utenza tecnica dello Studio è stato dato lo scope `prima-parte`;
  - 7 contenuti, 103 documenti e 93 immagini sono passati a `admin@quintaedizione.local`, con i backup prima.
- **Prove:** `prova-fase6.html` 27/27 (con un utente di prova rimasto revocato), pagine (`prova-fase6-ui.html`) 13/13, trasferimento verificato, test Go su grant e strumenti.

**Cosa è emerso dallo studio del codice (25/11/2026):**
- le azioni dell'amministratore (approva o rifiuta una richiesta, revoca, riattiva, nuove credenziali, approva o rifiuta un contenuto) esistono solo come gestori delle pagine `/app/admin`, che chiamano direttamente gli archivi: per la pagina di amministrazione dello Studio servono **endpoint REST nuovi** (per esempio `/rest/admin/...`, con lo scope `admin`), che saranno anche ciò che resta dopo la fase 7;
- `POST /oauth2/token` accetta solo le utenze tecniche (`client_credentials`, `refresh_token`); gli utenti hanno solo `/auth/login`, che apre una sessione con un cookie pensata per le pagine della webui. Perché lo Studio chiami l'API **per conto dell'utente** serve un modo per ottenere un token di utente (un grant per lo Studio come applicazione di prima parte, o lo scambio della sessione con un token);
- la registrazione degli utenti c'è già (richiesta → approvazione → password temporanea per email, che scade in un'ora); mancano gli strumenti scelti, da conservare con l'utente;
- oggi tutti i contenuti creati dallo Studio (carte, bozze, personaggi, contenuti nel database) appartengono all'utenza tecnica dello Studio: con gli utenti va deciso a chi passano.

## Fase 7 · Eliminazione della webui `/app` (M)

**Obiettivo:** lo Studio è l'unica interfaccia (decisione dell'utente del 24/11/2026); l'API resta REST, più `/openapi.json` e `/health`.

**Prima di cancellare:** controllare che lo Studio non usi nessuna rotta `/app` o `/auth` (verificato il 24/11/2026: nessuna) e che la fase 6 copra amministrazione, accesso e cambio password.

**Da conservare:** il motore dei moduli generati dallo schema (`internal/webui/transports/modulo_schema.go` e la configurazione dei moduli in `creazione.go`: etichette, valori fissi, passi, riferimenti) serve alla fase 9: si copia in `docs/riferimento/` prima di cancellare (il progetto non è sotto git, quindi una volta tolto non si recupera).

**Cosa si toglie:** `internal/webui` (pagine, motore dei moduli generati dallo schema, PDF delle schede se non serve ad altro), `web/templates`, le rotte e i log di avvio in `cmd/server/main.go`, le parti di `internal/webauth` che servono solo alle pagine; poi i rimandi a `/app` in README, CHANGELOG, swagger (per esempio il registro delle chiamate «consultabile da /app/admin») e nell'email di scadenza della password.

**Prove:** build e test completi, l'API si avvia senza template, `/app/...` risponde 404, lo Studio passa le sue prove.

**Stato (5/12/2026): fatta.**
- **Archiviato prima di cancellare:** `docs/riferimento/webui-eliminata-2026-12-05.zip` (34 file: `internal/webui`, `internal/webauth`, `web`) e il motore dei moduli come testo in `docs/riferimento/moduli-dallo-schema/`, con un `README.md` che spiega cosa c'è.
- **Tolti:** `internal/webui`, `internal/webauth`, `web/`; in `cmd/server/main.go` il collegamento, le rotte, i log di avvio e le variabili `WEBUI_TEMPLATES_DIR` e `SESSION_COOKIE_SECURE`; l'email di scadenza della password rimanda allo Studio.
- **Spostato:** `POST /auth/registrati` in `internal/amministrazione` (`RegistraPubbliche`). `REFRESH_TOKEN_TTL` ora vale per i refresh token degli utenti (grant `password`).
- **Resta:** la tabella `web_sessions`, non più usata (da togliere con una migrazione, se l'utente vuole).
- **Documenti:** README (accesso degli utenti, `/rest/admin`, `cmd/amministra`, sessione dello Studio), CHANGELOG.
- **Prove:** test Go tutti verdi; dal vivo `/app` e `/auth/login` danno 404, `/auth/registrati` risponde, `/health` e `/openapi.json` 200, 0 violazioni dello swagger, lo Studio passa le sue prove.

## Fase 8 · README di integrazione (S)

**Obiettivo:** una guida per chi vuole collegare un'applicazione a quintaedizione.api, con lo Studio come esempio concreto.

**Contenuti** (in `docs/integrazione.md`, con un rimando dal README):
1. **Registrazione:** utenza tecnica (client M2M) o utente, dallo Studio dopo la fase 6; stati della registrazione e approvazione dell'admin; tier e quote (per esempio 100 chiamate al giorno nel tier base, poi `429`).
2. **Autenticazione:** `POST /oauth2/token` con `client_credentials`, scadenza, refresh token, rinnovo dopo un `401`, scope (`read:all`, `admin`).
3. **Le applicazioni con un proprio server** (come lo Studio):
   - le credenziali restano sul server e il browser chiama un inoltro (`apps/condiviso`, `Inoltro` e `FornitoreToken`);
   - perché il segreto non va mai nel browser.
4. **Il catalogo:** elenchi, dettaglio, filtri, paginazione (`$limit`, `$offset`), ricerca e suggerimenti, cache.
5. **I contenuti degli utenti:**
   - tipi, validazione sullo swagger e come leggere gli errori (`campo: motivo`);
   - ciclo privato → in attesa → pubblico / rifiutato; approvazione con lo scope `admin`;
   - id assegnati dall'archivio.
6. **I calcoli:** `POST /rest/personaggi/calcolo`, `/rest/incontri/calcolo` e `budget-pe`.
7. **Errori e codici:** formato `{"errore": ...}`, 400/401/403/404/409/429/500.
8. **Esempi:** curl, JavaScript (fetch dal server e dal browser tramite inoltro) e Go (con `apps/condiviso`).
9. **Lo swagger come contratto:** dove si trova e come generare un client.

**Prove:** ogni esempio va eseguito davvero contro un'API locale, con un'utenza di prova creata e poi revocata.

## Fase 9 · Moduli guidati per effetti, cure, attacchi e incantesimi (L)

**Obiettivo:** in Classi, Sottoclassi e Privilegi gli effetti, le cure, gli attacchi, le azioni e gli incantesimi dei privilegi si compongono con moduli guidati invece che in JSON (richiesta dell'utente del 24/11/2026). Si sceglie cosa aggiungere e compaiono solo i campi che servono: per esempio effetto → modificatore → «bonus alla classe armatura» → valore e condizione.

**Cosa esiste già:**
- il contratto pubblico `GET /openapi.json` (esito 79), con gli schemi `Effetto`, i 29 tipi di modificatore, `Attacco`, `Cura`, `Azione`, `RiferimentoIncantesimoTratto`;
- il motore della webui che genera i moduli dallo schema (`modulo_schema.go`, conservato dalla fase 7), con la configurazione per i tipi di modificatore guidati voluta dall'utente nella fase 6 del piano frontend;
- `EditorCarte.moduli` nello Studio, che disegna gruppi, liste, scelte e campi condizionali.

**Cosa cambia:** un motore in JavaScript, in `apps/condiviso/comune`, che dallo schema (letto da `/openapi.json`) costruisce le definizioni per `EditorCarte.moduli`: gli `oneOf` e i discriminatori diventano una scelta che fa comparire i campi giusti, gli `enum` delle tendine, i riferimenti a incantesimi e oggetti delle ricerche per nome. Lo usano Classi, Sottoclassi e Privilegi; il JSON resta come «modalità esperta» per chi lo preferisce.

**Prove:** far passare dai moduli tutti i privilegi del catalogo con effetti strutturati e controllare che escano identici (come per i moduli della webui); i casi negativi dell'API devono comparire accanto al campo giusto.

**Stato (2/12/2026): fatta per Classi e Sottoclassi.** Scelte dell'utente: motore generato dallo schema; attacchi, cure e azioni dei privilegi anche nel calcolo della scheda.
- Il motore è `apps/condiviso/comune/moduloschema.js`. Usa la stessa procedura di `modulo_schema.go`, ma nel browser, e modifica sul posto il valore. Lo strumento Classi lo usa per effetti, attacchi, cure e azioni di ogni privilegio; il JSON resta come modalità esperta.
- `GET /openapi.json` perde l'ordine delle proprietà, perché Go serializza le mappe in ordine alfabetico. Il motore dà l'ordine per gli schemi principali (Effetto, Attacco, Cura, Azione, ElementoDanno, TiroSalvezzaEffetto, Formula…); negli altri schemi vengono prima i campi obbligatori. Se servirà un ordine ovunque, il contratto potrebbe pubblicarlo come estensione `x-` (da decidere).
- Gli errori dell'API arrivano a `Database.pannello` (opzione `errori`). Il percorso «proprietà-di-classe/i/tratti-di-classe/j/…» porta al campo.
- Calcolo: `Tratto.attacchi` → `attacchi[]` con tipo «Privilegio»; `Tratto.cure` e `Tratto.azioni` → `privilegi[].azioni`. Vale per tutti i tratti: classi, sottoclassi, specie, lignaggi e talenti.
- Prove: 51 tratti del catalogo identici dopo i moduli; una classe composta nello strumento, rifiutata dall'API per un consumo di risorsa vuoto con l'errore accanto al campo, poi salvata e tolta; il Soffio e Recuperare energie nella scheda calcolata e collegata. Prova nel browser 19/19, test Go superati, 0 violazioni dello swagger.
- Stesso giorno, su richiesta dell'utente, gli altri strumenti, con i moduli **accanto** agli effetti guidati già presenti:
  - Talenti: nei benefici.
  - Specie: in `tratto.avanzate`, uniti agli effetti guidati al salvataggio.
  - Oggetti: gli `effetti-magici` nella forma dell'API, modificabili.
  - Incantesimi: `effetto-incantesimo`, che prima non si inviava.
  - Prove nel browser: 18/18 negli strumenti, 19/19 in Classi, più le prove di Specie (15/15) e Oggetti (13/13).
- 5/12/2026, scelte dell'utente:
  - il contratto pubblica l'ordine delle proprietà (`x-ordine`) e il motore lo usa;
  - i Mostri hanno i moduli dello schema nei tratti e negli effetti al colpo degli attacchi, accanto ai loro moduli scritti a mano;
  - nella scheda collegata si modificano anche Effetto e Maestria degli attacchi.
  - La prova dei Mostri è stata fatta senza database: il database non accettava connessioni dall'API di prova. Mancano la validazione dell'API e l'andata e ritorno sul catalogo dei mostri.
- 5/12/2026, sette estensioni del modello volute dall'utente: bersaglio, colonna della classe nelle formule, effetti collegati, innesco, iniziativa, critico, modifiche agli incantesimi (vedi CHANGELOG). I moduli dello schema le mostrano senza codice in più; in Classi la colonna si sceglie da un elenco (`ModuloSchema.opzioni`). Provate con i test Go e nel browser senza database (`prova-modello-ui.html`, 8/8). Da ripetere con il database: salvataggio di una classe con i campi nuovi e scheda calcolata dall'API.
- Da valutare: le specie prese dal catalogo non portano con sé le parti strutturate dei tratti (es. il Soffio), perché `fonteDa` tiene solo i testi. Si potrebbero copiare in `tratto.avanzate`.

## Fase 10 · Alternativa agli iframe dello Studio (M)

**Obiettivo:** il guscio dello Studio oggi apre ogni strumento in un iframe della stessa origine (richiesta dell'utente del 24/11/2026 di valutare un approccio più sicuro).

**Cosa si sa già:** gli iframe della stessa origine non isolano niente (uno strumento può leggere il guscio e gli altri strumenti); i rischi concreti sono lo Studio incorniciato da un altro sito e i messaggi tra le schede (oggi controllano l'origine).

**Strade, da scegliere all'avvio:**
1. **subito, in ogni caso:** intestazioni `Content-Security-Policy: frame-ancestors 'self'` e `X-Frame-Options: SAMEORIGIN` su tutte le pagine dello Studio, permessi minimi degli iframe;
2. **pagine normali:** ogni strumento è una pagina vera e il guscio diventa una barra di navigazione; niente iframe, ma passando da uno strumento all'altro la pagina si ricarica e le modifiche non salvate vanno gestite (avviso o bozza automatica); i passaggi tra strumenti (generatore → carta mostro, personaggio → scheda) restano con `sessionStorage`;
3. **una sola pagina:** gli strumenti diventano moduli caricati al bisogno nello stesso documento; è la più pulita ma la più costosa, perché gli strumenti condividono id e stili.

Proposta: la 1 subito (può entrare già nella fase 6, insieme al login), poi la 2.

**Prove:** lo Studio non si apre dentro una pagina di un'altra origine; ogni strumento funziona da solo; i passaggi tra strumenti e le prove esistenti passano.

---

## Cose trasversali

- **Piani dello Studio** (`piani.json`): i nuovi strumenti entrano nei piani.

  | Piano | Strumenti nuovi |
  |---|---|
  | `admin` | tutti |
  | `carte` | classi, generatore |
  | `master` | generatore, personaggi (per i PNG) |
  | `giocatore` | personaggi |

- **Sezione «Database» comune:** oggi vive nell'editor delle carte mostro. Con classi, personaggi e generatore conviene spostarla in `apps/condiviso/comune` e riusarla.
- **Ogni modifica all'API** porta con sé swagger, modello Go, controlli dei contenuti, test, CHANGELOG e una prova negativa sulle chiavi JSON (vedi gli esiti del modello dati).
- **Prove dello Studio:** sempre su un archivio temporaneo e su un'API di prova quando il modello cambia. Si cancellano solo i contenuti creati dalla prova.

---

## Punti aperti

Non bloccano le fasi 6-8. Aggiornati il 24/11/2026.

| Punto | Cosa manca | Chi | Stato |
|---|---|---|---|
| Habitat dei mostri del catalogo | Rivedere la bozza `assets/srd/habitat_mostri.csv` (336 mostri, scritta a memoria sul Manuale dei mostri 2024: certezza alta 118, media 179, bassa 39; conviene partire dalle «bassa»). Dopo la revisione si carica nella tabella `mostri_habitat`, oggi vuota, con `python assets/srd/habitat_mostri_sql.py` | utente, poi caricamento | chiuso il 25/11/2026: rivista dall'utente (tutte le righe a certezza alta; corretti «collina» → colline per i draghi d'argento e «marino» → sottomarino per la piovra) e caricata: 636 associazioni per 331 mostri, verificate dall'API (habitat del mostro e filtri di mostri e incontri, 0 violazioni) |
| Sintesi dei 41 incantesimi | Rileggere le sintesi scritte a mano per gli incantesimi che non entrano in una carta (`assets/srd/sintesi_incantesimi.json`): Alleato planare, Allucinazione di forza, Alterare se stesso, Animare morti, Animare oggetti, Antipatia/simpatia, Bocca magica, Controllare acqua, Creare non morti, Desiderio, Elementalismo, Forma eterea, Gabbia di forza, Giara magica, Glifo di interdizione, Illusione programmata, Immagine maggiore, Imprigionare, Individuazione dei pensieri, Legame planare, Mano arcana, Metamorfosi pura, Modificare memoria, Muovere il terreno, Muro di ghiaccio, Muro di pietra, Muro prismatico, Palla di fuoco ritardata, Portale, Proibizione, Proiezione astrale, Reggia meravigliosa, Santificare, Sfera congelante, Simbolo, Telecinesi, Teletrasporto, Terremoto, Trova cavalcatura, Trova famiglio, Vigilanza e interdizione | utente | in revisione |
| Esito 84 | Capire quali informazioni vanno in `ProprietaLivelloClasse.modificatori-velocita` rispetto ai modificatori di velocità dei privilegi; intanto lo strumento Classi non lo compila (`docs/esiti-modello-dati.md`) | da decidere | aperto |
| Privilegi con la stessa logica (6/12/2026) | Richiesta dell'utente dopo il caso delle «Ricette rinvigorenti»: sottoclasse con tabella e opzioni come la classe, opzioni con le parti di un tratto, prove e ingredienti (`ProvaRichiesta`, `IngredienteRichiesto`), calcolo allineato (vedi CHANGELOG). Poi le segnalazioni sul creatore di classi (tipo di incantatore con slot SRD, «terzo», punti ferita, caratteristica a scelta, lista propria, colonne con privilegio obbligatorio). Test Go e prove nel browser superati | utente | da provare nello Studio |
