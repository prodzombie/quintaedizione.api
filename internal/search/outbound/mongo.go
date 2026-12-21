package outbound

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/search"
)

var catalogCollections = []string{
	"ability-scores", "alignments", "backgrounds", "classes", "conditions", "damage-types",
	"equipment", "feats", "languages", "magic-items", "monsters", "poisons", "proficiencies",
	"races", "rules", "skills", "spells", "subclasses", "species",
}

var searchDocumentCollections = append(append([]string(nil), catalogCollections...), "equipment-categories")

type MongoRepository struct {
	db *mongo.Database
}

func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{db: db}
}

func (r *MongoRepository) Load(ctx context.Context, edition, language string) ([]search.Entry, error) {
	return r.load(ctx, edition, language, catalogCollections, false)
}

func (r *MongoRepository) LoadSearchDocuments(ctx context.Context, edition, language string) ([]search.Entry, error) {
	return r.load(ctx, edition, language, searchDocumentCollections, true)
}

func (r *MongoRepository) load(ctx context.Context, edition, language string, collections []string, documents bool) ([]search.Entry, error) {
	var entries []search.Entry
	for _, collectionName := range collections {
		collection := r.db.Collection(collectionName)
		cursor, err := collection.Find(ctx, bson.M{"edition": edition, "language": language})
		if err != nil {
			return nil, fmt.Errorf("find %s for search: %w", collectionName, err)
		}
		var records []bson.M
		if err := cursor.All(ctx, &records); err != nil {
			_ = cursor.Close(ctx)
			return nil, fmt.Errorf("read %s for search: %w", collectionName, err)
		}
		if err := cursor.Close(ctx); err != nil {
			return nil, fmt.Errorf("close %s search cursor: %w", collectionName, err)
		}
		for _, record := range records {
			data := record["data"]
			slug, _ := record["slug"].(string)
			if slug == "" {
				slug, _ = documentField(data, "slug").(string)
			}
			name, _ := documentField(data, "name").(string)
			if slug == "" || name == "" {
				continue
			}
			classSlug, _ := documentField(documentField(data, "class"), "slug").(string)
			var spellLevel *int32
			var spellRange, castingTime string
			var armorClass, hitPoints *int32
			var challengeRating *float64
			if documents && collectionName == "spells" {
				spellLevel = int32Pointer(documentField(data, "level"))
				spellRange, _ = documentField(data, "range").(string)
				castingTime, _ = documentField(data, "casting_time").(string)
			}
			if documents && collectionName == "monsters" {
				armor := documentField(data, "armor_class")
				if values, ok := armor.(bson.A); ok && len(values) > 0 {
					armor = documentField(values[0], "value")
				}
				armorClass = int32Pointer(armor)
				hitPoints = int32Pointer(documentField(data, "hit_points"))
				challengeRating = challengeRatingPointer(documentField(data, "challenge_rating"))
			}
			var facts []search.Fact
			var sections []search.Section
			if documents {
				facts = quickFacts(collectionName, data)
				if collectionName == "rules" {
					sections = ruleSections(data)
				} else {
					sections = visibleSections(data)
				}
			}
			var description []string
			collectDescriptions(data, &description)
			entries = append(entries, search.Entry{
				Type: collectionName, ID: slug, ClassSlug: classSlug, Name: name,
				Description: strings.Join(description, "\n"), Language: language, Edition: edition,
				SpellLevel: spellLevel, SpellRange: spellRange, SpellCastingTime: castingTime,
				MonsterArmorClass: armorClass, MonsterHitPoints: hitPoints, MonsterChallengeRating: challengeRating,
				QuickFacts: facts,
				Sections:   sections,
			})
		}
	}
	if documents {
		if err := r.appendClassFeatureSections(ctx, edition, language, &entries); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

func (r *MongoRepository) appendClassFeatureSections(ctx context.Context, edition, language string, entries *[]search.Entry) error {
	classes := make([]string, 0)
	for _, entry := range *entries {
		if entry.Type == "classes" {
			classes = append(classes, entry.ID)
		}
	}
	if len(classes) == 0 {
		return nil
	}
	cursor, err := r.db.Collection("features").Find(ctx, bson.M{"edition": edition, "language": language, "$or": bson.A{bson.M{"data.class.slug": bson.M{"$in": classes}}, bson.M{"data.class.index": bson.M{"$in": classes}}}})
	if err != nil {
		return fmt.Errorf("find class features for search: %w", err)
	}
	defer cursor.Close(ctx)
	var records []bson.M
	if err := cursor.All(ctx, &records); err != nil {
		return fmt.Errorf("read class features for search: %w", err)
	}
	sort.Slice(records, func(i, j int) bool { return featureSlug(records[i]) < featureSlug(records[j]) })
	for _, record := range records {
		data := record["data"]
		if documentField(data, "subclass") != nil {
			continue
		}
		classSlug, _ := documentField(documentField(data, "class"), "index").(string)
		if classSlug == "" {
			classSlug, _ = documentField(documentField(data, "class"), "slug").(string)
		}
		name, _ := documentField(data, "name").(string)
		slug := featureSlug(record)
		levelName, _ := documentField(documentField(data, "level"), "name").(string)
		var paragraphs []string
		appendDescription(documentField(data, "desc"), &paragraphs)
		appendDescription(documentField(data, "description"), &paragraphs)
		text := strings.TrimSpace(strings.Join(paragraphs, "\n"))
		if classSlug == "" || name == "" || slug == "" || text == "" {
			continue
		}
		if levelName != "" {
			name += " · " + levelName
		}
		for i := range *entries {
			if (*entries)[i].Type == "classes" && (*entries)[i].ID == classSlug {
				(*entries)[i].Sections = append((*entries)[i].Sections, search.Section{ID: "features/" + slug, Heading: name, Text: text})
			}
		}
	}
	return nil
}

func featureSlug(record bson.M) string {
	if slug, ok := record["slug"].(string); ok && slug != "" {
		return slug
	}
	if slug, ok := documentField(record["data"], "slug").(string); ok && slug != "" {
		return slug
	}
	slug, _ := documentField(record["data"], "index").(string)
	return slug
}

// Keep Markdown blocks (especially tables) together. The ordinal distinguishes
// repeated headings within a chapter, even when the titles are identical.
func ruleSections(data any) []search.Section {
	text, ok := documentField(data, "desc").(string)
	if !ok {
		return visibleSections(data)
	}
	var sections []search.Section
	section := search.Section{ID: "description", Heading: "Descrizione"}
	start := 0
	flush := func(end int) {
		section.Text = strings.TrimSpace(text[start:end])
		if section.Text == "" && section.ID != "description" {
			section.Text = section.Heading
		}
		if section.Text != "" {
			sections = append(sections, section)
		}
	}
	pos := 0
	for line := range strings.SplitAfterSeq(text, "\n") {
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			flush(pos)
			section = search.Section{
				ID:      "description/" + strconv.Itoa(len(sections)+1),
				Heading: strings.TrimSpace(strings.TrimLeft(line, "#")),
			}
			start = pos + len(line)
		}
		pos += len(line)
	}
	flush(len(text))
	return sections
}

func visibleSections(data any) []search.Section {
	sections := make([]search.Section, 0, 2)
	var description []string
	seenParagraphs := make(map[string]bool)
	for _, key := range []string{"desc", "description"} {
		var paragraphs []string
		appendDescription(documentField(data, key), &paragraphs)
		for _, paragraph := range paragraphs {
			paragraph = strings.TrimSpace(paragraph)
			if paragraph != "" && !seenParagraphs[paragraph] {
				description = append(description, paragraph)
				seenParagraphs[paragraph] = true
			}
		}
	}
	if text := strings.Join(description, "\n"); text != "" {
		sections = append(sections, search.Section{ID: "description", Heading: "Descrizione", Text: text})
	}
	for _, field := range []struct{ key, id, heading string }{
		{"age", "age", "Età"},
		{"alignment", "alignment", "Allineamento"},
		{"language_desc", "language-description", "Lingue"},
		{"size_description", "size-description", "Taglia"},
		{"notes", "notes", "Note"},
		{"special", "special", "Speciale"},
		{"higher_level", "higher-level", "Ai livelli superiori"},
	} {
		var paragraphs []string
		appendDescription(documentField(data, field.key), &paragraphs)
		text := strings.TrimSpace(strings.Join(paragraphs, "\n"))
		if text != "" {
			sections = append(sections, search.Section{ID: field.id, Heading: field.heading, Text: text})
		}
	}
	for _, field := range []struct{ key, id string }{{"actions", "actions"}, {"bonus_actions", "bonus-actions"}, {"reactions", "reactions"}, {"legendary_actions", "legendary-actions"}, {"special_abilities", "traits"}} {
		for _, action := range arrayValues(documentField(data, field.key)) {
			heading, _ := documentField(action, "name").(string)
			if heading == "" {
				continue
			}
			var paragraphs []string
			appendDescription(documentField(action, "desc"), &paragraphs)
			text := strings.TrimSpace(strings.Join(paragraphs, "\n"))
			if text == "" {
				continue
			}
			id := field.id + "/" + strings.ReplaceAll(strings.ToLower(strings.TrimSpace(heading)), " ", "-")
			sections = append(sections, search.Section{ID: id, Heading: heading, Text: text})
		}
	}
	for _, key := range []string{"feature", "feat", "options", "choices", "trait_options", "features", "proficiency_choices", "starting_equipment_options"} {
		appendNestedSections(documentField(data, key), key, &sections)
	}
	return sections
}

func appendNestedSections(value any, path string, sections *[]search.Section) {
	switch node := value.(type) {
	case map[string]any:
		appendNestedSections(bson.M(node), path, sections)
	case bson.A:
		for i, child := range node {
			appendNestedSections(child, fmt.Sprintf("%s/%d", path, i), sections)
		}
	case []any:
		for i, child := range node {
			appendNestedSections(child, fmt.Sprintf("%s/%d", path, i), sections)
		}
	case bson.M, bson.D:
		name, _ := documentField(node, "name").(string)
		var paragraphs []string
		for _, key := range []string{"desc", "description", "note"} {
			appendDescription(documentField(node, key), &paragraphs)
		}
		text := strings.TrimSpace(strings.Join(paragraphs, "\n"))
		if text != "" {
			heading, id := name, path
			if heading != "" {
				id += "/" + strings.ReplaceAll(strings.ToLower(strings.TrimSpace(heading)), " ", "-")
			} else {
				heading = nestedSectionHeading(path)
			}
			*sections = append(*sections, search.Section{ID: id, Heading: heading, Text: text})
		}
		if object, ok := node.(bson.M); ok {
			keys := make([]string, 0, len(object))
			for key := range object {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				appendNestedSections(object[key], path+"/"+key, sections)
			}
		}
		if object, ok := node.(bson.D); ok {
			for _, field := range object {
				appendNestedSections(field.Value, path+"/"+field.Key, sections)
			}
		}
	}
}

func nestedSectionHeading(path string) string {
	root, _, _ := strings.Cut(path, "/")
	switch root {
	case "options":
		return "Opzione"
	case "choices":
		return "Scelta"
	case "trait_options":
		return "Tratto"
	case "features":
		return "Privilegio"
	case "proficiency_choices":
		return "Competenza"
	case "starting_equipment_options", "equipment_options":
		return "Equipaggiamento"
	case "language_options":
		return "Lingua"
	default:
		return "Dettaglio"
	}
}

func arrayValues(value any) []any {
	switch values := value.(type) {
	case bson.A:
		return []any(values)
	case []any:
		return values
	default:
		return nil
	}
}

func quickFacts(kind string, data any) []search.Fact {
	if kind == "languages" {
		if rare, ok := documentField(data, "is_rare").(bool); ok {
			value := "No"
			if rare {
				value = "Sì"
			}
			return []search.Fact{{Label: "Rara", Value: value}}
		}
	}
	if kind == "poisons" {
		cost := shortValue(documentField(data, "cost"))
		if cost != "" {
			if unit := shortValue(documentField(data, "cost_unit")); unit != "" {
				cost += " " + unit
			}
			return []search.Fact{{Label: "Costo", Value: cost}}
		}
	}
	candidates := map[string][]struct{ label, field string }{
		"ability-scores": {{"Caratteristica", "full_name"}},
		"alignments":     {{"Sigla", "abbreviation"}},
		"classes":        {{"Dado vita", "hit_die"}},
		"subclasses":     {{"Classe", "class.name"}},
		"backgrounds":    {{"Privilegio", "feature.name"}, {"Talento", "feat.name"}, {"Tipo", "category"}},
		"feats":          {{"Prerequisito", "prerequisites"}, {"Tipo", "type"}, {"Tipo", "category"}},
		"species":        {{"Taglia", "size"}, {"Velocità", "speed"}},
		"races":          {{"Taglia", "size"}, {"Velocità", "speed"}},
		"equipment":      {{"Costo", "cost"}, {"Categoria", "equipment_category.name"}},
		"poisons":        {{"Costo", "cost"}, {"Tipo", "type"}},
		"magic-items":    {{"Rarità", "rarity"}, {"Sintonizzazione", "attunement"}},
		"proficiencies":  {{"Categoria", "type"}, {"Ambito", "classes"}},
		"languages":      {{"Categoria", "type"}},
		"skills":         {{"Caratteristica", "ability_score.name"}},
	}
	for _, candidate := range candidates[kind] {
		if value := shortValue(dottedField(data, candidate.field)); value != "" {
			return []search.Fact{{Label: candidate.label, Value: value}}
		}
	}
	if value := shortValue(documentField(data, "category")); value != "" {
		return []search.Fact{{Label: "Categoria", Value: value}}
	}
	return nil
}

func dottedField(value any, path string) any {
	for _, field := range strings.Split(path, ".") {
		value = documentField(value, field)
	}
	return value
}

func shortValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return shortFactText(v)
	case int, int32, int64, float32, float64:
		return shortFactText(fmt.Sprint(v))
	case bool:
		if v {
			return "Richiesta"
		}
		return "Non richiesta"
	case bson.M, bson.D:
		quantity, unit := documentField(v, "quantity"), documentField(v, "unit")
		if quantity != nil && unit != nil {
			return shortFactText(fmt.Sprint(quantity) + " " + fmt.Sprint(unit))
		}
		for _, key := range []string{"name", "value"} {
			if text, ok := documentField(v, key).(string); ok {
				return shortFactText(strings.TrimSpace(text))
			}
		}
	case bson.A:
		if len(v) > 0 {
			return shortValue(v[0])
		}
	case []any:
		if len(v) > 0 {
			return shortValue(v[0])
		}
	}
	return ""
}

