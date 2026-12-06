package background

// ListaBackground è la response del GET /background
type ListaBackground struct {
    Pagina           int          `json:"pagina"`
    NumeroDiElementi int          `json:"numero-di-elementi"`
    Background       []Background `json:"background"`
}