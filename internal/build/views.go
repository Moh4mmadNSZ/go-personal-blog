package build

import (
	"encoding/json"
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"

	"moh4mmad.dev/internal/config"
	"moh4mmad.dev/internal/content"
	"moh4mmad.dev/internal/render"
)

// Common carries layout, navigation, asset, and SEO metadata shared by every
// page template. Page-specific views embed it so partials can receive it.
type Common struct {
	Site        *config.Site
	Title       string
	Description string
	NoIndex     bool

	Canonical  string
	OGType     string
	OGImage    string
	OGImageAlt string
	Published  string
	Modified   string
	Tags       []string
	JSONLD     template.JS

	Section      string
	SectionExact bool

	HomeURL     string
	BlogURL     string
	ProjectsURL string
	AboutURL    string
	GitHubURL   string
	RSSURL      string

	FaviconSVG string
	FaviconPNG string
	AppleIcon  string
	ChromaCSS  string
	StyleCSS   string
	AppJS      string

	HeroPhotoSrc     string
	HeroPhotoSrcset  string
	AboutPhotoSrc    string
	AboutPhotoSrcset string

	Year int
}

// PostCard is an article summary used on the home and blog index pages.
type PostCard struct {
	Title          string
	Description    string
	URL            string
	DateISO        string
	DateDisplay    string
	ReadingMinutes int
	Tags           []string
}

// PostView is the article header model.
type PostView struct {
	Title          string
	Description    string
	URL            string
	DateISO        string
	DateDisplay    string
	UpdatedISO     string
	UpdatedDisplay string
	ReadingMinutes int
	Tags           []string
	Author         string
	CoverURL       string
}

// NavLink is a previous/next article link.
type NavLink struct {
	Title string
	URL   string
}

// HomePage is the landing page model.
type HomePage struct {
	Common
	RecentPosts []PostCard
	Projects    []ProjectCard
}

// TagCount is a tag with the number of published articles carrying it.
type TagCount struct {
	Name  string
	Count int
}

// PageLink is one numbered pagination control.
type PageLink struct {
	Number  int
	URL     string
	Current bool
}

// BlogPage is one page of the paginated blog index.
type BlogPage struct {
	Common
	Posts      []PostCard
	Tags       []TagCount
	Page       int
	TotalPages int
	PrevURL    string
	NextURL    string
	Pages      []PageLink
}

// ArticlePage is an article detail page.
type ArticlePage struct {
	Common
	Post    PostView
	Body    template.HTML
	TOC     []render.TOCEntry
	ShowTOC bool
	Newer   *NavLink
	Older   *NavLink
}

// ProjectCard is a portfolio entry rendered on the projects page (and a
// compact version on the home page).
type ProjectCard struct {
	Anchor      string
	Number      string
	Title       string
	URL         string
	Description string
	Category    string
	Stack       []string
	StackText   string
	RepoURL     string
	DemoURL     string
	CoverURL    string
	CoverAlt    string
	Sample      bool
	Body        template.HTML
}

// ProjectsPage is the portfolio index model.
type ProjectsPage struct {
	Common
	Projects   []ProjectCard
	HasSamples bool
}

// AboutPage is the standalone About page model.
type AboutPage struct {
	Common
	// Heading is the page's own H1 from frontmatter title, without the site
	// name suffix used in Common.Title.
	Heading        string
	Body           template.HTML
	UpdatedISO     string
	UpdatedDisplay string
	Social         []config.Social
	RepoURL        string
}

// NotFoundPage is the custom 404 page model.
type NotFoundPage struct {
	Common
}

// siteViews holds every page view produced by a single build.
type siteViews struct {
	home     HomePage
	blog     []BlogPage
	articles []ArticlePage
	projects ProjectsPage
	about    AboutPage
	notFound NotFoundPage
}

// card converts a validated post into its summary view.
func (s *siteData) card(p *content.Post) PostCard {
	return PostCard{
		Title:          p.Title,
		Description:    p.Description,
		URL:            s.cfg.RelURL("blog/" + p.Slug + "/"),
		DateISO:        p.DateStr,
		DateDisplay:    displayDate(p.DateStr),
		ReadingMinutes: content.ReadingMinutes(p.Body, s.cfg.WordsPerMinute),
		Tags:           append([]string(nil), p.Tags...),
	}
}

func displayDate(iso string) string {
	t, err := content.ParseDate(iso)
	if err != nil {
		return iso
	}
	return t.Format("Jan 2, 2006")
}

func rfc3339Date(iso string) string {
	if iso == "" {
		return ""
	}
	return iso + "T00:00:00Z"
}

