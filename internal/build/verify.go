package build

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/html"

	"moh4mmad.dev/internal/config"
)

// requiredFiles are output artifacts every build must produce.
var requiredFiles = []string{
	"index.html",
	"blog/index.html",
	"projects/index.html",
	"about/index.html",
	"404.html",
	"rss.xml",
	"sitemap.xml",
	"robots.txt",
	"_headers",
	"assets/style.css",
	"assets/chroma.css",
	"assets/app.js",
	"assets/favicon.svg",
	"assets/favicon-32.png",
	"assets/apple-touch-icon.png",
	"assets/og-default.png",
}

var (
	dateOnlyRe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	htmlSuffix   = ".html"
	draftScanFmt = "blog/%s/"
)

type linkRef struct {
	kind   string // a, link, script, img
	value  string
	rel    string
	target string
}

type htmlPage struct {
	rel  string
	raw  []byte
	text string

	title      string
	titleCount int
	desc       string
	descCount  int

	canonical string
	noindex   bool

	lang       string
	hasCharset bool
	viewport   string

	h1Count   int
	mainCount int
	mainID    string

	ids    map[string]int
	links  []linkRef
	jsonld []string
	metas  map[string][]string
	issues []string
}

// VerifyOutput checks a generated output tree before it is published. It
// enforces the quality and safety invariants documented in
// docs/architecture.md: required files, unique titles/descriptions, canonical
// URLs, single h1/main, unique IDs, resolvable internal links and fragments,
// valid JSON-LD, RSS and sitemap coverage, robots.txt, and the complete
// absence of draft URLs from every artifact.
func VerifyOutput(dir string, cfg *config.Site, draftSlugs []string) error {
	if cfg == nil {
		return fmt.Errorf("verify: nil config")
	}
	files, err := readTree(dir)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	var issues []string
	add := func(format string, args ...any) {
		issues = append(issues, fmt.Sprintf(format, args...))
	}

	// Required artifacts.
	for _, rel := range requiredFiles {
		if _, ok := files[rel]; !ok {
			add("missing required file %s", rel)
		}
	}

	// Draft URLs must not appear anywhere in the output.
	for _, slug := range draftSlugs {
		if slug == "" {
			continue
		}
		needle := []byte(fmt.Sprintf(draftScanFmt, slug))
		if _, ok := files["blog/"+slug+"/index.html"]; ok {
			add("draft %q was rendered as a page", slug)
		}
		for rel, data := range files {
			if bytes.Contains(data, needle) {
				add("draft URL %q leaked into %s", "blog/"+slug+"/", rel)
			}
		}
	}

	// Parse every HTML file.
	rels := make([]string, 0, len(files))
	for rel := range files {
		if strings.HasSuffix(rel, htmlSuffix) {
			rels = append(rels, rel)
		}
	}
	sort.Strings(rels)
	pages := map[string]*htmlPage{}
	for _, rel := range rels {
		page, parseIssues := inspectHTML(rel, files[rel])
		pages[rel] = page
		for _, msg := range parseIssues {
			add("%s: %s", rel, msg)
		}
	}
	if len(pages) == 0 {
		add("no HTML pages found")
	}

	titles := map[string]string{}
	descriptions := map[string]string{}
	canonicals := map[string]string{}

	for _, rel := range rels {
		page := pages[rel]
		for _, msg := range page.issues {
			add("%s: %s", rel, msg)
		}

		// Structural and metadata requirements.
		if page.lang == "" {
			add("%s: <html> is missing a lang attribute", rel)
		}
		if !page.hasCharset {
			add("%s: missing <meta charset>", rel)
		}
		if !strings.Contains(page.viewport, "width=device-width") {
			add("%s: missing responsive viewport meta", rel)
		}
		if page.titleCount != 1 {
			add("%s: expected exactly one <title> element, found %d", rel, page.titleCount)
		}
		if page.title == "" {
			add("%s: missing or empty <title>", rel)
		} else if prev, dup := titles[page.title]; dup {
			add("%s: duplicate title %q (also used by %s)", rel, page.title, prev)
		} else {
			titles[page.title] = rel
		}
		if page.descCount != 1 {
			add("%s: expected exactly one meta description, found %d", rel, page.descCount)
		}
		if page.desc == "" {
			add("%s: missing or empty meta description", rel)
		} else if prev, dup := descriptions[page.desc]; dup {
			add("%s: duplicate meta description (also used by %s)", rel, prev)
		} else {
			descriptions[page.desc] = rel
		}
		if page.h1Count != 1 {
			add("%s: expected exactly one <h1>, found %d", rel, page.h1Count)
		}
		if page.mainCount != 1 {
			add("%s: expected exactly one <main>, found %d", rel, page.mainCount)
		} else if page.mainID != "main" {
			add("%s: <main> must have id=\"main\" for the skip link", rel)
		}
		for id, n := range page.ids {
			if n > 1 {
				add("%s: duplicate id %q appears %d times", rel, id, n)
			}
		}

		// Open Graph / Twitter basics.
		if got := firstMeta(page, "og:title"); got != page.title {
			add("%s: og:title %q does not match <title> %q", rel, got, page.title)
		}
		if got := firstMeta(page, "og:description"); got != page.desc {
			add("%s: og:description does not match meta description", rel)
		}
		if firstMeta(page, "og:type") == "" {
			add("%s: missing og:type", rel)
		}
		if firstMeta(page, "og:site_name") == "" {
			add("%s: missing og:site_name", rel)
		}
		ogImage := firstMeta(page, "og:image")
		if !isAbsoluteHTTP(ogImage) {
			add("%s: og:image %q must be an absolute http(s) URL", rel, ogImage)
		}
		if firstMeta(page, "twitter:card") == "" || firstMeta(page, "twitter:title") == "" || firstMeta(page, "twitter:description") == "" || !isAbsoluteHTTP(firstMeta(page, "twitter:image")) {
			add("%s: incomplete Twitter card metadata", rel)
		}

		jsonType, hasJSONLD := expectedJSONLDType(rel)
		if !hasJSONLD {
			switch rel {
			case "404.html":
				if page.noindex == false {
					add("%s: 404 page must include noindex", rel)
				}
				if page.canonical != "" {
					add("%s: 404 page must not declare a canonical URL", rel)
				}
				if len(page.jsonld) != 0 {
					add("%s: 404 page must not include JSON-LD", rel)
				}
			default:
				add("%s: unexpected HTML page not covered by sitemap rules", rel)
			}
		} else {
			expectedCanonical := cfg.AbsURL(relURLPath(rel))
			if page.canonical == "" {
				add("%s: missing canonical URL (expected %s)", rel, expectedCanonical)
			} else if page.canonical != expectedCanonical {
				add("%s: canonical URL %q, expected %q", rel, page.canonical, expectedCanonical)
			} else if prev, dup := canonicals[page.canonical]; dup {
				add("%s: duplicate canonical URL %q (also %s)", rel, page.canonical, prev)
			} else {
				canonicals[page.canonical] = rel
			}
			if page.noindex {
				add("%s: indexable page must not be marked noindex", rel)
			}
			if got := firstMeta(page, "og:url"); got != expectedCanonical {
				add("%s: og:url %q, expected %q", rel, got, expectedCanonical)
			}
			if len(page.jsonld) != 1 {
				add("%s: expected exactly one JSON-LD block, found %d", rel, len(page.jsonld))
			} else if err := checkJSONLD(page.jsonld[0], jsonType, expectedCanonical); err != "" {
				add("%s: JSON-LD: %s", rel, err)
			}
		}
	}

	// Internal links, assets, and fragments.
	siteFiles := map[string]bool{}
	for rel := range files {
		siteFiles[rel] = true
	}
	for _, rel := range rels {
		page := pages[rel]
		for _, l := range page.links {
			if problem := checkLink(rel, l, cfg, siteFiles, pages); problem != "" {
				add("%s: %s", rel, problem)
			}
		}
	}

	// Feeds, sitemap, robots.
	if data, ok := files["sitemap.xml"]; ok {
		verifySitemap(data, cfg, pages, add)
	}
	if data, ok := files["rss.xml"]; ok {
		verifyRSS(data, cfg, pages, pagesCanonical(pages), add)
	}
	if data, ok := files["robots.txt"]; ok {
		want := "Sitemap: " + cfg.AbsURL("sitemap.xml")
		if !strings.Contains(string(data), want) {
			add("robots.txt: missing %q", want)
		}
		if !strings.Contains(string(data), "User-agent:") {
			add("robots.txt: missing User-agent directive")
		}
	}
	if data, ok := files["_headers"]; ok {
		s := string(data)
		if !strings.Contains(s, "Content-Security-Policy:") || !strings.Contains(s, "script-src 'self'") {
			add("_headers: missing a same-origin Content-Security-Policy")
		}
	}

	if len(issues) > 0 {
		if len(issues) > 25 {
			extra := len(issues) - 25
			issues = append(issues[:25], fmt.Sprintf("... and %d more issue(s)", extra))
		}
		return fmt.Errorf("output verification failed:\n  - %s", strings.Join(issues, "\n  - "))
	}
	return nil
}

