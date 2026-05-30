# Tabla de marcadores — Plan

**Goal:** Web en Go con un ranking ordenado de puntuaciones (sort.Slice).
**Tech:** Go (net/http, html/template, go:embed, sort, sync). Sin deps externas.
Módulo: `github.com/samuelcatalanz123/leaderboard-go`. Commits autoría Samuel.

## Tareas
1. **board (con prueba):** `internal/board/board.go` (Entry, Board, New, Add, Top con sort.Slice) + `board_test.go` (orden desc; Top(n) limita).
2. **web:** `internal/web/handler.go` (GET / form+ranking con puesto; POST /submit) + `templates/index.html` + `static/style.css`.
3. **main.go:** servidor (:8080/PORT).
4. **README + .gitignore.**
5. Verificar build/vet/test; arrancar y probar; commits.

Self-review: cobertura del spec ✔ · sin placeholders ✔ · tipos consistentes
(Entry, Board, New, Add, Top) ✔.