// effectiveDate returns the updated date when present, otherwise the
// publication date (both YYYY-MM-DD, so lexical comparison is chronological).
func effectiveDate(p *content.Post) string {
	if p.UpdatedStr != "" {
		return p.UpdatedStr
	}
	return p.DateStr
}

// baseCommon builds the shared view fields every page starts from.
func (s *siteData) baseCommon(section string, sectionExact bool) Common {
	rel := s.cfg.RelURL
	githubURL := ""
	for _, soc := range s.cfg.Social {
		if strings.Contains(strings.ToLower(soc.URL), "github.com") {
			githubURL = soc.URL
			break
		}
	}
	if githubURL == "" {
		githubURL = s.cfg.RepoURL
	}
	return Common{
		Site:         s.cfg,
		Description:  s.cfg.Description,
		OGType:       "website",
		OGImage:      s.cfg.AbsURL("assets/og-default.png"),
		OGImageAlt:   fmt.Sprintf("%s — %s", s.cfg.Title, s.cfg.Role),
		Section:      section,
		SectionExact: sectionExact,
		HomeURL:      rel(""),
		BlogURL:      rel("blog/"),
		ProjectsURL:  rel("projects/"),
		AboutURL:     rel("about/"),
		GitHubURL:    githubURL,
		RSSURL:       rel("rss.xml"),
		FaviconSVG:   rel("assets/favicon.svg"),
		FaviconPNG:   rel("assets/favicon-32.png"),
		AppleIcon:    rel("assets/apple-touch-icon.png"),
		ChromaCSS:    rel("assets/chroma.css"),
		StyleCSS:     rel("assets/style.css"),
		AppJS:        rel("assets/app.js"),
		HeroPhotoSrc: rel("assets/photos/portrait-hero.jpg"),
		HeroPhotoSrcset: rel("assets/photos/portrait-hero-480.webp") + " 480w, " +
			rel("assets/photos/portrait-hero-720.webp") + " 720w, " +
			rel("assets/photos/portrait-hero-1040.webp") + " 1040w",
		AboutPhotoSrc: rel("assets/photos/portrait-about.jpg"),
		AboutPhotoSrcset: rel("assets/photos/portrait-about-400.webp") + " 400w, " +
			rel("assets/photos/portrait-about-640.webp") + " 640w, " +
			rel("assets/photos/portrait-about-880.webp") + " 880w",
		Year: s.year,
	}
}

// coverURL resolves a frontmatter cover value to a usable src attribute.
func (s *siteData) coverURL(cover string) string {
	if cover == "" {
		return ""
	}
	if strings.HasPrefix(cover, "http://") || strings.HasPrefix(cover, "https://") {
		return cover
	}
	if local := content.NormalizedCover(cover); local != "" {
		return s.cfg.RelURL(local)
	}
	return ""
}

// coverAbsolute resolves a cover to the absolute URL needed by social cards.
func (s *siteData) coverAbsolute(cover string) string {
	if cover == "" {
		return ""
	}
	if strings.HasPrefix(cover, "http://") || strings.HasPrefix(cover, "https://") {
		return cover
	}
	if local := content.NormalizedCover(cover); local != "" {
		return s.cfg.AbsURL(local)
	}
	return ""
}

func marshalJSONLD(v any) (template.JS, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal JSON-LD: %w", err)
	}
	return template.JS(b), nil
}

// websiteJSONLD describes the site itself for the home page.
func (s *siteData) websiteJSONLD() (template.JS, error) {
	return marshalJSONLD(map[string]any{
		"@context":    "https://schema.org",
		"@type":       "WebSite",
		"name":        s.cfg.Title,
		"url":         s.cfg.BaseURL,
		"description": s.cfg.Description,
		"inLanguage":  s.cfg.Language,
	})
}

// blogPostingJSONLD describes a single article for rich results.
func (s *siteData) blogPostingJSONLD(p *content.Post) (template.JS, error) {
	url := s.cfg.AbsURL("blog/" + p.Slug + "/")
	author := p.Author
	if author == "" {
		author = s.cfg.Author
	}
	doc := map[string]any{
		"@context":         "https://schema.org",
		"@type":            "BlogPosting",
		"headline":         p.Title,
		"description":      p.Description,
		"datePublished":    rfc3339Date(p.DateStr),
		"dateModified":     rfc3339Date(effectiveDate(p)),
		"inLanguage":       s.cfg.Language,
		"url":              url,
		"mainEntityOfPage": map[string]any{"@type": "WebPage", "@id": url},
		"author":           map[string]any{"@type": "Person", "name": author},
		"publisher":        map[string]any{"@type": "Person", "name": s.cfg.Author},
		"isPartOf":         map[string]any{"@type": "Blog", "name": s.cfg.Title, "url": s.cfg.AbsURL("blog/")},
	}
	if len(p.Tags) > 0 {
		doc["keywords"] = strings.Join(p.Tags, ", ")
	}
	if img := s.coverAbsolute(p.Cover); img != "" {
		doc["image"] = img
	}
	return marshalJSONLD(doc)
}

