package comic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAndExportLp(t *testing.T) {
	// Read the sample file
	samplePath := filepath.Join("..", "sample", "lp_sample.txt")
	contentBytes, err := os.ReadFile(samplePath)
	if err != nil {
		t.Fatalf("Failed to read sample file: %v", err)
	}
	content := string(contentBytes)

	var w WorkChapter
	err = w.ParseLp(content)
	if err != nil {
		t.Fatalf("ParseLp failed: %v", err)
	}

	// Verify Pages
	if len(w.Pages) != 2 {
		t.Errorf("Expected 2 pages, got %d", len(w.Pages))
	} else {
		if w.Pages[0].FileName != "01.jpg" || w.Pages[0].Format != JPG {
			t.Errorf("Page 0 mismatch: %+v", w.Pages[0])
		}
		if w.Pages[1].FileName != "02.jpg" || w.Pages[1].Format != JPG {
			t.Errorf("Page 1 mismatch: %+v", w.Pages[1])
		}
	}

	// Verify Labels
	if len(w.Labels) != 3 {
		t.Fatalf("Expected 3 labels, got %d", len(w.Labels))
	}

	l0 := w.Labels[0]
	if l0.Page != "01.jpg" || l0.Tag != 2 || l0.Text != "将真正的心意\n隐藏在背后——。" {
		t.Errorf("Label 0 mismatch: %+v", l0)
	}
	if l0.Pos[0] != 0.1588 || l0.Pos[1] != 0.0558 {
		t.Errorf("Label 0 Pos mismatch: %+v", l0.Pos)
	}

	l1 := w.Labels[1]
	if l1.Page != "02.jpg" || l1.Tag != 2 || l1.Text != "如果要回应喜欢\n这份心意" {
		t.Errorf("Label 1 mismatch: %+v", l1)
	}
	if l1.Pos[0] != 0.7085 || l1.Pos[1] != 0.1033 {
		t.Errorf("Label 1 Pos mismatch: %+v", l1.Pos)
	}

	l2 := w.Labels[2]
	if l2.Page != "02.jpg" || l2.Tag != 2 || l2.Text != "一定\n要用同等分量的" {
		t.Errorf("Label 2 mismatch: %+v", l2)
	}
	if l2.Pos[0] != 0.5273 || l2.Pos[1] != 0.2309 {
		t.Errorf("Label 2 Pos mismatch: %+v", l2.Pos)
	}

	// Verify Tags
	if len(w.Tags) != 2 || w.Tags[0] != "框内" || w.Tags[1] != "框外" {
		t.Errorf("Expected tags [框内, 框外], got %+v", w.Tags)
	}

	// Export back to LP
	exported, err := w.ExportLp()
	if err != nil {
		t.Fatalf("ExportLp failed: %v", err)
	}

	// Normalize newlines and ignore comment lines for comparison
	normalize := func(s string) string {
		s = strings.TrimPrefix(s, "\ufeff")
		s = strings.ReplaceAll(s, "\r\n", "\n")
		lines := strings.Split(s, "\n")
		dashCount := 0
		var filteredLines []string
		for _, line := range lines {
			trimmed := strings.TrimRight(line, " \t")
			if trimmed == "-" {
				dashCount++
				filteredLines = append(filteredLines, trimmed)
				continue
			}
			if dashCount == 2 {
				dashCount++
				continue
			}
			filteredLines = append(filteredLines, trimmed)
		}
		return strings.TrimSpace(strings.Join(filteredLines, "\n"))
	}

	if normalize(exported) != normalize(content) {
		t.Errorf("Exported content does not match original sample.\nExported:\n%s\nOriginal:\n%s", exported, content)
	}

	// Test Roundtrip parsing of the exported string
	var w2 WorkChapter
	err = w2.ParseLp(exported)
	if err != nil {
		t.Fatalf("Roundtrip ParseLp failed: %v", err)
	}

	if len(w2.Pages) != len(w.Pages) || len(w2.Labels) != len(w.Labels) {
		t.Fatalf("Roundtrip mismatch: pages count %d vs %d, labels count %d vs %d",
			len(w2.Pages), len(w.Pages), len(w2.Labels), len(w.Labels))
	}
	for i := range w.Labels {
		if w2.Labels[i].Page != w.Labels[i].Page ||
			w2.Labels[i].Tag != w.Labels[i].Tag ||
			w2.Labels[i].Text != w.Labels[i].Text ||
			w2.Labels[i].Pos[0] != w.Labels[i].Pos[0] ||
			w2.Labels[i].Pos[1] != w.Labels[i].Pos[1] {
			t.Errorf("Roundtrip label %d mismatch: %+v vs %+v", i, w2.Labels[i], w.Labels[i])
		}
	}
}
