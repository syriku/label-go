package comic

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/syriku/label-go/label"
)

// WorkComic represents a comic currently being worked on, extending the base Comic structure.
type WorkComic struct {
	Comic    `json:"comic"`
	WorkDir  string        `json:"work_dir"`
	Chapters []WorkChapter `json:"chapters"`
}

// WorkChapter represents a chapter being worked on, extending the base Chapter structure.
type WorkChapter struct {
	Chapter `json:"chapter"`
	DirName string       `json:"dir_name"`
	Pages   []PageMeta   `json:"pages"`
	Labels  label.Labels `json:"labels"`
	Tags    []string     `json:"tags"`
}

func (w *WorkChapter) ParseLp(content string) error {
	w.Labels = nil
	content = strings.TrimPrefix(content, "\ufeff")

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, "\r")
	}

	var tags []string
	inTagsSection := false
	firstDashSeen := false

	var pageName string
	var currentLabel *label.Label
	var currentText []string

	finalizeCurrentLabel := func() {
		if currentLabel != nil {
			currentLabel.Text = strings.Trim(strings.Join(currentText, "\n"), "\r\n")
			w.Labels = append(w.Labels, *currentLabel)
			currentLabel = nil
			currentText = nil
		}
	}

	for _, line := range lines {
		// Parse header/tags section
		if !firstDashSeen || inTagsSection {
			if line == "-" {
				if !firstDashSeen {
					firstDashSeen = true
					inTagsSection = true
				} else {
					inTagsSection = false
					w.Tags = tags
				}
				continue
			}
			if inTagsSection {
				tags = append(tags, line)
			}
			continue
		}

		// Parse page divider
		if strings.HasPrefix(line, ">>>>>>>>[") && strings.HasSuffix(line, "]<<<<<<<<") {
			finalizeCurrentLabel()
			pageName = line[len(">>>>>>>>[") : len(line)-len("]<<<<<<<<")]

			// Check if page already exists in w.Pages
			found := false
			for _, p := range w.Pages {
				if p.FileName == pageName {
					found = true
					break
				}
			}
			if !found {
				format := JPG
				ext := strings.ToLower(filepath.Ext(pageName))
				if ext == ".png" {
					format = PNG
				}
				w.Pages = append(w.Pages, PageMeta{
					FileName: pageName,
					Format:   format,
					Size:     [2]uint{0, 0},
				})
			}
			continue
		}

		// Parse label divider
		if strings.HasPrefix(line, "----------------[") {
			idx1 := strings.Index(line, "[")
			idx2 := strings.Index(line, "]----------------[")
			idx3 := strings.LastIndex(line, "]")
			if idx1 != -1 && idx2 != -1 && idx3 != -1 && idx2 > idx1 && idx3 > idx2+len("]----------------[") {
				finalizeCurrentLabel()

				coordsStr := line[idx2+len("]----------------[") : idx3]
				parts := strings.Split(coordsStr, ",")
				if len(parts) == 3 {
					xVal, errX := strconv.ParseFloat(strings.TrimSpace(parts[0]), 32)
					yVal, errY := strconv.ParseFloat(strings.TrimSpace(parts[1]), 32)
					tagIdx, errT := strconv.Atoi(strings.TrimSpace(parts[2]))

					if errX == nil && errY == nil && errT == nil {
						currentLabel = &label.Label{
							Pos:  [2]float32{float32(xVal), float32(yVal)},
							Tag:  tagIdx,
							Page: pageName,
						}
						currentText = []string{}
					}
				}
			}
			continue
		}

		// Collect label text
		if currentLabel != nil {
			currentText = append(currentText, line)
		}
	}

	finalizeCurrentLabel()
	return nil
}

func (w *WorkChapter) ExportLp() (string, error) {
	var sb strings.Builder
	sb.WriteString("1,0\n-\n")
	for _, tag := range w.Tags {
		sb.WriteString(tag)
		sb.WriteString("\n")
	}
	sb.WriteString("-\n使用 LabelGo 导出\n\n\n")

	var pagesToExport []string
	if len(w.Pages) > 0 {
		for _, p := range w.Pages {
			pagesToExport = append(pagesToExport, p.FileName)
		}
	} else {
		seen := make(map[string]bool)
		for _, l := range w.Labels {
			if l.Page != "" && !seen[l.Page] {
				seen[l.Page] = true
				pagesToExport = append(pagesToExport, l.Page)
			}
		}
	}

	for pIdx, pageName := range pagesToExport {
		if pIdx > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(">>>>>>>>[")
		sb.WriteString(pageName)
		sb.WriteString("]<<<<<<<<\n")

		var pageLabels []label.Label
		for _, l := range w.Labels {
			if l.Page == pageName {
				pageLabels = append(pageLabels, l)
			}
		}

		for i, l := range pageLabels {
			sb.WriteString(fmt.Sprintf("----------------[%d]----------------[%.4f,%.4f,%d]\n", i+1, l.Pos[0], l.Pos[1], l.Tag))
			sb.WriteString(l.Text)
			sb.WriteString("\n\n")
		}
	}

	return sb.String(), nil
}