func shortFactText(text string) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) > 80 {
		return string(runes[:80])
	}
	return string(runes)
}

func int32Pointer(value any) *int32 {
	switch v := value.(type) {
	case int32:
		return &v
	case int64:
		n := int32(v)
		return &n
	case int:
		n := int32(v)
		return &n
	default:
		return nil
	}
}

func challengeRatingPointer(value any) *float64 {
	if value == nil {
		return nil
	}
	text := fmt.Sprint(value)
	if strings.Contains(text, "/") {
		parts := strings.SplitN(text, "/", 2)
		numerator, firstErr := strconv.ParseFloat(parts[0], 64)
		denominator, secondErr := strconv.ParseFloat(parts[1], 64)
		if firstErr == nil && secondErr == nil && denominator != 0 {
			rating := numerator / denominator
			return &rating
		}
	}
	rating, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil
	}
	return &rating
}

func documentField(value any, name string) any {
	switch document := value.(type) {
	case map[string]any:
		return document[name]
	case bson.M:
		return document[name]
	case bson.D:
		for _, field := range document {
			if field.Key == name {
				return field.Value
			}
		}
	}
	return nil
}

func collectDescriptions(value any, parts *[]string) {
	switch node := value.(type) {
	case bson.M:
		keys := make([]string, 0, len(node))
		for key := range node {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			child := node[key]
			if key == "desc" || key == "description" || key == "higher_level" {
				appendDescription(child, parts)
			}
			collectDescriptions(child, parts)
		}
	case bson.D:
		for _, field := range node {
			if field.Key == "desc" || field.Key == "description" || field.Key == "higher_level" {
				appendDescription(field.Value, parts)
			}
			collectDescriptions(field.Value, parts)
		}
	case bson.A:
		for _, child := range node {
			collectDescriptions(child, parts)
		}
	case []any:
		for _, child := range node {
			collectDescriptions(child, parts)
		}
	}
}