func (s *siteData) blogJSONLD(c Common, description string) (template.JS, error) {
	return marshalJSONLD(map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Blog",
		"name":        c.Title,
		"description": description,
		"url":         c.Canonical,
		"inLanguage":  s.cfg.Language,
		"isPartOf":    map[string]any{"@type": "WebSite", "name": s.cfg.Title, "url": s.cfg.BaseURL},
	})
}

func (s *siteData) collectionJSONLD(c Common, kind, description string) (template.JS, error) {
	return marshalJSONLD(map[string]any{
		"@context":    "https://schema.org",
		"@type":       kind,
		"name":        c.Title,
		"description": description,
		"url":         c.Canonical,
		"inLanguage":  s.cfg.Language,
		"isPartOf":    map[string]any{"@type": "WebSite", "name": s.cfg.Title, "url": s.cfg.BaseURL},
	})
}

func (s *siteData) aboutJSONLD(c Common, pg *content.Page) (template.JS, error) {
	person := map[string]any{
		"@type": "Person",
		"name":  s.cfg.Author,
	}
	if s.cfg.Role != "" {
		person["jobTitle"] = s.cfg.Role
	}
	if s.cfg.Email != "" {
		person["email"] = "mailto:" + s.cfg.Email
	}
	if s.cfg.Organization != "" {
		person["worksFor"] = map[string]any{"@type": "Organization", "name": s.cfg.Organization}
	}
	for _, soc := range s.cfg.Social {
		if strings.Contains(strings.ToLower(soc.URL), "github.com") {
			person["url"] = soc.URL
			break
		}
	}
	person["image"] = s.cfg.AbsURL("assets/photos/portrait-about-640.webp")
	doc := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "AboutPage",
		"name":        c.Title,
		"description": pg.Description,
		"url":         c.Canonical,
		"inLanguage":  s.cfg.Language,
		"mainEntity":  person,
		"isPartOf":    map[string]any{"@type": "WebSite", "name": s.cfg.Title, "url": s.cfg.BaseURL},
	}
	if pg.UpdatedStr != "" {
		doc["dateModified"] = rfc3339Date(pg.UpdatedStr)
	}
	return marshalJSONLD(doc)
}

