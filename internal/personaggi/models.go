// Package personaggi calcola la scheda di un personaggio dalle sue scelte.
//
// Il personaggio (schema Personaggio dello swagger) contiene solo ciò che il
// giocatore decide: classe e livello, specie, background, punteggi,
// competenze, talenti, equipaggiamento, incantesimi. La scheda (schema
// SchedaPersonaggio) è ciò che ne deriva, calcolato dai dati strutturati del
// catalogo: modificatori di tratti, specie, talenti e oggetti, risorse per
// livello, slot, attacchi delle armi impugnate. Ciò che nel catalogo è solo
// testo arriva in scheda come testo, e la scheda lo dichiara (Copertura).
package personaggi

import "fmt"

// TipoContenuto è il tipo di contenuto dell'archivio per i personaggi.
const TipoContenuto = "personaggio"

// Metodi di assegnazione dei punteggi.
const (
	MetodoSerieStandard = "serie standard"
	MetodoAcquisto      = "acquisto a punti"
	MetodoLibero        = "libero"
)

// Metodi per i punti ferita.
const (
	PuntiFeritaFissi  = "fissi"
	PuntiFeritaTirati = "tirati"
)

// Caratteristiche nell'ordine della scheda.
var Caratteristiche = []string{"Forza", "Destrezza", "Costituzione", "Intelligenza", "Saggezza", "Carisma"}

// AbilitaScheda: le diciotto abilità con la loro caratteristica.
var AbilitaScheda = []struct{ Nome, Caratteristica string }{
	{"Acrobazia", "Destrezza"}, {"Addestrare Animali", "Saggezza"}, {"Arcano", "Intelligenza"}, {"Atletica", "Forza"},
	{"Furtività", "Destrezza"}, {"Indagare", "Intelligenza"}, {"Inganno", "Carisma"}, {"Intimidire", "Carisma"},
	{"Intrattenere", "Carisma"}, {"Intuizione", "Saggezza"}, {"Medicina", "Saggezza"}, {"Natura", "Intelligenza"},
	{"Percezione", "Saggezza"}, {"Persuasione", "Carisma"}, {"Rapidità di mano", "Destrezza"}, {"Religione", "Intelligenza"},
	{"Sopravvivenza", "Saggezza"}, {"Storia", "Intelligenza"},
}

// Personaggio: le scelte del giocatore.
type Personaggio struct {
	Nome string `json:"nome"`
	// Classi: la prima è la classe iniziale; le altre sono quelle prese
	// avanzando di livello (multiclasse). Il livello complessivo è la somma
	// dei loro livelli
	Classi       []ClassePersonaggio `json:"classi"`
	IDSpecie     string              `json:"id-specie,omitempty"`
	IDLignaggio  string              `json:"id-lignaggio,omitempty"`
	IDBackground string              `json:"id-background,omitempty"`
	Allineamento string              `json:"allineamento,omitempty"`
	// Punteggi: i sei valori prima di ogni aumento, e il metodo con cui sono
	// stati ottenuti
	Punteggi Punteggi `json:"punteggi"`
	// AumentiBackground: +2 e +1, oppure +1 a tre, tra le caratteristiche
	// che il background indica
	AumentiBackground []Aumento `json:"aumenti-background,omitempty"`
	// AumentiCaratteristica: i punti dati dal talento "Aumento dei punteggi
	// di caratteristica" e simili
	AumentiCaratteristica []Aumento `json:"aumenti-caratteristica,omitempty"`
	// CompetenzeAbilita: le abilità scelte (classi, specie, talenti); quelle
	// date dal background si aggiungono da sole
	CompetenzeAbilita []string `json:"competenze-abilità,omitempty"`
	MaestrieAbilita   []string `json:"maestrie-abilità,omitempty"`
	// Talenti: oltre a quello dato dal background. I talenti si possono
	// indicare anche come risposta alla scelta che li dà (Scelte): in quel
	// caso la scheda ne controlla la categoria
	Talenti []string `json:"talenti,omitempty"`
	// Scelte: le risposte alle scelte dei tratti (Scelta.id del catalogo)
	Scelte          []RispostaScelta   `json:"scelte,omitempty"`
	PuntiFerita     *PuntiFeritaScelta `json:"punti-ferita,omitempty"`
	Equipaggiamento []OggettoPosseduto `json:"equipaggiamento,omitempty"`
	Lingue          []string           `json:"lingue,omitempty"`
	Monete          *Monete            `json:"monete,omitempty"`
	Aspetto         string             `json:"aspetto,omitempty"`
	Storia          string             `json:"storia,omitempty"`
	// Ruolo: "giocatore" (anche quando manca) o "png", un personaggio non
	// giocante del master; le regole del calcolo sono le stesse
	Ruolo   string   `json:"ruolo,omitempty"`
	NotePNG *NotePNG `json:"note-png,omitempty"`
}

