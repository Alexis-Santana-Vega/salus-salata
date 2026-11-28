package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	"salus/backend/internal/model"
)

type Gastos struct{ db DBTX }

func NewGastos(db DBTX) *Gastos { return &Gastos{db: db} }

// Con folio, procedimiento y estado de la cirugía y quién lo registró (JOIN, sin N+1).
const selectGasto = `
SELECT G.ID, G.CIRUGIA_ID, C.FOLIO, P.NOMBRE, C.ESTADO, G.CONCEPTO, G.CATEGORIA_ID, K.NOMBRE, G.MONTO, G.FECHA, G.COBRABLE,
       U.NOMBRE, G.CREADO_EN, G.ACTUALIZADO_EN
FROM GASTO G
JOIN CIRUGIA C ON C.ID = G.CIRUGIA_ID
JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
JOIN USUARIO U ON U.ID = G.CREADO_POR
JOIN CATEGORIA_GASTO K ON K.ID = G.CATEGORIA_ID`

func scanGasto(s interface{ Scan(...any) error }) (*model.Gasto, error) {
	var g model.Gasto
	var monto string
	var fecha time.Time
	err := s.Scan(&g.ID, &g.CirugiaID, &g.Folio, &g.Procedimiento, &g.EstadoCirugia, &g.Concepto, &g.Categoria.ID, &g.Categoria.Nombre, &monto, &fecha,
		&g.Cobrable, &g.RegistradoPor, &g.CreadoEn, &g.ActualizadoEn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	g.Monto = float64(centavos(monto)) / 100
	g.Fecha = fechaTexto(fecha)
	return &g, nil
}

func (r *Gastos) PorID(ctx context.Context, id model.ID) (*model.Gasto, error) {
	return scanGasto(r.db.QueryRowContext(ctx, selectGasto+` WHERE G.ID = ? AND G.ACTIVO = TRUE`, id))
}

// DeCirugia: los gastos activos de la cirugía, por fecha y registro.
func (r *Gastos) DeCirugia(ctx context.Context, cirugia model.ID) ([]model.Gasto, error) {
	rows, err := r.db.QueryContext(ctx, selectGasto+` WHERE G.CIRUGIA_ID = ? AND G.ACTIVO = TRUE ORDER BY G.FECHA, G.ID`, cirugia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Gasto{}
	for rows.Next() {
		g, err := scanGasto(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *g)
	}
	return out, rows.Err()
}

// FilaGasto es lo que se guarda (importe en centavos).
type FilaGasto struct {
	ID, CirugiaID, CreadoPor model.ID
	CategoriaID              model.ID
	Concepto                 string
	Monto                    int64
	Fecha                    time.Time
	Cobrable                 bool
	Ahora                    time.Time
}

func (r *Gastos) Crear(ctx context.Context, g FilaGasto) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO GASTO (ID, CIRUGIA_ID, CONCEPTO, CATEGORIA_ID, MONTO, FECHA, COBRABLE, CREADO_POR, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.CirugiaID, g.Concepto, g.CategoriaID, importeSQL(g.Monto), g.Fecha, g.Cobrable, g.CreadoPor, g.Ahora, g.Ahora)
	return conflictoBloqueo(err)
}

// Actualizar cambia todo menos la cirugía y quién lo registró.
func (r *Gastos) Actualizar(ctx context.Context, g FilaGasto) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE GASTO SET CONCEPTO = ?, CATEGORIA_ID = ?, MONTO = ?, FECHA = ?, COBRABLE = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		g.Concepto, g.CategoriaID, importeSQL(g.Monto), g.Fecha, g.Cobrable, g.Ahora, g.ID)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

