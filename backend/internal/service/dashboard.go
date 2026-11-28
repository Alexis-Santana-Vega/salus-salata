package service

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Límites del dashboard (docs/09 §13).
const (
	dashUnidadesCiclo = 5
	dashInsumos       = 8
	dashProximas      = 5
	// AgendaMaxDias: rango máximo de la agenda (seis semanas, la vista Mes).
	AgendaMaxDias = 42
)

type Tableros struct{ db *sql.DB }

func NewTableros(db *sql.DB) *Tableros { return &Tableros{db: db} }

// --- Reglas puras ---

// SemanaDe: lunes y domingo de la semana del día dado (fecha de negocio,
// medianoche UTC).
func SemanaDe(dia time.Time) (lunes, domingo time.Time) {
	atras := (int(dia.Weekday()) + 6) % 7 // lunes = 0 … domingo = 6
	lunes = time.Date(dia.Year(), dia.Month(), dia.Day()-atras, 0, 0, 0, 0, time.UTC)
	return lunes, lunes.AddDate(0, 0, 6)
}

// RangoAgendaValido: desde ≤ hasta y a lo más AgendaMaxDias días (incluidos).
func RangoAgendaValido(desde, hasta time.Time) (ordenado, dentro bool) {
	if hasta.Before(desde) {
		return false, true
	}
	dias := int(hasta.Sub(desde).Hours()/24) + 1
	return true, dias <= AgendaMaxDias
}

// OrdenarPorCiclo: mayor % del ciclo máximo primero (ciclo / máx., sin
// decimales: a·mb > b·ma), luego más usos y por clave. Un máximo ≤ 0 cuenta
// como lleno (igual que el semáforo).
func OrdenarPorCiclo(us []model.DashCicloUnidad) {
	slices.SortStableFunc(us, func(a, b model.DashCicloUnidad) int {
		pa, pb := pesoCiclo(a), pesoCiclo(b)
		if c := pb.cmp(pa); c != 0 {
			return c
		}
		if a.CicloUsos != b.CicloUsos {
			return b.CicloUsos - a.CicloUsos
		}
		return strings.Compare(a.Clave, b.Clave)
	})
}

type fraccion struct{ num, den int }

func pesoCiclo(u model.DashCicloUnidad) fraccion {
	if u.CicloMax <= 0 {
		return fraccion{1, 1}
	}
	return fraccion{u.CicloUsos, u.CicloMax}
}

func (a fraccion) cmp(b fraccion) int {
	x, y := a.num*b.den, b.num*a.den
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	}
	return 0
}

// --- Operaciones ---

// Dashboard arma el resumen de inicio con un número fijo de consultas.
func (s *Tableros) Dashboard(ctx context.Context) (*model.Dashboard, error) {
	ahora := time.Now().UTC()
	hoy := model.Hoy()
	lunes, domingo := SemanaDe(hoy)
	d := &model.Dashboard{
		Semana:           model.Semana{Desde: lunes.Format("2006-01-02"), Hasta: domingo.Format("2006-01-02")},
		PurgasPendientes: []model.DashPurga{},
	}

	if err := s.unidades(ctx, d, ahora); err != nil {
		return nil, err
	}

	// Cirugías de la semana por día.
	repo := repository.NewTableros(s.db)
	cs, err := repo.CirugiasEntre(ctx, lunes, domingo)
	if err != nil {
		return nil, err
	}
	d.CirugiasSemana = cirugiasPorDia(lunes, cs)

	d.Insumos.Total, d.Insumos.BajoMinimo, d.Insumos.Lista, err = repo.ResumenInsumos(ctx, dashInsumos)
	if err != nil {
		return nil, err
	}

	inicioHoy := time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, model.ZonaNegocio).UTC()
	if d.Proximas, err = repo.Proximas(ctx, inicioHoy, dashProximas); err != nil {
		return nil, err
	}
	return d, nil
}

