package service

import (
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func idN(n byte) model.ID { var id model.ID; id[15] = n; return id }

func TestUsoPorEquipo(t *testing.T) {
	eqA, eqB, eqBaja := idN(1), idN(2), idN(3)
	u1, u2, uBaja := idN(11), idN(12), idN(13)
	catalogo := []repository.UnidadCatalogo{
		{EquipoID: eqB, Clave: "EQ-002", Nombre: "B"}, // sin unidades
		{EquipoID: eqA, Clave: "EQ-001", Nombre: "A", UnidadID: u2, UnidadClave: "EQ-001-02"},
		{EquipoID: eqA, Clave: "EQ-001", Nombre: "A", UnidadID: u1, UnidadClave: "EQ-001-01"},
	}
	filas := []repository.UsoFila{
		{EquipoID: eqA, Clave: "EQ-001", Nombre: "A", UnidadID: u1, UnidadClave: "EQ-001-01", Usos: 2, Minutos: 600},
		{EquipoID: eqA, Clave: "EQ-001", Nombre: "A", Usos: 1, Minutos: 120}, // sin unidad
		{EquipoID: eqBaja, Clave: "EQ-000", Nombre: "Baja", UnidadID: uBaja, UnidadClave: "EQ-000-01", Usos: 1, Minutos: 90},
	}
	got := UsoPorEquipo(catalogo, filas, map[model.ID]int{eqA: 2, eqBaja: 1})
	if len(got) != 3 || got[0].Clave != "EQ-000" || got[1].Clave != "EQ-001" || got[2].Clave != "EQ-002" {
		t.Fatalf("orden por clave: %+v", got)
	}
	a := got[1]
	if a.Usos != 3 || a.Horas != 12 || a.Cirugias != 2 {
		t.Errorf("modelo A: usos %d horas %v cirugías %d", a.Usos, a.Horas, a.Cirugias)
	}
	if len(a.Unidades) != 2 || a.Unidades[0].Clave != "EQ-001-01" || a.Unidades[0].Usos != 2 || a.Unidades[0].Horas != 10 || a.Unidades[1].Usos != 0 {
		t.Errorf("unidades de A: %+v", a.Unidades)
	}
	if got[0].Horas != 1.5 || len(got[0].Unidades) != 1 {
		t.Errorf("modelo dado de baja con usos: %+v", got[0])
	}
	if got[2].Usos != 0 || got[2].Horas != 0 || len(got[2].Unidades) != 0 {
		t.Errorf("modelo sin usos: %+v", got[2])
	}
}

func TestConteoPorGrupo(t *testing.T) {
	h1, h2 := idN(1), idN(2)
	filas := []repository.ConteoFila{
		{ID: h1, Nombre: "Ángeles", Estado: model.EstadoProgramada, Total: 1},
		{ID: h1, Nombre: "Ángeles", Estado: model.EstadoCancelada, Total: 4},
		{ID: h2, Nombre: "Español", Estado: model.EstadoCerrada, Total: 2},
		{ID: h2, Nombre: "Español", Estado: model.EstadoProgramada, Total: 1},
	}
	got := ConteoPorGrupo(filas)
	if len(got) != 2 || got[0].ID != h2 {
		t.Fatalf("más cirugías primero: %+v", got)
	}
	if got[0].Total != 3 || got[0].PorEstado[model.EstadoCerrada] != 2 || got[0].Canceladas != 0 {
		t.Errorf("Español: %+v", got[0])
	}
	if got[1].Total != 1 || got[1].Canceladas != 4 || got[1].PorEstado[model.EstadoEnHospital] != 0 {
		t.Errorf("Ángeles (canceladas aparte): %+v", got[1])
	}
	if _, ok := got[1].PorEstado[model.EstadoCancelada]; ok {
		t.Error("Cancelada no va en porEstado")
	}
	tot := ConteoTotal(filas)
	if tot.Total != 4 || tot.Canceladas != 4 || len(tot.PorEstado) != 5 {
		t.Errorf("total: %+v", tot)
	}
}

func TestEconomicoPeriodo(t *testing.T) {
	f := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	got := EconomicoPeriodo([]repository.EconomicoFila{
		// Inicial 1,000.00 + cobrable 150.00; gastos 400.00 (incluye el cobrable).
		{CirugiaID: idN(1), Folio: "CIR-001-26", Estado: model.EstadoProgramada, Fecha: f, Conceptos: 100000, Gastos: 40000, Cobrables: 15000},
		// Final 800.50 sin gastos.
		{CirugiaID: idN(2), Folio: "CIR-002-26", Estado: model.EstadoCerrada, Fecha: f, Conceptos: 80050, Final: true},
	})
	if len(got.PorCirugia) != 2 || got.Estimadas != 1 || got.Netas != 1 {
		t.Fatalf("conteo: %+v", got)
	}
	a := got.PorCirugia[0]
	if a.Cotizacion != 1150 || a.Ganancia != 750 || a.Tipo != model.GananciaEstimada || a.Fecha != "2026-11-03" {
		t.Errorf("estimada: %+v", a)
	}
	if b := got.PorCirugia[1]; b.Cotizacion != 800.5 || b.Ganancia != 800.5 || b.Tipo != model.GananciaNeta {
		t.Errorf("neta: %+v", b)
	}
	if got.Cotizacion != 1950.5 || got.Gastos != 400 || got.Cobrables != 150 || got.Ganancia != 1550.5 {
		t.Errorf("totales: %+v", got)
	}
}

func TestRangoYMes(t *testing.T) {
	d := time.Date(2026, 2, 14, 0, 0, 0, 0, time.UTC)
	ini, fin := MesDe(d)
	if ini.Format("2006-01-02") != "2026-02-01" || fin.Format("2006-01-02") != "2026-02-28" {
		t.Errorf("mes: %v %v", ini, fin)
	}
	if o, dentro := RangoValido(ini, ini.AddDate(0, 0, 365), ReporteMaxDias); !o || !dentro {
		t.Error("366 días caben")
	}
	if _, dentro := RangoValido(ini, ini.AddDate(0, 0, 366), ReporteMaxDias); dentro {
		t.Error("367 días no caben")
	}
	if o, _ := RangoValido(fin, ini, ReporteMaxDias); o {
		t.Error("hasta antes de desde")
	}
	if horas(90) != 1.5 || horas(0) != 0 {
		t.Error("horas")
	}
}
