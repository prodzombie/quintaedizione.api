package incantesimi

// ListaIncantesimi è la response del GET /incantesimi
type ListaIncantesimi struct {
	Pagina           int           `json:"pagina"`
	NumeroDiElementi int           `json:"numero-di-elementi"`
	Incantesimi      []Incantesimo `json:"incantesimi"`
}
