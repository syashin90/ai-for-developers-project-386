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
	mux.HandleFunc("GET /book", s.book)
	mux.HandleFunc("GET /events", s.events)
	return mux
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	s.render(w, "index.html", map[string]any{
		"Title":  "Календарь звонков",
		"Active": "",
	})
}

func (s *Server) book(w http.ResponseWriter, _ *http.Request) {
	s.renderPlaceholder(
		w,
		"book",
		"Запись на встречу",
		"Выбор типа встречи и свободного слота появится на следующем этапе. Пока можно вернуться на главную.",
	)
}

func (s *Server) events(w http.ResponseWriter, _ *http.Request) {
	s.renderPlaceholder(
		w,
		"events",
		"Предстоящие встречи",
		"Список встреч появится после реализации бронирования. Пока можно вернуться на главную.",
	)
}

func (s *Server) renderPlaceholder(w http.ResponseWriter, active, heading, message string) {
	s.render(w, "placeholder.html", map[string]any{
		"Title":   heading + " — Календарь звонков",
		"Heading": heading,
		"Message": message,
		"Active":  active,
	})
}

func (s *Server) render(w http.ResponseWriter, name string, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, name, data); err != nil {
		slog.Error("render page", "template", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
