package talenti

// ListaTalenti è la response del GET /talenti
type ListaTalenti struct {
	Pagina           int       `json:"pagina"`
	NumeroDiElementi int       `json:"numero-di-elementi"`
	Talenti          []Talento `json:"talenti"`
}