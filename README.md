# Tabla de marcadores (Go)

Una web de récords: envías tu nombre y puntuación y ves el **ranking ordenado**
(del mayor al menor), con 🥇🥈🥉 para los tres primeros. Hecha en **Go**.

## Uso

```bash
go run .
```

Abre **http://localhost:8080**, escribe un nombre y una puntuación, y míralos
aparecer ordenados en el ranking.

## Cómo funciona

- `internal/board`: guarda las puntuaciones y, con `sort.Slice`, las devuelve
  ordenadas de mayor a menor (`Top(n)`). La lista se protege con un `sync.Mutex`
  para que varios envíos a la vez no choquen.
- `internal/web`: el ranking (`GET /`) y enviar puntuación (`POST /submit`).

## Estructura

```
main.go                 arranque del servidor
internal/board/         puntuaciones + ordenación (ranking) + pruebas
internal/web/           formulario y ranking (handlers + plantilla)
```

## Pruebas

```bash
go test ./...
```

La prueba comprueba que el ranking sale ordenado (el más alto primero) y que
`Top(n)` limita a n resultados.

## Stack

Go (net/http, html/template, go:embed, sort, sync).
