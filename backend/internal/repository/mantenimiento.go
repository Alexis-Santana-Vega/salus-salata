package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"salus/backend/internal/model"
)

// Mantenimientos lee y escribe el historial de mantenimiento y el servicio
// de las unidades (docs/09 §12).
type Mantenimientos struct{ db DBTX }

func NewMantenimientos(db DBTX) *Mantenimientos { return &Mantenimientos{db: db} }

// UnidadInfo: una unidad activa con lo que hace falta para su ciclo, su
// purga y su servicio.
type UnidadInfo struct {
	UnidadID, EquipoID       model.ID
	Clave, NumSerie          string
	EquipoNombre             string
	FechaAlta                time.Time
	UsosPrevios, Usos        int  // usos = previos + cirugías cerradas
	UltimoCiclo, UltimaPurga *int // uso n.º del último preventivo/correctivo y de la última purga
	Servicio                 string
	ServicioDesde            *time.Time
	Regreso                  *time.Time // DATE
	Motivo                   *string
	CicloMax                 int
	RequierePurga            bool
	PurgaCada                *int
}

// selectUnidadInfo: usos y últimos mantenimientos con subconsultas en la
// misma consulta (sin N+1; MAX usa el índice UNIDAD_ID, TIPO, USO_NUMERO).
const selectUnidadInfo = `
SELECT U.ID, U.EQUIPO_ID, U.CLAVE, U.NUM_SERIE, E.NOMBRE, U.FECHA_ALTA, U.USOS_PREVIOS,
       U.USOS_PREVIOS + (SELECT COUNT(DISTINCT CE.CIRUGIA_ID) FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
                         WHERE CE.UNIDAD_ID = U.ID AND C.ESTADO = 'CERRADA'),
       (SELECT MAX(M.USO_NUMERO) FROM MANTENIMIENTO M WHERE M.UNIDAD_ID = U.ID AND M.TIPO IN ('PREVENTIVO', 'CORRECTIVO')),
       (SELECT MAX(M.USO_NUMERO) FROM MANTENIMIENTO M WHERE M.UNIDAD_ID = U.ID AND M.TIPO = 'PURGA'),
       U.SERVICIO, U.SERVICIO_DESDE, U.REGRESO_ESTIMADO, U.SERVICIO_MOTIVO,
       E.CICLO_MAX, E.REQUIERE_PURGA, E.PURGA_CADA
FROM EQUIPO_UNIDAD U JOIN EQUIPO E ON E.ID = U.EQUIPO_ID
WHERE U.ACTIVO = TRUE AND E.ACTIVO = TRUE`

