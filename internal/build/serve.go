package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const previewCSP = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'none'; frame-ancestors 'none'"

// PreviewOptions configures the local preview server.
type PreviewOptions struct {
	Options
	Addr string // listen address; empty means 127.0.0.1:8080
}

// previewHandler serves a generated output tree without directory listings.
// It is split from Serve so tests can exercise it with httptest.
func previewHandler(root string) http.Handler {
	notFound := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		data, err := os.ReadFile(filepath.Join(root, "404.html"))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "404 page not found\n")
			return
		}
		w.WriteHeader(http.StatusNotFound)
		if r.Method != http.MethodHead {
			_, _ = w.Write(data)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", previewCSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=(), payment=(), usb=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
			return
		}

		urlPath := r.URL.Path
		if urlPath == "" {
			urlPath = "/"
		}
		if strings.ContainsAny(urlPath, "\\\x00") || strings.Contains(urlPath, "..") || strings.Contains(urlPath, "//") {
			notFound(w, r)
			return
		}

		rel := strings.TrimPrefix(urlPath, "/")
		if strings.HasSuffix(urlPath, "/") {
			rel += "index.html"
		} else if rel != "" {
			full := filepath.Join(root, filepath.FromSlash(rel))
			info, err := os.Stat(full)
			if err == nil && info.Mode().IsRegular() {
				servePreviewFile(w, r, full, info)
				return
			}
			// No extension-less pretty URL: try the directory index and
			// redirect so relative URLs inside the page resolve correctly.
			if info, err := os.Stat(filepath.Join(full, "index.html")); err == nil && info.Mode().IsRegular() {
				http.Redirect(w, r, urlPath+"/", http.StatusMovedPermanently)
				return
			}
			notFound(w, r)
			return
		}
		// "/" or a directory URL: never list directories, only index.html.
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil || !info.Mode().IsRegular() {
			notFound(w, r)
			return
		}
		servePreviewFile(w, r, full, info)
	})
}

func previewContentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}

func servePreviewFile(w http.ResponseWriter, r *http.Request, full string, info os.FileInfo) {
	f, err := os.Open(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", previewContentType(full))
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func previewBaseURL(addr string, listener net.Addr) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		// addr like ":8080" or a bare port.
		if _, p, splitErr := net.SplitHostPort(listener.String()); splitErr == nil {
			return "http://" + net.JoinHostPort("127.0.0.1", p) + "/"
		}
		return "http://" + listener.String() + "/"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	if port == "0" {
		if _, actualPort, splitErr := net.SplitHostPort(listener.String()); splitErr == nil {
			port = actualPort
		}
	}
	return "http://" + net.JoinHostPort(host, port) + "/"
}

// Serve builds the site for a local base URL into a temporary directory and
// serves it on addr until interrupted. Drafts remain excluded, exactly as in
// a production build. The listener binds addr (default 127.0.0.1:8080).
func Serve(opts PreviewOptions) error {
	addr := strings.TrimSpace(opts.Addr)
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("serve: listen on %s: %w", addr, err)
	}
	defer ln.Close()

	baseURL := previewBaseURL(addr, ln.Addr())
	buildOpts := opts.Options
	buildOpts.BaseURL = baseURL

	s, err := loadSite(buildOpts)
	if err != nil {
		return err
	}
	views, err := s.buildViews()
	if err != nil {
		return err
	}
	tmpl, err := parseTemplates()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "go-personal-blog-serve-*")
	if err != nil {
		return fmt.Errorf("serve: create temp directory: %w", err)
	}
	defer os.RemoveAll(tmp)
	if err := s.renderAll(views, tmpl, tmp); err != nil {
		return err
	}
	if err := VerifyOutput(tmp, s.cfg, s.draftSlugs); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	srv := &http.Server{
		Handler:           previewHandler(tmp),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()
	fmt.Fprintf(os.Stdout, "Previewing %s\nPress Ctrl+C to stop.\n", baseURL)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}
}
