// Package render converts Markdown into safe HTML with syntax-highlighted
// code blocks, heading anchors, and table-of-contents data.
//
// Security policy: raw HTML inside Markdown is escaped (goldmark's default;
// html.WithUnsafe() is deliberately NOT used). Article files are authoring
// input, never a source of executable HTML, so a maliciously committed file
// cannot inject scripts into the generated site.
package render

import (
	"fmt"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// TOCEntry is one heading captured for the article table of contents.
type TOCEntry struct {
	ID    string
	Text  string
	Level int // 2..4
}

// Result holds rendered document HTML plus derived metadata.
type Result struct {
	HTML string
	TOC  []TOCEntry
}

// Chroma objects are reused across documents. The formatter emits CSS classes
// only (no inline styles) so pages stay small and the palette lives in our CSS.
var (
	chromaOnce sync.Once
	chromaFmt  *chromahtml.Formatter
	chromaSty  *chroma.Style
)

func chromaInit() {
	chromaOnce.Do(func() {
		chromaFmt = chromahtml.New(chromahtml.WithClasses(true))
		if s := styles.Get("native"); s != nil {
			chromaSty = s
		} else {
			chromaSty = styles.Fallback
		}
	})
}

// Highlight renders a code snippet to HTML using Chroma. Unknown languages
// fall back to plain text instead of failing the build.
func Highlight(code, language string) (string, error) {
	chromaInit()
	lower := strings.ToLower(strings.TrimSpace(language))
	var lexer chroma.Lexer
	if lower != "" {
		lexer = lexers.Get(lower)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, code)
	if err != nil {
		return "", fmt.Errorf("tokenise: %w", err)
	}
	var b strings.Builder
	if err := chromaFmt.Format(&b, chromaSty, it); err != nil {
		return "", fmt.Errorf("format: %w", err)
	}
	return b.String(), nil
}

// highlightExtension replaces fenced code blocks with Chroma output wrapped
// in our own markup that includes a copy button.
type highlightExtension struct{}

func (highlightExtension) Extend(m goldmark.Markdown) {
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(fencedRenderer{}, 100),
	))
}

type fencedRenderer struct{}

func (fencedRenderer) ID() string { return "render.ChromaFencedCodeBlock" }

func (fencedRenderer) AddOptions(...renderer.Option) {}

// RegisterFuncs implements renderer.NodeRendererRegistrar. A higher-priority
// node renderer must register functions for all kinds it claims via CanRender,
// otherwise goldmark panics during initialization.
func (fencedRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindCodeBlock, fencedRenderer{}.renderFenced)
	reg.Register(ast.KindFencedCodeBlock, fencedRenderer{}.renderFenced)
}

// renderFenced replaces fenced/indented code blocks with Chroma output wrapped
// in our own markup that includes a screen-reader-labelled copy button.
func (fencedRenderer) renderFenced(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	var sb strings.Builder
	language := ""
	switch n := node.(type) {
	case *ast.FencedCodeBlock:
		lines := n.Lines()
		for i := 0; i < lines.Len(); i++ {
			seg := lines.At(i)
			sb.Write(seg.Value(src))
		}
		language = strings.TrimSpace(string(n.Language(src)))
	case *ast.CodeBlock:
		for i := 0; i < n.Lines().Len(); i++ {
			seg := n.Lines().At(i)
			sb.Write(seg.Value(src))
		}
	}
	hl, err := Highlight(sb.String(), language)
	if err != nil {
		return ast.WalkStop, err
	}
	inner := extractPreContent(hl)
	cls := "code-block"
	if language != "" {
		cls += " language-" + htmlEscape(language)
	}
	fmt.Fprintf(w, "<div class=\"code-wrap\"><button class=\"copy-btn\" type=\"button\" data-copy aria-label=\"Copy code to clipboard\">Copy</button><pre class=%q tabindex=\"0\"><code>%s</code></pre></div>\n", cls, inner)
	return ast.WalkSkipChildren, nil
}

// extractPreContent pulls the text between <pre...> and </pre> from Chroma
// formatter output, falling back to escaping the whole string.
func extractPreContent(s string) string {
	start := strings.Index(s, "<pre")
	if start < 0 {
		return htmlEscape(strings.TrimRight(s, "\n"))
	}
	gt := strings.IndexByte(s[start:], '>')
	if gt < 0 {
		return htmlEscape(strings.TrimRight(s, "\n"))
	}
	body := s[start+gt+1:]
	end := strings.LastIndex(body, "</pre>")
	if end < 0 {
		return htmlEscape(strings.TrimRight(s, "\n"))
	}
	return body[:end]
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

// collectTOC walks the parsed AST and records h2–h4 headings together with the
// IDs goldmark's auto-heading-ID parser assigned, so TOC links always match
// the rendered anchors.
func collectTOC(doc ast.Node, src []byte) []TOCEntry {
	var entries []TOCEntry
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok || h.Level < 2 || h.Level > 4 {
			return ast.WalkContinue, nil
		}
		idStr := ""
		if v, _ := h.AttributeString("id"); v != nil {
			switch b := v.(type) {
			case []byte:
				idStr = string(b)
			case string:
				idStr = b
			}
		}
		text := inlineText(h, src)
		if idStr == "" {
			idStr = slugHeading(text)
		}
		entries = append(entries, TOCEntry{ID: idStr, Text: text, Level: h.Level})
		return ast.WalkContinue, nil
	})
	return entries
}

// inlineText extracts the visible text of an inline node tree.
func inlineText(n ast.Node, src []byte) string {
	var b strings.Builder
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch t := c.(type) {
		case *ast.Text:
			seg := t.Segment
			b.Write(seg.Value(src))
		case *ast.RawHTML:
		// skipped: raw HTML is escaped by the renderer anyway
		default:
			b.WriteString(inlineText(c, src))
		}
	}
	return strings.TrimSpace(b.String())
}

func slugHeading(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := true
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// Document renders a full Markdown document to safe HTML and extracts the
// table of contents. Headings receive stable IDs via goldmark's
// auto-heading-ID parser option.
func Document(src string) (*Result, error) {
	gm := goldmark.New(
		goldmark.WithExtensions(
			extension.Table,
			extension.Strikethrough,
			extension.TaskList,
			extension.Linkify,
			extension.Footnote,
			highlightExtension{},
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithXHTML(),
		),
	)
	source := []byte(src)
	reader := text.NewReader(source)
	doc := gm.Parser().Parse(reader)
	toc := collectTOC(doc, source)
	var buf strings.Builder
	if err := gm.Renderer().Render(&buf, source, doc); err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	return &Result{HTML: buf.String(), TOC: toc}, nil
}

// Inline renders a short Markdown fragment (used for project/page bodies).
func Inline(src string) (string, error) {
	r, err := Document(src)
	if err != nil {
		return "", err
	}
	return r.HTML, nil
}
