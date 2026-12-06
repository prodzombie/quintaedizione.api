package oggetti

import (
	"encoding/json"

	"quintaedizione.api/internal/common"
)

// ---------------------------------------------------------------------------
// Enum: TipoOggetto
// ---------------------------------------------------------------------------

// TipoOggetto rappresenta il tipo discriminatore dell'oggetto.
type TipoOggetto string

// TipoContenuto è il tipo di contenuto dell'archivio per gli oggetti creati
// dagli utenti (schema DatiOggetto).
const TipoContenuto = "oggetto"

const (
	TipoOggettoArma                     TipoOggetto = "Arma"
	TipoOggettoArmatura                 TipoOggetto = "Armatura"
	TipoOggettoUtensile                 TipoOggetto = "Utensile"
	TipoOggettoAttrezzaturaAvventuriero TipoOggetto = "Attrezzatura da Avventuriero"
	TipoOggettoFocusIncantesimo         TipoOggetto = "Focus Incantesimo"
	TipoOggettoCiboBevandeAlloggio      TipoOggetto = "Cibo Bevanda o Alloggio"
	TipoOggettoCavalcaturaVeicolo       TipoOggetto = "Cavalcature o Veicoli"
)

// AllTipiOggetto restituisce tutti i valori validi per TipoOggetto.
func AllTipiOggetto() []TipoOggetto {
	return []TipoOggetto{
		TipoOggettoArma,
		TipoOggettoArmatura,
		TipoOggettoUtensile,
		TipoOggettoAttrezzaturaAvventuriero,
		TipoOggettoFocusIncantesimo,
		TipoOggettoCiboBevandeAlloggio,
		TipoOggettoCavalcaturaVeicolo,
	}
}

