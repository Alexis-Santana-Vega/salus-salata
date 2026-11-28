package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// --- Reglas puras (docs/09 §12) ---

// CicloUsos: usos totales menos el uso n.º del último preventivo o
// correctivo (o los totales si no hay). Nunca negativo.
func CicloUsos(usos int, ultimo *int) int {
	if ultimo == nil {
		return usos
	}
	return max(usos-*ultimo, 0)
}

// Semaforo por porcentaje del ciclo máximo: hasta 40 % verde, hasta 80 %
// amarillo, arriba rojo (con 50: 0–20, 21–40, ≥ 41). En enteros.
func Semaforo(ciclo, maximo int) string {
	switch {
	case maximo <= 0 || ciclo*100 > 80*maximo:
		return model.SemaforoRojo
	case ciclo*100 > 40*maximo:
		return model.SemaforoAmarillo
	}
	return model.SemaforoVerde
}

// PurgaDesde: usos desde la última purga (o los totales). Pendiente cuando
// llega a "purga cada".
func PurgaDesde(usos int, ultima *int, cada int) (desde int, pendiente bool) {
	desde = usos
	if ultima != nil {
		desde = max(usos-*ultima, 0)
	}
	return desde, cada > 0 && desde >= cada
}

// Salud: semáforo, ciclo y purga de una unidad.
func Salud(u repository.UnidadInfo) model.SaludUnidad {
	ciclo := CicloUsos(u.Usos, u.UltimoCiclo)
	s := model.SaludUnidad{Semaforo: Semaforo(ciclo, u.CicloMax), CicloUsos: ciclo, CicloMax: u.CicloMax}
	if u.RequierePurga && u.PurgaCada != nil {
		_, s.PurgaPendiente = PurgaDesde(u.Usos, u.UltimaPurga, *u.PurgaCada)
	}
	return s
}

// Alerta: la unidad está en rojo o le toca purga (se asigna al final).
func Alerta(s model.SaludUnidad) bool { return s.Semaforo == model.SemaforoRojo || s.PurgaPendiente }

// fechaDe lee el día de un DATE (sin cambiar de zona).
func fechaDe(t time.Time) (int, time.Month, int) { return t.Date() }

// FinMantenimiento: instante (UTC) desde el que una unidad en mantenimiento
// vuelve a estar disponible: el fin del día (México) de su regreso estimado,
// o de hoy si ese día ya pasó.
func FinMantenimiento(regreso *time.Time, ahora time.Time) time.Time {
	y, m, d := ahora.In(model.ZonaNegocio).Date()
	hoy := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	dia := hoy
	if regreso != nil {
		ry, rm, rd := fechaDe(*regreso)
		if r := time.Date(ry, rm, rd, 0, 0, 0, 0, time.UTC); r.After(hoy) {
			dia = r
		}
	}
	return time.Date(dia.Year(), dia.Month(), dia.Day()+1, 0, 0, 0, 0, model.ZonaNegocio).UTC()
}

// DisponiblePorServicio: FUERA nunca; MANTENIMIENTO solo en ventanas cuya
// entrega es desde el fin de su regreso estimado; ACTIVA siempre.
func DisponiblePorServicio(servicio string, regreso *time.Time, entrega, ahora time.Time) bool {
	switch servicio {
	case model.ServicioFuera:
		return false
	case model.ServicioMantenimiento:
		return !entrega.Before(FinMantenimiento(regreso, ahora))
	}
	return true
}

var mesesCortos = [...]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}

// MotivoServicio: por qué la unidad no está disponible ("" si está activa).
func MotivoServicio(servicio string, regreso *time.Time) string {
	switch servicio {
	case model.ServicioFuera:
		return "Fuera de servicio"
	case model.ServicioMantenimiento:
		if regreso == nil {
			return "En mantenimiento"
		}
		_, m, d := fechaDe(*regreso)
		return fmt.Sprintf("En mantenimiento hasta %d %s", d, mesesCortos[m-1])
	}
	return ""
}

// prevUnidad: la unidad con su salud, como se muestra al asignar.
func prevUnidad(u repository.UnidadInfo) model.PrevUnidad {
	return model.PrevUnidad{UnidadID: u.UnidadID, Clave: u.Clave, SaludUnidad: Salud(u)}
}

// avisosAsignadas: "EQ-001-03: ciclo en rojo · 45/50", "EQ-004-01: purga pendiente".
func avisosAsignadas(us []model.PrevUnidad) []string {
	out := []string{}
	for _, u := range us {
		if u.Semaforo == model.SemaforoRojo {
			out = append(out, fmt.Sprintf("%s: ciclo en rojo · %d/%d", u.Clave, u.CicloUsos, u.CicloMax))
		}
		if u.PurgaPendiente {
			out = append(out, u.Clave+": purga pendiente")
		}
	}
	return out
}

