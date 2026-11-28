package repository

import (
	"context"
	"time"

	"salus/backend/internal/model"
)

// Tableros lee lo agregado del dashboard y de la agenda (docs/09 §13). Cada
// método hace un número fijo de consultas (sin N+1).
type Tableros struct{ db DBTX }

func NewTableros(db DBTX) *Tableros { return &Tableros{db: db} }

// CirugiaDia: una cirugía no cancelada de un rango de fechas.
type CirugiaDia struct {
	Fecha           time.Time
	Folio, Hospital string
}

// CirugiasEntre: cirugías no canceladas con fecha en [desde, hasta], por
// fecha, entrega y folio.
func (r *Tableros) CirugiasEntre(ctx context.Context, desde, hasta time.Time) ([]CirugiaDia, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.FECHA, C.FOLIO, H.NOMBRE FROM CIRUGIA C JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		WHERE C.FECHA >= ? AND C.FECHA <= ? AND C.ESTADO <> 'CANCELADA'
		ORDER BY C.FECHA, C.ENTREGA, C.FOLIO`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CirugiaDia{}
	for rows.Next() {
		var x CirugiaDia
		if err := rows.Scan(&x.Fecha, &x.Folio, &x.Hospital); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Proximas: las n cirugías programadas o en entrega con entrega desde el
// instante dado, por entrega.
func (r *Tableros) Proximas(ctx context.Context, desde time.Time, n int) ([]model.DashProxima, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, C.ENTREGA, C.DEVOLUCION, P.NOMBRE, D.NOMBRE, H.NOMBRE
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		JOIN DOCTOR D ON D.ID = C.DOCTOR_ID
		WHERE C.ESTADO IN ('PROGRAMADA', 'EN_ENTREGA') AND C.ENTREGA >= ?
		ORDER BY C.ENTREGA, C.FOLIO
		FETCH FIRST ? ROWS ONLY`, desde, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.DashProxima{}
	for rows.Next() {
		var x model.DashProxima
		var fecha, entrega, devolucion time.Time
		if err := rows.Scan(&x.ID, &x.Folio, &x.Estado, &fecha, &entrega, &devolucion, &x.Procedimiento, &x.Doctor, &x.Hospital); err != nil {
			return nil, err
		}
		x.Fecha, x.Entrega, x.Devolucion = fechaTexto(fecha), horaTexto(entrega), horaTexto(devolucion)
		out = append(out, x)
	}
	return out, rows.Err()
}

// ResumenInsumos: insumos activos, cuántos bajo mínimo (stock actual menor al
// mínimo, como el inventario) y los n para la gráfica: bajo mínimo primero
// (los más faltos arriba), luego por clave.
func (r *Tableros) ResumenInsumos(ctx context.Context, n int) (total, bajo int, lista []model.DashInsumo, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN STOCK_ACTUAL < STOCK_MINIMO THEN 1 ELSE 0 END), 0)
		FROM INSUMO WHERE ACTIVO = TRUE`).Scan(&total, &bajo)
	if err != nil {
		return 0, 0, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT ID, CLAVE, DESCRIPCION, STOCK_ACTUAL, STOCK_MINIMO, `+apartadoSQL+`
		FROM INSUMO WHERE ACTIVO = TRUE
		ORDER BY CASE WHEN STOCK_ACTUAL < STOCK_MINIMO THEN 0 ELSE 1 END, STOCK_ACTUAL - STOCK_MINIMO, CLAVE
		FETCH FIRST ? ROWS ONLY`, n)
	if err != nil {
		return 0, 0, nil, err
	}
	defer rows.Close()
	lista = []model.DashInsumo{}
	for rows.Next() {
		var x model.DashInsumo
		var apartado int
		if err := rows.Scan(&x.InsumoID, &x.Clave, &x.Descripcion, &x.StockActual, &x.StockMinimo, &apartado); err != nil {
			return 0, 0, nil, err
		}
		x.Disponible = x.StockActual - apartado
		lista = append(lista, x)
	}
	return total, bajo, lista, rows.Err()
}

