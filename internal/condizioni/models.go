package condizioni

import "quintaedizione.api/internal/common/effetti"

// Condizione rappresenta lo schema Condizione dello swagger
type Condizione struct {
	ID                        string            `json:"id"`
	Nome                      NomeCondizione    `json:"nome"`
	Descrizione               string            `json:"descrizione"`
	DocumentazioneRiferimento string            `json:"documentazione-di-riferimento"`
	Effetto                   []effetti.Effetto `json:"effetto"`
}

type NomeCondizione struct {
	Categoria        Categoria      `json:"categoria"`
	TipoDiCondizione TipoCondizione `json:"tipo-di-condizione"`
}

// ---------------------------------------------------------------------------
// Enum: TipoCondizione
// ---------------------------------------------------------------------------

// TipoCondizione rappresenta il tipo discriminatore dell'oggetto.
type TipoCondizione string

const (
	TipoCondizioneAccecato      TipoCondizione = "Accecato"
	TipoCondizioneAffascinato   TipoCondizione = "Affascinato"
	TipoCondizioneAfferrato     TipoCondizione = "Afferrato"
	TipoCondizioneAssordato     TipoCondizione = "Assordato"
	TipoCondizioneAvvelenato    TipoCondizione = "Avvelenato"
	TipoCondizioneInFiamme      TipoCondizione = "In fiamme"
	TipoCondizioneIncapacitato  TipoCondizione = "Incapacitato"
	TipoCondizioneIndebolimento TipoCondizione = "Indebolimento"
	TipoCondizioneInvisibile    TipoCondizione = "Invisibile"
	TipoCondizioneParalizzato   TipoCondizione = "Paralizzato"
	TipoCondizionePietrificato  TipoCondizione = "Pietrificato"
	TipoCondizionePrivoDiSensi  TipoCondizione = "Privo di sensi"
	TipoCondizioneProno         TipoCondizione = "Prono"
	TipoCondizioneSorpreso      TipoCondizione = "Sorpreso"
	TipoCondizioneSpaventato    TipoCondizione = "Spaventato"
	TipoCondizioneStordito      TipoCondizione = "Stordito"
	TipoCondizioneTrattenuto    TipoCondizione = "Trattenuto"
)

// AllTipiCondizione restituisce tutti i valori validi per TipoCondizione.
func AllTipiCondizione() []TipoCondizione {
	return []TipoCondizione{
		TipoCondizioneAccecato,
		TipoCondizioneAffascinato,
		TipoCondizioneAfferrato,
		TipoCondizioneAssordato,
		TipoCondizioneAvvelenato,
		TipoCondizioneInFiamme,
		TipoCondizioneIncapacitato,
		TipoCondizioneIndebolimento,
		TipoCondizioneInvisibile,
		TipoCondizioneParalizzato,
		TipoCondizionePietrificato,
		TipoCondizionePrivoDiSensi,
		TipoCondizioneProno,
		TipoCondizioneSorpreso,
		TipoCondizioneSpaventato,
		TipoCondizioneStordito,
		TipoCondizioneTrattenuto,
	}
}

// IsValid verifica se il valore è un TipoCondizione valido.
func (t TipoCondizione) IsValid() bool {
	for _, v := range AllTipiCondizione() {
		if t == v {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Enum: Categoria
// ---------------------------------------------------------------------------

// TipoOggetto rappresenta il tipo discriminatore dell'oggetto.
type Categoria string

const (
	CategoriaDanno      Categoria = "Danno"
	CategoriaCondizione Categoria = "Condizione"
)

// AllCategoria restituisce tutti i valori validi per Categoria.
func AllCategoria() []Categoria {
	return []Categoria{
		CategoriaDanno,
		CategoriaCondizione,
	}
}

// IsValid verifica se il valore è un Categoria valido.
func (t Categoria) IsValid() bool {
	for _, v := range AllCategoria() {
		if t == v {
			return true
		}
	}
	return false
}
