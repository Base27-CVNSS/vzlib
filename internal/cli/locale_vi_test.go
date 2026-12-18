package cli

import (
	"fmt"
	"testing"
)

func TestVietnameseLabels(t *testing.T) {
	old := vietnameseUI
	defer func() { vietnameseUI = old }()
	vietnameseUI = false
	if got := vi("Search books"); got != "Search books" {
		t.Fatalf("English: %q", got)
	}
	vietnameseUI = true
	if got := vi("Search books"); got != "Tim sach" {
		t.Fatalf("Vietnamese: %q", got)
	}
	if got := fmt.Sprintf(vi("Page %d of %d"), 2, 5); got != "Trang 2/5" {
		t.Fatalf("format: %q", got)
	}
	if got := vi("untranslated title"); got != "untranslated title" {
		t.Fatalf("fallback: %q", got)
	}
	for key, value := range vietnameseMessages {
		for _, r := range value {
			if r > 127 {
				t.Errorf("non-ASCII translation of %q: %q", key, value)
			}
		}
	}
}
