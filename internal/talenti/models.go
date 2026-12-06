package talenti

import (
	"quintaedizione.api/internal/common"
    "quintaedizione.api/internal/common/tratto"
	)

// Talento rappresenta lo schema Talento dello swagger
type Talento struct {
	ID                        string     `json:"id"`
	Nome                      string     `json:"nome"`
	Descrizione               string     `json:"descrizione"`
	DocumentazioneRiferimento string     `json:"documentazione-di-riferimento"`
	Categoria                 string     `json:"categoria"`
	SottoCategoria            *string    `json:"sotto-categoria,omitempty"`
	Ripetibile                bool       `json:"ripetibile"`
	Prerequisiti              common.StringSliceJSONB  `json:"prerequisiti"`
	Benefici                  []tratto.Tratto `json:"benefici"`
}