// Ruoli di un personaggio (Personaggio.ruolo).
const (
	RuoloGiocatore = "giocatore"
	RuoloPNG       = "png"
)

// NotePNG: ciò che serve al master per usare un personaggio non giocante.
type NotePNG struct {
	RuoloNellaTrama string `json:"ruolo-nella-trama,omitempty"`
	// Atteggiamento: "amichevole", "indifferente" o "ostile" (regole 2024)
	Atteggiamento string `json:"atteggiamento,omitempty"`
	Luogo         string `json:"luogo,omitempty"`
	Segreti       string `json:"segreti,omitempty"`
}

// RuoloEffettivo: il ruolo, con giocatore quando manca.
func (p Personaggio) RuoloEffettivo() string {
	if p.Ruolo == "" {
		return RuoloGiocatore
	}
	return p.Ruolo
}

// ClassePersonaggio è una classe scelta, con il livello raggiunto.
type ClassePersonaggio struct {
	IDClasse      string `json:"id-classe"`
	Livello       int    `json:"livello"`
	IDSottoclasse string `json:"id-sotto-classe,omitempty"`
	// Incantesimi: quelli preparati (e i trucchetti conosciuti) con questa
	// classe: ognuno usa la caratteristica da incantatore della sua classe
	Incantesimi []string `json:"incantesimi,omitempty"`
	// TiriDadoVita: con i punti ferita tirati, il risultato del dado vita di
	// questa classe per ogni suo livello; la classe iniziale ne ha uno in
	// meno, perché al 1º livello complessivo vale il massimo che il dado dà
	TiriDadoVita []int `json:"tiri-dado-vita,omitempty"`
}

// RispostaScelta è la risposta a una scelta di un tratto: gli id dei talenti
// per una scelta di talento, i nomi delle opzioni per una scelta che le ha,
// altrimenti il nome di un'abilità, di una caratteristica o di una lingua.
type RispostaScelta struct {
	IDScelta string   `json:"id-scelta"`
	Valori   []string `json:"valori"`
}

// LivelloTotale è il livello complessivo: la somma dei livelli delle classi.
func (p Personaggio) LivelloTotale() int {
	totale := 0
	for _, c := range p.Classi {
		totale += c.Livello
	}
	return totale
}

type Punteggi struct {
	Metodo       string `json:"metodo"`
	Forza        int    `json:"forza"`
	Destrezza    int    `json:"destrezza"`
	Costituzione int    `json:"costituzione"`
	Intelligenza int    `json:"intelligenza"`
	Saggezza     int    `json:"saggezza"`
	Carisma      int    `json:"carisma"`
}

// Valori restituisce i punteggi per nome di caratteristica.
func (p Punteggi) Valori() map[string]int {
	return map[string]int{"Forza": p.Forza, "Destrezza": p.Destrezza, "Costituzione": p.Costituzione,
		"Intelligenza": p.Intelligenza, "Saggezza": p.Saggezza, "Carisma": p.Carisma}
}

type Aumento struct {
	Caratteristica string `json:"caratteristica"`
	Valore         int    `json:"valore"`
}

// PuntiFeritaScelta: con "tirati" i tiri stanno in ogni classe (TiriDadoVita).
type PuntiFeritaScelta struct {
	Metodo string `json:"metodo"`
}

