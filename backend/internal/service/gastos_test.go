package service

import (
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func TestEstadoStock(t *testing.T) {
	casos := []struct {
		stock, minimo int
		want          string
	}{
		{0, 0, model.StockSin}, {0, 5, model.StockSin}, {3, 5, model.StockBajo}, {5, 5, model.StockOK}, {9, 0, model.StockOK},
	}
	for _, c := range casos {
		if got := model.EstadoStock(c.stock, c.minimo); got != c.want {
			t.Errorf("stock %d, mínimo %d: %s, se esperaba %s", c.stock, c.minimo, got, c.want)
		}
	}
}

func TestAceptaGastos(t *testing.T) {
	for _, e := range []string{model.EstadoProgramada, model.EstadoEnEntrega} {
		if !AceptaGastos(e) {
			t.Errorf("%s debería aceptar gastos", e)
		}
	}
	for _, e := range []string{model.EstadoEnHospital, model.EstadoDevuelta, model.EstadoCerrada, model.EstadoCancelada} {
		if AceptaGastos(e) {
			t.Errorf("%s no debería aceptar gastos", e)
		}
	}
}

func TestConceptosGastoSoloCobrables(t *testing.T) {
	gs := []model.Gasto{{Concepto: "Traslado", Monto: 450.1, Cobrable: true}, {Concepto: "Comida", Monto: 200, Cobrable: false}}
	cs := repository.ConceptosGasto(gs)
	if len(cs) != 1 || cs[0].Tipo != model.ItemGasto || cs[0].Importe != 45010 || cs[0].Cantidad != 1 || cs[0].Unidad != model.UnidadServicio {
		t.Fatalf("conceptos: %+v", cs)
	}
}

func TestEconomico(t *testing.T) {
	// Estimada: cotización inicial (ya con el cobrable de 100) − gastos (100 + 50).
	c := &model.Cirugia{CotizacionInicial: model.Cotizacion{Total: 1100},
		Gastos: []model.Gasto{{Monto: 100, Cobrable: true}, {Monto: 50.25}}}
	e := Economico(c)
	if e.Tipo != model.GananciaEstimada || e.Cotizacion != 1100 || e.Gastos != 150.25 || e.Cobrables != 100 || e.Ganancia != 949.75 {
		t.Fatalf("estimada: %+v", e)
	}
	// Neta: con cotización final.
	c.CotizacionFinal = &model.Cotizacion{Total: 900}
	e = Economico(c)
	if e.Tipo != model.GananciaNeta || e.Cotizacion != 900 || e.Ganancia != 749.75 {
		t.Fatalf("neta: %+v", e)
	}
}

func TestResumenGastos(t *testing.T) {
	d := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	h := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	r := ResumenGastos(d, h, []repository.TotalCirugia{{Folio: "CIR-001-26", Total: 20000, Numero: 2}, {Folio: "CIR-002-26", Total: 10000, Numero: 1}})
	if r.Total != 300 || r.Numero != 3 || r.Desde != "2026-11-01" || r.Hasta != "2026-11-30" {
		t.Fatalf("resumen: %+v", r)
	}
	if r.PorCirugia[0].Porcentaje != 66.7 || r.PorCirugia[1].Porcentaje != 33.3 {
		t.Fatalf("porcentajes: %+v", r.PorCirugia)
	}
	if v := ResumenGastos(d, h, nil); v.Total != 0 || len(v.PorCirugia) != 0 {
		t.Fatalf("vacío: %+v", v)
	}
}

func TestInicioMes(t *testing.T) {
	// 1 de noviembre 00:00 en México (UTC-6) = 06:00 UTC.
	got := InicioMes(time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC))
	if want := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("%v, se esperaba %v", got, want)
	}
}

func TestLigados(t *testing.T) {
	if got := ligados(2, 1); got != "2 equipos y 1 insumo" {
		t.Errorf("%q", got)
	}
	if got := ligados(0, 3); got != "3 insumos" {
		t.Errorf("%q", got)
	}
}
