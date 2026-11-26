package service

import (
	"context"
	"database/sql"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// VentanaReserva: una unidad con una cirugía programada que sale dentro de
// este plazo se muestra como Reservado (provisional, docs/09 §10).
const VentanaReserva = 7 * 24 * time.Hour

type Disponibilidad struct{ db *sql.DB }

func NewDisponibilidad(db *sql.DB) *Disponibilidad { return &Disponibilidad{db: db} }

// Rango es la ventana consultada (UTC) y la cirugía que no cuenta (la que se
// reprograma; cero = ninguna).
type Rango struct {
	Desde, Hasta time.Time
	Excluir      model.ID
}

func (r Rango) ventana() repository.Ventana {
	return repository.Ventana{Entrega: r.Desde, Devolucion: r.Hasta, Excluir: r.Excluir}
}

// Equipos: cada modelo activo con sus unidades libres y ocupadas en el rango.
func (s *Disponibilidad) Equipos(ctx context.Context, r Rango) ([]model.DispEquipo, error) {
	repo := repository.NewDisponibilidad(s.db)
	modelos, err := repo.Modelos(ctx)
	if err != nil {
		return nil, err
	}
	ocupacion, err := repo.OcupacionUnidades(ctx, r.ventana())
	if err != nil {
		return nil, err
	}
	out := make([]model.DispEquipo, 0, len(modelos))
	for _, m := range modelos {
		d := model.DispEquipo{EquipoID: m.ID, Clave: m.Clave, Nombre: m.Nombre, MarcaModelo: m.MarcaModelo,
			NumUnidades: len(m.Unidades), UnidadesLibres: []model.PrevUnidad{}, Ocupadas: []model.DispOcupada{}}
		for _, u := range m.Unidades {
			ocs := ocupacion[u.UnidadID]
			if len(ocs) == 0 {
				d.UnidadesLibres = append(d.UnidadesLibres, u)
				continue
			}
			for _, o := range ocs {
				d.Ocupadas = append(d.Ocupadas, model.DispOcupada{UnidadID: u.UnidadID, Clave: u.Clave, Folio: o.Folio, CirugiaID: o.CirugiaID})
			}
		}
		d.Libres = len(d.UnidadesLibres)
		out = append(out, d)
	}
	return out, nil
}

// Tecnicos: cada técnico activo, si está libre en el rango y dónde está si no.
func (s *Disponibilidad) Tecnicos(ctx context.Context, r Rango) ([]model.DispTecnico, error) {
	tecnicos, folios, err := repository.NewDisponibilidad(s.db).Tecnicos(ctx, r.ventana())
	if err != nil {
		return nil, err
	}
	for i := range tecnicos {
		f := folios[tecnicos[i].TecnicoID]
		if f == nil {
			f = []string{}
		}
		tecnicos[i].Folios, tecnicos[i].Libre = f, len(f) == 0
	}
	return tecnicos, nil
}

// Unidades arma el tablero: cada unidad activa con su estado; estado ("" =
// todos) y q filtran.
func (s *Disponibilidad) Unidades(ctx context.Context, estado, q string) ([]model.TableroUnidad, error) {
	ahora := time.Now().UTC()
	repo := repository.NewDisponibilidad(s.db)
	unidades, err := repo.UnidadesActivas(ctx, q)
	if err != nil {
		return nil, err
	}
	usos, err := repo.UsosUnidades(ctx, ahora)
	if err != nil {
		return nil, err
	}
	out := make([]model.TableroUnidad, 0, len(unidades))
	for _, u := range unidades {
		t := EstadoUnidad(usos[u.UnidadID], ahora)
		if estado != "" && t.Estado != estado {
			continue
		}
		t.UnidadID, t.Clave, t.EquipoID, t.EquipoClave, t.EquipoNombre = u.UnidadID, u.Clave, u.EquipoID, u.EquipoClave, u.EquipoNombre
		t.Posicion, t.NumUnidades = u.Posicion, u.NumUnidades
		out = append(out, t)
	}
	return out, nil
}

// EstadoUnidad deriva el estado de una unidad de sus cirugías (en entrega,
// en hospital o programadas con entrega futura, ordenadas por entrega):
//   - En tránsito / En hospital: la cirugía actual, su hospital y su devolución.
//   - Reservado: la próxima programada sale antes de ahora + VentanaReserva;
//     libre desde su devolución.
//   - Disponible: lo demás (libre desde ahora).
//
// La próxima reserva es la primera programada con entrega futura.
func EstadoUnidad(usos []repository.UsoUnidad, ahora time.Time) model.TableroUnidad {
	t := model.TableroUnidad{Estado: model.UnidadDisponible}
	var actual, proxima *repository.UsoUnidad
	for i := range usos {
		u := &usos[i]
		switch {
		case actual == nil && (u.Estado == model.EstadoEnEntrega || u.Estado == model.EstadoEnHospital):
			actual = u
		case proxima == nil && u.Estado == model.EstadoProgramada && !u.Entrega.Before(ahora):
			proxima = u
		}
	}
	if proxima != nil {
		t.ProximaReserva = &model.ProximaReserva{CirugiaID: proxima.CirugiaID, Folio: proxima.Folio,
			Entrega: proxima.Entrega.UTC(), Hospital: proxima.Hospital.Nombre}
	}
	switch {
	case actual != nil:
		t.Estado = model.UnidadEnTransito
		if actual.Estado == model.EstadoEnHospital {
			t.Estado = model.UnidadEnHospital
		}
		h := actual.Hospital
		dev := actual.Devolucion.UTC()
		t.Hospital, t.CirugiaActual, t.LibreDesde = &h, &model.CirugiaRef{CirugiaID: actual.CirugiaID, Folio: actual.Folio}, &dev
	case proxima != nil && proxima.Entrega.Before(ahora.Add(VentanaReserva)):
		t.Estado = model.UnidadReservado
		dev := proxima.Devolucion.UTC()
		t.LibreDesde = &dev
	}
	return t
}