type OggettoPosseduto struct {
	IDOggetto    string `json:"id-oggetto"`
	Quantita     int    `json:"quantità,omitempty"`
	Equipaggiato bool   `json:"equipaggiato,omitempty"`
	InSintonia   bool   `json:"in-sintonia,omitempty"`
	// Posto: dove il personaggio porta l'oggetto in uso (mani, cintura,
	// corpo, testa, collo, altro); per la scheda da stampare, non per il calcolo
	Posto string `json:"posto,omitempty"`
	// IDOggettoBase: per un'arma o un'armatura magica, quale dei suoi
	// oggetti base (proprietà-magiche.oggetti-base) è questo esemplare
	IDOggettoBase string `json:"id-oggetto-base,omitempty"`
}

type Monete struct {
	Rame     int `json:"rame,omitempty"`
	Argento  int `json:"argento,omitempty"`
	Electrum int `json:"electrum,omitempty"`
	Oro      int `json:"oro,omitempty"`
	Platino  int `json:"platino,omitempty"`
}

// ---------------------------------------------------------------------------
// Scheda calcolata
// ---------------------------------------------------------------------------

// Scheda è ciò che deriva dalle scelte (schema SchedaPersonaggio).
type Scheda struct {
	Nome string `json:"nome"`
	// Ruolo: giocatore o png (Personaggio.ruolo)
	Ruolo string `json:"ruolo"`
	// Classi: nell'ordine delle scelte, la prima è quella iniziale
	Classi            []ClasseScheda         `json:"classi"`
	Specie            *Riferimento           `json:"specie,omitempty"`
	Lignaggio         *Riferimento           `json:"lignaggio,omitempty"`
	Background        *Riferimento           `json:"background,omitempty"`
	Livello           int                    `json:"livello"`
	BonusCompetenza   int                    `json:"bonus-competenza"`
	Caratteristiche   []CaratteristicaScheda `json:"caratteristiche"`
	Abilita           []AbilitaCalcolata     `json:"abilità"`
	PercezionePassiva int                    `json:"percezione-passiva"`
	PuntiFerita       PuntiFeritaScheda      `json:"punti-ferita"`
	ClasseArmatura    ClasseArmaturaScheda   `json:"classe-armatura"`
	Iniziativa        int                    `json:"iniziativa"`
	Velocita          []VelocitaScheda       `json:"velocità"`
	Taglia            string                 `json:"taglia,omitempty"`
	Competenze        CompetenzeScheda       `json:"competenze"`
	Attacchi          []AttaccoScheda        `json:"attacchi"`
	AttacchiPerAzione int                    `json:"attacchi-per-azione"`
	Incantesimi       *IncantesimiScheda     `json:"incantesimi,omitempty"`
	Risorse           []RisorsaScheda        `json:"risorse"`
	// Valori: i valori della tabella delle classi (Danni dell'Ira, Dado di
	// Arti Marziali), che non si spendono
	Valori    []ValoreScheda     `json:"valori"`
	Privilegi []PrivilegioScheda `json:"privilegi"`
	// TalentiSpettanti: i talenti che il personaggio può scegliere al suo
	// livello, uno per voce; non comprende quello del background
	TalentiSpettanti []TalentoSpettante `json:"talenti-spettanti"`
	// Scelte: le scelte che i tratti del personaggio chiedono al suo
	// livello, con ciò che è stato risposto
	Scelte          []SceltaScheda  `json:"scelte"`
	Difese          []VoceScheda    `json:"difese"`
	Sensi           []VoceScheda    `json:"sensi"`
	Lingue          []VoceScheda    `json:"lingue"`
	Equipaggiamento []OggettoScheda `json:"equipaggiamento"`
	// AltriEffetti: i modificatori strutturati che la scheda non somma a un
	// valore (vantaggi, danni aggiuntivi, effetti che valgono solo a certe
	// condizioni): si leggono, non si calcolano
	AltriEffetti []EffettoScheda `json:"altri-effetti"`
	// Avvisi: ciò che nelle scelte non torna con le regole, senza impedire
	// il calcolo
	Avvisi    []string  `json:"avvisi"`
	Copertura Copertura `json:"copertura"`
}

