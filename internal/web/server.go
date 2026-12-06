package web

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"imgcrawler/internal/model"
	"imgcrawler/internal/storage"
)

//go:embed templates/index.html
var files embed.FS

type Server struct {
	store     *storage.Store
	template  *template.Template
	thumbsDir string
}

type page struct {
	Filter model.Filter
	Images []model.Image
}

func New(store *storage.Store, thumbsDir string) *Server {
	return &Server{
		store:     store,
		template:  template.Must(template.ParseFS(files, "templates/index.html")),
		thumbsDir: thumbsDir,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.Handle("GET /thumbs/", http.StripPrefix("/thumbs/", http.FileServer(http.Dir(s.thumbsDir))))
	return mux
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := model.Filter{
		URL:       query.Get("url"),
		PageURL:   query.Get("page"),
		Filename:  query.Get("filename"),
		Alt:       query.Get("alt"),
		Title:     query.Get("title"),
		Format:    query.Get("format"),
		MinWidth:  number(query.Get("min_width")),
		MaxWidth:  number(query.Get("max_width")),
		MinHeight: number(query.Get("min_height")),
		MaxHeight: number(query.Get("max_height")),
	}

	images, err := s.store.Search(r.Context(), filter)
	if err != nil {
		log.Printf("search: %v", err)
		http.Error(w, "search failed", http.StatusInternalServerError)
		return
	}

	if err := s.template.ExecuteTemplate(w, "index.html", page{Filter: filter, Images: images}); err != nil {
		log.Printf("render: %v", err)
	}
}

func number(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}
