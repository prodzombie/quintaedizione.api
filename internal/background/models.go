package background

import "quintaedizione.api/internal/common"

// Background rappresenta lo schema Background dello swagger
type Background struct {
    ID                     string                  `json:"id"`
    Nome                   string                  `json:"nome"`
    DocumentazioneRiferimento string               `json:"documentazione-di-riferimento"`
    CaratteristicheAssociate []common.Caratteristica  `json:"caratteristiche-associate"` // enum Caratteristica
    IDTalento              *string                 `json:"id-talento,omitempty"`
    CompetenzaAbilita      []common.AbilitaStruct     `json:"competenza-abilità"`        // enum Abilita
    CompetenzaUtensili     []CompetenzaUtensile    `json:"competenza-utensili"`
    // la stessa forma dell'equipaggiamento di partenza delle classi (esito 81):
    // opzione A oggetti e monete, opzione B solo monete
    Equipaggiamento        *common.EquipaggiamentoDiPartenza `json:"equipaggiamento,omitempty"`
}

type CompetenzaUtensile struct {
    IDUtensile string `json:"id-utensile"`
}