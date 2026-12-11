package ancestry

type speciesSize struct {
	Fixed   *string `json:"fixed,omitempty"`
	Options *Choice `json:"options,omitempty"`
}

type traitGrant struct {
	Trait Reference `json:"trait"`
	Level *int      `json:"level,omitempty"`
}

type subspeciesDetail struct {
	Slug       string        `json:"slug"`
	Name       string        `json:"name"`
	Species    *Reference    `json:"species,omitempty"`
	DamageType *Reference    `json:"damage_type,omitempty"`
	Traits     *[]traitGrant `json:"traits,omitempty"`
}

type subspeciesReference struct {
	Slug   string            `json:"slug"`
	Name   string            `json:"name"`
	Detail *subspeciesDetail `json:"detail,omitempty"`
}

func (p Parent) SpeciesDetail() any {
	result := map[string]any{"slug": p.Slug, "name": p.Name, "speed": p.Speed, "traits": p.Traits}
	if p.Type != nil {
		result["type"] = p.Type
	}
	if p.Size != nil || p.SizeOptions != nil {
		result["size"] = speciesSize{Fixed: p.Size, Options: p.SizeOptions}
	}
	if p.Subspecies == nil {
		return result
	}
	children := make([]subspeciesReference, 0, len(*p.Subspecies))
	for _, ref := range *p.Subspecies {
		child := subspeciesReference{Slug: ref.Slug, Name: ref.Name}
		if d := ref.Detail; d != nil {
			child.Detail = &subspeciesDetail{Slug: d.Slug, Name: d.Name, Species: d.Species, DamageType: d.DamageType}
			if d.Traits != nil {
				grants := make([]traitGrant, 0, len(*d.Traits))
				for _, trait := range *d.Traits {
					grants = append(grants, traitGrant{Trait: Reference{Slug: trait.Slug, Name: trait.Name}, Level: trait.Level})
				}
				child.Detail.Traits = &grants
			}
		}
		children = append(children, child)
	}
	result["subspecies"] = children
	return result
}
