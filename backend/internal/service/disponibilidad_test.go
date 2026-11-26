package service

import (
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func TestEstadoUnidad(t *testing.T) {
	ahora := time.Date(2026, 11, 26, 18, 0, 0, 0, time.UTC)
	h := model.HospitalRef{ID: model.NuevoID(), Clave: "HGO-001", Nombre: "Hospital A"}
	uso := func(estado string, entregaEn time.Duration, folio string) repository.UsoUnidad {
		return repository.UsoUnidad{CirugiaID: model.NuevoID(), Folio: folio, Estado: estado,
			Entrega: ahora.Add(entregaEn), Devolucion: ahora.Add(entregaEn + 5*time.Hour), Hospital: h}
	}
	dia := 24 * time.Hour

	// Sin cirugías: disponible desde ahora, sin reserva.
	if got := EstadoUnidad(nil, Servicio{}, ahora); got.Estado != model.UnidadDisponible || got.LibreDesde != nil || got.ProximaReserva != nil || got.Hospital != nil {
		t.Errorf("sin usos: %+v", got)
	}
	// Programada dentro de 7 días: reservado, libre desde su devolución.
	p := uso(model.EstadoProgramada, 2*dia, "CIR-001-26")
	got := EstadoUnidad([]repository.UsoUnidad{p}, Servicio{}, ahora)
	if got.Estado != model.UnidadReservado || got.LibreDesde == nil || !got.LibreDesde.Equal(p.Devolucion) ||
		got.ProximaReserva == nil || got.ProximaReserva.Folio != "CIR-001-26" || got.ProximaReserva.Hospital != "Hospital A" || got.CirugiaActual != nil {
		t.Errorf("reservado: %+v", got)
	}
	// Programada a 8 días: disponible, pero con próxima reserva.
	got = EstadoUnidad([]repository.UsoUnidad{uso(model.EstadoProgramada, 8*dia, "CIR-002-26")}, Servicio{}, ahora)
	if got.Estado != model.UnidadDisponible || got.LibreDesde != nil || got.ProximaReserva == nil || got.ProximaReserva.Folio != "CIR-002-26" {
		t.Errorf("más allá de 7 días: %+v", got)
	}
	// En hospital con una programada después: en hospital, su hospital y su devolución.
	a := uso(model.EstadoEnHospital, -3*time.Hour, "CIR-003-26")
	got = EstadoUnidad([]repository.UsoUnidad{a, uso(model.EstadoProgramada, dia, "CIR-004-26")}, Servicio{}, ahora)
	if got.Estado != model.UnidadEnHospital || got.Hospital == nil || got.Hospital.Clave != "HGO-001" ||
		got.CirugiaActual == nil || got.CirugiaActual.Folio != "CIR-003-26" || !got.LibreDesde.Equal(a.Devolucion) ||
		got.ProximaReserva == nil || got.ProximaReserva.Folio != "CIR-004-26" {
		t.Errorf("en hospital: %+v", got)
	}
	// En entrega: en tránsito.
	if got = EstadoUnidad([]repository.UsoUnidad{uso(model.EstadoEnEntrega, -time.Hour, "CIR-005-26")}, Servicio{}, ahora); got.Estado != model.UnidadEnTransito {
		t.Errorf("en tránsito: %+v", got)
	}
	// Una programada cuya entrega ya pasó no reserva.
	if got = EstadoUnidad([]repository.UsoUnidad{uso(model.EstadoProgramada, -time.Hour, "CIR-006-26")}, Servicio{}, ahora); got.Estado != model.UnidadDisponible || got.ProximaReserva != nil {
		t.Errorf("programada vencida: %+v", got)
	}
}
