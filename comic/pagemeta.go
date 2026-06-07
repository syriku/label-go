package comic

// ImageFormat represents the image file format.
type ImageFormat int

const (
	JPG ImageFormat = iota
	PNG
)

// PageMeta represents the metadata of a single comic page.
type PageMeta struct {
	FileName string      `json:"filename"`
	Format   ImageFormat `json:"format"`
	Size     [2]uint     `json:"size"`
}
