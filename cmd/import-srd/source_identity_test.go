package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceIdentities(t *testing.T) {
	files, err := filepath.Glob("../../data/srd/*/*/*.json")
	if err != nil || len(files) != 100 {
		t.Fatalf("catalog files = %d, error = %v", len(files), err)
	}
	for _, filename := range files {
		t.Run(filename, func(t *testing.T) {
			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			var records []map[string]any
			if err := json.Unmarshal(content, &records); err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]bool)
			for _, record := range records {
				slug, _ := record["slug"].(string)
				if slug == "" || seen[slug] {
					t.Fatalf("empty or duplicate slug %q", slug)
				}
				seen[slug] = true
				checkSourceIdentity(t, slug, record)
			}
		})
	}
}

func checkSourceIdentity(t *testing.T, path string, value any) {
	t.Helper()
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			switch key {
			case "index", "url", "class_levels", "subclass_levels", "resource_list_url":
				t.Errorf("%s contains obsolete key %q", path, key)
			}
			checkSourceIdentity(t, path+"."+key, child)
		}
	case []any:
		for _, member := range v {
			checkSourceIdentity(t, path, member)
		}
	case string:
		if strings.Contains(v, "/api/2014/") || strings.Contains(v, "/api/2024/") || strings.Contains(v, "/api/images/") {
			t.Errorf("%s contains an API URL", path)
		}
	}
}

func TestTypedSourceReferencesResolve(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, language := range []string{"en", "it"} {
			t.Run(edition+"/"+language, func(t *testing.T) {
				files, err := filepath.Glob(filepath.Join("../../data/srd", edition, language, "*.json"))
				if err != nil {
					t.Fatal(err)
				}
				catalog := make(map[string]map[string]map[string]any)
				for _, filename := range files {
					content, err := os.ReadFile(filename)
					if err != nil {
						t.Fatal(err)
					}
					var records []map[string]any
					if err := json.Unmarshal(content, &records); err != nil {
						t.Fatal(err)
					}
					kind := strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(filename), "5e-SRD-"), ".json"))
					catalog[kind] = make(map[string]map[string]any)
					for _, record := range records {
						catalog[kind][record["slug"].(string)] = record
					}
				}
				for kind, records := range catalog {
					for slug, record := range records {
						checkTypedReference(t, catalog, kind+"/"+slug, record)
					}
				}
				for slug, feature := range catalog["features"] {
					prerequisites, _ := feature["prerequisites"].([]any)
					for _, entry := range prerequisites {
						row := entry.(map[string]any)
						for _, kind := range []string{"spell", "feature"} {
							if target, ok := row[kind].(string); ok && catalog[kind+"s"][target] == nil {
								t.Errorf("features/%s has missing %s prerequisite %q", slug, kind, target)
							}
						}
					}
				}
			})
		}
	}
}

func checkTypedReference(t *testing.T, catalog map[string]map[string]map[string]any, path string, value any) {
	t.Helper()
	check := func(kind, slug string) {
		if catalog[kind][slug] == nil {
			t.Errorf("%s has unresolved reference %s/%s", path, kind, slug)
		}
	}
	switch v := value.(type) {
	case map[string]any:
		if item, ok := v["item"].(map[string]any); ok && v["option_type"] == "reference" {
			if kind, _ := item["kind"].(string); kind == "" {
				t.Errorf("%s has an option without a destination kind", path)
			}
		}
		if kind, ok := v["kind"].(string); ok {
			if slug, ok := v["slug"].(string); ok {
				check(kind, slug)
			}
		}
		for _, pair := range []struct{ kind, reference string }{{"subject_kind", "reference"}, {"of_kind", "of"}} {
			if kind, ok := v[pair.kind].(string); ok {
				ref := v[pair.reference].(map[string]any)
				check(kind, ref["slug"].(string))
			}
		}
		if kind, ok := v["all_of_kind"].(string); ok && len(catalog[kind]) == 0 {
			t.Errorf("%s has unresolved pool %s", path, kind)
		}
		for key, child := range v {
			checkTypedReference(t, catalog, path+"."+key, child)
		}
	case []any:
		for _, member := range v {
			checkTypedReference(t, catalog, path, member)
		}
	}
}
