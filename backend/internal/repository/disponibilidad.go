package repository

import (
	"context"
	"database/sql"
	"time"

	"salus/backend/internal/model"
)

// Disponibilidad lee la ocupación de unidades y técnicos. Cada método hace
// un número fijo de consultas (sin N+1).
type Disponibilidad struct{ db DBTX }

func NewDisponibilidad(db DBTX) *Disponibilidad { return &Disponibilidad{db: db} }

// ModeloDisp: un modelo activo con sus unidades activas por clave.
type ModeloDisp struct {
	ID                         model.ID
	Clave, Nombre, MarcaModelo string
	Unidades                   []UnidadInfo
}

// Modelos devuelve los modelos activos (por nombre) con sus unidades activas.
func (r *Disponibilidad) Modelos(ctx context.Context) ([]*ModeloDisp, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ID, CLAVE, NOMBRE, MARCA_MODELO FROM EQUIPO WHERE ACTIVO = TRUE ORDER BY NOMBRE, CLAVE`)
	if err != nil {
		return nil, err
	}
	out := []*ModeloDisp{}
	por := map[model.ID]*ModeloDisp{}
	for rows.Next() {
		m := &ModeloDisp{Unidades: []UnidadInfo{}}
		if err := rows.Scan(&m.ID, &m.Clave, &m.Nombre, &m.MarcaModelo); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, m)
		por[m.ID] = m
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	unidades, err := NewMantenimientos(r.db).Unidades(ctx, nil)
	if err != nil {
		return nil, err
	}
	for eq, us := range unidades {
		if m, ok := por[eq]; ok {
			m.Unidades = us
		}
	}
	return out, nil
}

// Ocupacion: una cirugía no cancelada que ocupa la unidad en la ventana.
type Ocupacion struct {
	CirugiaID model.ID
	Folio     string
}

// OcupacionUnidades: por unidad, las cirugías que la ocupan en la ventana
// (orden por entrega), sin contar v.Excluir.
func (r *Disponibilidad) OcupacionUnidades(ctx context.Context, v Ventana) (map[model.ID][]Ocupacion, error) {
	cond, args := v.traslape()
	rows, err := r.db.QueryContext(ctx, `
		SELECT CE.UNIDAD_ID, C.ID, C.FOLIO FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		WHERE CE.UNIDAD_ID IS NOT NULL`+cond+` ORDER BY C.ENTREGA, C.FOLIO`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.ID][]Ocupacion{}
	for rows.Next() {
		var u model.ID
		var o Ocupacion
		if err := rows.Scan(&u, &o.CirugiaID, &o.Folio); err != nil {
			return nil, err
		}
		out[u] = append(out[u], o)
	}
	return out, rows.Err()
}

// Tecnicos devuelve los técnicos activos por nombre y, aparte, los folios que
// ocupan a cada uno en la ventana.
func (r *Disponibilidad) Tecnicos(ctx context.Context, v Ventana) ([]model.DispTecnico, map[model.ID][]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT ID, NOMBRE, PUESTO FROM TECNICO WHERE ACTIVO = TRUE ORDER BY NOMBRE, ID`)
	if err != nil {
		return nil, nil, err
	}
	out := []model.DispTecnico{}
	for rows.Next() {
		var t model.DispTecnico
		if err := rows.Scan(&t.TecnicoID, &t.Nombre, &t.Puesto); err != nil {
			rows.Close()
			return nil, nil, err
		}
		out = append(out, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	cond, args := v.traslape()
	folios, err := (&Cirugias{db: r.db}).ocupados(ctx, `
		SELECT CP.TECNICO_ID, C.FOLIO FROM CIRUGIA_PERSONAL CP JOIN CIRUGIA C ON C.ID = CP.CIRUGIA_ID
		WHERE 1 = 1`+cond+` ORDER BY C.ENTREGA, C.FOLIO`, args)
	return out, folios, err
}

// UnidadTablero: una unidad activa con su lugar dentro del modelo.
type UnidadTablero struct {
	UnidadID, EquipoID               model.ID
	Clave, EquipoClave, EquipoNombre string
	Posicion, NumUnidades            int
	Servicio                         string
	Regreso                          *time.Time
}

// UnidadesActivas devuelve las unidades activas de modelos activos por clave;
// q filtra por clave de la unidad o nombre del modelo (sin acentos ni
// mayúsculas). Posición y total del modelo se cuentan sobre todas.
func (r *Disponibilidad) UnidadesActivas(ctx context.Context, q string) ([]UnidadTablero, error) {
	where, args := ``, []any{}
	if q != "" {
		where = ` AND (U.CLAVE CONTAINING ? OR E.NOMBRE CONTAINING ?)`
		args = append(args, q, q)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT U.ID, U.CLAVE, E.ID, E.CLAVE, E.NOMBRE,
		       (SELECT COUNT(*) FROM EQUIPO_UNIDAD X WHERE X.EQUIPO_ID = E.ID AND X.ACTIVO = TRUE AND X.CLAVE <= U.CLAVE),
		       (SELECT COUNT(*) FROM EQUIPO_UNIDAD X WHERE X.EQUIPO_ID = E.ID AND X.ACTIVO = TRUE),
		       U.SERVICIO, U.REGRESO_ESTIMADO
		FROM EQUIPO_UNIDAD U JOIN EQUIPO E ON E.ID = U.EQUIPO_ID
		WHERE U.ACTIVO = TRUE AND E.ACTIVO = TRUE`+where+` ORDER BY U.CLAVE`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UnidadTablero{}
	for rows.Next() {
		var u UnidadTablero
		var regreso sql.NullTime
		if err := rows.Scan(&u.UnidadID, &u.Clave, &u.EquipoID, &u.EquipoClave, &u.EquipoNombre, &u.Posicion, &u.NumUnidades, &u.Servicio, &regreso); err != nil {
			return nil, err
		}
		if regreso.Valid {
			t := regreso.Time
			u.Regreso = &t
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UsoUnidad: una cirugía que hoy importa para el estado de la unidad.
type UsoUnidad struct {
	CirugiaID           model.ID
	Folio, Estado       string
	Entrega, Devolucion time.Time
	Hospital            model.HospitalRef
}

// UsosUnidades: por unidad activa, sus cirugías en entrega o en hospital y
// las programadas con entrega desde ahora, por entrega; equipo (si no es
// cero) se limita a sus unidades. Una consulta.
func (r *Disponibilidad) UsosUnidades(ctx context.Context, ahora time.Time, equipo model.ID) (map[model.ID][]UsoUnidad, error) {
	delEquipo, args := ``, []any{ahora}
	if !equipo.IsZero() {
		delEquipo, args = ` AND U.EQUIPO_ID = ?`, append(args, equipo)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT CE.UNIDAD_ID, C.ID, C.FOLIO, C.ESTADO, C.ENTREGA, C.DEVOLUCION, H.ID, H.CLAVE, H.NOMBRE
		FROM CIRUGIA_EQUIPO CE
		JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		JOIN EQUIPO_UNIDAD U ON U.ID = CE.UNIDAD_ID
		WHERE U.ACTIVO = TRUE
		  AND (C.ESTADO IN ('EN_ENTREGA', 'EN_HOSPITAL') OR (C.ESTADO = 'PROGRAMADA' AND C.ENTREGA >= ?))`+delEquipo+`
		ORDER BY C.ENTREGA, C.FOLIO`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.ID][]UsoUnidad{}
	for rows.Next() {
		var u model.ID
		var x UsoUnidad
		if err := rows.Scan(&u, &x.CirugiaID, &x.Folio, &x.Estado, &x.Entrega, &x.Devolucion,
			&x.Hospital.ID, &x.Hospital.Clave, &x.Hospital.Nombre); err != nil {
			return nil, err
		}
		out[u] = append(out[u], x)
	}
	return out, rows.Err()
}