// unidades: estado de cada unidad activa (como el tablero), ciclo y purgas.
func (s *Tableros) unidades(ctx context.Context, d *model.Dashboard, ahora time.Time) error {
	porModelo, err := repository.NewMantenimientos(s.db).Unidades(ctx, nil)
	if err != nil {
		return err
	}
	usos, err := repository.NewDisponibilidad(s.db).UsosUnidades(ctx, ahora, model.ID{})
	if err != nil {
		return err
	}
	d.Equipos.PorEstado = map[string]int{
		model.UnidadDisponible: 0, model.UnidadReservado: 0, model.UnidadEnTransito: 0,
		model.UnidadEnHospital: 0, model.UnidadMantenimiento: 0, model.UnidadFuera: 0,
	}
	ciclo := []model.DashCicloUnidad{}
	for _, us := range porModelo {
		for _, u := range us {
			t := EstadoUnidad(usos[u.UnidadID], Servicio{Estado: u.Servicio, Regreso: u.Regreso}, ahora)
			d.Equipos.PorEstado[t.Estado]++
			d.Equipos.Total++

			c := CicloUsos(u.Usos, u.UltimoCiclo)
			x := model.DashCicloUnidad{UnidadID: u.UnidadID, Clave: u.Clave, EquipoID: u.EquipoID, Equipo: u.EquipoNombre,
				CicloUsos: c, CicloMax: u.CicloMax, Semaforo: Semaforo(c, u.CicloMax)}
			if x.Semaforo != model.SemaforoVerde {
				d.Ciclo.Alerta++
			}
			if u.RequierePurga && u.PurgaCada != nil {
				desde, pendiente := PurgaDesde(u.Usos, u.UltimaPurga, *u.PurgaCada)
				x.Purga = &model.DashPurgaEstado{Desde: desde, Cada: *u.PurgaCada, Pendiente: pendiente}
				if pendiente {
					d.PurgasPendientes = append(d.PurgasPendientes, model.DashPurga{UnidadID: u.UnidadID, Clave: u.Clave,
						EquipoID: u.EquipoID, Equipo: u.EquipoNombre, Desde: desde, Cada: *u.PurgaCada})
				}
			}
			ciclo = append(ciclo, x)
		}
	}
	OrdenarPorCiclo(ciclo)
	d.Ciclo.Unidades = ciclo[:min(dashUnidadesCiclo, len(ciclo))]
	// El mapa por modelo no tiene orden: las purgas salen por clave.
	slices.SortFunc(d.PurgasPendientes, func(a, b model.DashPurga) int { return strings.Compare(a.Clave, b.Clave) })
	return nil
}

// cirugiasPorDia: los 7 días desde el lunes con su conteo y folios, y los
// hospitales distintos (por nombre).
func cirugiasPorDia(lunes time.Time, cs []repository.CirugiaDia) model.DashCirugias {
	out := model.DashCirugias{Total: len(cs), PorDia: make([]model.DashDia, 7), Hospitales: []string{}}
	for i := range out.PorDia {
		out.PorDia[i] = model.DashDia{Fecha: lunes.AddDate(0, 0, i).Format("2006-01-02"), Folios: []string{}}
	}
	vistos := map[string]bool{}
	for _, c := range cs {
		f := c.Fecha.Format("2006-01-02")
		for i := range out.PorDia {
			if out.PorDia[i].Fecha == f {
				out.PorDia[i].Total++
				out.PorDia[i].Folios = append(out.PorDia[i].Folios, c.Folio)
			}
		}
		if !vistos[c.Hospital] {
			vistos[c.Hospital] = true
			out.Hospitales = append(out.Hospitales, c.Hospital)
		}
	}
	slices.Sort(out.Hospitales)
	return out
}

// Agenda: cirugías no canceladas del rango (validado en el handler).
func (s *Tableros) Agenda(ctx context.Context, f repository.FiltroAgenda) ([]model.AgendaCirugia, error) {
	return repository.NewTableros(s.db).Agenda(ctx, f)
}
