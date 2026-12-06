package incantesimi

import (
	"encoding/json"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
)

// Incantesimo rappresenta lo schema Incantesimo dello swagger
type Incantesimo struct {
	ID                  string                       `json:"id"`
	Nome                string                       `json:"nome"`
	TipoElemento        common.TipoElemento          `json:"tipo-elemento"`
	Livello             int                          `json:"livello"`
	ScuolaDiMagia       string                       `json:"scuola-di-magia"`
	TempoDiLancio       string                       `json:"tempo-di-lancio"`
	Gittata             GittataIncantesimo           `json:"gittata"`
	Bersaglio           *string                      `json:"bersaglio,omitempty"`
	Area                *common.Misura               `json:"area,omitempty"`
	TipoArea            *string                      `json:"tipo-area,omitempty"`
	Concentrazione      bool                         `json:"concentrazione"`
	SemprePrepara       bool                         `json:"sempre-preparato"`
	Rituale             bool                         `json:"rituale"`
	EffettoIncantesimo  []effetti.EffettoIncantesimo `json:"effetto-incantesimo,omitempty"`
	Componenti          []string                     `json:"componenti"`
	ComponentiMateriali *string                      `json:"componenti-materiali,omitempty"`
	Durata              string                       `json:"durata"`
	DurataDettaglio     *common.Durata               `json:"durata-dettaglio,omitempty"`
	Descrizione         string                       `json:"descrizione"`
	EffettiAvanzati     *string                      `json:"effetti-avanzati,omitempty"`
	// Sintesi: testo per le carte, scritto a mano; solo dove descrizione ed
	// effetti avanzati non entrano in una carta
	Sintesi *string `json:"sintesi,omitempty"`
	// Tabella dell'incantesimo (schema TabellaOggetto dello swagger)
	Tabella                   json.RawMessage `json:"tabella,omitempty"`
	Classi                    []string        `json:"classi"`
	DocumentazioneRiferimento string          `json:"documentazione-di-riferimento"`
}

// Gittata è un oneOf tra gittata numerica, ravvicinata e descrittiva.
// Gestiamo con un tipo unificato: è valorizzato un solo gruppo di campi.
type GittataIncantesimo struct {
	// Per gittata ravvicinata: "Tocco" o "Sé Stessi"
	Distanza *string `json:"distanza,omitempty"`
	// Per gittata descrittiva: testo libero ("Illimitata", "vista",
	// "1,5 chilometri", "speciale")
	Descrizione *string `json:"descrizione,omitempty"`
	// Per gittata normale
	DistanzaMinima  *float64 `json:"distanza-minima,omitempty"`
	DistanzaMassima *float64 `json:"distanza-massima,omitempty"`
	UnitaDiMisura   *string  `json:"unità-di-misura,omitempty"`
}