// Origine dice da dove viene una voce della scheda: una classe, una
// sottoclasse (con la classe a cui appartiene), la specie, il lignaggio, un
// talento, un oggetto, oppure una scelta scritta dal giocatore.
type Origine struct {
	// Tipo: "Classe", "Sottoclasse", "Specie", "Lignaggio", "Talento",
	// "Oggetto" o "Personaggio"
	Tipo string `json:"tipo"`
	ID   string `json:"id,omitempty"`
	Nome string `json:"nome"`
	// Livello: per classi e sottoclassi, il livello di classe a cui la voce
	// si ottiene
	Livello int `json:"livello,omitempty"`
	// IDClasse e Classe: per le sottoclassi la classe a cui appartengono, per
	// le classi la classe stessa
	IDClasse string `json:"id-classe,omitempty"`
	Classe   string `json:"classe,omitempty"`
}

// TalentoSpettante è un talento che un privilegio o un tratto fa scegliere.
type TalentoSpettante struct {
	// Categoria: "Qualsiasi", "Origine", "Stile di combattimento" o "Dono
	// Epico" (i nomi delle categorie dei talenti)
	Categoria string `json:"categoria"`
	// IDScelta: la scelta del catalogo a cui rispondere
	IDScelta string  `json:"id-scelta,omitempty"`
	Origine  Origine `json:"origine"`
}

// SceltaScheda è una scelta che un tratto chiede, con le risposte date.
// FiltroIncantesimiScheda: livello e liste di classe di una scelta di incantesimo
type FiltroIncantesimiScheda struct {
	Livello *int     `json:"livello,omitempty"`
	Classi  []string `json:"classi,omitempty"`
}

type SceltaScheda struct {
	IDScelta string `json:"id-scelta,omitempty"`
	// Categoria: quella di Scelta ("Talento", "Abilità", "Caratteristica",
	// "Lingua", "Tipo di danno", ...)
	Categoria        string `json:"categoria"`
	CategoriaTalento string `json:"categoria-talento,omitempty"`
	// FiltroIncantesimi e SostituisceIncantesimi: per le scelte di categoria
	// "Incantesimo" (Scelta.filtro-incantesimi, Scelta.sostituisce-incantesimi)
	FiltroIncantesimi      *FiltroIncantesimiScheda `json:"filtro-incantesimi,omitempty"`
	SostituisceIncantesimi bool                     `json:"sostituisce-incantesimi,omitempty"`
	Descrizione            string                   `json:"descrizione,omitempty"`
	// Tratto: il nome del tratto o del privilegio che chiede la scelta
	Tratto       string `json:"tratto"`
	NumeroScelte int    `json:"numero-scelte"`
	// Opzioni: i nomi delle opzioni, se la scelta le elenca; vuoto se è
	// libera nella categoria
	Opzioni []string `json:"opzioni"`
	// Valori: ciò che il personaggio ha risposto e la scheda ha accettato
	Valori  []string `json:"valori"`
	Origine Origine  `json:"origine"`
	// Sostituzione: per le opzioni di classe e di sottoclasse, quando e quante
	// opzioni scelte si possono cambiare (GruppoOpzioniClasse.sostituzione),
	// in parole: «1 dopo un riposo lungo»
	Sostituzione string `json:"sostituzione,omitempty"`
}

// VoceScheda è una difesa, un senso o una lingua, con la sua origine.
type VoceScheda struct {
	Descrizione string  `json:"descrizione"`
	Origine     Origine `json:"origine"`
}

type Riferimento struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

type ClasseScheda struct {
	ID          string       `json:"id"`
	Nome        string       `json:"nome"`
	Livello     int          `json:"livello"`
	Sottoclasse *Riferimento `json:"sotto-classe,omitempty"`
}

type CaratteristicaScheda struct {
	Caratteristica string `json:"caratteristica"`
	Punteggio      int    `json:"punteggio"`
	Modificatore   int    `json:"modificatore"`
	// TiroSalvezza: il bonus al tiro salvezza, con la competenza se c'è
	TiroSalvezza           int  `json:"tiro-salvezza"`
	CompetenzaTiroSalvezza bool `json:"competenza-tiro-salvezza"`
}

type AbilitaCalcolata struct {
	Abilita        string `json:"abilità"`
	Caratteristica string `json:"caratteristica"`
	// Competenza: "Nessuna", "Competenza" o "Maestria"
	Competenza string `json:"competenza"`
	Valore     int    `json:"valore"`
}

