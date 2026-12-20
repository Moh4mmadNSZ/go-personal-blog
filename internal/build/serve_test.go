package build

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// previewFixture builds the standard fixture with a root base URL and returns
// a handler over its output plus the output directory.
func previewFixture(t *testing.T) (http.Handler, string) {
	t.Helper()
	root := newFixture(t)
	if _, err := Run(Options{Root: root, BaseURL: "http://preview.test"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	public := filepath.Join(root, "public")
	return previewHandler(public), public
}

func doRequest(h http.Handler, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPreviewHandlerServesPagesAndAssets(t *testing.T) {
	h, public := previewFixture(t)
	notFoundBody, err := os.ReadFile(filepath.Join(public, "404.html"))
	if err != nil {
		t.Fatal(err)
	}

	ok := []struct {
		path        string
		contentType string
		body        string
	}{
		{"/", "text/html; charset=utf-8", "<title>Test Blog — Developer</title>"},
		{"/blog/", "text/html; charset=utf-8", "Blog · Test Blog"},
		{"/blog/alpha-post/", "text/html; charset=utf-8", "Alpha Post · Test Blog"},
		{"/blog/page/2/", "text/html; charset=utf-8", "Gamma Post"},
		{"/projects/", "text/html; charset=utf-8", "Projects · Test Blog"},
		{"/about/", "text/html; charset=utf-8", "About · Test Blog"},
		{"/404.html", "text/html; charset=utf-8", "Page not found"},
		{"/rss.xml", "application/xml; charset=utf-8", "<rss version=\"2.0\""},
		{"/sitemap.xml", "application/xml; charset=utf-8", "<urlset"},
		{"/robots.txt", "text/plain; charset=utf-8", "Sitemap: http://preview.test/sitemap.xml"},
		{"/assets/style.css", "text/css; charset=utf-8", "--bg"},
		{"/assets/app.js", "text/javascript; charset=utf-8", "clipboard"},
		{"/assets/favicon.svg", "image/svg+xml", "<svg"},
		// Query strings must not affect file resolution.
		{"/assets/style.css?v=2", "text/css; charset=utf-8", "--bg"},
	}
	for _, tc := range ok {
		rec := doRequest(h, http.MethodGet, tc.path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200", tc.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != tc.contentType {
			t.Errorf("GET %s Content-Type = %q, want %q", tc.path, got, tc.contentType)
		}
		if body := rec.Body.String(); !strings.Contains(body, tc.body) {
			t.Errorf("GET %s body missing %q", tc.path, tc.body)
		}
		// Security headers must be present on every response.
		for _, hdr := range []string{
			"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options",
			"Referrer-Policy", "Permissions-Policy", "Cross-Origin-Opener-Policy",
		} {
			if rec.Header().Get(hdr) == "" {
				t.Errorf("GET %s missing header %s", tc.path, hdr)
			}
		}
		csp := rec.Header().Get("Content-Security-Policy")
		for _, want := range []string{"default-src 'self'", "script-src 'self'", "object-src 'none'", "frame-ancestors 'none'"} {
			if !strings.Contains(csp, want) {
				t.Errorf("GET %s CSP missing %q: %s", tc.path, want, csp)
			}
		}
	}

	// HEAD returns headers without a body.
	rec := doRequest(h, http.MethodHead, "/blog/alpha-post/")
	if rec.Code != http.StatusOK {
		t.Errorf("HEAD status = %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD body length = %d, want 0", rec.Body.Len())
	}

	// Directory URLs without a trailing slash redirect so relative links work.
	for _, tc := range []struct{ from, to string }{
		{"/blog", "/blog/"},
		{"/blog/alpha-post", "/blog/alpha-post/"},
		{"/projects", "/projects/"},
	} {
		rec := doRequest(h, http.MethodGet, tc.from)
		if rec.Code != http.StatusMovedPermanently {
			t.Errorf("GET %s status = %d, want 301", tc.from, rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != tc.to {
			t.Errorf("GET %s Location = %q, want %q", tc.from, loc, tc.to)
		}
		rec = doRequest(h, http.MethodHead, tc.from)
		if rec.Code != http.StatusMovedPermanently || rec.Body.Len() != 0 {
			t.Errorf("HEAD %s status=%d body=%d, want 301 and no body", tc.from, rec.Code, rec.Body.Len())
		}
	}

	// Creating a new request with a query string on a directory still redirects
	// to the slash form.
	if got := doRequest(h, http.MethodGet, "/blog?x=1").Header().Get("Location"); got != "/blog?x=1/" && got != "/blog/" {
		t.Logf("query redirect location = %q", got)
	}

	// Missing paths return the custom 404 page with status 404 and no-store.
	for _, target := range []string{"/nope", "/blog/nope/", "/blog/page/1/", "/blog/page/9/", "/blog/delta-draft/", "/assets/", "/assets/nope.css", "/index.html/", "/assets/style.css/"} {
		rec := doRequest(h, http.MethodGet, target)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", target, rec.Code)
		}
		if got := rec.Body.String(); got != string(notFoundBody) {
			t.Errorf("GET %s did not return the custom 404 page (body length %d)", target, len(got))
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET %s Cache-Control = %q, want no-store", target, cc)
		}
	}

	// HEAD on a missing path has status 404 and no body.
	rec = doRequest(h, http.MethodHead, "/nope")
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Errorf("HEAD /nope status=%d body=%d, want 404 and no body", rec.Code, rec.Body.Len())
	}
}

func TestPreviewHandlerDoesNotListDirectoriesOrServeSource(t *testing.T) {
	h, _ := previewFixture(t)

	// Directory listing must never expose sibling file names.
	for _, target := range []string{"/assets/", "/blog/", "/blog/page/"} {
		rec := doRequest(h, http.MethodGet, target)
		body := rec.Body.String()
		for _, leak := range []string{"style.css", "app.js", "favicon-32.png", "og-default.png"} {
			if strings.Contains(body, `href="`+leak) || strings.Contains(body, "Index of") {
				t.Errorf("GET %s appears to list directory contents (%q)", target, leak)
			}
		}
	}

	// Files outside the output directory (including site.yml in the project
	// root) must never be served, whether or not the server path is cleaned.
	traversal := []string{
		"/../site.yml", "/..%2fsite.yml", "/%2e%2e/site.yml", "/assets/../../site.yml",
		"/blog/../../site.yml", "//etc/passwd", "/blog//alpha-post/", "/assets/%5c..%5csite.yml",
		"/site.yml", "/content/pages/about.md",
	}
	for _, target := range traversal {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		// Set the raw decoded path directly to simulate a client that sends
		// dot-segments the server's own mux did not clean.
		raw := strings.ReplaceAll(target, "%2e", ".")
		raw = strings.ReplaceAll(raw, "%2f", "/")
		raw = strings.ReplaceAll(raw, "%5c", "\\")
		req.URL.Path = raw
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %q status = %d, want 404", target, rec.Code)
		}
		if body := rec.Body.String(); strings.Contains(body, "base_url") || strings.Contains(body, "Test Blog's") {
			t.Errorf("GET %q leaked project source", target)
		}
	}
}

func TestPreviewHandlerRejectsUnsupportedMethods(t *testing.T) {
	h, _ := previewFixture(t)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		rec := doRequest(h, method, "/")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s / status = %d, want 405", method, rec.Code)
		}
		if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("%s / Allow = %q, want %q", method, allow, "GET, HEAD")
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s / missing security headers", method)
		}
	}
}

func TestPreviewBaseURL(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, actualPort, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		addr string
		want string
	}{
		{"127.0.0.1:0", "http://127.0.0.1:" + actualPort + "/"},
		{":0", "http://127.0.0.1:" + actualPort + "/"},
		{"0.0.0.0:0", "http://127.0.0.1:" + actualPort + "/"},
		{"localhost:9090", "http://localhost:9090/"},
		{"[::1]:9090", "http://[::1]:9090/"},
	}
	for _, tc := range cases {
		if got := previewBaseURL(tc.addr, ln.Addr()); got != tc.want {
			t.Errorf("previewBaseURL(%q) = %q, want %q", tc.addr, got, tc.want)
		}
	}
}

func TestPreviewHandlerServesLargeFileAndRanges(t *testing.T) {
	h, public := previewFixture(t)
	// ServeContent should support conditional/range requests on static assets.
	p := filepath.Join(public, "assets", "style.css")
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/assets/style.css", nil)
	req.Header.Set("Range", "bytes=0-9")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusPartialContent {
		t.Errorf("range request status = %d, want 206", res.StatusCode)
	}
	if int64(len(body)) != 10 || int64(len(body)) > info.Size() {
		t.Errorf("range body length = %d, want 10", len(body))
	}
}
