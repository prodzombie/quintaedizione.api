package oggetti

// OggettiListResponse rappresenta la risposta paginata per l'endpoint
// GET /oggetti. Contiene le informazioni di paginazione e la lista degli
// oggetti risultanti.
type OggettiListResponse struct {
	Pagina           int       `json:"pagina"`
	NumeroDiElementi int       `json:"numero-di-elementi"`
	Oggetti          []Oggetto `json:"oggetti"`
}

// NewOggettiListResponse crea una nuova risposta paginata a partire dai
// risultati del service.
func NewOggettiListResponse(oggetti []Oggetto, totale int, limit int, offset int) OggettiListResponse {
	pagina := 1
	if limit > 0 {
		pagina = (offset / limit) + 1
	}

	if oggetti == nil {
		oggetti = []Oggetto{}
	}

	return OggettiListResponse{
		Pagina:           pagina,
		NumeroDiElementi: totale,
		Oggetti:          oggetti,
	}
}
