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

func TestRankNameMatchesBeforeDescriptionMatches(t *testing.T) {
	search := New([]Entry{
		{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: "It is wreathed in fuoco."},
		{Type: "spell", ID: "palla-di-fuoco", Name: "Palla di fuoco"},
	})

	got := search.Find("uoc")
	if len(got) != 2 || got[0].ID != "palla-di-fuoco" || got[1].ID != "fire-elemental" {
		t.Fatalf("Find(uoc) identities = %#v, want spell then monster", got)
	}
}

func TestEntryMatchingNameAndDescriptionAppearsOnce(t *testing.T) {
	search := New([]Entry{{Type: "spell", ID: "palla-di-fuoco", Name: "Palla di fuoco", Description: "A burst of fuoco."}})

	got := search.Find("uoc")
	if len(got) != 1 || got[0].ID != "palla-di-fuoco" {
		t.Fatalf("Find(uoc) = %#v, want the spell exactly once", got)
	}
}
