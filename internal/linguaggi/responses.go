package linguaggi

// ListaLinguaggi è la response del GET /linguaggi
type ListaLinguaggi struct {
    Pagina           int        `json:"pagina"`
    NumeroDiElementi int        `json:"numero-di-elementi"`
    Linguaggi         []Linguaggio `json:"linguaggi"`
}