// --- Operaciones ---

type Mantenimiento struct{ db *sql.DB }

func NewMantenimiento(db *sql.DB) *Mantenimiento { return &Mantenimiento{db: db} }

// DatosMantenimiento es lo que se captura al registrar un mantenimiento.
type DatosMantenimiento struct {
	Tipo        string
	Fecha       time.Time // día (medianoche UTC)
	Responsable string
	Costo       *float64
	Notas       string
}

// Ficha arma la ficha del modelo: datos, resumen por estado y unidades con
// ciclo, purga, servicio, estado del tablero y último mantenimiento.
// Un número fijo de consultas (sin N+1).
func (s *Mantenimiento) Ficha(ctx context.Context, equipo model.ID) (*model.FichaEquipo, error) {
	ahora := time.Now().UTC()
	e, err := repository.NewEquipos(s.db).PorID(ctx, equipo, model.Hoy())
	if err != nil {
		return nil, err
	}
	mant := repository.NewMantenimientos(s.db)
	unidades, err := mant.Unidades(ctx, []model.ID{equipo})
	if err != nil {
		return nil, err
	}
	usos, err := repository.NewDisponibilidad(s.db).UsosUnidades(ctx, ahora, equipo)
	if err != nil {
		return nil, err
	}
	ultimos, err := mant.Ultimos(ctx, equipo)
	if err != nil {
		return nil, err
	}
	f := &model.FichaEquipo{
		Equipo: model.FichaModelo{ID: e.ID, Clave: e.Clave, Nombre: e.Nombre, MarcaModelo: e.MarcaModelo, CostoHora: e.CostoHora,
			CicloMax: e.CicloMax, RequierePurga: e.RequierePurga, PurgaCada: e.PurgaCada, Notas: e.Notas, NumUnidades: e.NumUnidades, Proveedor: e.Proveedor},
		Unidades: []model.FichaUnidad{},
	}
	for _, u := range unidades[equipo] {
		fu := fichaUnidad(u, usos[u.UnidadID], ahora)
		if x, ok := ultimos[u.UnidadID]; ok {
			fu.UltimoMantenimiento = &x
		}
		switch fu.Estado {
		case model.UnidadEnTransito, model.UnidadEnHospital:
			f.Resumen.EnUso++
		case model.UnidadMantenimiento:
			f.Resumen.Mantenimiento++
		case model.UnidadFuera:
			f.Resumen.Fuera++
		default:
			f.Resumen.Disponibles++
		}
		f.Unidades = append(f.Unidades, fu)
	}
	return f, nil
}

// fichaUnidad junta ciclo, purga, servicio y estado de una unidad.
func fichaUnidad(u repository.UnidadInfo, usos []repository.UsoUnidad, ahora time.Time) model.FichaUnidad {
	t := EstadoUnidad(usos, Servicio{Estado: u.Servicio, Regreso: u.Regreso}, ahora)
	ciclo := CicloUsos(u.Usos, u.UltimoCiclo)
	fu := model.FichaUnidad{ID: u.UnidadID, Clave: u.Clave, NumSerie: u.NumSerie, FechaAlta: u.FechaAlta.Format("2006-01-02"),
		UsosPrevios: u.UsosPrevios, Usos: u.Usos,
		Ciclo:    model.CicloUnidad{Usos: ciclo, Max: u.CicloMax, Semaforo: Semaforo(ciclo, u.CicloMax)},
		Servicio: model.ServicioUnidad{Estado: u.Servicio, Desde: u.ServicioDesde, Motivo: u.Motivo},
		Estado:   t.Estado, Hospital: t.Hospital, CirugiaActual: t.CirugiaActual, LibreDesde: t.LibreDesde, ProximaReserva: t.ProximaReserva}
	if u.Regreso != nil {
		r := u.Regreso.Format("2006-01-02")
		fu.Servicio.RegresoEstimado = &r
	}
	if u.RequierePurga && u.PurgaCada != nil {
		desde, pendiente := PurgaDesde(u.Usos, u.UltimaPurga, *u.PurgaCada)
		fu.Purga = &model.PurgaUnidad{Cada: *u.PurgaCada, Desde: desde, Pendiente: pendiente}
	}
	return fu
}

// unidadFicha relee una unidad como sale en la ficha de su modelo.
func (s *Mantenimiento) unidadFicha(ctx context.Context, equipo, unidad model.ID) (model.FichaUnidad, error) {
	f, err := s.Ficha(ctx, equipo)
	if err != nil {
		return model.FichaUnidad{}, err
	}
	for _, u := range f.Unidades {
		if u.ID == unidad {
			return u, nil
		}
	}
	return model.FichaUnidad{}, repository.ErrNoEncontrado
}

