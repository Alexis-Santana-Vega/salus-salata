package service

import (
	"testing"
	"time"

	"salus/backend/internal/model"
)

func TestEstadoMaterial(t *testing.T) {
	casos := map[string]string{
		model.EstadoProgramada: model.MaterialConfirmado,
		model.EstadoEnEntrega:  model.MaterialEnCamino,
		model.EstadoEnHospital: model.MaterialEntregado,
		model.EstadoDevuelta:   model.MaterialDevuelto,
		model.EstadoCerrada:    model.MaterialDevuelto,
		model.EstadoCancelada:  model.MaterialConfirmado,
	}
	for estado, esperado := range casos {
		if got := EstadoMaterial(estado); got != esperado {
			t.Errorf("%s: %s, se esperaba %s", estado, got, esperado)
		}
	}
}

func TestCotizacionDoctorSinPrecioUnitario(t *testing.T) {
	k := CotizacionDoctor(model.Cotizacion{Total: 650, Conceptos: []model.Concepto{
		{Descripcion: "Monitor", Unidad: "HORA", Cantidad: 3, PrecioUnitario: 200, Importe: 600},
		{Descripcion: "Gasa", Unidad: "PIEZA", Cantidad: 5, PrecioUnitario: 10, Importe: 50},
	}})
	if k.Total != 650 || len(k.Conceptos) != 2 || k.Conceptos[0] != (model.MiConcepto{Descripcion: "Monitor", Cantidad: 3, Unidad: "HORA", Importe: 600}) {
		t.Errorf("cotización inesperada: %+v", k)
	}
}

func TestPasosSeguimiento(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	t1, t2, t3 := t0.Add(time.Hour), t0.Add(2*time.Hour), t0.Add(5*time.Hour)
	ana, juan, luis := "Ana", "Juan Pérez", "Luis"
	c := &model.Cirugia{Estado: model.EstadoDevuelta, CreadoEn: t0, CreadoPor: "Sofía",
		RegistroEntrega: &model.RegistroEntrega{Momento: model.Momento{IniciadaEn: &t1, IniciadaPor: &ana,
			ConfirmadaEn: &t2, ConfirmadaPor: &ana}, Recibe: &juan},
		RegistroDevolucion: &model.RegistroDevolucion{Momento: model.Momento{IniciadaEn: &t3, IniciadaPor: &ana,
			ConfirmadaEn: &t3, ConfirmadaPor: &ana}, Entrega: &luis}}
	pasos := PasosSeguimiento(c)
	estados := []string{model.EstadoProgramada, model.EstadoEnEntrega, model.EstadoEnHospital, model.EstadoDevuelta, model.EstadoCerrada}
	hechos := []bool{true, true, true, true, false}
	if len(pasos) != 5 {
		t.Fatalf("se esperaban 5 pasos, hay %d", len(pasos))
	}
	for i, p := range pasos {
		if p.Estado != estados[i] || p.Hecho != hechos[i] {
			t.Errorf("paso %d: %+v", i, p)
		}
	}
	if *pasos[0].Por != "Sofía" || !pasos[0].En.Equal(t0) {
		t.Errorf("programada: %+v", pasos[0])
	}
	if pasos[2].Detalle == nil || *pasos[2].Detalle != "Recibió Juan Pérez" || !pasos[2].En.Equal(t2) {
		t.Errorf("en hospital: %+v", pasos[2])
	}
	if pasos[3].Detalle == nil || *pasos[3].Detalle != "Entregó Luis" {
		t.Errorf("devuelta: %+v", pasos[3])
	}
	if pasos[4].En != nil || pasos[4].Por != nil {
		t.Errorf("cerrada no ocurrió: %+v", pasos[4])
	}

	// Cancelada desde Programada: solo el primer paso.
	cancelada := &model.Cirugia{Estado: model.EstadoCancelada, CreadoEn: t0, CreadoPor: "Sofía"}
	for i, p := range PasosSeguimiento(cancelada) {
		if p.Hecho != (i == 0) {
			t.Errorf("cancelada, paso %d: %+v", i, p)
		}
	}
}