type PuntiFeritaScheda struct {
	Massimi  int    `json:"massimi"`
	DadiVita string `json:"dadi-vita"`
	// DadiVitaPerTipo: gli stessi dadi raggruppati per tipo di dado (d10 del
	// guerriero e del paladino in una riga), per tirarli o segnarli
	DadiVitaPerTipo []DadiVitaTipo `json:"dadi-vita-per-tipo"`
	// TipoDadoPrimoLivello: il dado della classe iniziale, che al 1º livello
	// complessivo vale il massimo invece di essere tirato
	TipoDadoPrimoLivello string `json:"tipo-dado-primo-livello"`
	// PerLivello: ciò che ogni livello aggiunge al dado vita (Costituzione e
	// bonus per livello di tratti e talenti)
	PerLivello int `json:"per-livello"`
	// BonusFisso: punti ferita che tratti e talenti danno una volta sola
	BonusFisso int    `json:"bonus-fisso"`
	Metodo     string `json:"metodo"`
	// Dettaglio: come si arriva al totale
	Dettaglio string `json:"dettaglio"`
}

// DadiVitaTipo: quanti dadi vita di un tipo ha il personaggio, e da quali classi
type DadiVitaTipo struct {
	TipoDiDado   string   `json:"tipo-di-dado"`
	NumeroDiDadi int      `json:"numero-di-dadi"`
	Classi       []string `json:"classi"`
}

type ClasseArmaturaScheda struct {
	Valore    int    `json:"valore"`
	Scudo     bool   `json:"scudo"`
	Dettaglio string `json:"dettaglio"`
}

type VelocitaScheda struct {
	Tipo   string  `json:"tipo"`
	Valore float64 `json:"valore"`
	Unita  string  `json:"unità-di-misura"`
}

type CompetenzeScheda struct {
	Armature  []string `json:"armature"`
	Armi      string   `json:"armi"`
	Strumenti []string `json:"strumenti"`
}

// MaestriaScheda: la maestria di un'arma che il personaggio può usare
type MaestriaScheda struct {
	ID          string `json:"id"`
	Nome        string `json:"nome"`
	Descrizione string `json:"descrizione,omitempty"`
}

type AttaccoScheda struct {
	Nome string `json:"nome"`
	// Maestria: la maestria dell'arma, se il personaggio ha la padronanza delle armi
	Maestria *MaestriaScheda `json:"maestria,omitempty"`
	// Tipo: Arma, Colpo senz'armi, Incantesimo, Oggetto magico
	Tipo string `json:"tipo,omitempty"`
	// Bonus: del tiro per colpire; nil se non c'è (tiro salvezza, colpo
	// automatico come Dardo incantato)
	Bonus        *int                `json:"bonus,omitempty"`
	TiroSalvezza *TiroSalvezzaScheda `json:"tiro-salvezza,omitempty"`
	// Danno: es. "1d8 + 3 Tagliente"
	Danno      string `json:"danno"`
	Competente bool   `json:"competente"`
	// per incantesimi e oggetti magici
	Fonte   string `json:"fonte,omitempty"`
	Livello *int   `json:"livello,omitempty"`
	Gittata string `json:"gittata,omitempty"`
	// Critico: il risultato minimo del d20 per un colpo critico, se è meno di 20
	Critico int    `json:"critico,omitempty"`
	Uso     string `json:"uso,omitempty"`
	Note    string `json:"note,omitempty"`
}

// TiroSalvezzaScheda: il tiro salvezza di un attacco da incantesimo.
type TiroSalvezzaScheda struct {
	Caratteristica   string `json:"caratteristica"`
	ClasseDifficolta *int   `json:"classe-difficoltà,omitempty"`
	AlSuccesso       string `json:"al-successo,omitempty"`
}

