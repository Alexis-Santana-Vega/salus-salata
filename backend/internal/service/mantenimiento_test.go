package service

import (
	"reflect"
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

func ptr(n int) *int { return &n }

func TestSemaforo(t *testing.T) {
	// Con ciclo 50: 0–20 verde, 21–40 amarillo, ≥ 41 rojo (RF-52).
	casos := map[int]string{0: model.SemaforoVerde, 20: model.SemaforoVerde, 21: model.SemaforoAmarillo,
		40: model.SemaforoAmarillo, 41: model.SemaforoRojo, 50: model.SemaforoRojo, 90: model.SemaforoRojo}
	for ciclo, want := range casos {
		if got := Semaforo(ciclo, 50); got != want {
			t.Errorf("Semaforo(%d, 50) = %s, esperado %s", ciclo, got, want)
		}
	}
	// Proporcional a otro máximo: con 10, 4 verde, 5 amarillo, 8 amarillo, 9 rojo.
	for ciclo, want := range map[int]string{4: model.SemaforoVerde, 5: model.SemaforoAmarillo, 8: model.SemaforoAmarillo, 9: model.SemaforoRojo} {
		if got := Semaforo(ciclo, 10); got != want {
			t.Errorf("Semaforo(%d, 10) = %s, esperado %s", ciclo, got, want)
		}
	}
}

func TestCicloYPurga(t *testing.T) {
	if CicloUsos(41, nil) != 41 || CicloUsos(41, ptr(41)) != 0 || CicloUsos(45, ptr(41)) != 4 || CicloUsos(3, ptr(10)) != 0 {
		t.Error("ciclo de uso")
	}
	if d, p := PurgaDesde(5, nil, 5); d != 5 || !p {
		t.Errorf("sin purgas: %d %v", d, p)
	}
	if d, p := PurgaDesde(9, ptr(5), 5); d != 4 || p {
		t.Errorf("4 desde la última: %d %v", d, p)
	}
	if d, p := PurgaDesde(10, ptr(5), 5); d != 5 || !p {
		t.Errorf("llega a 5: %d %v", d, p)
	}
	u := repository.UnidadInfo{Usos: 46, UltimoCiclo: ptr(1), CicloMax: 50, RequierePurga: true, PurgaCada: ptr(5), UltimaPurga: ptr(41)}
	if s := Salud(u); s.Semaforo != model.SemaforoRojo || s.CicloUsos != 45 || s.CicloMax != 50 || !s.PurgaPendiente || !Alerta(s) {
		t.Errorf("salud: %+v", s)
	}
	u.RequierePurga, u.PurgaCada = false, nil
	if s := Salud(u); s.PurgaPendiente {
		t.Errorf("sin purga no hay pendiente: %+v", s)
	}
}

func TestDisponiblePorServicio(t *testing.T) {
	// 26 nov 2026 12:00 en México (18:00 UTC).
	ahora := time.Date(2026, 11, 26, 18, 0, 0, 0, time.UTC)
	regreso := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	fin := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC) // 1 dic 00:00 en México
	if got := FinMantenimiento(&regreso, ahora); !got.Equal(fin) {
		t.Errorf("fin del regreso = %v, esperado %v", got, fin)
	}
	// Regreso ya pasado: cuenta hasta el fin de hoy.
	pasado := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	if got := FinMantenimiento(&pasado, ahora); !got.Equal(time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC)) {
		t.Errorf("regreso vencido = %v", got)
	}
	m := model.ServicioMantenimiento
	if DisponiblePorServicio(m, &regreso, fin.Add(-time.Minute), ahora) || !DisponiblePorServicio(m, &regreso, fin, ahora) {
		t.Error("mantenimiento: no antes del fin del regreso, sí desde")
	}
	if DisponiblePorServicio(model.ServicioFuera, nil, fin.AddDate(1, 0, 0), ahora) {
		t.Error("fuera de servicio nunca está disponible")
	}
	if !DisponiblePorServicio(model.ServicioActiva, nil, ahora, ahora) {
		t.Error("activa siempre")
	}
	if got := MotivoServicio(m, &regreso); got != "En mantenimiento hasta 30 nov" {
		t.Errorf("motivo: %q", got)
	}
	if got := MotivoServicio(model.ServicioFuera, nil); got != "Fuera de servicio" {
		t.Errorf("motivo fuera: %q", got)
	}
}

