package service

import (
	"testing"

	"salus/backend/internal/model"
)

func valor(s *string) string {
	if s == nil {
		return "<nulo>"
	}
	return *s
}

func TestDinero(t *testing.T) {
	casos := map[int64]string{0: "$0.00", 5: "$0.05", 80000: "$800.00", 1640000: "$16,400.00", 123456789: "$1,234,567.89", -2500: "-$25.00"}
	for c, esperado := range casos {
		if got := Dinero(c); got != esperado {
			t.Errorf("Dinero(%d) = %s, esperado %s", c, got, esperado)
		}
	}
}

func fichaBase() *model.Cirugia {
	u1, u2 := "EQ-001-01", "EQ-002-01"
	return &model.Cirugia{
		Fecha: "2026-12-01", Entrega: "08:00", Inicio: "09:00", Fin: "12:00", Devolucion: "13:00",
		Procedimiento:     model.CirugiaProcedimiento{Nombre: "Colecistectomía"},
		Hospital:          model.CirugiaHospital{Nombre: "Hospital Ángeles"},
		Doctor:            model.CirugiaDoctor{Nombre: "Dr. Aguayo"},
		Personal:          []model.CirugiaPersonal{{Nombre: "Rodrigo"}},
		Equipos:           []model.CirugiaEquipo{{Nombre: "Torre", UnidadClave: &u2}, {Nombre: "Láser", UnidadClave: &u1}},
		Insumos:           []model.CirugiaInsumo{{Descripcion: "Gasas", Piezas: 10}},
		CotizacionInicial: model.Cotizacion{Total: 16400},
	}
}

func TestCambiosReprogramacion(t *testing.T) {
	antes := fichaBase()

	// Sin cambios: nada que registrar como antes → después.
	if cs := CambiosReprogramacion(antes, fichaBase()); len(cs) != 0 {
		t.Fatalf("sin cambios dio %v", cs)
	}

	despues := fichaBase()
	despues.Fecha = "2026-12-03"
	despues.Entrega, despues.Devolucion = "07:00", "14:00"
	despues.Hospital.Nombre = "Hospital San José"
	u3 := "EQ-001-02"
	despues.Equipos = append(despues.Equipos, model.CirugiaEquipo{Nombre: "Láser", UnidadClave: &u3})
	despues.Insumos[0].Piezas = 12
	despues.CotizacionInicial.Total = 24900.5

	cs := CambiosReprogramacion(antes, despues)
	esperado := []struct{ campo, antes, despues string }{
		{"fecha", "1 dic 2026", "3 dic 2026"},
		{"ventana", "8:00 – 13:00", "7:00 – 14:00"},
		{"hospital", "Hospital Ángeles", "Hospital San José"},
		{"equipo", "Láser, Torre", "Láser ×2, Torre"},
		{"unidades", "EQ-001-01, EQ-002-01", "EQ-001-01, EQ-001-02, EQ-002-01"},
		{"insumos", "Gasas ×10", "Gasas ×12"},
		{"cotizacion", "$16,400.00", "$24,900.50"},
	}
	if len(cs) != len(esperado) {
		t.Fatalf("cambios = %d (%v), esperado %d", len(cs), cs, len(esperado))
	}
	for i, e := range esperado {
		c := cs[i]
		if c.Campo != e.campo || valor(c.Antes) != e.antes || valor(c.Despues) != e.despues {
			t.Errorf("cambio %d = %s: %s → %s, esperado %s: %s → %s", i, c.Campo, valor(c.Antes), valor(c.Despues), e.campo, e.antes, e.despues)
		}
	}

	// Quitar todo el personal: el después queda nulo.
	sin := fichaBase()
	sin.Personal = nil
	cs = CambiosReprogramacion(antes, sin)
	if len(cs) != 1 || cs[0].Campo != "personal" || valor(cs[0].Antes) != "Rodrigo" || cs[0].Despues != nil {
		t.Errorf("quitar personal = %v", cs)
	}
}

func TestCambioEstado(t *testing.T) {
	cs := CambioEstado(model.EstadoProgramada, model.EstadoEnEntrega)
	if len(cs) != 1 || cs[0].Campo != "estado" || valor(cs[0].Antes) != "Programada" || valor(cs[0].Despues) != "En entrega" {
		t.Errorf("CambioEstado = %v", cs)
	}
	cs = CambioEstado(model.EstadoProgramada, model.EstadoCancelada)
	if valor(cs[0].Despues) != "Cancelada" {
		t.Errorf("cancelación = %v", cs)
	}
}

func TestCambiosGasto(t *testing.T) {
	antes := &model.Gasto{Concepto: "Traslado", Categoria: model.Ref{Nombre: "Transporte"}, Monto: 800, Fecha: "2026-12-01"}
	despues := *antes
	despues.Monto, despues.Cobrable = 950, true
	cs := CambiosGasto(antes, &despues)
	if len(cs) != 2 || cs[0].Campo != "monto" || valor(cs[0].Antes) != "$800.00" || valor(cs[0].Despues) != "$950.00" ||
		cs[1].Campo != "cobrable" || valor(cs[1].Despues) != "Sí" {
		t.Errorf("CambiosGasto = %v", cs)
	}
	if got := textoGasto(&despues); got != "Traslado · $950.00 (cobrable)" {
		t.Errorf("textoGasto = %s", got)
	}
}
