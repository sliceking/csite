// csite is a brochure website server: it serves a handful of HTML pages
// and their static assets. There is no database and no server-side form
// handling -- form interactions are simulated in the browser.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed web
var webFiles embed.FS

// page describes one server-rendered HTML page.
type page struct {
	Title       string
	Description string
	Template    string
}

// pages maps a URL path to the template that renders it.
var pages = map[string]page{
	"/":           {Title: "Home", Description: "Grace Chapel is a community church in your neighborhood.", Template: "home"},
	"/about":      {Title: "About", Description: "Who we are, what we believe, and the people who lead Grace Chapel.", Template: "about"},
	"/ministries": {Title: "Ministries", Description: "Kids, youth, outreach, and care ministries at Grace Chapel.", Template: "ministries"},
	"/sermons":    {Title: "Sermons", Description: "Watch and listen to recent messages from Grace Chapel.", Template: "sermons"},
	"/events":     {Title: "Events", Description: "Upcoming gatherings and events at Grace Chapel.", Template: "events"},
	"/contact":    {Title: "Contact", Description: "Get in touch or send a prayer request to Grace Chapel.", Template: "contact"},
	"/give":       {Title: "Give", Description: "Support the work of Grace Chapel.", Template: "give"},
	"/not-found":  {Title: "Page not found", Description: "The page you were looking for does not exist.", Template: "notfound"},
}

type pageData struct {
	Title       string
	Description string
	Active      string // path of the current page, for nav highlighting
	Year        int
}

// templateSet holds one fully parsed template per page (base + content).
type templateSet struct {
	pages map[string]*template.Template
}

func loadTemplates() (*templateSet, error) {
	ts := &templateSet{pages: make(map[string]*template.Template)}
	for path, p := range pages {
		tmpl, err := template.ParseFS(webFiles,
			"web/templates/base.html",
			"web/templates/"+p.Template+".html",
		)
		if err != nil {
			return nil, fmt.Errorf("parse template for %s: %w", path, err)
		}
		ts.pages[path] = tmpl
	}
	return ts, nil
}

// render writes the page for the given path with the given HTTP status.
func (ts *templateSet) render(w http.ResponseWriter, r *http.Request, path string, status int) {
	p, ok := pages[path]
	if !ok {
		http.Error(w, "unknown page", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:       p.Title,
		Description: p.Description,
		Active:      path,
		Year:        time.Now().Year(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := ts.pages[path].ExecuteTemplate(w, "base", data); err != nil {
		slog.Error("render page", "path", path, "error", err)
	}
}

func newMux(ts *templateSet) *http.ServeMux {
	mux := http.NewServeMux()

	for path := range pages {
		if path == "/not-found" {
			continue
		}
		route := path
		if route == "/" {
			route = "/{$}"
		}
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			ts.render(w, r, path, http.StatusOK)
		})
	}

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := w.Write([]byte("ok\n")); err != nil {
			slog.Error("write healthz", "error", err)
		}
	})

	staticFS, err := fs.Sub(webFiles, "web/static")
	if err != nil {
		// fs.Sub only fails on an invalid path, which is a programming error.
		panic(err)
	}
	mux.Handle("GET /static/", cacheControl(http.StripPrefix("/static/", http.FileServerFS(staticFS))))

	// Anything else is a 404 rendered with the site layout.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		ts.render(w, r, "/not-found", http.StatusNotFound)
	})

	return mux
}

// cacheControl marks static assets as cacheable for an hour.
func cacheControl(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		next.ServeHTTP(w, r)
	})
}

// securityHeaders sets conservative defaults suitable for a static brochure site.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; base-uri 'self'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// statusRecorder captures the response status for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// requestLogging logs method, path, status, and duration for each request.
func requestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func newHandler() (http.Handler, error) {
	ts, err := loadTemplates()
	if err != nil {
		return nil, err
	}
	return requestLogging(securityHeaders(newMux(ts))), nil
}

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()

	handler, err := newHandler()
	if err != nil {
		slog.Error("setup failed", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("csite listening", "addr", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "error", err)
	}
}
