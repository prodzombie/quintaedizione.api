package ricerca

// RisultatoRicerca è la response della POST /ricerca
// È una mappa tipo → lista di risultati (con field projection applicata)
// Ogni tipo ha la propria lista con i propri risultati
type RisultatoRicerca map[string]RisultatoPerTipo

// RisultatoPerTipo contiene i risultati per un singolo tipo
type RisultatoPerTipo struct {
	Totale    int                      `json:"totale"`
	Risultati []map[string]interface{} `json:"risultati"`
}