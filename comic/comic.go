package comic

// Comic represents a comic.
type Comic struct {
	Title    string `gorm:"uniqueIndex" json:"title"`
	Chapters uint   `json:"chapters"`
}

// Chapter represents a single chapter of a comic.
type Chapter struct {
	Title     string `gorm:"uniqueIndex:idx_chapter_title_order" json:"title"`
	Order     uint   `gorm:"uniqueIndex:idx_chapter_title_order" json:"order"`
	PageCount uint   `json:"page_count"`
}
