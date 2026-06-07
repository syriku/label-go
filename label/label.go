package label

// Label represents a label.
type Label struct {
	Pos        [2]float32 `json:"pos"`
	Tag        int        `json:"tag"`
	Text       string     `json:"text"`
	Translated bool       `json:"translated"`
	Reviewed   bool       `json:"reviewed"`
	Page       string     `json:"page"`
}

type Labels []Label
