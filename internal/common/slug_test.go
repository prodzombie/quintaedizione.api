package common

import "testing"

func TestSlugNome_ComeLaPipeline(t *testing.T) {
	for nome, atteso := range map[string]string{
		"Sguardo letale (solo immondo)": "sguardo-letale-solo-immondo",
		"Lenti dell'aquila":             "lenti-dellaquila",
		"  Soffio di  Fuoco ":           "soffio-di-fuoco",
		"Velocità":                      "velocita",
		"":                              "",
	} {
		if s := SlugNome(nome); s != atteso {
			t.Errorf("SlugNome(%q) = %q, atteso %q", nome, s, atteso)
		}
	}
}
