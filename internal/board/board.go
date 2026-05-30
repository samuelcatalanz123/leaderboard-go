// Package board guarda puntuaciones y las devuelve ordenadas (ranking).
package board

import (
	"sort"
	"sync"
)

// Entry es una puntuación de un jugador.
type Entry struct {
	Name  string
	Score int
}

// Board es la tabla de marcadores.
type Board struct {
	mu      sync.Mutex
	entries []Entry
}

// New crea una tabla vacía.
func New() *Board {
	return &Board{}
}

// Add agrega una puntuación.
func (b *Board) Add(name string, score int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries = append(b.entries, Entry{Name: name, Score: score})
}

// Top devuelve las puntuaciones ordenadas de MAYOR a menor. Si n > 0, solo n.
func (b *Board) Top(n int) []Entry {
	b.mu.Lock()
	defer b.mu.Unlock()

	ordenado := make([]Entry, len(b.entries))
	copy(ordenado, b.entries)
	sort.Slice(ordenado, func(i, j int) bool {
		return ordenado[i].Score > ordenado[j].Score // mayor primero
	})

	if n > 0 && len(ordenado) > n {
		ordenado = ordenado[:n]
	}
	return ordenado
}
