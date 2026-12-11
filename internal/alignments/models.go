package alignments

type Alignment struct {
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	Abbreviation string   `json:"abbreviation"`
	Description  []string `json:"description"`
}
