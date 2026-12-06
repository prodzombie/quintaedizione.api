package condizioni

// ListaCondizioni è la response del GET /condizioni
type ListaCondizioni struct {
    Pagina           int        `json:"pagina"`
    NumeroDiElementi int        `json:"numero-di-elementi"`
    Condizioni       []Condizione `json:"condizioni"`
}