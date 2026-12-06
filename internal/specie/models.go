package specie

import (
    "quintaedizione.api/internal/common"
    "quintaedizione.api/internal/common/tratto"
)

// Specie rappresenta lo schema Specie dello swagger
type Specie struct {
	ID                        string     `json:"id"`
	Nome                      string     `json:"nome"`
	Tipo                      common.TipoCreatura `json:"tipo"`
	Taglia                    common.Taglia       `json:"taglia"`
	DettaglioTaglia           *string    `json:"dettaglio-taglia,omitempty"`
	Descrizione               *string    `json:"descrizione,omitempty"`
	DocumentazioneRiferimento string     `json:"documentazione-di-riferimento"`
	Velocità                  []common.Velocita `json:"velocità"`
	Lingua                    []LinguaRef `json:"lingua"`
	Tratti                    []tratto.Tratto   `json:"tratti"`
	Lignaggio                 []Lignaggio `json:"lignaggio"`
}

// LinguaRef è il riferimento a una lingua
// { "id-lingua": "elfico" }
type LinguaRef struct {
	IDLingua string `json:"id-lingua"`
}

// Lignaggio rappresenta lo schema Lignaggio dello swagger
type Lignaggio struct {
	ID          string   `json:"id"`
	Nome        string   `json:"nome"`
	Descrizione *string  `json:"descrizione,omitempty"`
	Tratti      []tratto.Tratto `json:"tratti"`
}