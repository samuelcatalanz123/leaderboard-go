package board

import (
	"fmt"
	"testing"
)

func TestTopOrdenado(t *testing.T) {
	b := New()
	b.Add("Ana", 50)
	b.Add("Luis", 90)
	b.Add("Sam", 70)

	top := b.Top(10)
	if len(top) != 3 {
		t.Fatalf("esperaba 3, obtuve %d", len(top))
	}
	// Deben salir de mayor a menor: Luis(90), Sam(70), Ana(50)
	if top[0].Name != "Luis" || top[1].Name != "Sam" || top[2].Name != "Ana" {
		t.Errorf("orden incorrecto: %+v", top)
	}
}

func TestTopLimite(t *testing.T) {
	b := New()
	for i := 0; i < 5; i++ {
		b.Add(fmt.Sprintf("jugador%d", i), i)
	}
	if got := b.Top(3); len(got) != 3 {
		t.Errorf("Top(3) devolvió %d, esperaba 3", len(got))
	}
}
