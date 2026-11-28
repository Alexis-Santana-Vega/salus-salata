package service

import (
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func TestSituacionEntrega(t *testing.T) {
	casos := map[string]string{
		model.EstadoProgramada: model.SituacionPendiente,
		model.EstadoEnEntrega:  model.SituacionEnCurso,
		model.EstadoEnHospital: model.SituacionConfirmada,
		model.EstadoDevuelta:   model.SituacionConfirmada,
		model.EstadoCerrada:    model.SituacionConfirmada,
	}
	for estado, want := range casos {
		if got := SituacionEntrega(estado); got != want {
			t.Errorf("%s: %s, se esperaba %s", estado, got, want)
		}
	}
}

func TestSituacionDevolucion(t *testing.T) {
	casos := []struct {
		estado   string
		iniciada bool
		want     string
	}{
		{model.EstadoProgramada, false, model.SituacionPendiente},
		{model.EstadoEnHospital, false, model.SituacionPendiente},
		{model.EstadoEnHospital, true, model.SituacionEnCurso},
		{model.EstadoDevuelta, true, model.SituacionConfirmada},
		{model.EstadoCerrada, true, model.SituacionConfirmada},
	}
	for _, c := range casos {
		if got := SituacionDevolucion(c.estado, c.iniciada); got != c.want {
			t.Errorf("%s/%v: %s, se esperaba %s", c.estado, c.iniciada, got, c.want)
		}
	}
}

func TestMovimientosDia(t *testing.T) {
	hoy := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	ayer := hoy.AddDate(0, 0, -1)
	en := func(d time.Time, h int) time.Time { return instante(d, h*60) }
	filas := []repository.FilaDia{
		// Atrasadas de ayer: una entrega sin confirmar y una devolución en hospital.
		{Folio: "A", Estado: model.EstadoEnEntrega, Fecha: ayer, Entrega: en(ayer, 9), Devolucion: en(ayer, 14), TotEntrega: 3, RevEntrega: 1},
		{Folio: "B", Estado: model.EstadoEnHospital, Fecha: ayer, Entrega: en(ayer, 8), Devolucion: en(ayer, 12), Equipos: 1, Insumos: 1},
		// De hoy: su entrega y su devolución.
		{Folio: "C", Estado: model.EstadoProgramada, Fecha: hoy, Entrega: en(hoy, 7), Devolucion: en(hoy, 10), Equipos: 2, Insumos: 1, Personal: 1},
	}
	got := MovimientosDia(filas, hoy)
	type r struct {
		folio, tipo, hora, sit string
		atrasada               bool
		total                  int
	}
	want := []r{
		{"A", model.EtapaEntrega, "09:00", model.SituacionEnCurso, true, 3},
		{"B", model.EtapaDevolucion, "12:00", model.SituacionPendiente, true, 2},
		{"C", model.EtapaEntrega, "07:00", model.SituacionPendiente, false, 4},
		{"C", model.EtapaDevolucion, "10:00", model.SituacionPendiente, false, 3},
	}
	if len(got) != len(want) {
		t.Fatalf("%d movimientos, se esperaban %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Folio != w.folio || g.Tipo != w.tipo || g.Hora != w.hora || g.Situacion != w.sit || g.Atrasada != w.atrasada || g.Total != w.total {
			t.Errorf("%d: %+v, se esperaba %+v", i, g, w)
		}
	}
}

func TestRetornadosValidos(t *testing.T) {
	for _, c := range []struct {
		r, llevados int
		ok          bool
	}{{0, 3, true}, {3, 3, true}, {4, 3, false}, {-1, 3, false}} {
		if RetornadosValidos(c.r, c.llevados) != c.ok {
			t.Errorf("%d de %d: se esperaba %v", c.r, c.llevados, c.ok)
		}
	}
}

func TestFaltantesStock(t *testing.T) {
	a, b := model.NuevoID(), model.NuevoID()
	llevados := []repository.Llevado{{InsumoID: a, Descripcion: "Gasa", Llevados: 3}, {InsumoID: b, Descripcion: "Sonda", Llevados: 2}}
	got := FaltantesStock(llevados, map[model.ID]int{a: 3, b: 1})
	if len(got) != 1 || got[0].Field != "insumos.1" || got[0].Message != "Stock insuficiente de Sonda: hay 1, se llevan 2" {
		t.Errorf("%+v", got)
	}
}

func TestCotizacionFinal(t *testing.T) {
	eq, gasa, sonda := model.NuevoID(), model.NuevoID(), model.NuevoID()
	inicial := []repository.ConceptoFila{
		{Tipo: "EQUIPO", EquipoID: eq, Unidad: "HORA", Cantidad: 5, PrecioUnitario: 80000, Importe: 400000},
		{Tipo: "INSUMO", InsumoID: gasa, Unidad: "PIEZA", Cantidad: 3, PrecioUnitario: 12550, Importe: 37650},
		{Tipo: "INSUMO", InsumoID: sonda, Unidad: "PIEZA", Cantidad: 2, PrecioUnitario: 1000, Importe: 2000},
	}
	got := CotizacionFinal(inicial, map[model.ID]int{gasa: 1, sonda: 2})
	if len(got) != 3 {
		t.Fatalf("%d renglones", len(got))
	}
	if got[0] != inicial[0] {
		t.Errorf("el equipo cambió: %+v", got[0])
	}
	if got[1].Cantidad != 2 || got[1].Importe != 25100 || got[1].PrecioUnitario != 12550 {
		t.Errorf("gasa: %+v", got[1])
	}
	if got[2].Cantidad != 0 || got[2].Importe != 0 {
		t.Errorf("sonda sin consumo: %+v", got[2])
	}
	if inicial[1].Cantidad != 3 {
		t.Error("modificó la cotización inicial")
	}
}

func TestNormalizarCodigo(t *testing.T) {
	casos := map[string]string{" eq-001-01 \n": "EQ-001-01", "ins-0001": "INS-0001", "  ": ""}
	for in, want := range casos {
		if got := NormalizarCodigo(in); got != want {
			t.Errorf("%q: %q, se esperaba %q", in, got, want)
		}
	}
}

func TestErrCodigoAjeno(t *testing.T) {
	if got := (ErrCodigoAjeno{"X1", model.EtapaEntrega}).Error(); got != "El código X1 no pertenece a esta entrega" {
		t.Errorf("entrega: %q", got)
	}
	if got := (ErrCodigoAjeno{"X1", model.EtapaDevolucion}).Error(); got != "El código X1 no pertenece a esta devolución" {
		t.Errorf("devolución: %q", got)
	}
}
