package catalogv2

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	"github.com/prodzombie/quintaedizione.api/internal/mechanics"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

var linkPattern = regexp.MustCompile(`\]\(([a-z-]+):([^#)]+)(?:#([^)]*))?\)`)
var relationKinds = map[string]string{
	"ability": "ability-scores", "spellcasting_ability": "ability-scores", "gear_category": "equipment-categories", "equipment_categories": "equipment-categories", "alignments": "alignments", "ammunition": "equipment", "contents": "equipment", "armor": "equipment", "craft": "equipment", "storage": "equipment", "backgrounds": "backgrounds", "children": "rules", "forms": "monsters", "invocations": "features", "racial_traits": "traits", "ability_score": "ability-scores", "ability_scores": "ability-scores", "dc_type": "ability-scores", "school": "magic-schools", "classes": "classes", "class": "classes", "subclasses": "subclasses", "subclass": "subclasses", "races": "races", "race": "races", "subraces": "subraces", "subrace": "subraces", "species": "species", "subspecies": "subspecies", "traits": "traits", "trait": "traits", "proficiencies": "proficiencies", "proficiency": "proficiencies", "starting_proficiencies": "proficiencies", "saving_throws": "ability-scores", "skills": "skills", "languages": "languages", "language": "languages", "damage_type": "damage-types", "condition": "conditions", "condition_immunities": "conditions", "equipment_category": "equipment-categories", "equipment": "equipment", "starting_equipment": "equipment", "properties": "weapon-properties", "weapon_mastery": "weapon-mastery-properties", "mastery": "weapon-mastery-properties", "features": "features", "feature": "features", "prerequisite_feature": "features", "spells": "spells", "spell": "spells", "prerequisite_spell": "spells", "feat": "feats", "feats": "feats",
}

func relationsFor(p *snapshot, r Record) []*pb.CatalogRelation {
	var result []*pb.CatalogRelation
	seen := map[string]bool{}
	add := func(kind, slug, path, section string) {
		if slug == "" || p.byID[key(r.Language, kind, slug)].Slug == "" || (kind == r.Kind && slug == r.Slug) {
			return
		}
		relation := "references"
		switch {
		case strings.Contains(path, "choice") || strings.Contains(path, "option"):
			relation = "can-choose"
		case strings.Contains(path, "prerequisite"):
			relation = "requires"
		case strings.Contains(path, "starting_") || strings.HasPrefix(path, "features") || strings.HasPrefix(path, "traits"):
			relation = "grants"
		case strings.HasPrefix(path, "class") || strings.HasPrefix(path, "race") || strings.HasPrefix(path, "species") || strings.HasPrefix(path, "subclass"):
			relation = "belongs-to"
		}
		identity := kind + ":" + slug + ":" + path + ":" + section
		if seen[identity] {
			return
		}
		seen[identity] = true
		result = append(result, &pb.CatalogRelation{Source: reference(r), Target: &pb.Reference{Kind: kind, Slug: slug}, Path: path, Relation: relation, Level: integer(r.Data["level"]), Section: section})
	}
	var walk func(any, string, string)
	walk = func(v any, path, kind string) {
		switch n := v.(type) {
		case map[string]any:
			if path != "" {
				if strings.Contains(path, "prerequisites") && str(n["type"]) == "level" {
					kind = "levels"
				}
				if t := str(n["kind"]); knownKind(t) {
					kind = t
				}
				if kind != "" {
					add(kind, refSlug(n), path, str(n["section"]))
				}
			}
			keys := make([]string, 0, len(n))
			for k := range n {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				ck := relationKinds[k]
				if k == "of" {
					ck = str(n["of_kind"])
				}
				if k == "reference" && r.Kind == "proficiencies" {
					ck = str(r.Data["subject_kind"])
				}
				if k == "variants" {
					ck = r.Kind
				}
				if k == "parent" {
					ck = r.Kind
				}
				if k == "item" && ck == "" {
					ck = kind
				}
				if k == "prerequisites" {
					ck = "features"
				}
				if k == "level" && object(n[k]) != nil {
					ck = "levels"
				}
				child := k
				if path != "" {
					child = path + "." + k
				}
				walk(n[k], child, ck)
			}
		case []any:
			for i, x := range n {
				walk(x, fmt.Sprintf("%s[%d]", path, i), kind)
			}
		case string:
			if kind != "" {
				add(kind, n, path, "")
			}
			for _, m := range linkPattern.FindAllStringSubmatch(n, -1) {
				add(m[1], m[2], path, m[3])
			}
		}
	}
	walk(r.Data, "", "")
	m := mechanics.Project(r.Edition, r.Language, r.Kind, r.Data)
	addGrants := func(grants []*pb.Grant, path string) {
		for i, g := range grants {
			if ref := g.GetCast().GetSpell(); ref != nil {
				before := len(result)
				add(ref.Kind, ref.Slug, fmt.Sprintf("%s[%d].cast", path, i), "")
				if len(result) > before {
					result[len(result)-1].Relation = "grants"
					if g.GetRequirement() != nil {
						result[len(result)-1].Condition = g.GetRequirement().String()
					}
				}
			}
		}
	}
	addGrants(m.GetGrants(), "mechanics.grants")
	for i, a := range m.GetActions() {
		addGrants(a.GetGrants(), fmt.Sprintf("mechanics.actions[%d].grants", i))
	}
	return result
}