// Usos: historial de cirugías (no canceladas) de una unidad activa.
func (s *Mantenimiento) Usos(ctx context.Context, unidad model.ID) ([]model.UsoCirugia, error) {
	repo := repository.NewMantenimientos(s.db)
	if _, err := repo.EquipoDeUnidad(ctx, unidad); err != nil {
		return nil, err
	}
	return repo.UsosDeUnidad(ctx, unidad)
}

// Historial: mantenimientos de una unidad activa, el más reciente primero.
func (s *Mantenimiento) Historial(ctx context.Context, unidad model.ID) ([]model.Mantenimiento, error) {
	repo := repository.NewMantenimientos(s.db)
	if _, err := repo.EquipoDeUnidad(ctx, unidad); err != nil {
		return nil, err
	}
	return repo.Historial(ctx, unidad)
}

// bloquearUnidad toma el candado del modelo de la unidad (el mismo que al
// programar) y la lee ya bloqueada.
func bloquearUnidad(ctx context.Context, tx *sql.Tx, unidad model.ID) (*repository.UnidadInfo, error) {
	mant := repository.NewMantenimientos(tx)
	eq, err := mant.EquipoDeUnidad(ctx, unidad)
	if err != nil {
		return nil, err
	}
	if err := repository.NewCirugias(tx).BloquearEquipos(ctx, []model.ID{eq}); err != nil {
		return nil, err
	}
	return mant.Unidad(ctx, unidad)
}

// Registrar guarda un mantenimiento con el uso n.º = usos totales. Un
// preventivo o correctivo de una unidad en mantenimiento la regresa a ACTIVA
// (misma transacción). La purga no cambia el servicio.
func (s *Mantenimiento) Registrar(ctx context.Context, unidad model.ID, d DatosMantenimiento, usuario model.ID) (*model.Mantenimiento, error) {
	if d.Fecha.After(model.Hoy()) {
		return nil, ErrCampo{"fecha", "La fecha no puede ser futura"}
	}
	ahora := time.Now().UTC()
	m := model.Mantenimiento{ID: model.NuevoID(), Tipo: d.Tipo, Responsable: limpiar(d.Responsable), Costo: d.Costo, CreadoEn: ahora}
	if n := limpiar(d.Notas); n != "" {
		m.Notas = &n
	}
	var out *model.Mantenimiento
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		u, err := bloquearUnidad(ctx, tx, unidad)
		if err != nil {
			return err
		}
		ay, am, ad := fechaDe(u.FechaAlta)
		if d.Fecha.Before(time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)) {
			return ErrCampo{"fecha", "La fecha no puede ser antes del alta de la unidad (" + u.FechaAlta.Format("2006-01-02") + ")"}
		}
		if d.Tipo == model.MantPurga && !u.RequierePurga {
			return ErrCampo{"tipo", "Este equipo no requiere purga"}
		}
		m.UsoNumero = u.Usos
		repo := repository.NewMantenimientos(tx)
		if err := repo.Crear(ctx, unidad, m, d.Fecha, usuario); err != nil {
			return err
		}
		if u.Servicio == model.ServicioMantenimiento && d.Tipo != model.MantPurga {
			if err := repo.FijarServicio(ctx, unidad, model.ServicioActiva, nil, nil, nil, ahora); err != nil {
				return err
			}
		}
		out, err = repo.PorID(ctx, m.ID)
		return err
	})
	return out, err
}

// EnviarMantenimiento: de ACTIVA a MANTENIMIENTO hasta el regreso estimado.
// Las reservas programadas que caen en el periodo pasan a otra unidad.
func (s *Mantenimiento) EnviarMantenimiento(ctx context.Context, unidad model.ID, regreso time.Time, motivo string) (*model.CambioServicio, error) {
	if regreso.Before(model.Hoy()) {
		return nil, ErrCampo{"regresoEstimado", "El regreso no puede ser antes de hoy"}
	}
	return s.cambiar(ctx, unidad, model.ServicioMantenimiento, &regreso, motivo)
}

// FueraDeServicio: de ACTIVA o MANTENIMIENTO a FUERA (indefinido). Todas sus
// reservas programadas pasan a otra unidad.
func (s *Mantenimiento) FueraDeServicio(ctx context.Context, unidad model.ID, motivo string) (*model.CambioServicio, error) {
	return s.cambiar(ctx, unidad, model.ServicioFuera, nil, motivo)
}

// RegresarServicio: de MANTENIMIENTO o FUERA a ACTIVA (sin registrar mantenimiento).
func (s *Mantenimiento) RegresarServicio(ctx context.Context, unidad model.ID) (*model.CambioServicio, error) {
	return s.cambiar(ctx, unidad, model.ServicioActiva, nil, "")
}