// readTree reads every regular file below dir into memory keyed by a
// forward-slash path relative to dir. Symlinks and other special files are
// rejected so verification always covers exactly what was generated.
func readTree(dir string) (map[string][]byte, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("output directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("output path %q is not a directory", dir)
	}
	files := map[string][]byte{}
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected non-regular file %s", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// inspectHTML parses one page and extracts the facts verification needs.
func inspectHTML(rel string, raw []byte) (*htmlPage, []string) {
	p := &htmlPage{
		rel:   rel,
		raw:   raw,
		ids:   map[string]int{},
		metas: map[string][]string{},
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return p, []string{fmt.Sprintf("cannot parse HTML: %v", err)}
	}
	var issues []string
	addIssue := func(format string, args ...any) {
		p.issues = append(p.issues, fmt.Sprintf(format, args...))
	}

	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrs := map[string]string{}
			hasAlt := false
			for _, a := range n.Attr {
				key := strings.ToLower(a.Key)
				attrs[key] = a.Val
				if key == "alt" {
					hasAlt = true
				}
				if strings.HasPrefix(key, "on") {
					addIssue("inline event handler attribute %q on <%s> is not allowed", key, n.Data)
				}
				if key == "style" {
					addIssue("inline style attribute on <%s> is not allowed under style-src 'self'", n.Data)
				}
			}
			if id := attrs["id"]; id != "" {
				p.ids[id]++
			} else if _, present := attrs["id"]; present {
				addIssue("<%s> has an empty id attribute", n.Data)
			}

			switch n.Data {
			case "html":
				p.lang = attrs["lang"]
			case "title":
				p.titleCount++
				p.title = strings.TrimSpace(textOf(n))
			case "meta":
				if _, ok := attrs["charset"]; ok {
					p.hasCharset = true
				}
				if attrs["name"] == "viewport" {
					p.viewport = attrs["content"]
				}
				if attrs["name"] == "description" {
					p.descCount++
				}
				if attrs["name"] == "robots" && strings.Contains(strings.ToLower(attrs["content"]), "noindex") {
					p.noindex = true
				}
				key := attrs["name"]
				if key == "" {
					key = attrs["property"]
				}
				if key != "" {
					p.metas[key] = append(p.metas[key], attrs["content"])
				}
			case "h1":
				p.h1Count++
			case "main":
				p.mainCount++
				p.mainID = attrs["id"]
			case "a":
				if href, ok := attrs["href"]; ok {
					p.links = append(p.links, linkRef{kind: "a", value: href, rel: attrs["rel"], target: attrs["target"]})
				} else {
					addIssue("<a> without href")
				}
			case "link":
				relAttr := strings.ToLower(attrs["rel"])
				href, ok := attrs["href"]
				if !ok {
					break
				}
				if relAttr == "canonical" {
					if p.canonical != "" {
						addIssue("multiple canonical link elements")
					}
					p.canonical = href
				} else {
					p.links = append(p.links, linkRef{kind: "link", value: href})
				}
			case "script":
				if attrs["type"] == "application/ld+json" {
					p.jsonld = append(p.jsonld, textOf(n))
				}
				if src, ok := attrs["src"]; ok {
					p.links = append(p.links, linkRef{kind: "script", value: src})
				}
			case "img":
				src, ok := attrs["src"]
				if !ok || strings.TrimSpace(src) == "" {
					addIssue("<img> without src")
				} else {
					p.links = append(p.links, linkRef{kind: "img", value: src})
				}
				if !hasAlt {
					addIssue("<img src=%q> is missing an alt attribute", src)
				}
			case "iframe", "object", "embed", "form":
				addIssue("<%s> elements are not allowed in generated pages", n.Data)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	p.desc = strings.TrimSpace(firstMeta(p, "description"))
	if strings.Contains(strings.ToLower(firstMeta(p, "robots")), "noindex") {
		p.noindex = true
	}
	return p, issues
}

func firstMeta(p *htmlPage, key string) string {
	if v := p.metas[key]; len(v) > 0 {
		return strings.TrimSpace(v[0])
	}
	return ""
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// relURLPath converts an output HTML file path into its site-relative URL
// path (without leading slash): index.html -> "", about/index.html -> "about/".
func relURLPath(rel string) string {
	if rel == "index.html" {
		return ""
	}
	if strings.HasSuffix(rel, "/index.html") {
		return strings.TrimSuffix(rel, "index.html")
	}
	return rel
}

// expectedJSONLDType returns the structured data type expected for a page.
// ok is false for pages where no JSON-LD, canonical, or sitemap entry applies.
func expectedJSONLDType(rel string) (typ string, ok bool) {
	switch rel {
	case "index.html":
		return "WebSite", true
	case "blog/index.html":
		return "Blog", true
	case "projects/index.html":
		return "CollectionPage", true
	case "about/index.html":
		return "AboutPage", true
	case "404.html":
		return "", false
	}
	if strings.HasPrefix(rel, "blog/page/") && strings.HasSuffix(rel, "/index.html") {
		// Only blog/page/<n>/index.html is generated.
		mid := strings.TrimSuffix(strings.TrimPrefix(rel, "blog/page/"), "/index.html")
		if mid != "" && !strings.Contains(mid, "/") && isDigits(mid) {
			return "Blog", true
		}
	}
	if strings.HasPrefix(rel, "blog/") && strings.HasSuffix(rel, "/index.html") {
		slug := strings.TrimSuffix(strings.TrimPrefix(rel, "blog/"), "/index.html")
		if slug != "" && !strings.Contains(slug, "/") {
			return "BlogPosting", true
		}
	}
	return "", false
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// checkJSONLD validates one JSON-LD block against the expected schema type.
func checkJSONLD(raw, wantType, canonical string) string {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return fmt.Sprintf("invalid JSON: %v", err)
	}
	if got, _ := doc["@context"].(string); got != "https://schema.org" {
		return fmt.Sprintf("@context must be https://schema.org, got %v", doc["@context"])
	}
	gotType, _ := doc["@type"].(string)
	if gotType != wantType {
		return fmt.Sprintf("@type %q, expected %q", gotType, wantType)
	}
	name, _ := doc["name"].(string)
	if wantType == "BlogPosting" {
		name, _ = doc["headline"].(string)
	}
	if strings.TrimSpace(name) == "" {
		return "missing headline/name"
	}
	if d, _ := doc["description"].(string); strings.TrimSpace(d) == "" {
		return "missing description"
	}
	if wantType == "BlogPosting" {
		url, _ := doc["url"].(string)
		if url != canonical {
			return fmt.Sprintf("url %q does not match canonical %q", url, canonical)
		}
		author, _ := doc["author"].(map[string]any)
		if author == nil {
			return "missing author"
		}
		if n, _ := author["name"].(string); strings.TrimSpace(n) == "" {
			return "missing author.name"
		}
		for _, field := range []string{"datePublished", "dateModified"} {
			v, _ := doc[field].(string)
			if _, err := time.Parse(time.RFC3339, v); err != nil {
				return fmt.Sprintf("%s %q is not an RFC 3339 timestamp", field, v)
			}
		}
		main, _ := doc["mainEntityOfPage"].(map[string]any)
		if main == nil {
			return "missing mainEntityOfPage"
		}
		if id, _ := main["@id"].(string); id != canonical {
			return fmt.Sprintf("mainEntityOfPage.@id %q does not match canonical", id)
		}
	}
	return ""
}

func isAbsoluteHTTP(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// checkLink validates one href/src attribute, including internal files and
// fragment identifiers.
func checkLink(pageRel string, l linkRef, cfg *config.Site, siteFiles map[string]bool, pages map[string]*htmlPage) string {
	raw := strings.TrimSpace(l.value)
	label := fmt.Sprintf("<%s> %s=%q", linkKindTag(l.kind), linkAttr(l.kind), l.value)
	if l.kind == "link" {
		label = "link"
	}
	if raw == "" {
		return fmt.Sprintf("%s has an empty target", label)
	}
	if l.target != "" {
		return fmt.Sprintf("%s uses target=%q; generated pages must not force new windows", label, l.target)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Sprintf("%s is not a valid URL: %v", label, err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "" {
		switch scheme {
		case "http", "https":
			if l.kind == "script" {
				return fmt.Sprintf("%s loads a third-party script; scripts must be same-origin", label)
			}
			if l.kind == "a" {
				return externalAnchorProblem(label, l.rel)
			}
			return ""
		case "mailto", "tel":
			if l.kind == "a" {
				return ""
			}
			return fmt.Sprintf("%s scheme %q is not allowed here", label, scheme)
		case "data":
			return fmt.Sprintf("%s uses disallowed data: URL", label)
		default:
			return fmt.Sprintf("%s uses disallowed URL scheme %q", label, scheme)
		}
	}
	if u.Host != "" {
		// Protocol-relative external URL.
		if l.kind == "script" {
			return fmt.Sprintf("%s loads a third-party script; scripts must be same-origin", label)
		}
		if l.kind == "a" {
			return externalAnchorProblem(label, l.rel)
		}
		return ""
	}

	// Internal reference.
	base := cfg.BasePath()
	targetSitePath := ""
	switch {
	case u.Path == "":
		// Same-page query/fragment reference.
		targetSitePath = relURLPath(pageRel)
		if pageRel == "404.html" {
			targetSitePath = pageRel
		}
	case strings.HasPrefix(u.Path, "/"):
		if !strings.HasPrefix(u.Path, base) {
			return fmt.Sprintf("%s targets %q outside the configured base path %q", label, u.Path, base)
		}
		targetSitePath = strings.TrimPrefix(u.Path, base)
	case strings.Contains(u.Path, "\\"):
		return fmt.Sprintf("%s contains a backslash", label)
	default:
		dir := path.Dir(pageRel)
		if dir == "." {
			dir = ""
		}
		joined := path.Join(dir, u.Path)
		if joined == ".." || strings.HasPrefix(joined, "../") {
			return fmt.Sprintf("%s escapes the output directory", label)
		}
		targetSitePath = joined
		if strings.HasSuffix(u.Path, "/") {
			targetSitePath += "/"
		}
		if targetSitePath == "." {
			targetSitePath = ""
		}
	}

	// Map the site path to an output file.
	var targetRel string
	switch {
	case targetSitePath == "" || strings.HasSuffix(targetSitePath, "/"):
		targetRel = targetSitePath + "index.html"
	default:
		targetRel = targetSitePath
	}
	if !siteFiles[targetRel] {
		return fmt.Sprintf("%s does not resolve to a generated file (looked for %q)", label, targetRel)
	}
	if l.kind != "a" && u.Fragment != "" {
		return fmt.Sprintf("%s must not include a fragment", label)
	}
	if u.Fragment != "" {
		target, isPage := pages[targetRel]
		if !isPage {
			return fmt.Sprintf("%s targets fragment %q of non-HTML file %q", label, u.Fragment, targetRel)
		}
		if target.ids[u.Fragment] == 0 {
			return fmt.Sprintf("%s targets missing fragment #%s in %s", label, u.Fragment, targetRel)
		}
	}
	return ""
}

// externalAnchorProblem enforces the outbound-link policy: no new windows and
// rel="noopener" (templates also add noreferrer) so linked sites cannot reach
// back through window.opener.
func externalAnchorProblem(label, rel string) string {
	for _, tok := range strings.Fields(strings.ToLower(rel)) {
		if tok == "noopener" {
			return ""
		}
	}
	return fmt.Sprintf("%s is an external link without rel=\"noopener\"", label)
}

func linkKindTag(kind string) string {
	switch kind {
	case "script":
		return "script"
	case "img":
		return "img"
	case "link":
		return "link"
	}
	return "a"
}

func linkAttr(kind string) string {
	if kind == "script" || kind == "img" {
		return "src"
	}
	return "href"
}

func pagesCanonical(pages map[string]*htmlPage) map[string]string {
	out := map[string]string{}
	for rel, p := range pages {
		if p.canonical != "" {
			out[p.canonical] = rel
		}
	}
	return out
}

type parsedSitemap struct {
	XMLName xml.Name `xml:"urlset"`
	URLs    []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
}

func verifySitemap(data []byte, cfg *config.Site, pages map[string]*htmlPage, add func(string, ...any)) {
	var sm parsedSitemap
	if err := xml.Unmarshal(data, &sm); err != nil {
		add("sitemap.xml: invalid XML: %v", err)
		return
	}
	seen := map[string]bool{}
	listed := map[string]bool{}
	for _, u := range sm.URLs {
		loc := strings.TrimSpace(u.Loc)
		if !strings.HasPrefix(loc, cfg.BaseURL) {
			add("sitemap.xml: loc %q is outside the configured base URL %q", loc, cfg.BaseURL)
			continue
		}
		relPath := strings.TrimPrefix(loc, cfg.BaseURL)
		if relPath == "" {
			relPath = "index.html"
		} else if strings.HasSuffix(relPath, "/") {
			relPath += "index.html"
		}
		if _, ok := pages[relPath]; !ok {
			add("sitemap.xml: loc %q does not correspond to a generated HTML page", loc)
			continue
		}
		if relPath == "404.html" {
			add("sitemap.xml: the 404 page must not be listed")
		}
		if seen[loc] {
			add("sitemap.xml: duplicate loc %q", loc)
		}
		seen[loc] = true
		listed[relPath] = true
		if u.LastMod != "" && !dateOnlyRe.MatchString(strings.TrimSpace(u.LastMod)) {
			add("sitemap.xml: lastmod %q for %s is not YYYY-MM-DD", u.LastMod, loc)
		}
	}
	for rel := range pages {
		if rel == "404.html" {
			continue
		}
		if !listed[rel] {
			add("sitemap.xml: indexable page %s is missing from the sitemap", rel)
		}
	}
}

type parsedRSS struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel struct {
		Title         string `xml:"title"`
		Description   string `xml:"description"`
		Language      string `xml:"language"`
		LastBuildDate string `xml:"lastBuildDate"`
		// Both RSS <link> and Atom <atom:link> are named "link"; collect all
		// of them and tell them apart by XML namespace.
		Links []struct {
			XMLName xml.Name
			Href    string `xml:"href,attr"`
			Rel     string `xml:"rel,attr"`
			Type    string `xml:"type,attr"`
			Value   string `xml:",chardata"`
		} `xml:"link"`
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
			PubDate     string `xml:"pubDate"`
			GUID        struct {
				IsPermaLink string `xml:"isPermaLink,attr"`
				Value       string `xml:",chardata"`
			} `xml:"guid"`
			Categories []string `xml:"category"`
		} `xml:"item"`
	} `xml:"channel"`
}

func verifyRSS(data []byte, cfg *config.Site, pages map[string]*htmlPage, byCanonical map[string]string, add func(string, ...any)) {
	var feed parsedRSS
	if err := xml.Unmarshal(data, &feed); err != nil {
		add("rss.xml: invalid XML: %v", err)
		return
	}
	if feed.Version != "2.0" {
		add("rss.xml: version must be 2.0, got %q", feed.Version)
	}
	ch := feed.Channel
	if strings.TrimSpace(ch.Title) == "" || strings.TrimSpace(ch.Description) == "" {
		add("rss.xml: channel title and description are required")
	}
	var channelLink, selfHref, selfRel, selfType string
	for _, l := range ch.Links {
		switch l.XMLName.Space {
		case "":
			channelLink = strings.TrimSpace(l.Value)
		case "http://www.w3.org/2005/Atom":
			selfHref, selfRel, selfType = l.Href, l.Rel, l.Type
		}
	}
	if channelLink != cfg.BaseURL {
		add("rss.xml: channel link %q, expected %q", channelLink, cfg.BaseURL)
	}
	if selfRel != "self" || selfHref != cfg.AbsURL("rss.xml") || selfType != "application/rss+xml" {
		add("rss.xml: atom:link self reference is missing or wrong (got href=%q rel=%q type=%q)", selfHref, selfRel, selfType)
	}
	if ch.LastBuildDate != "" {
		if _, err := time.Parse(time.RFC1123Z, ch.LastBuildDate); err != nil {
			add("rss.xml: lastBuildDate %q is not RFC 1123: %v", ch.LastBuildDate, err)
		}
	}

	wantArticles := map[string]bool{}
	for rel := range pages {
		if typ, ok := expectedJSONLDType(rel); ok && typ == "BlogPosting" {
			wantArticles[rel] = true
		}
	}
	gotArticles := map[string]bool{}
	seenLinks := map[string]bool{}
	for i, it := range ch.Items {
		label := fmt.Sprintf("rss.xml: item %d (%q)", i+1, it.Title)
		if strings.TrimSpace(it.Title) == "" || strings.TrimSpace(it.Description) == "" {
			add("%s is missing a title or description", label)
		}
		if _, err := time.Parse(time.RFC1123Z, strings.TrimSpace(it.PubDate)); err != nil {
			add("%s has an invalid pubDate %q", label, it.PubDate)
		}
		if it.GUID.IsPermaLink != "true" || it.GUID.Value != it.Link {
			add("%s guid must be a permalink equal to the item link", label)
		}
		if seenLinks[it.Link] {
			add("%s duplicates link %q", label, it.Link)
			continue
		}
		seenLinks[it.Link] = true
		rel, ok := byCanonical[it.Link]
		if !ok || !wantArticles[rel] {
			add("%s link %q is not a published article page", label, it.Link)
			continue
		}
		gotArticles[rel] = true
	}
	for rel := range wantArticles {
		if !gotArticles[rel] {
			add("rss.xml: published article %s is missing from the feed", rel)
		}
	}
}