func (s *Service) ListRelated(ctx context.Context, req *pb.ListRelatedRequest) (*pb.ListRelatedResponse, error) {
	ref := req.GetReference()
	if err := validReference(ref); err != nil {
		return nil, err
	}
	direction := req.GetDirection()
	if direction != "" && direction != "outgoing" && direction != "incoming" && direction != "both" {
		return nil, status.Error(codes.InvalidArgument, "direction: expected outgoing, incoming or both")
	}
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	lang := cataloglanguage.FromContext(ctx)
	if _, ok := p.byID[key(lang, ref.Kind, ref.Slug)]; !ok {
		return nil, status.Error(codes.NotFound, "resource not found")
	}
	rows := []*pb.CatalogRelation{}
	id := key(lang, ref.Kind, ref.Slug)
	candidates := []*pb.CatalogRelation{}
	if direction != "incoming" {
		candidates = append(candidates, p.outgoing[id]...)
	}
	if direction == "incoming" || direction == "both" {
		candidates = append(candidates, p.incoming[id]...)
	}
	for _, r := range candidates {
		if len(req.GetRelations()) > 0 && !includes(req.GetRelations(), r.Relation) {
			continue
		}
		if ((direction != "incoming") && proto.Equal(r.Source, ref)) || ((direction == "incoming" || direction == "both") && proto.Equal(r.Target, ref)) {
			rows = append(rows, r)
		}
	}
	scope := proto.Clone(req).(*pb.ListRelatedRequest)
	scope.PageToken = ""
	scope.PageSize = 0
	start, end, next, err := page(p, "related:"+lang, scope, req.GetPageSize(), req.GetPageToken(), len(rows))
	if err != nil {
		return nil, err
	}
	return &pb.ListRelatedResponse{Items: rows[start:end], NextPageToken: next, Revision: p.revision}, nil
}

func (s *Service) GetProgression(ctx context.Context, req *pb.GetProgressionRequest) (*pb.GetProgressionResponse, error) {
	ref := req.GetReference()
	if err := validReference(ref); err != nil {
		return nil, err
	}
	if ref.Kind != "classes" && ref.Kind != "subclasses" {
		return nil, status.Error(codes.InvalidArgument, "reference.kind: progression requires classes or subclasses")
	}
	from, to := req.GetFromLevel(), req.GetToLevel()
	if from == 0 {
		from = 1
	}
	if to == 0 {
		to = 20
	}
	if from < 1 || to > 20 || from > to {
		return nil, status.Error(codes.InvalidArgument, "invalid level interval")
	}
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	lang := cataloglanguage.FromContext(ctx)
	if _, ok := p.byID[key(lang, ref.Kind, ref.Slug)]; !ok {
		return nil, status.Error(codes.NotFound, "resource not found")
	}
	result := &pb.GetProgressionResponse{Revision: p.revision}
	field := "class"
	if ref.Kind == "subclasses" {
		field = "subclass"
	}
	rows := []Record{}
	for _, r := range p.records[lang] {
		if r.Kind != "levels" && r.Kind != "features" {
			continue
		}
		if refSlug(r.Data[field]) != ref.Slug {
			continue
		}
		if ref.Kind == "classes" && object(r.Data["subclass"]) != nil {
			continue
		}
		level := integer(r.Data["level"])
		if level == nil {
			o := object(r.Data["level"])
			level = integer(o["level"])
			if level == nil {
				if source, ok := p.byID[key(lang, "levels", refSlug(o))]; ok {
					level = integer(source.Data["level"])
				}
			}
		}
		if level == nil || *level < from || *level > to {
			continue
		}
		rows = append(rows, r)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := integer(rows[i].Data["level"]), integer(rows[j].Data["level"])
		return a != nil && b != nil && *a < *b
	})
	seen := map[string]bool{}
	for _, r := range rows {
		res, err := s.resource(ctx, r)
		if err != nil {
			return nil, err
		}
		if r.Kind == "levels" {
			result.Events = append(result.Events, res)
		} else {
			result.Definitions = append(result.Definitions, res)
			seen[r.Slug] = true
		}
	}
	for _, r := range rows {
		for _, rel := range relationsFor(p, r) {
			if rel.Target.Kind == "features" && !seen[rel.Target.Slug] {
				res, err := s.resource(ctx, p.byID[key(lang, "features", rel.Target.Slug)])
				if err != nil {
					return nil, err
				}
				result.Definitions = append(result.Definitions, res)
				seen[rel.Target.Slug] = true
			}
		}
	}
	return result, nil
}
