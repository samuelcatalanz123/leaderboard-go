# Diseño: Tabla de marcadores (Go)

**Fecha:** 2026-05-30 · **Estado:** Aprobado · **Autor:** Samuel (13º proyecto)

## Objetivo

Una web de récords: el usuario envía su nombre y puntuación, y ve el **ranking
ordenado** (del mayor al menor). Objetivo de aprendizaje: **ordenar datos** en Go
(`sort.Slice`).

## Pantalla y rutas

- **Inicio** — `GET /`: formulario (nombre + puntuación) + el ranking ordenado
  (puesto, nombre, puntos; 🥇🥈🥉 para los 3 primeros).
- **Enviar** — `POST /submit`: valida y agrega la puntuación; redirige a `/`.

## Arquitectura

```
leaderboard-go/
  main.go                 arranca el servidor (:8080 o PORT)
  internal/board/
    board.go              Entry{Name,Score}; Board con Mutex; Add; Top(n) (ordenado)
    board_test.go         prueba: Top devuelve ordenado desc; Top(n) limita a n
  internal/web/
    handler.go            GET / (form + ranking), POST /submit
    templates/index.html
    static/style.css
  README.md
```

- **board.go:** `Entry{Name string; Score int}`. `Board{ mu sync.Mutex; entries []Entry }`.
  `New()`; `Add(name, score)`; `Top(n) []Entry` → copia ordenada por Score desc
  (con `sort.Slice`); si n>0 corta a n.
- **handler.go:** `home` arma filas con el puesto (Rank) a partir de `Top(10)` y
  renderiza; `submit` lee `name` y `score` (entero), valida y `Add`.

## Manejo de errores

- Nombre vacío o puntuación no numérica → no se agrega (vuelve al inicio).

## Pruebas

- **board_test.go:** se agregan varias puntuaciones; `Top` las devuelve de mayor a
  menor; `Top(3)` devuelve solo 3. Concurrencia segura (Mutex).
- `go build/vet/test` limpios.

## Fuera de alcance (YAGNI)

Base de datos, cuentas de usuario, varios juegos, borrar puntuaciones.

## Criterios de éxito

1. `go run .` sirve en http://localhost:8080.
2. Al enviar puntuaciones, aparecen en el ranking **ordenadas** (mayor primero).
3. Los 3 primeros muestran 🥇🥈🥉.
4. La prueba del board pasa.
