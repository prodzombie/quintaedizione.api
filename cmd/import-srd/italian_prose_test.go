package main

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

func TestItalianMagicItemHeadings(t *testing.T) {
	source, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Magic-Items.json")
	if err != nil {
		t.Fatal(err)
	}
	var items []struct {
		Index string
		Desc  []string
	}
	if err := json.Unmarshal(source, &items); err != nil {
		t.Fatal(err)
	}
	broken := regexp.MustCompile(`\*\* [A-Z][^*\n]{1,60}\*\*|\*\*_[A-Za-z]`)
	for _, item := range items {
		for _, paragraph := range item.Desc {
			if label := broken.FindString(paragraph); label != "" {
				t.Errorf("%s has a split label %q", item.Index, label)
			}
		}
	}
}
