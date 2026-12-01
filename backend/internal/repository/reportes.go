package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

// Línea de tiempo por equipo y reportes por periodo (docs/09 §21). Cada
// método hace un número fijo de consultas (sin N+1).

// fechaHoraTexto: instante en hora de México como AAAA-MM-DDTHH:MM.
func fechaHoraTexto(t time.Time) string { return t.In(model.ZonaNegocio).Format("2006-01-02T15:04") }

// LineaTiempo: modelo activo, sus unidades activas por clave, las cirugías no
// canceladas cuya ventana traslapa [ini, fin) y los mantenimientos con fecha
// en [desde, hasta]. Cuatro consultas.
func (r *Tableros) LineaTiempo(ctx context.Context, equipo model.ID, desde, hasta, ini, fin time.Time) (*model.LineaTiempo, error) {
	out := &model.LineaTiempo{Desde: fechaTexto(desde), Hasta: fechaTexto(hasta), Unidades: []model.LineaUnidad{}}
	err := r.db.QueryRowContext(ctx, `SELECT ID, CLAVE, NOMBRE FROM EQUIPO WHERE ID = ? AND ACTIVO = TRUE`, equipo).
		Scan(&out.Equipo.ID, &out.Equipo.Clave, &out.Equipo.Nombre)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT ID, CLAVE, SERVICIO, SERVICIO_DESDE, REGRESO_ESTIMADO, SERVICIO_MOTIVO
		FROM EQUIPO_UNIDAD WHERE EQUIPO_ID = ? AND ACTIVO = TRUE ORDER BY CLAVE`, equipo)
	if err != nil {
		return nil, err
	}
	pos := map[model.ID]int{}
	for rows.Next() {
		var u model.LineaUnidad
		var desdeS sql.NullTime
		var regreso sql.NullTime
		var motivo sql.NullString
		if err := rows.Scan(&u.ID, &u.Clave, &u.Servicio.Estado, &desdeS, &regreso, &motivo); err != nil {
			rows.Close()
			return nil, err
		}
		if desdeS.Valid {
			s := desdeS.Time.In(model.ZonaNegocio).Format("2006-01-02")
			u.Servicio.Desde = &s
		}
		if regreso.Valid {
			s := fechaTexto(regreso.Time)
			u.Servicio.Regreso = &s
		}
		if motivo.Valid {
			m := motivo.String
			u.Servicio.Motivo = &m
		}
		u.Rentas, u.Mantenimientos = []model.LineaRenta{}, []model.LineaMantenimiento{}
		pos[u.ID] = len(out.Unidades)
		out.Unidades = append(out.Unidades, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out.Unidades) == 0 {
		return out, nil
	}

	// Ventanas que traslapan el periodo (misma regla que la disponibilidad).
	rows, err = r.db.QueryContext(ctx, `
		SELECT CE.UNIDAD_ID, C.ID, C.FOLIO, C.ESTADO, H.NOMBRE, C.ENTREGA, C.DEVOLUCION
		FROM CIRUGIA_EQUIPO CE
		JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		WHERE CE.EQUIPO_ID = ? AND CE.UNIDAD_ID IS NOT NULL AND C.ESTADO <> 'CANCELADA'
		  AND C.ENTREGA < ? AND C.DEVOLUCION > ?
		ORDER BY C.ENTREGA, C.FOLIO`, equipo, fin, ini)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var unidad model.ID
		var x model.LineaRenta
		var entrega, devolucion time.Time
		if err := rows.Scan(&unidad, &x.CirugiaID, &x.Folio, &x.Estado, &x.Hospital, &entrega, &devolucion); err != nil {
			rows.Close()
			return nil, err
		}
		i, ok := pos[unidad]
		if !ok { // unidad dada de baja
			continue
		}
		x.Entrega, x.Devolucion = fechaHoraTexto(entrega), fechaHoraTexto(devolucion)
		out.Unidades[i].Rentas = append(out.Unidades[i].Rentas, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT M.UNIDAD_ID, M.ID, M.TIPO, M.FECHA
		FROM MANTENIMIENTO M JOIN EQUIPO_UNIDAD U ON U.ID = M.UNIDAD_ID
		WHERE U.EQUIPO_ID = ? AND U.ACTIVO = TRUE AND M.FECHA >= ? AND M.FECHA <= ?
		ORDER BY M.FECHA, M.CREADO_EN`, equipo, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var unidad model.ID
		var m model.LineaMantenimiento
		var fecha time.Time
		if err := rows.Scan(&unidad, &m.ID, &m.Tipo, &fecha); err != nil {
			return nil, err
		}
		m.Fecha = fechaTexto(fecha)
		if i, ok := pos[unidad]; ok {
			out.Unidades[i].Mantenimientos = append(out.Unidades[i].Mantenimientos, m)
		}
	}
	return out, rows.Err()
}