func (r *Gastos) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `UPDATE GASTO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// FiltroGastos: vacíos = sin filtro. Q busca en folio o concepto. Desde y
// Hasta son fechas del gasto (incluidas).
type FiltroGastos struct {
	Q            string
	Desde, Hasta *time.Time
	CategoriaID  *model.ID
	Cobrable     *bool
	CirugiaID    *model.ID
	Limite       int
	Despues      *Cursor
}

// Listar: gastos activos, fecha más reciente primero (keyset fecha + id).
func (r *Gastos) Listar(ctx context.Context, f FiltroGastos) ([]model.Gasto, *Cursor, error) {
	where, args := ` WHERE G.ACTIVO = TRUE`, []any{}
	if f.Q != "" {
		where += ` AND (C.FOLIO CONTAINING ? OR G.CONCEPTO CONTAINING ?)`
		args = append(args, f.Q, f.Q)
	}
	if f.Desde != nil {
		where += ` AND G.FECHA >= ?`
		args = append(args, *f.Desde)
	}
	if f.Hasta != nil {
		where += ` AND G.FECHA <= ?`
		args = append(args, *f.Hasta)
	}
	if f.CategoriaID != nil {
		where += ` AND G.CATEGORIA_ID = ?`
		args = append(args, *f.CategoriaID)
	}
	if f.Cobrable != nil {
		where += ` AND G.COBRABLE = ?`
		args = append(args, *f.Cobrable)
	}
	if f.CirugiaID != nil {
		where += ` AND G.CIRUGIA_ID = ?`
		args = append(args, *f.CirugiaID)
	}
	if f.Despues != nil {
		where += ` AND (G.FECHA < ? OR (G.FECHA = ? AND G.ID < ?))`
		args = append(args, f.Despues.Entrega, f.Despues.Entrega, f.Despues.ID)
	}
	rows, err := r.db.QueryContext(ctx, selectGasto+where+` ORDER BY G.FECHA DESC, G.ID DESC FETCH FIRST ? ROWS ONLY`,
		append(args, f.Limite+1)...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]model.Gasto, 0, f.Limite)
	var hayMas bool
	for rows.Next() {
		if len(out) == f.Limite {
			hayMas = true
			break
		}
		g, err := scanGasto(rows)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, *g)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if !hayMas {
		return out, nil, nil
	}
	u := out[len(out)-1]
	fecha, _ := time.Parse("2006-01-02", u.Fecha)
	return out, &Cursor{Entrega: fecha, ID: u.ID}, nil
}

// TotalCirugia: total y número de gastos de una cirugía en el periodo (centavos).
type TotalCirugia struct {
	CirugiaID            model.ID
	Folio, Procedimiento string
	Total                int64
	Numero               int
}

// PorCirugia: gastos activos del periodo agrupados por cirugía, el mayor primero.
func (r *Gastos) PorCirugia(ctx context.Context, desde, hasta time.Time) ([]TotalCirugia, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT G.CIRUGIA_ID, C.FOLIO, P.NOMBRE, SUM(G.MONTO), COUNT(*)
		FROM GASTO G
		JOIN CIRUGIA C ON C.ID = G.CIRUGIA_ID
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		WHERE G.ACTIVO = TRUE AND G.FECHA >= ? AND G.FECHA <= ?
		GROUP BY G.CIRUGIA_ID, C.FOLIO, P.NOMBRE
		ORDER BY 4 DESC, 2`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TotalCirugia{}
	for rows.Next() {
		var t TotalCirugia
		var total string
		if err := rows.Scan(&t.CirugiaID, &t.Folio, &t.Procedimiento, &total, &t.Numero); err != nil {
			return nil, err
		}
		t.Total = centavos(total)
		out = append(out, t)
	}
	return out, rows.Err()
}

// ConceptosGasto: los gastos cobrables como renglones GASTO de la cotización
// (cantidad 1, unidad SERVICIO, importe = monto). Se agregan al leer.
func ConceptosGasto(gastos []model.Gasto) []ConceptoFila {
	out := []ConceptoFila{}
	for _, g := range gastos {
		if !g.Cobrable {
			continue
		}
		c := int64(math.Round(g.Monto * 100))
		out = append(out, ConceptoFila{Tipo: model.ItemGasto, Descripcion: g.Concepto, Unidad: model.UnidadServicio,
			Cantidad: 1, PrecioUnitario: c, Importe: c})
	}
	return out
}
