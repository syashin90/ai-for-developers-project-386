package server

import (
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/syashin90/ai-for-developers-project-386/web"
)

// Server wires HTTP routes to handlers and templates.
type Server struct {
	templates *template.Template
	health    http.Handler
	static    http.Handler
}

func New(healthHandler http.Handler) (*Server, error) {
	templates, err := template.ParseFS(web.FS, "templates/*.html")
	if err != nil {
		return nil, err
	}

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		return nil, err
	}

	return &Server{
		templates: templates,
		health:    healthHandler,
		static:    http.FileServer(http.FS(staticFS)),
	}, nil
}

// Handler returns the application router.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", s.health)
	mux.Handle("GET /static/", http.StripPrefix("/static/", s.static))
	mux.HandleFunc("GET /", s.home)
	return mux
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, "index.html", map[string]any{
		"Title": "Календарь звонков",
	}); err != nil {
		slog.Error("render home page", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
