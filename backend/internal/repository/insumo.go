package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"salus/backend/internal/model"
)

type Insumos struct{ db DBTX }

func NewInsumos(db DBTX) *Insumos { return &Insumos{db: db} }

var (
	ordenInsumos   = map[string]string{"clave": "CLAVE", "descripcion": "DESCRIPCION", "precio": "PRECIO", "stockActual": "STOCK_ACTUAL", "stockMinimo": "STOCK_MINIMO", "creadoEn": "CREADO_EN"}
	indicesInsumos = map[string]string{"PK_CLAVE_CATALOGO": "clave", "UQ_INSUMO_CLAVE": "clave", "UQ_INSUMO_CODIGO_BARRAS": "codigoBarras"}
)

// El apartado (piezas en cirugías PROGRAMADA) sale con una subconsulta en la
// misma consulta (sin N+1).
const selectInsumo = `
SELECT ID, CLAVE, DESCRIPCION, UNIDAD, PRECIO, CODIGO_BARRAS, STOCK_ACTUAL, STOCK_MINIMO, CREADO_EN, ACTUALIZADO_EN,
       ` + apartadoSQL + `
FROM INSUMO`

// apartadoSQL: piezas del insumo (INSUMO.ID) pedidas en cirugías programadas;
// al iniciar la entrega ya salen del stock y dejan de estar apartadas.
const apartadoSQL = `(SELECT COALESCE(SUM(CI.LLEVADOS), 0) FROM CIRUGIA_INSUMO CI JOIN CIRUGIA C ON C.ID = CI.CIRUGIA_ID
         WHERE CI.INSUMO_ID = INSUMO.ID AND C.ESTADO = 'PROGRAMADA')`

func scanInsumo(s interface{ Scan(...any) error }) (*model.Insumo, error) {
	var i model.Insumo
	var precio string
	var codigo sql.NullString
	err := s.Scan(&i.ID, &i.Clave, &i.Descripcion, &i.Unidad, &precio, &codigo, &i.StockActual, &i.StockMinimo, &i.CreadoEn, &i.ActualizadoEn, &i.Apartado)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	i.Precio, _ = strconv.ParseFloat(precio, 64) // NUMERIC llega como texto
	i.CodigoBarras = codigo.String
	i.BajoMinimo = i.StockActual < i.StockMinimo
	i.Disponible = i.StockActual - i.Apartado
	return &i, nil
}

// Listar devuelve una página de insumos activos; busca por clave, descripción o código de barras.
func (r *Insumos) Listar(ctx context.Context, q Consulta) ([]model.Insumo, int, error) {
	orden, err := orderBy(q.Orden, ordenInsumos, "clave", "ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := " WHERE ACTIVO = TRUE", []any{}
	if q.Q != "" {
		where += " AND (CLAVE CONTAINING ? OR DESCRIPCION CONTAINING ? OR CODIGO_BARRAS CONTAINING ?)"
		args = append(args, q.Q, q.Q, q.Q)
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM INSUMO`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, selectInsumo+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`,
		append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]model.Insumo, 0, q.Limite)
	for rows.Next() {
		i, err := scanInsumo(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *i)
	}
	return out, total, rows.Err()
}

func (r *Insumos) PorID(ctx context.Context, id model.ID) (*model.Insumo, error) {
	return scanInsumo(r.db.QueryRowContext(ctx, selectInsumo+` WHERE ID = ? AND ACTIVO = TRUE`, id))
}

// ReservarClave registra la clave en CLAVE_CATALOGO (falla si ya la usa un
// equipo o un insumo, aunque esté dado de baja).
func (r *Insumos) ReservarClave(ctx context.Context, clave string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO CLAVE_CATALOGO (CLAVE, TIPO) VALUES (?, 'INSUMO')`, clave)
	return integridad(err, indicesInsumos, nil)
}

func precioSQL(p float64) string { return strconv.FormatFloat(p, 'f', 2, 64) }

func (r *Insumos) Crear(ctx context.Context, i model.Insumo) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO INSUMO (ID, CLAVE, DESCRIPCION, UNIDAD, PRECIO, CODIGO_BARRAS, STOCK_ACTUAL, STOCK_MINIMO, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		i.ID, i.Clave, i.Descripcion, i.Unidad, precioSQL(i.Precio), nulo(i.CodigoBarras), i.StockActual, i.StockMinimo, i.CreadoEn, i.ActualizadoEn)
	return integridad(err, indicesInsumos, nil)
}

// Actualizar cambia todo menos la clave (esa va por CambiarClave).
func (r *Insumos) Actualizar(ctx context.Context, i model.Insumo) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE INSUMO SET DESCRIPCION = ?, UNIDAD = ?, PRECIO = ?, CODIGO_BARRAS = ?, STOCK_ACTUAL = ?, STOCK_MINIMO = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		i.Descripcion, i.Unidad, precioSQL(i.Precio), nulo(i.CodigoBarras), i.StockActual, i.StockMinimo, i.ActualizadoEn, i.ID)
	if err != nil {
		return integridad(err, indicesInsumos, nil)
	}
	return unaFila(res)
}

func (r *Insumos) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE INSUMO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return err
	}
	return unaFila(res)
}

// BloquearStock toma el candado del insumo y devuelve su stock actual y lo
// apartado en cirugías programadas (para no dejar el stock bajo lo apartado).
func (r *Insumos) BloquearStock(ctx context.Context, id model.ID) (stock, apartado int, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT STOCK_ACTUAL FROM INSUMO WHERE ID = ? AND ACTIVO = TRUE WITH LOCK`, id).Scan(&stock)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, ErrNoEncontrado
	}
	if err != nil {
		return 0, 0, conflictoBloqueo(err)
	}
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CI.LLEVADOS), 0) FROM CIRUGIA_INSUMO CI JOIN CIRUGIA C ON C.ID = CI.CIRUGIA_ID
		WHERE CI.INSUMO_ID = ? AND C.ESTADO = 'PROGRAMADA'`, id).Scan(&apartado)
	return stock, apartado, err
}
