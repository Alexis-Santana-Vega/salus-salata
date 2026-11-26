package service

import (
	"reflect"
	"testing"
	"time"

	"salus/backend/internal/model"
)

func TestHorasCobro(t *testing.T) {
	casos := map[int]int{0: 0, 60: 1, 120: 2, 300: 5, 1440: 24, 320: 5}
	for min, horas := range casos {
		if got := HorasCobro(min); got != horas {
			t.Errorf("HorasCobro(%d) = %d, esperado %d", min, got, horas)
		}
	}
}

func TestFolio(t *testing.T) {
	casos := []struct {
		n, anio int
		folio   string
	}{{1, 2026, "CIR-001-26"}, {42, 2026, "CIR-042-26"}, {1000, 2027, "CIR-1000-27"}, {7, 2100, "CIR-007-00"}}
	for _, c := range casos {
		if got := Folio(c.n, c.anio); got != c.folio {
			t.Errorf("Folio(%d, %d) = %s, esperado %s", c.n, c.anio, got, c.folio)
		}
	}
}

func TestOrdenHorario(t *testing.T) {
	campos := func(es []ErrCampo) []string {
		out := []string{}
		for _, e := range es {
			out = append(out, e.Campo)
		}
		return out
	}
	casos := []struct {
		e, i, f, d int
		errores    []string
	}{
		{540, 660, 780, 840, []string{}},             // 9:00 11:00 13:00 14:00
		{540, 540, 600, 600, []string{}},             // entrega = inicio y fin = devolución
		{600, 540, 780, 840, []string{"inicio"}},     // inicio antes de la entrega
		{540, 660, 660, 840, []string{"fin"}},        // fin = inicio
		{540, 660, 780, 700, []string{"devolucion"}}, // devolución antes del fin
		{900, 800, 700, 600, []string{"inicio", "fin", "devolucion"}},
		{560, 660, 780, 860, []string{}},             // 9:20 → 14:20 = 5 h
		{540, 660, 780, 860, []string{"devolucion"}}, // 9:00 → 14:20 no es de horas completas
	}
	for _, c := range casos {
		if got := campos(OrdenHorario(c.e, c.i, c.f, c.d)); !reflect.DeepEqual(got, c.errores) {
			t.Errorf("OrdenHorario(%d,%d,%d,%d) = %v, esperado %v", c.e, c.i, c.f, c.d, got, c.errores)
		}
	}
}

func TestInstanteUTC(t *testing.T) {
	// México (sin horario de verano desde 2022) es UTC-6.
	got := instante(time.Date(2026, 8, 7, 0, 0, 0, 0, time.UTC), 9*60+30)
	if want := time.Date(2026, 8, 7, 15, 30, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("instante = %v, esperado %v", got, want)
	}
}

func TestAsignar(t *testing.T) {
	u1, u2, u3 := model.NuevoID(), model.NuevoID(), model.NuevoID()
	unidades := []model.PrevUnidad{{UnidadID: u1, Clave: "EQ-001-01"}, {UnidadID: u2, Clave: "EQ-001-02"}, {UnidadID: u3, Clave: "EQ-001-03"}}
	claves := func(us []model.PrevUnidad) []string {
		out := []string{}
		for _, u := range us {
			out = append(out, u.Clave)
		}
		return out
	}
	// La primera libre por clave.
	a, f := asignar(unidades, 1, map[model.ID][]string{u1: {"CIR-001-26"}}, nil)
	if !reflect.DeepEqual(claves(a), []string{"EQ-001-02"}) || len(f) != 0 {
		t.Errorf("libre por clave: %v %v", claves(a), f)
	}
	// Dos libres de tres.
	a, _ = asignar(unidades, 2, map[model.ID][]string{}, nil)
	if !reflect.DeepEqual(claves(a), []string{"EQ-001-01", "EQ-001-02"}) {
		t.Errorf("dos libres: %v", claves(a))
	}
	// Al reprogramar conserva la propia aunque no sea la menor.
	a, _ = asignar(unidades, 1, map[model.ID][]string{}, map[model.ID]bool{u3: true})
	if !reflect.DeepEqual(claves(a), []string{"EQ-001-03"}) {
		t.Errorf("conserva la propia: %v", claves(a))
	}
	// Faltan unidades: devuelve los folios que las ocupan, sin repetir.
	ocup := map[model.ID][]string{u1: {"CIR-001-26"}, u2: {"CIR-002-26", "CIR-001-26"}}
	a, f = asignar(unidades[:2], 1, ocup, nil)
	if len(a) != 0 || !reflect.DeepEqual(f, []string{"CIR-001-26", "CIR-002-26"}) {
		t.Errorf("sin unidad: %v %v", claves(a), f)
	}
	// Más de las que existen, sin choques.
	a, f = asignar(unidades[:1], 3, map[model.ID][]string{}, nil)
	if len(a) != 1 || len(f) != 0 {
		t.Errorf("insuficientes: %v %v", claves(a), f)
	}
}

func TestHorasCompletas(t *testing.T) {
	for min, ok := range map[int]bool{0: false, 60: true, 300: true, 320: false, 59: false, -60: false} {
		if HorasCompletas(min) != ok {
			t.Errorf("HorasCompletas(%d) esperado %v", min, ok)
		}
	}
}