func TestAsignarPrefiereSinAlerta(t *testing.T) {
	rojo := model.SaludUnidad{Semaforo: model.SemaforoRojo, CicloUsos: 45, CicloMax: 50}
	purga := model.SaludUnidad{Semaforo: model.SemaforoVerde, PurgaPendiente: true}
	verde := model.SaludUnidad{Semaforo: model.SemaforoVerde}
	u1, u2, u3 := model.NuevoID(), model.NuevoID(), model.NuevoID()
	us := []model.PrevUnidad{{UnidadID: u1, Clave: "EQ-001-01", SaludUnidad: rojo},
		{UnidadID: u2, Clave: "EQ-001-02", SaludUnidad: purga}, {UnidadID: u3, Clave: "EQ-001-03", SaludUnidad: verde}}
	claves := func(a []model.PrevUnidad) []string {
		out := []string{}
		for _, u := range a {
			out = append(out, u.Clave)
		}
		return out
	}
	// La verde antes que la roja y la de purga pendiente.
	if a, _ := asignar(us, 1, nil, nil); !reflect.DeepEqual(claves(a), []string{"EQ-001-03"}) {
		t.Errorf("prefiere la verde: %v", claves(a))
	}
	// Si no alcanza, toma también las de alerta (por clave) y avisa.
	a, _ := asignar(us, 2, nil, nil)
	if !reflect.DeepEqual(claves(a), []string{"EQ-001-01", "EQ-001-03"}) {
		t.Errorf("dos: %v", claves(a))
	}
	if got := avisosAsignadas(a); !reflect.DeepEqual(got, []string{"EQ-001-01: ciclo en rojo · 45/50"}) {
		t.Errorf("avisos: %v", got)
	}
	// La propia se conserva aunque esté en rojo.
	if a, _ := asignar(us, 1, nil, map[model.ID]bool{u1: true}); !reflect.DeepEqual(claves(a), []string{"EQ-001-01"}) {
		t.Errorf("conserva la propia: %v", claves(a))
	}
	if got := avisosAsignadas(us[1:2]); !reflect.DeepEqual(got, []string{"EQ-001-02: purga pendiente"}) {
		t.Errorf("aviso de purga: %v", got)
	}
}

func TestEstadoUnidadServicio(t *testing.T) {
	ahora := time.Date(2026, 11, 26, 18, 0, 0, 0, time.UTC)
	regreso := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	h := model.HospitalRef{ID: model.NuevoID(), Clave: "HGO-001", Nombre: "Hospital A"}
	enHospital := repository.UsoUnidad{CirugiaID: model.NuevoID(), Folio: "CIR-001-26", Estado: model.EstadoEnHospital,
		Entrega: ahora.Add(-time.Hour), Devolucion: ahora.Add(time.Hour), Hospital: h}
	prog := repository.UsoUnidad{CirugiaID: model.NuevoID(), Folio: "CIR-002-26", Estado: model.EstadoProgramada,
		Entrega: ahora.Add(24 * time.Hour), Devolucion: ahora.Add(26 * time.Hour), Hospital: h}
	mant := Servicio{Estado: model.ServicioMantenimiento, Regreso: &regreso}
	// Mantenimiento gana a Reservado y libera al fin del regreso.
	got := EstadoUnidad([]repository.UsoUnidad{prog}, mant, ahora)
	if got.Estado != model.UnidadMantenimiento || got.LibreDesde == nil || !got.LibreDesde.Equal(FinMantenimiento(&regreso, ahora)) {
		t.Errorf("mantenimiento: %+v", got)
	}
	// Fuera gana a mantenimiento y no tiene "libre a partir de".
	if got = EstadoUnidad(nil, Servicio{Estado: model.ServicioFuera}, ahora); got.Estado != model.UnidadFuera || got.LibreDesde != nil {
		t.Errorf("fuera: %+v", got)
	}
	// En hospital gana a todo.
	if got = EstadoUnidad([]repository.UsoUnidad{enHospital}, Servicio{Estado: model.ServicioFuera}, ahora); got.Estado != model.UnidadEnHospital {
		t.Errorf("en hospital: %+v", got)
	}
}
