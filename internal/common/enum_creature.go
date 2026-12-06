package common

// Enum di mostri e specie (schemi Taglia, Allineamento, TipoCreatura dello
// swagger). Prima erano semplici string: un valore fuori enum arrivava al
// client senza alcun controllo. I valori sono verificati contro lo swagger
// da TestEnumAllineatiAlloSwagger.

// Taglia enum
type Taglia string

const (
	TagliaMinuscola    Taglia = "Minuscola"
	TagliaPiccola      Taglia = "Piccola"
	TagliaMedia        Taglia = "Media"
	TagliaGrande       Taglia = "Grande"
	TagliaEnorme       Taglia = "Enorme"
	TagliaGargantuesca Taglia = "Gargantuesca" // "Mastodontica" nell'SRD italiano
)

// AllTaglia restituisce tutti i valori validi per Taglia.
func AllTaglia() []Taglia {
	return []Taglia{TagliaMinuscola, TagliaPiccola, TagliaMedia, TagliaGrande,
		TagliaEnorme, TagliaGargantuesca}
}

// Valid verifica se il valore è una Taglia valida.
func (t Taglia) Valid() bool {
	for _, v := range AllTaglia() {
		if t == v {
			return true
		}
	}
	return false
}

// Allineamento enum
type Allineamento string

const (
	AllineamentoLegaleBuono       Allineamento = "Legale Buono"
	AllineamentoNeutraleBuono     Allineamento = "Neutrale Buono"
	AllineamentoCaoticoBuono      Allineamento = "Caotico Buono"
	AllineamentoNeutrale          Allineamento = "Neutrale"
	AllineamentoCaoticoNeutrale   Allineamento = "Caotico Neutrale"
	AllineamentoLegaleMalvagio    Allineamento = "Legale Malvagio"
	AllineamentoNeutraleMalvagio  Allineamento = "Neutrale Malvagio"
	AllineamentoCaoticoMalvagio   Allineamento = "Caotico Malvagio"
	AllineamentoLegaleNeutrale    Allineamento = "Legale Neutrale"
	AllineamentoSenzaAllineamento Allineamento = "Senza Allineamento"
)

// AllAllineamento restituisce tutti i valori validi per Allineamento.
func AllAllineamento() []Allineamento {
	return []Allineamento{AllineamentoLegaleBuono, AllineamentoNeutraleBuono,
		AllineamentoCaoticoBuono, AllineamentoNeutrale, AllineamentoCaoticoNeutrale,
		AllineamentoLegaleMalvagio, AllineamentoNeutraleMalvagio,
		AllineamentoCaoticoMalvagio, AllineamentoLegaleNeutrale,
		AllineamentoSenzaAllineamento}
}

// Valid verifica se il valore è un Allineamento valido.
func (t Allineamento) Valid() bool {
	for _, v := range AllAllineamento() {
		if t == v {
			return true
		}
	}
	return false
}

// TipoCreatura enum
type TipoCreatura string

const (
	TipoCreaturaAberrazione TipoCreatura = "Aberrazione"
	TipoCreaturaBestia      TipoCreatura = "Bestia"
	TipoCreaturaCelestiale  TipoCreatura = "Celestiale"
	TipoCreaturaCostrutto   TipoCreatura = "Costrutto"
	TipoCreaturaDrago       TipoCreatura = "Drago"
	TipoCreaturaElementale  TipoCreatura = "Elementale"
	TipoCreaturaFolletto    TipoCreatura = "Folletto"
	TipoCreaturaGigante     TipoCreatura = "Gigante"
	TipoCreaturaUmanoide    TipoCreatura = "Umanoide"
	TipoCreaturaMostruosita TipoCreatura = "Mostruosità"
	TipoCreaturaDemone      TipoCreatura = "Demone" // "Immondo" nell'SRD italiano
	TipoCreaturaPianta      TipoCreatura = "Pianta" // "Vegetale" nell'SRD italiano
	TipoCreaturaNonMorto    TipoCreatura = "Non Morto"
	TipoCreaturaMelma       TipoCreatura = "Melma"
)

// AllTipoCreatura restituisce tutti i valori validi per TipoCreatura.
func AllTipoCreatura() []TipoCreatura {
	return []TipoCreatura{TipoCreaturaAberrazione, TipoCreaturaBestia,
		TipoCreaturaCelestiale, TipoCreaturaCostrutto, TipoCreaturaDrago,
		TipoCreaturaElementale, TipoCreaturaFolletto, TipoCreaturaGigante,
		TipoCreaturaUmanoide, TipoCreaturaMostruosita, TipoCreaturaDemone,
		TipoCreaturaPianta, TipoCreaturaNonMorto, TipoCreaturaMelma}
}

// Valid verifica se il valore è un TipoCreatura valido.
func (t TipoCreatura) Valid() bool {
	for _, v := range AllTipoCreatura() {
		if t == v {
			return true
		}
	}
	return false
}
