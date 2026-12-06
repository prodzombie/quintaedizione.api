package maestrie

import "quintaedizione.api/internal/common/effetti"

// Maestria rappresenta lo schema Maestria dello swagger
type Maestria struct {
    ID                        string          `json:"id"`
    Nome                      string          `json:"nome"`
    Descrizione               string          `json:"descrizione"`
    DocumentazioneRiferimento string          `json:"documentazione-di-riferimento"`
    Armi                      []ArmaRef       `json:"armi"`
    Effetto                   effetti.Effetto         `json:"effetto"`
}

// ArmaRef è il riferimento all'arma che possiede la maestria
type ArmaRef struct {
    IDArma string `json:"id_arma"`
}