// IncantesimiScheda: gli slot sono comuni, gli incantesimi di ogni classe
// hanno la loro sezione.
type IncantesimiScheda struct {
	// Slot: quelli dati dal privilegio Incantesimi. Con più classi che lo
	// hanno vengono dalla tabella "Incantatore multiclasse", al livello
	// LivelloDaIncantatore
	Slot                 []SlotScheda `json:"slot"`
	LivelloDaIncantatore int          `json:"livello-da-incantatore,omitempty"`
	// SlotDelPatto: quelli della Magia del patto, che restano a parte
	SlotDelPatto []SlotScheda              `json:"slot-del-patto,omitempty"`
	PerClasse    []IncantesimiClasseScheda `json:"per-classe"`
	// DaTratti: gli incantesimi di specie, lignaggi e talenti, una sezione per
	// fonte con la sua caratteristica da incantatore (quelli dei privilegi di
	// classe e sottoclasse stanno nella sezione della classe)
	DaTratti []IncantesimiFonteScheda `json:"da-tratti,omitempty"`
}

// IncantesimiFonteScheda: gli incantesimi dati da una specie (con il suo
// lignaggio) o da un talento, tutti sempre preparati.
type IncantesimiFonteScheda struct {
	Fonte            Origine             `json:"fonte"`
	Caratteristica   string              `json:"caratteristica,omitempty"`
	Modificatore     *int                `json:"modificatore,omitempty"`
	ClasseDifficolta *int                `json:"classe-difficoltà,omitempty"`
	BonusAttacco     *int                `json:"bonus-attacco,omitempty"`
	Elenco           []IncantesimoScheda `json:"elenco"`
}

// IncantesimiClasseScheda: gli incantesimi preparati con una classe, con la
// sua caratteristica da incantatore.
type IncantesimiClasseScheda struct {
	Classe           Riferimento `json:"classe"`
	Caratteristica   string      `json:"caratteristica,omitempty"`
	Modificatore     *int        `json:"modificatore,omitempty"`
	ClasseDifficolta *int        `json:"classe-difficoltà,omitempty"`
	BonusAttacco     *int        `json:"bonus-attacco,omitempty"`
	Preparati        int         `json:"incantesimi-preparati"`
	Trucchetti       int         `json:"trucchetti-conosciuti"`
	// LivelloMassimo: il livello più alto degli incantesimi che la classe,
	// al suo livello, può preparare
	LivelloMassimo int                 `json:"livello-massimo"`
	Elenco         []IncantesimoScheda `json:"elenco"`
}

type SlotScheda struct {
	Livello int `json:"livello"`
	Numero  int `json:"numero"`
}

type IncantesimoScheda struct {
	ID              string `json:"id"`
	Nome            string `json:"nome"`
	Livello         int    `json:"livello"`
	TempoDiLancio   string `json:"tempo-di-lancio,omitempty"`
	Gittata         string `json:"gittata,omitempty"`
	Durata          string `json:"durata,omitempty"`
	Concentrazione  bool   `json:"concentrazione"`
	Rituale         bool   `json:"rituale"`
	Materiale       bool   `json:"materiale"`
	SemprePreparato bool   `json:"sempre-preparato"`
	// Fonte: il tratto che lo dà, se non è una scelta della classe (es.
	// «Incantesimi del Circolo della Terra», «Elfo alto»)
	Fonte string `json:"fonte,omitempty"`
	// SenzaSlot: la risorsa che si consuma per lanciarlo senza slot, se c'è
	// (es. «Passo velato (senza slot)», una volta per riposo lungo)
	SenzaSlot string `json:"senza-slot,omitempty"`
	// Modifiche: ciò che i modificatori TipoModIncantesimo hanno cambiato
	// (già applicato agli altri campi), con il tratto da cui vengono
	Modifiche []string `json:"modifiche,omitempty"`
	// scuola e classi dell'incantesimo, per i filtri dei TipoModIncantesimo
	scuola string
	classi []string
}

type RisorsaScheda struct {
	Nome    string  `json:"nome"`
	Massimo int     `json:"massimo"`
	Origine Origine `json:"origine"`
	// Recupero: "riposo breve", "riposo lungo", "alba" o vuoto
	Recupero string `json:"recupero,omitempty"`
}

// ValoreScheda è un valore della tabella di una classe al livello del
// personaggio: un intero ("2") o un dado ("1d8").
type ValoreScheda struct {
	Nome    string  `json:"nome"`
	Valore  string  `json:"valore"`
	Origine Origine `json:"origine"`
}

