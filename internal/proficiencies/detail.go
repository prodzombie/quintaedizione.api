package proficiencies

func (p Proficiency) Detail() map[string]any {
	grants := map[string]any{"classes": p.Classes}
	if p.Races != nil {
		grants["races"] = p.Races
	}
	if p.Backgrounds != nil {
		grants["backgrounds"] = p.Backgrounds
	}
	return map[string]any{
		"slug": p.Slug, "name": p.Name, "type": p.Type,
		"subject":    map[string]any{"kind": p.SubjectKind, "reference": p.Reference},
		"granted_by": grants,
	}
}
