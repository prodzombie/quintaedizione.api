package search

import "testing"

func TestFindFragmentInsideSpellName(t *testing.T) {
	search := New([]Entry{{Type: "spell", ID: "palla-di-fuoco", Name: "Palla di fuoco"}})

	got := search.Find("uoc")
	if len(got) != 1 || got[0].Name != "Palla di fuoco" {
		t.Fatalf("Find(uoc) = %#v, want Palla di fuoco", got)
	}
}

func TestFindFragmentInsideDescription(t *testing.T) {
	search := New([]Entry{{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: "It is wreathed in fuoco."}})

	got := search.Find("uoc")
	if len(got) != 1 || got[0].ID != "fire-elemental" {
		t.Fatalf("Find(uoc) = %#v, want fire-elemental", got)
	}
}