func entero(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func scanUnidadInfo(s interface{ Scan(...any) error }) (UnidadInfo, error) {
	var u UnidadInfo
	var serie, motivo sql.NullString
	var ciclo, purga, cada sql.NullInt64
	var desde, regreso sql.NullTime
	err := s.Scan(&u.UnidadID, &u.EquipoID, &u.Clave, &serie, &u.EquipoNombre, &u.FechaAlta, &u.UsosPrevios, &u.Usos,
		&ciclo, &purga, &u.Servicio, &desde, &regreso, &motivo, &u.CicloMax, &u.RequierePurga, &cada)
	if err != nil {
		return u, err
	}
	u.NumSerie = serie.String
	u.UltimoCiclo, u.UltimaPurga, u.PurgaCada = entero(ciclo), entero(purga), entero(cada)
	if desde.Valid {
		t := desde.Time.UTC()
		u.ServicioDesde = &t
	}
	if regreso.Valid {
		t := regreso.Time
		u.Regreso = &t
	}
	if motivo.Valid {
		m := motivo.String
		u.Motivo = &m
	}
	return u, nil
}

// Unidades: por modelo, sus unidades activas por clave (todos los modelos
// activos si equipos es nil). Una consulta.
func (r *Mantenimientos) Unidades(ctx context.Context, equipos []model.ID) (map[model.ID][]UnidadInfo, error) {
	out := map[model.ID][]UnidadInfo{}
	q, args := selectUnidadInfo, []any{}
	if equipos != nil {
		if len(equipos) == 0 {
			return out, nil
		}
		var in string
		in, args = marcas(equipos)
		q += ` AND U.EQUIPO_ID IN (` + in + `)`
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY U.CLAVE`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		u, err := scanUnidadInfo(rows)
		if err != nil {
			return nil, err
		}
		out[u.EquipoID] = append(out[u.EquipoID], u)
	}
	return out, rows.Err()
}

// Unidad devuelve una unidad activa (de un modelo activo).
func (r *Mantenimientos) Unidad(ctx context.Context, id model.ID) (*UnidadInfo, error) {
	u, err := scanUnidadInfo(r.db.QueryRowContext(ctx, selectUnidadInfo+` AND U.ID = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// EquipoDeUnidad devuelve el modelo de una unidad activa (para bloquearlo).
func (r *Mantenimientos) EquipoDeUnidad(ctx context.Context, id model.ID) (model.ID, error) {
	var eq model.ID
	err := r.db.QueryRowContext(ctx, `
		SELECT U.EQUIPO_ID FROM EQUIPO_UNIDAD U JOIN EQUIPO E ON E.ID = U.EQUIPO_ID
		WHERE U.ID = ? AND U.ACTIVO = TRUE AND E.ACTIVO = TRUE`, id).Scan(&eq)
	if errors.Is(err, sql.ErrNoRows) {
		return eq, ErrNoEncontrado
	}
	return eq, err
}

// FijarServicio cambia el servicio de la unidad (ACTIVA limpia desde,
// regreso y motivo).
func (r *Mantenimientos) FijarServicio(ctx context.Context, id model.ID, servicio string, desde, regreso *time.Time, motivo *string, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE EQUIPO_UNIDAD SET SERVICIO = ?, SERVICIO_DESDE = ?, REGRESO_ESTIMADO = ?, SERVICIO_MOTIVO = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`, servicio, nulable(desde), nulable(regreso), nulable(motivo), ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// CirugiaEnUso devuelve el folio de la cirugía en entrega o en hospital que
// tiene la unidad ("" si no hay).
func (r *Mantenimientos) CirugiaEnUso(ctx context.Context, unidad model.ID) (string, error) {
	var folio string
	err := r.db.QueryRowContext(ctx, `
		SELECT FIRST 1 C.FOLIO FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		WHERE CE.UNIDAD_ID = ? AND C.ESTADO IN ('EN_ENTREGA', 'EN_HOSPITAL') ORDER BY C.ENTREGA`, unidad).Scan(&folio)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return folio, err
}

// Reserva: una cirugía PROGRAMADA que tiene la unidad.
type Reserva struct {
	CirugiaID           model.ID
	Folio               string
	Entrega, Devolucion time.Time
}

// ReservasProgramadas: cirugías PROGRAMADA con la unidad cuya entrega es
// anterior a hasta (todas si hasta es nil), por entrega.
func (r *Mantenimientos) ReservasProgramadas(ctx context.Context, unidad model.ID, hasta *time.Time) ([]Reserva, error) {
	q, args := `
		SELECT C.ID, C.FOLIO, C.ENTREGA, C.DEVOLUCION FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		WHERE CE.UNIDAD_ID = ? AND C.ESTADO = 'PROGRAMADA'`, []any{unidad}
	if hasta != nil {
		q += ` AND C.ENTREGA < ?`
		args = append(args, *hasta)
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY C.ENTREGA, C.FOLIO`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Reserva{}
	for rows.Next() {
		var x Reserva
		if err := rows.Scan(&x.CirugiaID, &x.Folio, &x.Entrega, &x.Devolucion); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// CambiarUnidad pasa el renglón de la cirugía de una unidad a otra.
func (r *Mantenimientos) CambiarUnidad(ctx context.Context, cirugia, de, a model.ID) error {
	res, err := r.db.ExecContext(ctx, `UPDATE CIRUGIA_EQUIPO SET UNIDAD_ID = ? WHERE CIRUGIA_ID = ? AND UNIDAD_ID = ?`, a, cirugia, de)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Crear guarda un registro de mantenimiento.
func (r *Mantenimientos) Crear(ctx context.Context, unidad model.ID, m model.Mantenimiento, fecha time.Time, creadoPor model.ID) error {
	var costo any
	if m.Costo != nil {
		costo = precioSQL(*m.Costo)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO MANTENIMIENTO (ID, UNIDAD_ID, TIPO, FECHA, USO_NUMERO, RESPONSABLE, COSTO, NOTAS, CREADO_POR, CREADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, unidad, m.Tipo, fecha, m.UsoNumero, m.Responsable, costo, nulable(m.Notas), creadoPor, m.CreadoEn)
	return err
}

const selectMantenimiento = `
SELECT M.ID, M.TIPO, M.FECHA, M.USO_NUMERO, M.RESPONSABLE, M.COSTO, M.NOTAS, US.NOMBRE, M.CREADO_EN
FROM MANTENIMIENTO M JOIN USUARIO US ON US.ID = M.CREADO_POR`

func scanMantenimiento(s interface{ Scan(...any) error }) (model.Mantenimiento, error) {
	var m model.Mantenimiento
	var fecha time.Time
	var costo, notas sql.NullString
	if err := s.Scan(&m.ID, &m.Tipo, &fecha, &m.UsoNumero, &m.Responsable, &costo, &notas, &m.CreadoPor, &m.CreadoEn); err != nil {
		return m, err
	}
	m.Fecha = fechaTexto(fecha)
	if costo.Valid {
		c, _ := strconv.ParseFloat(costo.String, 64)
		m.Costo = &c
	}
	if notas.Valid {
		n := notas.String
		m.Notas = &n
	}
	return m, nil
}

// PorID devuelve un registro de mantenimiento.
func (r *Mantenimientos) PorID(ctx context.Context, id model.ID) (*model.Mantenimiento, error) {
	m, err := scanMantenimiento(r.db.QueryRowContext(ctx, selectMantenimiento+` WHERE M.ID = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Historial: los mantenimientos de la unidad, el más reciente primero.
func (r *Mantenimientos) Historial(ctx context.Context, unidad model.ID) ([]model.Mantenimiento, error) {
	rows, err := r.db.QueryContext(ctx, selectMantenimiento+` WHERE M.UNIDAD_ID = ? ORDER BY M.FECHA DESC, M.CREADO_EN DESC`, unidad)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Mantenimiento{}
	for rows.Next() {
		m, err := scanMantenimiento(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Ultimos: por unidad activa del modelo, su mantenimiento más reciente. Una consulta.
func (r *Mantenimientos) Ultimos(ctx context.Context, equipo model.ID) (map[model.ID]model.UltimoMantenimiento, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT M.UNIDAD_ID, M.TIPO, M.FECHA, M.USO_NUMERO FROM MANTENIMIENTO M JOIN EQUIPO_UNIDAD U ON U.ID = M.UNIDAD_ID
		WHERE U.EQUIPO_ID = ? AND U.ACTIVO = TRUE ORDER BY M.UNIDAD_ID, M.FECHA DESC, M.CREADO_EN DESC`, equipo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.ID]model.UltimoMantenimiento{}
	for rows.Next() {
		var u model.ID
		var x model.UltimoMantenimiento
		var fecha time.Time
		if err := rows.Scan(&u, &x.Tipo, &fecha, &x.UsoNumero); err != nil {
			return nil, err
		}
		if _, ok := out[u]; !ok {
			x.Fecha = fechaTexto(fecha)
			out[u] = x
		}
	}
	return out, rows.Err()
}

// UsosDeUnidad: cirugías no canceladas en que estuvo la unidad, la más reciente primero.
func (r *Mantenimientos) UsosDeUnidad(ctx context.Context, unidad model.ID) ([]model.UsoCirugia, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, C.ENTREGA, C.DEVOLUCION, H.NOMBRE, D.NOMBRE
		FROM CIRUGIA C
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		JOIN DOCTOR D ON D.ID = C.DOCTOR_ID
		WHERE C.ESTADO <> 'CANCELADA'
		  AND EXISTS (SELECT 1 FROM CIRUGIA_EQUIPO CE WHERE CE.CIRUGIA_ID = C.ID AND CE.UNIDAD_ID = ?)
		ORDER BY C.ENTREGA DESC, C.FOLIO DESC`, unidad)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.UsoCirugia{}
	for rows.Next() {
		var x model.UsoCirugia
		var fecha, entrega, devolucion time.Time
		if err := rows.Scan(&x.CirugiaID, &x.Folio, &x.Estado, &fecha, &entrega, &devolucion, &x.Hospital, &x.Doctor); err != nil {
			return nil, err
		}
		x.Fecha, x.Entrega, x.Devolucion = fechaTexto(fecha), horaTexto(entrega), horaTexto(devolucion)
		x.Horas = int(devolucion.Sub(entrega).Minutes()) / 60
		out = append(out, x)
	}
	return out, rows.Err()
}

// nulable manda NULL por un apuntador nulo y el valor si no.
func nulable[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
