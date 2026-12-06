package classi

// ListaClassi è la response del GET /classi
type ListaClassi struct {
	Pagina           int      `json:"pagina"`
	NumeroDiElementi int      `json:"numero-di-elementi"`
	Classi           []Classe `json:"classi"`
}

// ListaSottoclassi è la response del GET /classi/{id-classe}/sotto-classi
type ListaSottoclassi struct {
	Pagina           int           `json:"pagina"`
	NumeroDiElementi int           `json:"numero-di-elementi"`
	Sottoclassi      []SottoClasse `json:"sotto-classi"`
}
