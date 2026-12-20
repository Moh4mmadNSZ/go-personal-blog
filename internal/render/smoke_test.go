package render

import (
	"strings"
	"testing"
)

func TestDocumentSmoke(t *testing.T) {
	src := "# Title\n\n## Hello World & More\n\nSome *text* with `code`.\n\n```go\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```\n\n### Second heading\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n<script>alert(1)</script>\n"
	r, err := Document(src)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("TOC:", r.TOC)
	t.Log("\n" + r.HTML)
	if strings.Contains(r.HTML, "<script>") {
		t.Error("raw HTML was not escaped")
	}
	if len(r.TOC) != 2 {
		t.Errorf("want 2 TOC entries, got %d", len(r.TOC))
	}
	for _, e := range r.TOC {
		if !strings.Contains(r.HTML, `id="`+e.ID+`"`) {
			t.Errorf("TOC id %q missing from rendered heading", e.ID)
		}
	}
}
