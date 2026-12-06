package regole

// Regola rappresenta lo schema Regola dello swagger
type Regola struct {
	ID                        string        `json:"id"`
	Nome                      string        `json:"nome"`
	Descrizione               string        `json:"descrizione"`
	DocumentazioneRiferimento string        `json:"documentazione-di-riferimento"`
	Sottopunti                []Sottopunto  `json:"sottopunti"`
	Tabelle                   []interface{} `json:"tabelle,omitempty"`
}

// Sottopunto è il riferimento al sottopunto che possiede la regola
type Sottopunto struct {
	Nome        string `json:"nome"`
	Descrizione string `json:"descrizione"`
}