type PrivilegioScheda struct {
	Nome string `json:"nome"`
	// Origine: la classe, la sottoclasse, la specie, il lignaggio o il
	// talento che dà il privilegio
	Origine     Origine `json:"origine"`
	Descrizione string  `json:"descrizione,omitempty"`
	// Sintesi: la descrizione breve per le schede da stampare (Tratto.sintesi)
	Sintesi string `json:"sintesi,omitempty"`
	// TipoAzione: azione, azione bonus, reazione…; vuoto per «Nessuna»
	TipoAzione string `json:"tipo-azione,omitempty"`
	// Strutturato: il catalogo ne dà effetti, risorse, attacchi, cure, scelte
	// o incantesimi oltre al testo
	Strutturato bool `json:"strutturato"`
	// InPiuClassi: un privilegio con lo stesso nome viene da più di una
	// classe; l'SRD di norma non li rende cumulativi
	InPiuClassi bool `json:"in-più-classi,omitempty"`
	// RegolaMulticlasse: la regola speciale che l'SRD dà al privilegio nel
	// multiclasse (Tratto.regola-multiclasse), se ne ha una
	RegolaMulticlasse string `json:"regola-multiclasse,omitempty"`
	// Azioni: le cure e le azioni strutturate del privilegio (Tratto.cure,
	// Tratto.azioni), calcolate: cosa fa, con quale azione e cosa costa
	Azioni []AzionePrivilegio `json:"azioni,omitempty"`
	// Requisiti: le prove e gli ingredienti che il privilegio chiede
	// (Tratto.prove, Tratto.ingredienti), in parole: «Preparazione: prova di
	// Atletica CD 12; se fallisce, l'ingrediente diventa inutilizzabile.»
	Requisiti []string `json:"requisiti,omitempty"`
}

// AzionePrivilegio: una cura o un'azione di un privilegio, in parole.
type AzionePrivilegio struct {
	Nome string `json:"nome"`
	// TipoAzione: quella della cura o dell'azione, o del privilegio se non la dice
	TipoAzione string `json:"tipo-azione,omitempty"`
	// Testo: es. «Recupera 1d10 + 3 PF (1 Recuperare energie).»
	Testo string `json:"testo"`
}

type OggettoScheda struct {
	ID           string `json:"id"`
	Nome         string `json:"nome"`
	Quantita     int    `json:"quantità"`
	Equipaggiato bool   `json:"equipaggiato"`
	InSintonia   bool   `json:"in-sintonia"`
	NomeBase     string `json:"oggetto-base,omitempty"`
	// Posto: dove lo porta (OggettoPosseduto.posto), se indicato
	Posto string `json:"posto,omitempty"`
}

type EffettoScheda struct {
	Origine     Origine `json:"origine"`
	Descrizione string  `json:"descrizione"`
}

// Copertura dice quanta parte della scheda viene dai dati strutturati.
type Copertura struct {
	Privilegi             int `json:"privilegi"`
	PrivilegiSoloTesto    int `json:"privilegi-solo-testo"`
	ModificatoriApplicati int `json:"modificatori-applicati"`
	ModificatoriSoloLetti int `json:"modificatori-solo-letti"`
}

// ErrRichiesta è un errore nelle scelte del personaggio (HTTP 400).
type ErrRichiesta struct{ Messaggio string }

func (e *ErrRichiesta) Error() string { return e.Messaggio }

func errRichiesta(formato string, args ...interface{}) error {
	return &ErrRichiesta{Messaggio: fmt.Sprintf(formato, args...)}
}

// Generi delle voci del catalogo che il calcolo legge.
const (
	GenereClasse      = "classe"
	GenereSottoclasse = "sottoclasse"
	GenereSpecie      = "specie"
	GenereBackground  = "background"
	GenereTalento     = "talento"
	GenereOggetto     = "oggetto"
	GenereIncantesimo = "incantesimo"
	GenereMaestria    = "maestria"
	GenereRegola      = "regola"

	// IDRegolaIncantatoreMulticlasse: la regola con la tabella degli slot
	IDRegolaIncantatoreMulticlasse = "incantatore-multiclasse-dnd-2024"
	// MaxClassi: quante classi può avere un personaggio
	MaxClassi = 6
)
