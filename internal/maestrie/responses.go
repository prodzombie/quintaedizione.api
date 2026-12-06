package maestrie

// ListaMaestrie è la response del GET /maestrie
type ListaMaestrie struct {
    Pagina           int        `json:"pagina"`
    NumeroDiElementi int        `json:"numero-di-elementi"`
    Maestrie         []Maestria `json:"maestrie"`
}