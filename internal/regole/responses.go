package regole

// ListaRegole è la response del GET /regole
type ListaRegole struct {
    Pagina           int        `json:"pagina"`
    NumeroDiElementi int        `json:"numero-di-elementi"`
    Regole         []Regola 	`json:"regole"`
}