// UnidadCatalogo: un modelo activo con una de sus unidades activas (unidad
// en cero si no tiene).
type UnidadCatalogo struct {
	EquipoID      model.ID
	Clave, Nombre string
	UnidadID      model.ID
	UnidadClave   string
}

// CatalogoUnidades: modelos activos con sus unidades activas, por clave.
func (r *Tableros) CatalogoUnidades(ctx context.Context) ([]UnidadCatalogo, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT E.ID, E.CLAVE, E.NOMBRE, U.ID, U.CLAVE
		FROM EQUIPO E LEFT JOIN EQUIPO_UNIDAD U ON U.EQUIPO_ID = E.ID AND U.ACTIVO = TRUE
		WHERE E.ACTIVO = TRUE
		ORDER BY E.CLAVE, U.CLAVE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UnidadCatalogo{}
	for rows.Next() {
		var x UnidadCatalogo
		var clave sql.NullString
		if err := rows.Scan(&x.EquipoID, &x.Clave, &x.Nombre, &x.UnidadID, &clave); err != nil {
			return nil, err
		}
		x.UnidadClave = clave.String
		out = append(out, x)
	}
	return out, rows.Err()
}

// UsoFila: usos (renglones unidad × cirugía) y minutos rentados de un modelo
// y una unidad (unidad en cero = "Sin unidad") en el periodo.
type UsoFila struct {
	EquipoID      model.ID
	Clave, Nombre string
	UnidadID      model.ID
	UnidadClave   string
	Usos          int
	Minutos       int64
}

// UsoEquipo: por modelo y unidad, renglones de cirugías no canceladas con
// fecha en [desde, hasta] y la suma de sus ventanas entrega → devolución;
// también las cirugías distintas por modelo. Dos consultas.
func (r *Tableros) UsoEquipo(ctx context.Context, desde, hasta time.Time) ([]UsoFila, map[model.ID]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT CE.EQUIPO_ID, E.CLAVE, E.NOMBRE, CE.UNIDAD_ID, U.CLAVE, COUNT(*),
		       SUM(DATEDIFF(MINUTE FROM C.ENTREGA TO C.DEVOLUCION))
		FROM CIRUGIA_EQUIPO CE
		JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		JOIN EQUIPO E ON E.ID = CE.EQUIPO_ID
		LEFT JOIN EQUIPO_UNIDAD U ON U.ID = CE.UNIDAD_ID
		WHERE C.FECHA >= ? AND C.FECHA <= ? AND C.ESTADO <> 'CANCELADA'
		GROUP BY CE.EQUIPO_ID, E.CLAVE, E.NOMBRE, CE.UNIDAD_ID, U.CLAVE`, desde, hasta)
	if err != nil {
		return nil, nil, err
	}
	filas := []UsoFila{}
	for rows.Next() {
		var x UsoFila
		var clave sql.NullString
		if err := rows.Scan(&x.EquipoID, &x.Clave, &x.Nombre, &x.UnidadID, &clave, &x.Usos, &x.Minutos); err != nil {
			rows.Close()
			return nil, nil, err
		}
		x.UnidadClave = clave.String
		filas = append(filas, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT CE.EQUIPO_ID, COUNT(DISTINCT CE.CIRUGIA_ID)
		FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		WHERE C.FECHA >= ? AND C.FECHA <= ? AND C.ESTADO <> 'CANCELADA'
		GROUP BY CE.EQUIPO_ID`, desde, hasta)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	cirugias := map[model.ID]int{}
	for rows.Next() {
		var id model.ID
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, nil, err
		}
		cirugias[id] = n
	}
	return filas, cirugias, rows.Err()
}

