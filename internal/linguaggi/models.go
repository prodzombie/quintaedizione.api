package linguaggi


// Linguaggio rappresenta lo schema Linguaggio dello swagger
type Linguaggio struct {
    ID                        string          `json:"id"`
    Nome                      string          `json:"nome"`
    Descrizione               string          `json:"descrizione"`
    // Tipo: "standard" o "rara" (tabelle dell'SRD); prima stava in Descrizione (esito 86)
    Tipo                      *string         `json:"tipo,omitempty"`
    DocumentazioneRiferimento string          `json:"documentazione-di-riferimento"`
    SpecieAssociate           []SpecieRef     `json:"specie-associate"`
}

// SpecieRef è il riferimento alla specie che è competente con il linguaggio
type SpecieRef  struct {
    IDSpecie string `json:"id-specie"`
}