// IsValid verifica se il valore è un TipoOggetto valido.
func (t TipoOggetto) IsValid() bool {
	for _, v := range AllTipiOggetto() {
		if t == v {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Enum: Rarità
// ---------------------------------------------------------------------------

// Rarita rappresenta il livello di rarità di un oggetto.
type Rarita string

const (
	RaritaNessuna           Rarita = "Nessuna"
	RaritaComune            Rarita = "Comune"
	RaritaNonComune         Rarita = "Non Comune"
	RaritaRaro              Rarita = "Raro"
	RaritaMoltoRaro         Rarita = "Molto Raro"
	RaritaLeggendario       Rarita = "Leggendario"
	RaritaArtefatto         Rarita = "Artefatto"
	RaritaVario             Rarita = "Vario"
	RaritaSconosciuto       Rarita = "Sconosciuto"
	RaritaSconosciutoMagico Rarita = "Sconosciuto (magico)"
	RaritaAltro             Rarita = "Altro"
)

// AllRarita restituisce tutti i valori validi per Rarita.
func AllRarita() []Rarita {
	return []Rarita{
		RaritaNessuna, RaritaComune, RaritaNonComune, RaritaRaro,
		RaritaMoltoRaro, RaritaLeggendario, RaritaArtefatto,
		RaritaVario, RaritaSconosciuto, RaritaSconosciutoMagico, RaritaAltro,
	}
}

// ---------------------------------------------------------------------------
// Enum: CategoriaArmatura
// ---------------------------------------------------------------------------

type CategoriaArmatura string

const (
	CategoriaArmaturaLeggera CategoriaArmatura = "Leggera"
	CategoriaArmaturaMedia   CategoriaArmatura = "Media"
	CategoriaArmaturaPesante CategoriaArmatura = "Pesante"
	CategoriaArmaturaScudo   CategoriaArmatura = "Scudo"
)

// ---------------------------------------------------------------------------
// Enum: CategoriaArma
// ---------------------------------------------------------------------------

type CategoriaArma string

const (
	CategoriaArmaSemplice CategoriaArma = "Semplice"
	CategoriaArmaMarziale CategoriaArma = "Marziale"
)

// ---------------------------------------------------------------------------
// Enum: TipoArma
// ---------------------------------------------------------------------------

type TipoArma string

const (
	TipoArmaMelee    TipoArma = "Melee"
	TipoArmaDistanza TipoArma = "Distanza"
)

// ---------------------------------------------------------------------------
// Strutture comuni
// ---------------------------------------------------------------------------

// Costo rappresenta il costo di un oggetto.
type Costo struct {
	Quantita   int     `json:"quantita"`
	TipoMoneta string  `json:"tipo-moneta"`
	ValoreOro  float64 `json:"valore-oro"`
}

// Peso rappresenta il peso di un oggetto.
type Peso struct {
	Valore float64 `json:"valore"`
	Unita  string  `json:"unita"`
}

// ---------------------------------------------------------------------------
// Struct principale: Oggetto
// ---------------------------------------------------------------------------

// Oggetto è la struttura radice del dominio, polimorfica sul campo Proprietà.
type Oggetto struct {
	ID               string                   `json:"id"`
	Nome             string                   `json:"nome"`
	Descrizione      string                   `json:"descrizione,omitempty"`
	DocRiferimento   string                   `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto      TipoOggetto              `json:"tipo-oggetto"`
	Quantita         int64                    `json:"quantità"`
	Rarita           Rarita                   `json:"rarità"`
	Proprieta        ProprietaOggetto         `json:"proprieta,omitempty"`
	ProprietaMagiche *ProprietaMagicheOggetto `json:"proprietà-magiche,omitempty"`
	// Tabella dell'oggetto (schema TabellaOggetto dello swagger), magico o no
	Tabella json.RawMessage `json:"tabella,omitempty"`
}

// ProprietaOggetto è un wrapper per il campo oneOf delle proprietà.
// In fase di serializzazione/deserializzazione, solo uno dei campi è popolato,
// determinato dal TipoOggetto dell'oggetto padre.
type ProprietaOggetto struct {
	Utensile                 *Utensile                 `json:"utensile,omitempty"`
	Armatura                 *Armatura                 `json:"armatura,omitempty"`
	Arma                     *Arma                     `json:"arma,omitempty"`
	FocusIncantesimo         *FocusIncantesimo         `json:"focus-incantesimo,omitempty"`
	AttrezzaturaAvventuriero *AttrezzaturaAvventuriero `json:"attrezzatura-avventuriero,omitempty"`
	CiboBevandeAlloggio      *CiboBevandeAlloggio      `json:"cibo-bevande-alloggio,omitempty"`
	CavalcaturaVeicolo       *CavalcaturaVeicolo       `json:"cavalcatura-veicolo,omitempty"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: Utensile
// ---------------------------------------------------------------------------

// Utensile rappresenta un utensile utilizzabile dai personaggi.
type Utensile struct {
	ID                      string             `json:"id"`
	Nome                    string             `json:"nome"`
	Descrizione             string             `json:"descrizione,omitempty"`
	DocRiferimento          string             `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto             TipoOggetto        `json:"tipo-oggetto"`
	Costo                   *Costo             `json:"costo,omitempty"`
	Competenza              string             `json:"competenza,omitempty"`
	CaratteristicaAssociata string             `json:"caratteristica-associata,omitempty"`
	Utilizzo                []Utilizzo         `json:"utilizzo,omitempty"`
	Peso                    *Peso              `json:"peso,omitempty"`
	TipoDiCreazione         []TipoDiCreazione  `json:"tipo-di-creazione,omitempty"`
	Varianti                []VarianteUtensile `json:"varianti,omitempty"`
}

// Utilizzo rappresenta un possibile utilizzo dell'utensile.
type Utilizzo struct {
	ID               string `json:"id"`
	Descrizione      string `json:"descrizione"`
	ClasseDifficolta int    `json:"classe-difficolta,omitempty"`
}

// TipoDiCreazione descrive un tipo di creazione legato all'utensile.
type TipoDiCreazione struct {
	ID            string `json:"id"`
	TipoCreazione string `json:"tipo-creazione"`
}

// VarianteUtensile rappresenta una variante dell'utensile.
type VarianteUtensile struct {
	ID                string `json:"id"`
	IDOggettoVariante string `json:"id-oggetto-variante"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: Armatura
// ---------------------------------------------------------------------------

// Armatura rappresenta un'armatura indossabile.
type Armatura struct {
	ID             string            `json:"id"`
	Nome           string            `json:"nome"`
	Descrizione    string            `json:"descrizione,omitempty"`
	DocRiferimento string            `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto    TipoOggetto       `json:"tipo-oggetto"`
	Categoria      CategoriaArmatura `json:"categoria"`
	ManiOccupate   int               `json:"mani-occupate"`
	ClasseArmatura ClasseArmatura    `json:"classe-armatura"`
	Peso           *Peso             `json:"peso,omitempty"`
	Costo          *Costo            `json:"costo,omitempty"`
}

// ClasseArmatura contiene i dettagli della CA dell'armatura.
type ClasseArmatura struct {
	Valore               int    `json:"valore"`
	BonusCaratteristica  string `json:"bonus-caratteristica,omitempty"`
	ValoreForzaRichiesto int    `json:"valore-forza-richiesto,omitempty"`
	SvantaggioStealth    bool   `json:"svantaggio-stealth"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: Arma
// ---------------------------------------------------------------------------

// Arma rappresenta un'arma utilizzabile in combattimento.
type Arma struct {
	ID             string          `json:"id"`
	Nome           string          `json:"nome"`
	Descrizione    string          `json:"descrizione,omitempty"`
	DocRiferimento string          `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto    TipoOggetto     `json:"tipo-oggetto"`
	Categoria      CategoriaArma   `json:"categoria"`
	Tipo           TipoArma        `json:"tipo"`
	ManiOccupate   int             `json:"mani-occupate"`
	Peso           *Peso           `json:"peso,omitempty"`
	Danno          []Danno         `json:"danno,omitempty"`
	Proprieta      []ProprietaArma `json:"proprieta,omitempty"`
	IDMaestria     string          `json:"id-maestria,omitempty"`
	Costo          *Costo          `json:"costo,omitempty"`
	Azioni         []AzioneArma    `json:"azioni,omitempty"`
}

// Danno descrive il danno dell'arma: a dadi (NumeroDadi e TipoDado) oppure
// fisso (solo Bonus, es. Cerbottana: 1 danno perforante).
type Danno struct {
	ID                      string `json:"id"`
	TipoDanno               string `json:"tipo-danno"`
	NumeroDadi              *int   `json:"numero-dadi,omitempty"`
	TipoDado                string `json:"tipo-dado,omitempty"`
	CaratteristicaAssociata string `json:"caratteristica-associata,omitempty"`
	// Bonus: danno fisso, da solo o sommato ai dadi
	Bonus *int `json:"bonus,omitempty"`
}

// ProprietaArma rappresenta una proprietà speciale dell'arma.
type ProprietaArma struct {
	ID            string `json:"id"`
	NomeProprieta string `json:"nome-proprieta"`
	Descrizione   string `json:"descrizione,omitempty"`
}

// AzioneArma rappresenta un'azione speciale eseguibile con l'arma.
type AzioneArma struct {
	ID            string          `json:"id"`
	ProprietaArma string          `json:"proprieta-arma,omitempty"`
	Attacco       json.RawMessage `json:"attacco,omitempty"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: AttrezzaturaAvventuriero
// ---------------------------------------------------------------------------

// AttrezzaturaAvventuriero rappresenta equipaggiamento generico da avventura.
type AttrezzaturaAvventuriero struct {
	ID             string                   `json:"id"`
	Nome           string                   `json:"nome"`
	Descrizione    string                   `json:"descrizione,omitempty"`
	DocRiferimento string                   `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto    TipoOggetto              `json:"tipo-oggetto"`
	Consumabile    bool                     `json:"consumabile"`
	Peso           *Peso                    `json:"peso,omitempty"`
	Variazioni     []VariazioneAttrezzatura `json:"variazioni,omitempty"`
	Costo          *Costo                   `json:"costo,omitempty"`
}

// VariazioneAttrezzatura è una variazione di un'attrezzatura da avventuriero.
type VariazioneAttrezzatura struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Peso     *Peso  `json:"peso,omitempty"`
	Costo    *Costo `json:"costo,omitempty"`
	Quantita int    `json:"quantita,omitempty"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: FocusIncantesimo
// ---------------------------------------------------------------------------

// FocusIncantesimo rappresenta un focus arcano/divino per incantesimi.
type FocusIncantesimo struct {
	ID             string            `json:"id"`
	Nome           string            `json:"nome"`
	Descrizione    string            `json:"descrizione,omitempty"`
	DocRiferimento string            `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto    TipoOggetto       `json:"tipo-oggetto"`
	Costo          *Costo            `json:"costo,omitempty"`
	Peso           *Peso             `json:"peso,omitempty"`
	Classi         []ClasseFocus     `json:"classi,omitempty"`
	Variazioni     []VariazioneFocus `json:"variazioni,omitempty"`
}

// ClasseFocus rappresenta una classe che può usare il focus.
type ClasseFocus struct {
	ID       string `json:"id"`
	IDClasse string `json:"id-classe"`
}

// VariazioneFocus rappresenta una variazione del focus.
type VariazioneFocus struct {
	ID        string `json:"id"`
	IDOggetto string `json:"id-oggetto"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: CiboBevandeAlloggio
// ---------------------------------------------------------------------------

// CiboBevandeAlloggio rappresenta cibo, bevande o alloggi.
type CiboBevandeAlloggio struct {
	ID             string      `json:"id"`
	Nome           string      `json:"nome"`
	Descrizione    string      `json:"descrizione,omitempty"`
	DocRiferimento string      `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto    TipoOggetto `json:"tipo-oggetto"`
	Tipo           string      `json:"tipo,omitempty"`
	TipoAlloggio   *string     `json:"tipo-alloggio,omitempty"`
	Costo          *Costo      `json:"costo,omitempty"`
	Peso           *Peso       `json:"peso,omitempty"`
}

// ---------------------------------------------------------------------------
// Sotto-tipo: CavalcaturaVeicolo
// ---------------------------------------------------------------------------

// CavalcaturaVeicolo rappresenta cavalcature o veicoli. Equipaggio/
// Passeggeri/ClasseArmatura/PuntiFerita/SogliaDanno sono popolati solo per
// "Veicolo aereo o imbarcazione" (navi/imbarcazioni): le cavalcature e i
// veicoli terrestri non hanno questi dati nel sorgente.
type CavalcaturaVeicolo struct {
	ID             string      `json:"id"`
	Nome           string      `json:"nome"`
	Descrizione    string      `json:"descrizione,omitempty"`
	DocRiferimento string      `json:"documentazione-di-riferimento,omitempty"`
	TipoOggetto    TipoOggetto `json:"tipo-oggetto"`
	Tipo           string      `json:"tipo,omitempty"`
	Velocita       string      `json:"velocita,omitempty"`
	CapacitaCarico float64     `json:"capacita-carico,omitempty"`
	Costo          *Costo      `json:"costo,omitempty"`
	Peso           *Peso       `json:"peso,omitempty"`
	Equipaggio     *int        `json:"equipaggio,omitempty"`
	Passeggeri     *int        `json:"passeggeri,omitempty"`
	ClasseArmatura *int        `json:"classe-armatura,omitempty"`
	PuntiFerita    *int        `json:"punti-ferita,omitempty"`
	SogliaDanno    *int        `json:"soglia-danno,omitempty"`
}

// ---------------------------------------------------------------------------
// Proprietà Magiche
// ---------------------------------------------------------------------------

// ProprietaMagicheOggetto descrive le proprietà magiche di un oggetto.
type ProprietaMagicheOggetto struct {
	ID string `json:"id"`
	// RichiedeSintonia: la sintonia serve; ArmonizzazionePrerequisiti dice
	// con chi, quando c'è un prerequisito ("con un mago")
	RichiedeSintonia           bool   `json:"richiede-sintonia"`
	ArmonizzazionePrerequisiti string `json:"armonizzazione-prerequisiti,omitempty"`
	// schema Risorsa dello swagger (prima una struttura locale
	// {corrente, massimo, ripristino} mai popolata e diversa dal contratto)
	Cariche       *common.Risorsa `json:"cariche,omitempty"`
	EffettiMagici []EffettoMagico `json:"effetti-magici,omitempty"`
	// categoria originale (Anello, Pozione, Bacchetta...): TipoOggetto la
	// riconduce a una delle 7 categorie di equipaggiamento
	Categoria   *string `json:"categoria,omitempty"`
	OggettoBase *string `json:"oggetto-base,omitempty"`
	// OggettiBase: per un'arma o un'armatura magica, gli id degli oggetti
	// del catalogo su cui può essere costruita (OggettoBase lo dice a
	// parole); le statistiche sono quelle dell'oggetto base scelto
	OggettiBase []string `json:"oggetti-base,omitempty"`
}

// EffettoMagico descrive un singolo effetto magico dell'oggetto.
type EffettoMagico struct {
	ID string `json:"id"`
	// puntatore: un costo di 0 cariche (es. Luce del Bastone dei magi) è un
	// valore, diverso dal costo assente
	CaricheDaSpendere *int            `json:"cariche-da-spendere,omitempty"`
	TipoEffetto       string          `json:"effetto-magico-tipo"`
	// Nome e TipoAzione: per gli oggetti degli utenti, il nome dell'effetto
	// sulla scheda e come si attiva (senza: sempre attivo finché è in uso)
	Nome       string `json:"nome,omitempty"`
	TipoAzione string `json:"tipo-azione,omitempty"`
	EffettoMagico     json.RawMessage `json:"effetto-magico,omitempty"`
	// Cura: guarigione concessa dall'oggetto (TipoEffetto "Cura"), in
	// alternativa a EffettoMagico
	Cura json.RawMessage `json:"cura,omitempty"`
}