// cambiar aplica el cambio de servicio y reasigna reservas en UNA transacción.
func (s *Mantenimiento) cambiar(ctx context.Context, unidad model.ID, servicio string, regreso *time.Time, motivo string) (*model.CambioServicio, error) {
	ahora := time.Now().UTC()
	var equipo model.ID
	reasignadas := []string{}
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		u, err := bloquearUnidad(ctx, tx, unidad)
		if err != nil {
			return err
		}
		equipo = u.EquipoID
		if err := puedeCambiar(u.Servicio, servicio); err != nil {
			return err
		}
		repo := repository.NewMantenimientos(tx)
		if servicio == model.ServicioActiva {
			return repo.FijarServicio(ctx, unidad, servicio, nil, nil, nil, ahora)
		}
		folio, err := repo.CirugiaEnUso(ctx, unidad)
		if err != nil {
			return err
		}
		if folio != "" {
			return ErrEstado{"La unidad está en la cirugía " + folio + " (en entrega o en hospital): espera a que regrese"}
		}
		var m *string
		if t := limpiar(motivo); t != "" {
			m = &t
		}
		if err := repo.FijarServicio(ctx, unidad, servicio, &ahora, regreso, m, ahora); err != nil {
			return err
		}
		// Periodo: hasta el fin del regreso estimado; fuera de servicio, indefinido.
		var hasta *time.Time
		if servicio == model.ServicioMantenimiento {
			h := FinMantenimiento(regreso, ahora)
			hasta = &h
		}
		reasignadas, err = reasignar(ctx, tx, *u, hasta, ahora)
		return err
	})
	if err != nil {
		return nil, err
	}
	fu, err := s.unidadFicha(ctx, equipo, unidad)
	if err != nil {
		return nil, err
	}
	return &model.CambioServicio{Unidad: fu, Reasignadas: reasignadas}, nil
}

// puedeCambiar revisa el estado de origen de cada cambio de servicio.
func puedeCambiar(actual, nuevo string) error {
	switch {
	case nuevo == model.ServicioMantenimiento && actual != model.ServicioActiva:
		if actual == model.ServicioMantenimiento {
			return ErrEstado{"La unidad ya está en mantenimiento"}
		}
		return ErrEstado{"La unidad está fuera de servicio: primero regrésala a servicio"}
	case nuevo == model.ServicioFuera && actual == model.ServicioFuera:
		return ErrEstado{"La unidad ya está fuera de servicio"}
	case nuevo == model.ServicioActiva && actual == model.ServicioActiva:
		return ErrEstado{"La unidad ya está en servicio"}
	}
	return nil
}

// reasignar pasa cada cirugía PROGRAMADA de la unidad con entrega antes de
// hasta (todas si es nil) a otra unidad libre del mismo modelo: libre en su
// ventana, disponible por servicio y prefiriendo las que no están en rojo ni
// con purga pendiente. Va dentro de la transacción del cambio (el modelo ya
// está bloqueado y la unidad ya tiene su servicio nuevo). Si alguna no tiene
// unidad, ErrChoque con un detalle por folio.
func reasignar(ctx context.Context, tx *sql.Tx, u repository.UnidadInfo, hasta *time.Time, ahora time.Time) ([]string, error) {
	mant := repository.NewMantenimientos(tx)
	reservas, err := mant.ReservasProgramadas(ctx, u.UnidadID, hasta)
	if err != nil || len(reservas) == 0 {
		return []string{}, err
	}
	modelo, err := mant.Unidades(ctx, []model.ID{u.EquipoID})
	if err != nil {
		return nil, err
	}
	cir := repository.NewCirugias(tx)
	hechas := []string{}
	var choques []model.Choque
	for _, r := range reservas {
		// Ocupadas en su ventana, contando la propia cirugía y lo ya reasignado.
		ocupadas, err := cir.UnidadesOcupadas(ctx, []model.ID{u.EquipoID}, repository.Ventana{Entrega: r.Entrega, Devolucion: r.Devolucion})
		if err != nil {
			return nil, err
		}
		candidatas := []model.PrevUnidad{}
		for _, x := range modelo[u.EquipoID] {
			if x.UnidadID != u.UnidadID && DisponiblePorServicio(x.Servicio, x.Regreso, r.Entrega, ahora) {
				candidatas = append(candidatas, prevUnidad(x))
			}
		}
		asignadas, _ := asignar(candidatas, 1, ocupadas, nil)
		if len(asignadas) == 0 {
			choques = append(choques, model.Choque{Field: r.Folio, Message: r.Folio + ": no hay otra unidad libre de " + u.EquipoNombre + " en su horario"})
			continue
		}
		if err := mant.CambiarUnidad(ctx, r.CirugiaID, u.UnidadID, asignadas[0].UnidadID); err != nil {
			return nil, err
		}
		hechas = append(hechas, r.Folio)
	}
	if len(choques) > 0 {
		return nil, ErrChoque{choques}
	}
	return hechas, nil
}
