package build

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"time"

	"moh4mmad.dev/internal/content"
)

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	AtomNS  string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language,omitempty"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	AtomLink      rssLink   `xml:"atom:link"`
	Items         []rssItem `xml:"item"`
}

type rssLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssGUID struct {
	IsPermaLink string `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        rssGUID  `xml:"guid"`
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description"`
	Categories  []string `xml:"category,omitempty"`
}

// rssTime formats a YYYY-MM-DD calendar date as an RFC 822 / RFC 1123 UTC
// timestamp, the date format required by RSS 2.0.
func rssTime(iso string) (string, error) {
	t, err := content.ParseDate(iso)
	if err != nil {
		return "", err
	}
	return t.UTC().Format(time.RFC1123Z), nil
}

// rssXML builds the RSS 2.0 feed for published posts. Drafts never reach this
// function because s.posts contains published posts only.
func (s *siteData) rssXML() ([]byte, error) {
	feed := rssFeed{
		Version: "2.0",
		AtomNS:  "http://www.w3.org/2005/Atom",
		Channel: rssChannel{
			Title:       s.cfg.Title,
			Link:        s.cfg.BaseURL,
			Description: s.cfg.Description,
			Language:    s.cfg.Language,
			AtomLink: rssLink{
				Href: s.cfg.AbsURL("rss.xml"),
				Rel:  "self",
				Type: "application/rss+xml",
			},
		},
	}
	if len(s.posts) > 0 {
		latest, err := rssTime(effectiveDate(s.posts[0]))
		if err != nil {
			return nil, fmt.Errorf("rss: lastBuildDate: %w", err)
		}
		feed.Channel.LastBuildDate = latest
	}
	for _, p := range s.posts {
		pub, err := rssTime(p.DateStr)
		if err != nil {
			return nil, fmt.Errorf("rss: post %s: %w", p.Slug, err)
		}
		url := s.cfg.AbsURL("blog/" + p.Slug + "/")
		feed.Channel.Items = append(feed.Channel.Items, rssItem{
			Title:       p.Title,
			Link:        url,
			GUID:        rssGUID{IsPermaLink: "true", Value: url},
			PubDate:     pub,
			Description: p.Description,
			Categories:  append([]string(nil), p.Tags...),
		})
	}
	return encodeXML(feed)
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// sitemapXML lists every indexable public page: home, blog index pages,
// published articles, projects, and About. The 404 page and feeds are
// intentionally excluded.
func (s *siteData) sitemapXML() ([]byte, error) {
	latest := ""
	if len(s.posts) > 0 {
		latest = effectiveDate(s.posts[0])
	}
	if s.about.UpdatedStr > latest {
		latest = s.about.UpdatedStr
	}

	set := sitemapURLSet{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
	}
	set.URLs = append(set.URLs, sitemapURL{Loc: s.cfg.BaseURL, LastMod: latest})

	// Blog index pages: page 1 is /blog/, page N is /blog/page/N/.
	totalPages := (len(s.posts) + s.cfg.PostsPerPage - 1) / s.cfg.PostsPerPage
	if totalPages < 1 {
		totalPages = 1
	}
	for page := 1; page <= totalPages; page++ {
		loc := s.cfg.AbsURL("blog/")
		if page > 1 {
			loc = s.cfg.AbsURL(fmt.Sprintf("blog/page/%d/", page))
		}
		lastmod := ""
		start := (page - 1) * s.cfg.PostsPerPage
		if start < len(s.posts) {
			lastmod = effectiveDate(s.posts[start])
		}
		set.URLs = append(set.URLs, sitemapURL{Loc: loc, LastMod: lastmod})
	}

	for _, p := range s.posts {
		set.URLs = append(set.URLs, sitemapURL{
			Loc:     s.cfg.AbsURL("blog/" + p.Slug + "/"),
			LastMod: effectiveDate(p),
		})
	}
	set.URLs = append(set.URLs, sitemapURL{Loc: s.cfg.AbsURL("projects/")})
	set.URLs = append(set.URLs, sitemapURL{
		Loc:     s.cfg.AbsURL("about/"),
		LastMod: s.about.UpdatedStr,
	})
	return encodeXML(set)
}

func encodeXML(v any) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	if err := enc.Flush(); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

// robotsTxt points crawlers at the sitemap. See docs/architecture.md for the
// caveat that crawlers only read robots.txt at an origin root.
func (s *siteData) robotsTxt() []byte {
	return []byte("User-agent: *\nAllow: /\n\nSitemap: " + s.cfg.AbsURL("sitemap.xml") + "\n")
}

// headersFile returns a Netlify/Cloudflare Pages _headers file. GitHub Pages
// does not apply custom response headers; it ignores this file. The CSP allows
// only same-origin scripts and styles; the inline ld+json block is data, not
// executable script. External images are allowed in case a cover uses https.
func headersFile() []byte {
	return []byte(`# Response headers for static hosts that honour the Netlify / Cloudflare
# Pages _headers format. GitHub Pages ignores this file.
/*
  Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'none'; frame-ancestors 'none'; upgrade-insecure-requests
  X-Content-Type-Options: nosniff
  X-Frame-Options: DENY
  Referrer-Policy: strict-origin-when-cross-origin
  Permissions-Policy: camera=(), geolocation=(), microphone=(), payment=(), usb=()
  Cross-Origin-Opener-Policy: same-origin
  Cache-Control: public, max-age=0, must-revalidate

/assets/*
  Cache-Control: public, max-age=3600

/rss.xml
  Cache-Control: public, max-age=1800

/sitemap.xml
  Cache-Control: public, max-age=1800
`)
}
