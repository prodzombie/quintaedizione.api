package mostri

// ListaMostri è la response del GET /mostri
type ListaMostri struct {
	Pagina           int      `json:"pagina"`
	NumeroDiElementi int      `json:"numero-di-elementi"`
	Mostri           []Mostro `json:"mostri"`
}