// FiltroAgenda: rango de fechas (incluido) y filtros opcionales.
type FiltroAgenda struct {
	Desde, Hasta                   time.Time
	HospitalID, DoctorID, EquipoID *model.ID
}

// loteIN: tamaño máximo de cada IN (Firebird acepta hasta 1500 valores).
const loteIN = 500

// Agenda: cirugías no canceladas del rango por fecha y entrega, con sus
// modelos de equipo y su personal (dos consultas por lote de IN).
func (r *Tableros) Agenda(ctx context.Context, f FiltroAgenda) ([]model.AgendaCirugia, error) {
	where, args := ``, []any{f.Desde, f.Hasta}
	if f.HospitalID != nil {
		where += ` AND C.HOSPITAL_ID = ?`
		args = append(args, *f.HospitalID)
	}
	if f.DoctorID != nil {
		where += ` AND C.DOCTOR_ID = ?`
		args = append(args, *f.DoctorID)
	}
	if f.EquipoID != nil {
		where += ` AND EXISTS (SELECT 1 FROM CIRUGIA_EQUIPO CE WHERE CE.CIRUGIA_ID = C.ID AND CE.EQUIPO_ID = ?)`
		args = append(args, *f.EquipoID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, C.ENTREGA, C.INICIO, C.FIN, C.DEVOLUCION, P.NOMBRE, D.NOMBRE, H.NOMBRE
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		JOIN DOCTOR D ON D.ID = C.DOCTOR_ID
		WHERE C.FECHA >= ? AND C.FECHA <= ? AND C.ESTADO <> 'CANCELADA'`+where+`
		ORDER BY C.FECHA, C.ENTREGA, C.FOLIO`, args...)
	if err != nil {
		return nil, err
	}
	out := []model.AgendaCirugia{}
	pos := map[model.ID]int{}
	for rows.Next() {
		var x model.AgendaCirugia
		var fecha, entrega, inicio, fin, devolucion time.Time
		if err := rows.Scan(&x.ID, &x.Folio, &x.Estado, &fecha, &entrega, &inicio, &fin, &devolucion, &x.Procedimiento, &x.Doctor, &x.Hospital); err != nil {
			rows.Close()
			return nil, err
		}
		x.Fecha, x.Entrega, x.Inicio, x.Fin, x.Devolucion = fechaTexto(fecha), horaTexto(entrega), horaTexto(inicio), horaTexto(fin), horaTexto(devolucion)
		x.Equipos, x.Personal = []model.AgendaEquipo{}, []string{}
		pos[x.ID] = len(out)
		out = append(out, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ids := make([]model.ID, len(out))
	for i, x := range out {
		ids[i] = x.ID
	}
	for ini := 0; ini < len(ids); ini += loteIN {
		lote := ids[ini:min(ini+loteIN, len(ids))]
		if err := r.agendaDetalle(ctx, lote, out, pos); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// agendaDetalle llena modelos (sin repetir, por clave) y personal (por orden)
// de un lote de cirugías.
func (r *Tableros) agendaDetalle(ctx context.Context, ids []model.ID, out []model.AgendaCirugia, pos map[model.ID]int) error {
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT CE.CIRUGIA_ID, E.CLAVE, E.NOMBRE FROM CIRUGIA_EQUIPO CE JOIN EQUIPO E ON E.ID = CE.EQUIPO_ID
		WHERE CE.CIRUGIA_ID IN (`+in+`) ORDER BY 1, 2`, args...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id model.ID
		var e model.AgendaEquipo
		if err := rows.Scan(&id, &e.Clave, &e.Nombre); err != nil {
			rows.Close()
			return err
		}
		x := &out[pos[id]]
		x.Equipos = append(x.Equipos, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT CP.CIRUGIA_ID, T.NOMBRE FROM CIRUGIA_PERSONAL CP JOIN TECNICO T ON T.ID = CP.TECNICO_ID
		WHERE CP.CIRUGIA_ID IN (`+in+`) ORDER BY CP.CIRUGIA_ID, CP.ORDEN`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		var nombre string
		if err := rows.Scan(&id, &nombre); err != nil {
			return err
		}
		x := &out[pos[id]]
		x.Personal = append(x.Personal, nombre)
	}
	return rows.Err()
}
