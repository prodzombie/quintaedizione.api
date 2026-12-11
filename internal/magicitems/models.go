package magicitems

type Reference struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type Rarity struct {
	Name string `json:"name"`
}

type Variants struct {
	IsVariant bool        `json:"is_variant"`
	Entries   []Reference `json:"entries"`
}

type Attunement struct {
	Required    bool    `json:"required"`
	Restriction *string `json:"restriction,omitempty"`
}

type MagicItem struct {
	Slug              string      `json:"slug"`
	Name              string      `json:"name"`
	Description       []string    `json:"description"`
	EquipmentCategory Reference   `json:"equipment_category"`
	Rarity            Rarity      `json:"rarity"`
	Variants          Variants    `json:"variants"`
	Image             *string     `json:"image,omitempty"`
	Attunement        *Attunement `json:"attunement,omitempty"`
	LimitedTo         *string     `json:"limited_to,omitempty"`
}
