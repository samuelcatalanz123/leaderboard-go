// Package web sirve la tabla de marcadores.
package web

import (
	"embed"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/samuelcatalanz123/leaderboard-go/internal/board"
)

//go:embed templates/*.html static/*
var files embed.FS

// Handler sirve la web.
type Handler struct {
	tmpl  *template.Template
	board *board.Board
}

// New crea el Handler con una tabla vacía.
func New() (*Handler, error) {
	tmpl, err := template.ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Handler{tmpl: tmpl, board: board.New()}, nil
}

// Routes monta las rutas.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("POST /submit", h.submit)
	return mux
}

// row es una fila del ranking con su puesto.
type row struct {
	Rank  int
	Name  string
	Score int
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	top := h.board.Top(10)
	rows := make([]row, len(top))
	for i, e := range top {
		rows[i] = row{Rank: i + 1, Name: e.Name, Score: e.Score}
	}
	if err := h.tmpl.ExecuteTemplate(w, "index.html", rows); err != nil {
		http.Error(w, "error del servidor", http.StatusInternalServerError)
	}
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	score, err := strconv.Atoi(strings.TrimSpace(r.FormValue("score")))
	if name != "" && err == nil {
		h.board.Add(name, score)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
