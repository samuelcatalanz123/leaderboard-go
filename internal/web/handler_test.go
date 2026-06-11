package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postForm(h *Handler, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	return rec
}

// TestSubmitYRanking envía dos puntuaciones y comprueba que el ranking queda
// ordenado de mayor a menor.
func TestSubmitYRanking(t *testing.T) {
	h, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	postForm(h, "/submit", url.Values{"name": {"Ana"}, "score": {"50"}})
	postForm(h, "/submit", url.Values{"name": {"Beto"}, "score": {"80"}})

	top := h.board.Top(10)
	if len(top) != 2 {
		t.Fatalf("esperaba 2 entradas, hay %d", len(top))
	}
	if top[0].Name != "Beto" || top[1].Name != "Ana" {
		t.Errorf("ranking mal ordenado: %v", top)
	}
}

// TestSubmitInvalido: nombre vacío o puntuación no numérica no se añaden.
func TestSubmitInvalido(t *testing.T) {
	h, _ := New()

	postForm(h, "/submit", url.Values{"name": {""}, "score": {"10"}})   // sin nombre
	postForm(h, "/submit", url.Values{"name": {"X"}, "score": {"abc"}}) // score no numérico

	if got := len(h.board.Top(10)); got != 0 {
		t.Errorf("no debería haberse añadido nada, hay %d entradas", got)
	}
}

// TestHome comprueba que la página principal responde 200.
func TestHome(t *testing.T) {
	h, _ := New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("home: código %d, esperaba 200", rec.Code)
	}
}
