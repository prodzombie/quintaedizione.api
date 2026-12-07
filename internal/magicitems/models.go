package magicitems

type Reference struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type Rarity struct {
	Name string `json:"name"`
}

type MagicItem struct {
	Slug              string      `json:"slug"`
	Name              string      `json:"name"`
	Description       []string    `json:"description"`
	EquipmentCategory Reference   `json:"equipment_category"`
	Rarity            Rarity      `json:"rarity"`
	Variant           bool        `json:"variant"`
	Variants          []Reference `json:"variants"`
	Image             *string     `json:"image,omitempty"`
	Attunement        *bool       `json:"attunement,omitempty"`
	LimitedTo         *string     `json:"limited_to,omitempty"`
}