// tagCounts returns published tag counts ordered by frequency, then name.
func (s *siteData) tagCounts() []TagCount {
	counts := map[string]int{}
	names := map[string]string{}
	for _, p := range s.posts {
		for _, t := range p.Tags {
			key := strings.ToLower(t)
			counts[key]++
			if _, ok := names[key]; !ok {
				names[key] = t
			}
		}
	}
	out := make([]TagCount, 0, len(counts))
	for key, n := range counts {
		out = append(out, TagCount{Name: names[key], Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// buildProjectCards renders every project body and converts entries to cards
// in display order.
func (s *siteData) buildProjectCards() ([]ProjectCard, error) {
	cards := make([]ProjectCard, 0, len(s.projects))
	for i, pr := range s.projects {
		rendered, err := render.Render(pr.Body, render.Options{
			BasePath:      s.cfg.BasePath(),
			HeadingPrefix: "project-" + pr.Slug + "--",
		})
		if err != nil {
			return nil, fmt.Errorf("render project %s: %w", pr.File, err)
		}
		anchor := "project-" + pr.Slug
		coverAlt := pr.CoverAlt
		if coverAlt == "" && pr.Cover != "" {
			coverAlt = "Preview image for " + pr.Title
		}
		cards = append(cards, ProjectCard{
			Anchor:      anchor,
			Number:      fmt.Sprintf("%02d", i+1),
			Title:       pr.Title,
			URL:         s.cfg.RelURL("projects/") + "#" + anchor,
			Description: pr.Description,
			Category:    pr.Category,
			Stack:       append([]string(nil), pr.Stack...),
			StackText:   strings.Join(pr.Stack, " · "),
			RepoURL:     pr.Repo,
			DemoURL:     pr.Demo,
			CoverURL:    s.coverURL(pr.Cover),
			CoverAlt:    coverAlt,
			Sample:      pr.Sample,
			Body:        template.HTML(rendered.HTML), //nolint:gosec // sanitizer output from internal/render
		})
	}
	return cards, nil
}

// homeProjects picks up to limit projects for the landing page. Real featured
// projects come first, then real projects in display order. Sample entries
// are only used when a site has nothing else yet, and stay labelled.
func homeProjects(all []ProjectCard, featured map[string]bool, limit int) []ProjectCard {
	var out []ProjectCard
	used := map[string]bool{}
	for _, pc := range all {
		if len(out) >= limit {
			break
		}
		if !pc.Sample && featured[pc.Anchor] {
			out = append(out, pc)
			used[pc.Anchor] = true
		}
	}
	for _, pc := range all {
		if len(out) >= limit {
			break
		}
		if pc.Sample || used[pc.Anchor] {
			continue
		}
		out = append(out, pc)
		used[pc.Anchor] = true
	}
	if len(out) == 0 {
		for _, pc := range all {
			if len(out) >= limit {
				break
			}
			out = append(out, pc)
		}
	}
	return out
}

// buildViews renders Markdown bodies and assembles every page view. It does
// not write files; the caller renders the views to the staging directory.
func (s *siteData) buildViews() (*siteViews, error) {
	v := &siteViews{}

	projectCards, err := s.buildProjectCards()
	if err != nil {
		return nil, err
	}
	featured := map[string]bool{}
	for _, pr := range s.projects {
		if pr.Featured {
			featured["project-"+pr.Slug] = true
		}
	}

	// Home --------------------------------------------------------------
	home := HomePage{Common: s.baseCommon("home", true)}
	home.Title = fmt.Sprintf("%s — %s", s.cfg.Title, s.cfg.Role)
	home.Canonical = s.cfg.BaseURL
	for i, p := range s.posts {
		if i >= s.cfg.HomePosts {
			break
		}
		home.RecentPosts = append(home.RecentPosts, s.card(p))
	}
	home.Projects = homeProjects(projectCards, featured, s.cfg.HomeProjects)
	home.JSONLD, err = s.websiteJSONLD()
	if err != nil {
		return nil, err
	}
	v.home = home

	// Blog index (paginated) --------------------------------------------
	postCards := make([]PostCard, 0, len(s.posts))
	for _, p := range s.posts {
		postCards = append(postCards, s.card(p))
	}
	totalPages := (len(postCards) + s.cfg.PostsPerPage - 1) / s.cfg.PostsPerPage
	if totalPages < 1 {
		totalPages = 1
	}
	for page := 1; page <= totalPages; page++ {
		start := (page - 1) * s.cfg.PostsPerPage
		end := start + s.cfg.PostsPerPage
		if start > len(postCards) {
			start = len(postCards)
		}
		if end > len(postCards) {
			end = len(postCards)
		}
		bp := BlogPage{Common: s.baseCommon("blog", page == 1)}
		bp.Posts = postCards[start:end]
		bp.Tags = s.tagCounts()
		bp.Page = page
		bp.TotalPages = totalPages
		if page == 1 {
			bp.Title = fmt.Sprintf("Blog · %s", s.cfg.Title)
			bp.Canonical = s.cfg.AbsURL("blog/")
			bp.Description = s.cfg.BlogIntro
		} else {
			bp.Title = fmt.Sprintf("Blog — Page %d · %s", page, s.cfg.Title)
			bp.Canonical = s.cfg.AbsURL(fmt.Sprintf("blog/page/%d/", page))
			bp.Description = fmt.Sprintf("Page %d of the blog archive: %s", page, s.cfg.BlogIntro)
		}
		if page > 1 {
			if page == 2 {
				bp.PrevURL = s.cfg.RelURL("blog/")
			} else {
				bp.PrevURL = s.cfg.RelURL(fmt.Sprintf("blog/page/%d/", page-1))
			}
		}
		if page < totalPages {
			bp.NextURL = s.cfg.RelURL(fmt.Sprintf("blog/page/%d/", page+1))
		}
		for n := 1; n <= totalPages; n++ {
			url := s.cfg.RelURL("blog/")
			if n > 1 {
				url = s.cfg.RelURL(fmt.Sprintf("blog/page/%d/", n))
			}
			bp.Pages = append(bp.Pages, PageLink{Number: n, URL: url, Current: n == page})
		}
		bp.JSONLD, err = s.blogJSONLD(bp.Common, bp.Description)
		if err != nil {
			return nil, err
		}
		v.blog = append(v.blog, bp)
	}

	// Articles -----------------------------------------------------------
	for i, p := range s.posts {
		rendered, err := render.Render(p.Body, render.Options{BasePath: s.cfg.BasePath()})
		if err != nil {
			return nil, fmt.Errorf("render post %s: %w", p.File, err)
		}
		ap := ArticlePage{Common: s.baseCommon("blog", false)}
		ap.Title = fmt.Sprintf("%s · %s", p.Title, s.cfg.Title)
		ap.Canonical = s.cfg.AbsURL("blog/" + p.Slug + "/")
		ap.Description = p.Description
		ap.OGType = "article"
		ap.Published = rfc3339Date(p.DateStr)
		ap.Modified = rfc3339Date(effectiveDate(p))
		ap.Tags = append([]string(nil), p.Tags...)
		if img := s.coverAbsolute(p.Cover); img != "" {
			ap.OGImage = img
			ap.OGImageAlt = "Cover image for " + p.Title
		}
		author := p.Author
		if author == "" {
			author = s.cfg.Author
		}
		ap.Post = PostView{
			Title:          p.Title,
			Description:    p.Description,
			URL:            ap.Canonical,
			DateISO:        p.DateStr,
			DateDisplay:    displayDate(p.DateStr),
			ReadingMinutes: content.ReadingMinutes(p.Body, s.cfg.WordsPerMinute),
			Tags:           append([]string(nil), p.Tags...),
			Author:         author,
			CoverURL:       s.coverURL(p.Cover),
		}
		if p.UpdatedStr != "" {
			ap.Post.UpdatedISO = p.UpdatedStr
			ap.Post.UpdatedDisplay = displayDate(p.UpdatedStr)
		}
		ap.Body = template.HTML(rendered.HTML) //nolint:gosec // sanitizer output from internal/render
		ap.TOC = rendered.TOC
		ap.ShowTOC = len(rendered.TOC) >= 3
		if i > 0 {
			newer := s.posts[i-1]
			ap.Newer = &NavLink{Title: newer.Title, URL: s.cfg.RelURL("blog/" + newer.Slug + "/")}
		}
		if i+1 < len(s.posts) {
			older := s.posts[i+1]
			ap.Older = &NavLink{Title: older.Title, URL: s.cfg.RelURL("blog/" + older.Slug + "/")}
		}
		ap.JSONLD, err = s.blogPostingJSONLD(p)
		if err != nil {
			return nil, err
		}
		v.articles = append(v.articles, ap)
	}

	// Projects -----------------------------------------------------------
	pp := ProjectsPage{Common: s.baseCommon("projects", true)}
	pp.Title = fmt.Sprintf("Projects · %s", s.cfg.Title)
	pp.Canonical = s.cfg.AbsURL("projects/")
	pp.Description = fmt.Sprintf("Software projects by %s: what each one does, the stack behind it, and links to the code or a live demo.", s.cfg.Author)
	pp.Projects = projectCards
	for _, pc := range pp.Projects {
		if pc.Sample {
			pp.HasSamples = true
		}
	}
	pp.JSONLD, err = s.collectionJSONLD(pp.Common, "CollectionPage", pp.Description)
	if err != nil {
		return nil, err
	}
	v.projects = pp

	// About --------------------------------------------------------------
	pg := s.about
	rendered, err := render.Render(pg.Body, render.Options{BasePath: s.cfg.BasePath()})
	if err != nil {
		return nil, fmt.Errorf("render about page: %w", err)
	}
	ap := AboutPage{Common: s.baseCommon("about", true)}
	ap.Title = fmt.Sprintf("%s · %s", pg.Title, s.cfg.Title)
	ap.Heading = pg.Title
	ap.Canonical = s.cfg.AbsURL("about/")
	ap.Description = pg.Description
	ap.Body = template.HTML(rendered.HTML) //nolint:gosec // sanitizer output from internal/render
	if pg.UpdatedStr != "" {
		ap.UpdatedISO = pg.UpdatedStr
		ap.UpdatedDisplay = displayDate(pg.UpdatedStr)
	}
	ap.Social = s.cfg.Social
	ap.RepoURL = s.cfg.RepoURL
	ap.JSONLD, err = s.aboutJSONLD(ap.Common, pg)
	if err != nil {
		return nil, err
	}
	v.about = ap

	// 404 -----------------------------------------------------------------
	nf := NotFoundPage{Common: s.baseCommon("", false)}
	nf.Title = fmt.Sprintf("Page not found · %s", s.cfg.Title)
	nf.Description = fmt.Sprintf("The page you requested could not be found on %s.", s.cfg.Title)
	nf.NoIndex = true
	v.notFound = nf

	return v, nil
}

// buildTime returns the current UTC time; the footer year is the only output
// that depends on the build clock.
func buildTime() time.Time { return time.Now().UTC() }
