package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type entry struct {
	id, name, body string
}

func descriptions(value any, parts *[]string) {
	switch node := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(node))
		for key := range node {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := node[key]
			if key == "desc" || key == "description" || key == "higher_level" {
				switch field := value.(type) {
				case string:
					*parts = append(*parts, field)
				case []any:
					for _, item := range field {
						if s, ok := item.(string); ok {
							*parts = append(*parts, s)
						}
					}
				}
			}
			descriptions(value, parts)
		}
	case []any:
		for _, item := range node {
			descriptions(item, parts)
		}
	}
}

func load(dir string) []entry {
	collections := strings.Fields("Ability-Scores Alignments Backgrounds Classes Conditions Damage-Types Equipment Feats Languages Magic-Items Monsters Poisons Proficiencies Races Rules Skills Species Spells Subclasses")
	var docs []entry
	for _, collection := range collections {
		data, err := os.ReadFile(filepath.Join(dir, "5e-SRD-"+collection+".json"))
		if os.IsNotExist(err) {
			continue
		}
		check(err)
		var rows []map[string]any
		check(json.Unmarshal(data, &rows))
		for _, row := range rows {
			var parts []string
			descriptions(row, &parts)
			docs = append(docs, entry{collection + "/" + row["index"].(string), row["name"].(string), strings.Join(parts, "\n")})
		}
	}
	sort.Slice(docs, func(i, j int) bool {
		if docs[i].name == docs[j].name {
			return docs[i].id < docs[j].id
		}
		return docs[i].name < docs[j].name
	})
	return docs
}

type hit struct {
	id, name, before, match, after string
}

func result(doc entry, q string, inName bool) hit {
	h := hit{id: doc.id, name: doc.name}
	if inName {
		return h
	}
	// Convert the folded offset to a rune position before slicing original text.
	folded := strings.ToLower(doc.body)
	pos := strings.Index(folded, q)
	start := len([]rune(folded[:pos]))
	end := start + len([]rune(q))
	source := []rune(doc.body)
	h.before = string(source[max(0, start-36):start])
	h.match = string(source[start:end])
	h.after = string(source[end:min(len(source), end+36)])
	return h
}
