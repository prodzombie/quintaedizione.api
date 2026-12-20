package catalogv2

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"sort"
)

func paragraphs(v any) []string {
	if s := str(v); s != "" {
		return []string{s}
	}
	out := []string{}
	for _, p := range array(v) {
		if s := str(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
func projectDefinition(out *pb.CatalogResource, r Record) {
	d := r.Data
	definition := &pb.Definition{Slug: r.Slug, Name: recordName(r), Paragraphs: append(paragraphs(d["description"]), paragraphs(d["desc"])...), Level: integer(d["level"])}
	for k, kind := range relationKinds {
		if k == "trait" || k == "feature" || k == "class" || k == "race" || k == "species" || k == "subclass" || k == "traits" || k == "racial_traits" || k == "damage_type" {
			refs := array(d[k])
			if object(d[k]) != nil {
				refs = []any{d[k]}
			}
			for _, v := range refs {
				if slug := refSlug(v); slug != "" {
					definition.References = append(definition.References, &pb.Reference{Kind: kind, Slug: slug})
				}
			}
		}
	}
	sort.Slice(definition.References, func(i, j int) bool {
		a, b := definition.References[i], definition.References[j]
		return a.Kind+":"+a.Slug < b.Kind+":"+b.Slug
	})
	switch r.Kind {
	case "features":
		out.Detail = &pb.CatalogResource_Feature{Feature: definition}
	case "magic-schools":
		out.Detail = &pb.CatalogResource_MagicSchool{MagicSchool: definition}
	case "subraces":
		out.Detail = &pb.CatalogResource_Subrace{Subrace: definition}
	case "subspecies":
		out.Detail = &pb.CatalogResource_Subspecies{Subspecies: definition}
	case "traits":
		out.Detail = &pb.CatalogResource_Trait{Trait: definition}
	case "weapon-mastery-properties":
		out.Detail = &pb.CatalogResource_WeaponMasteryProperty{WeaponMasteryProperty: definition}
	case "weapon-properties":
		out.Detail = &pb.CatalogResource_WeaponProperty{WeaponProperty: definition}
	case "levels":
		level := &pb.LevelDetail{Slug: r.Slug, Name: recordName(r), Level: out.Mechanics.GetLevel(), Series: out.Mechanics.GetSeries()}
		if slug := refSlug(d["class"]); slug != "" {
			level.Class = &pb.Reference{Kind: "classes", Slug: slug}
		}
		if slug := refSlug(d["subclass"]); slug != "" {
			level.Subclass = &pb.Reference{Kind: "subclasses", Slug: slug}
		}
		for _, v := range array(d["features"]) {
			if slug := refSlug(v); slug != "" {
				level.Features = append(level.Features, &pb.Reference{Kind: "features", Slug: slug})
			}
		}
		out.Detail = &pb.CatalogResource_Level{Level: level}
	}
}
