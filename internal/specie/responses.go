package specie

// ListaSpecie è la response del GET /specie
type ListaSpecie struct {
	Pagina           int      `json:"pagina"`
	NumeroDiElementi int      `json:"numero-di-elementi"`
	Specie           []Specie `json:"specie"`
}