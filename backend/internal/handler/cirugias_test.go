package handler

import (
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func TestMinutosDelDia(t *testing.T) {
	casos := map[string]int{"00:00": 0, "09:00": 540, "14:20": 860, "23:59": 1439}
	for h, m := range casos {
		if got, ok := minutosDelDia(h); !ok || got != m {
			t.Errorf("minutosDelDia(%q) = %d, %v; esperado %d", h, got, ok, m)
		}
	}
	for _, h := range []string{"", "9", "24:00", "12:60", "aa:bb"} {
		if _, ok := minutosDelDia(h); ok {
			t.Errorf("minutosDelDia(%q) debió fallar", h)
		}
	}
	for h, ok := range map[string]bool{"09:00": true, "9:00": false, "23:59": true, "24:00": false, "12:5": false} {
		if reHora.MatchString(h) != ok {
			t.Errorf("reHora(%q) esperado %v", h, ok)
		}
	}
}

func TestCursor(t *testing.T) {
	k := repository.Cursor{Entrega: time.Date(2026, 8, 7, 15, 0, 0, 0, time.UTC), ID: model.NuevoID()}
	got, ok := decodificarCursor(codificarCursor(k))
	if !ok || !got.Entrega.Equal(k.Entrega) || got.ID != k.ID {
		t.Errorf("ida y vuelta del cursor: %+v %v", got, ok)
	}
	for _, s := range []string{"x", "!!!", codificarCursor(k)[:5]} {
		if _, ok := decodificarCursor(s); ok {
			t.Errorf("cursor %q debió ser inválido", s)
		}
	}
}