func appendDescription(value any, parts *[]string) {
	switch value := value.(type) {
	case string:
		*parts = append(*parts, value)
	case bson.A:
		for _, item := range value {
			if text, ok := item.(string); ok {
				*parts = append(*parts, text)
			}
		}
	case []any:
		for _, item := range value {
			if text, ok := item.(string); ok {
				*parts = append(*parts, text)
			}
		}
	case []string:
		*parts = append(*parts, value...)
	}
}

func ProjectSearchDocument(kind, slug, language string, data any) *searchv1.SearchDocument {
	name, _ := documentField(data, "name").(string)
	classSlug, _ := documentField(documentField(data, "class"), "slug").(string)
	doc := &searchv1.SearchDocument{ResourceType: kind, Slug: slug, Name: name, ClassSlug: classSlug}
	if kind == "spells" {
		doc.SpellLevel = int32Pointer(documentField(data, "level"))
		doc.SpellRange, _ = documentField(data, "range").(string)
		doc.SpellCastingTime, _ = documentField(data, "casting_time").(string)
	}
	if kind == "monsters" {
		armor := documentField(data, "armor_class")
		if values := arrayValues(armor); len(values) > 0 {
			armor = documentField(values[0], "value")
		}
		doc.MonsterArmorClass = int32Pointer(armor)
		doc.MonsterHitPoints = int32Pointer(documentField(data, "hit_points"))
		doc.MonsterChallengeRating = challengeRatingPointer(documentField(data, "challenge_rating"))
	}
	for _, fact := range quickFacts(kind, data) {
		doc.QuickFacts = append(doc.QuickFacts, &searchv1.QuickFact{Label: fact.Label, Value: fact.Value})
	}
	sections := visibleSections(data)
	if kind == "rules" {
		sections = ruleSections(data)
	}
	for _, section := range sections {
		doc.Sections = append(doc.Sections, &searchv1.SearchSection{SectionId: section.ID, Heading: section.Heading, Text: section.Text})
	}
	return doc
}
