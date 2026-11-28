package service

import (
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func dia(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestSemanaDe(t *testing.T) {
	casos := []struct{ hoy, lunes, domingo string }{
		{"2026-11-23", "2026-11-23", "2026-11-29"}, // lunes
		{"2026-11-27", "2026-11-23", "2026-11-29"}, // viernes
		{"2026-11-29", "2026-11-23", "2026-11-29"}, // domingo
		{"2026-12-02", "2026-11-30", "2026-12-06"}, // cruza de mes
		{"2027-01-01", "2026-12-28", "2027-01-03"}, // cruza de año
	}
	for _, c := range casos {
		l, d := SemanaDe(dia(c.hoy))
		if l.Format("2006-01-02") != c.lunes || d.Format("2006-01-02") != c.domingo {
			t.Errorf("SemanaDe(%s) = %s…%s; quería %s…%s", c.hoy, l.Format("2006-01-02"), d.Format("2006-01-02"), c.lunes, c.domingo)
		}
		if l.Weekday() != time.Monday || d.Weekday() != time.Sunday {
			t.Errorf("SemanaDe(%s): no va de lunes a domingo", c.hoy)
		}
	}
}

func TestRangoAgendaValido(t *testing.T) {
	casos := []struct {
		desde, hasta      string
		ordenado, adentro bool
	}{
		{"2026-11-23", "2026-11-23", true, true},
		{"2026-11-23", "2026-11-29", true, true},
		{"2026-11-01", "2026-12-12", true, true},  // 42 días
		{"2026-11-01", "2026-12-13", true, false}, // 43 días
		{"2026-11-29", "2026-11-23", false, true},
	}
	for _, c := range casos {
		o, a := RangoAgendaValido(dia(c.desde), dia(c.hasta))
		if o != c.ordenado || (o && a != c.adentro) {
			t.Errorf("RangoAgendaValido(%s, %s) = %v, %v", c.desde, c.hasta, o, a)
		}
	}
}

func TestOrdenarPorCiclo(t *testing.T) {
	us := []model.DashCicloUnidad{
		{Clave: "EQ-001-01", CicloUsos: 10, CicloMax: 50}, // 20 %
		{Clave: "EQ-002-01", CicloUsos: 4, CicloMax: 5},   // 80 %
		{Clave: "EQ-001-02", CicloUsos: 41, CicloMax: 50}, // 82 %
		{Clave: "EQ-003-01", CicloUsos: 40, CicloMax: 50}, // 80 %, más usos
		{Clave: "EQ-004-01", CicloUsos: 0, CicloMax: 0},   // sin máximo = lleno
		{Clave: "EQ-000-01", CicloUsos: 10, CicloMax: 50}, // empata con EQ-001-01: por clave
	}
	OrdenarPorCiclo(us)
	quiero := []string{"EQ-004-01", "EQ-001-02", "EQ-003-01", "EQ-002-01", "EQ-000-01", "EQ-001-01"}
	for i, q := range quiero {
		if us[i].Clave != q {
			t.Fatalf("posición %d = %s; quería %s (orden %v)", i, us[i].Clave, q, us)
		}
	}
}

func TestCirugiasPorDia(t *testing.T) {
	lunes := dia("2026-11-23")
	cs := []repository.CirugiaDia{
		{Fecha: dia("2026-11-23"), Folio: "CIR-001-26", Hospital: "Ángeles"},
		{Fecha: dia("2026-11-23"), Folio: "CIR-002-26", Hospital: "ABC"},
		{Fecha: dia("2026-11-29"), Folio: "CIR-003-26", Hospital: "ABC"},
	}
	d := cirugiasPorDia(lunes, cs)
	if d.Total != 3 || len(d.PorDia) != 7 {
		t.Fatalf("total %d, días %d", d.Total, len(d.PorDia))
	}
	if d.PorDia[0].Total != 2 || d.PorDia[6].Total != 1 || d.PorDia[3].Total != 0 || d.PorDia[3].Folios == nil {
		t.Errorf("conteo por día: %+v", d.PorDia)
	}
	if d.PorDia[6].Fecha != "2026-11-29" {
		t.Errorf("último día %s", d.PorDia[6].Fecha)
	}
	if len(d.Hospitales) != 2 {
		t.Errorf("hospitales %v", d.Hospitales)
	}
}