// ConteoFila: cirugías de un hospital o doctor en un estado.
type ConteoFila struct {
	ID     model.ID
	Nombre string
	Estado string
	Total  int
}

// ConteoCirugias: cirugías con fecha en [desde, hasta] (canceladas incluidas)
// por hospital y por doctor, y estado. Dos consultas.
func (r *Tableros) ConteoCirugias(ctx context.Context, desde, hasta time.Time) (hospitales, doctores []ConteoFila, err error) {
	leer := func(tabla, columna string) ([]ConteoFila, error) {
		rows, err := r.db.QueryContext(ctx, `
			SELECT X.ID, X.NOMBRE, C.ESTADO, COUNT(*)
			FROM CIRUGIA C JOIN `+tabla+` X ON X.ID = C.`+columna+`
			WHERE C.FECHA >= ? AND C.FECHA <= ?
			GROUP BY X.ID, X.NOMBRE, C.ESTADO`, desde, hasta)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []ConteoFila{}
		for rows.Next() {
			var x ConteoFila
			if err := rows.Scan(&x.ID, &x.Nombre, &x.Estado, &x.Total); err != nil {
				return nil, err
			}
			out = append(out, x)
		}
		return out, rows.Err()
	}
	if hospitales, err = leer("HOSPITAL", "HOSPITAL_ID"); err != nil {
		return nil, nil, err
	}
	doctores, err = leer("DOCTOR", "DOCTOR_ID")
	return hospitales, doctores, err
}

// EconomicoFila: una cirugía no cancelada con su cotización guardada (final si
// ya se devolvió, si no inicial; sin cobrables) y sus gastos, en centavos.
type EconomicoFila struct {
	CirugiaID                    model.ID
	Folio, Estado                string
	Fecha                        time.Time
	Procedimiento, Hospital      string
	Conceptos, Gastos, Cobrables int64
	Final                        bool
}

// Economico: cirugías no canceladas con fecha en [desde, hasta] por fecha y
// entrega, con subconsultas de cotización y gastos (una consulta).
func (r *Tableros) Economico(ctx context.Context, desde, hasta time.Time) ([]EconomicoFila, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, P.NOMBRE, H.NOMBRE,
		       COALESCE((SELECT SUM(Q.IMPORTE) FROM COTIZACION_CONCEPTO Q WHERE Q.CIRUGIA_ID = C.ID
		                 AND Q.ETAPA = CASE WHEN C.ESTADO IN ('DEVUELTA', 'CERRADA') THEN 'FINAL' ELSE 'INICIAL' END), 0),
		       COALESCE((SELECT SUM(G.MONTO) FROM GASTO G WHERE G.CIRUGIA_ID = C.ID AND G.ACTIVO = TRUE), 0),
		       COALESCE((SELECT SUM(G.MONTO) FROM GASTO G WHERE G.CIRUGIA_ID = C.ID AND G.ACTIVO = TRUE AND G.COBRABLE = TRUE), 0)
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		WHERE C.FECHA >= ? AND C.FECHA <= ? AND C.ESTADO <> 'CANCELADA'
		ORDER BY C.FECHA, C.ENTREGA, C.FOLIO`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EconomicoFila{}
	for rows.Next() {
		var x EconomicoFila
		var conceptos, gastos, cobrables string
		if err := rows.Scan(&x.CirugiaID, &x.Folio, &x.Estado, &x.Fecha, &x.Procedimiento, &x.Hospital, &conceptos, &gastos, &cobrables); err != nil {
			return nil, err
		}
		x.Conceptos, x.Gastos, x.Cobrables = centavos(conceptos), centavos(gastos), centavos(cobrables)
		x.Final = x.Estado == model.EstadoDevuelta || x.Estado == model.EstadoCerrada
		out = append(out, x)
	}
	return out, rows.Err()
}
