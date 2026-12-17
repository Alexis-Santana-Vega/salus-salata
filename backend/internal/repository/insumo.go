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

// Apartado, proveedor, entradas y usadas salen con subconsultas en la misma
// consulta (sin N+1). Usadas = salidas − retornos (la salida es negativa).
const selectInsumo = `
SELECT ID, CLAVE, DESCRIPCION, UNIDAD, PRECIO, CODIGO_BARRAS, STOCK_ACTUAL, STOCK_MINIMO, ACTIVO, CREADO_EN, ACTUALIZADO_EN,
       ` + apartadoSQL + `, TIPO_MATERIAL_ID, (SELECT T.NOMBRE FROM TIPO_MATERIAL T WHERE T.ID = INSUMO.TIPO_MATERIAL_ID), NOTAS, PROVEEDOR_ID,
       (SELECT P.NOMBRE FROM PROVEEDOR P WHERE P.ID = INSUMO.PROVEEDOR_ID),
       (SELECT COALESCE(SUM(M.CANTIDAD), 0) FROM MOVIMIENTO_INSUMO M WHERE M.INSUMO_ID = INSUMO.ID AND M.TIPO = 'ENTRADA'),
       -(SELECT COALESCE(SUM(M.CANTIDAD), 0) FROM MOVIMIENTO_INSUMO M WHERE M.INSUMO_ID = INSUMO.ID AND M.TIPO IN ('SALIDA', 'RETORNO'))
FROM INSUMO`

// apartadoSQL: piezas del insumo (INSUMO.ID) pedidas en cirugías programadas;
// al iniciar la entrega ya salen del stock y dejan de estar apartadas.
const apartadoSQL = `(SELECT COALESCE(SUM(CI.LLEVADOS), 0) FROM CIRUGIA_INSUMO CI JOIN CIRUGIA C ON C.ID = CI.CIRUGIA_ID
         WHERE CI.INSUMO_ID = INSUMO.ID AND C.ESTADO = 'PROGRAMADA')`

func scanInsumo(s interface{ Scan(...any) error }) (*model.Insumo, error) {
	var i model.Insumo
	var precio string
	var codigo, tipo, notas, proveedor sql.NullString
	var tipoID, proveedorID model.ID
	err := s.Scan(&i.ID, &i.Clave, &i.Descripcion, &i.Unidad, &precio, &codigo, &i.StockActual, &i.StockMinimo, &i.Activo, &i.CreadoEn, &i.ActualizadoEn,
		&i.Apartado, &tipoID, &tipo, &notas, &proveedorID, &proveedor, &i.Entradas, &i.Usadas)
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
	i.Estado = model.EstadoStock(i.StockActual, i.StockMinimo)
	i.Notas = textoPtr(notas)
	if !tipoID.IsZero() {
		i.TipoMaterial = &model.Ref{ID: tipoID, Nombre: tipo.String}
	}
	if !proveedorID.IsZero() {
		i.Proveedor = &model.ProveedorRef{ID: proveedorID, Nombre: proveedor.String}
	}
	return &i, nil
}

// FiltroInsumos: estado del stock (SIN, BAJO, OK) y tipo de material; vacíos = sin filtro.
type FiltroInsumos struct {
	Estado         string
	TipoMaterialID *model.ID
}

// Misma regla que model.EstadoStock.
var condicionEstado = map[string]string{
	model.StockSin:  " AND STOCK_ACTUAL = 0",
	model.StockBajo: " AND STOCK_ACTUAL > 0 AND STOCK_ACTUAL < STOCK_MINIMO",
	model.StockOK:   " AND STOCK_ACTUAL > 0 AND STOCK_ACTUAL >= STOCK_MINIMO",
}

// Listar devuelve una página de insumos según ?estado; busca por clave, descripción o código de barras.
func (r *Insumos) Listar(ctx context.Context, q Consulta, f FiltroInsumos) ([]model.Insumo, int, error) {
	orden, err := orderBy(q.Orden, ordenInsumos, "clave", "ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "CLAVE", "DESCRIPCION", "CODIGO_BARRAS")
	where += filtro
	args = append(args, valores...)
	where += condicionEstado[f.Estado]
	if f.TipoMaterialID != nil {
		where += " AND TIPO_MATERIAL_ID = ?"
		args = append(args, *f.TipoMaterialID)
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

// PorID devuelve el insumo aunque esté dado de baja (ver Activo).
func (r *Insumos) PorID(ctx context.Context, id model.ID) (*model.Insumo, error) {
	return scanInsumo(r.db.QueryRowContext(ctx, selectInsumo+` WHERE ID = ?`, id))
}

// PorCodigo busca un insumo activo por código de barras o clave (código ya
// normalizado). Ambos son únicos; si uno coincidiera con la clave de otro,
// gana el código de barras.
func (r *Insumos) PorCodigo(ctx context.Context, codigo string) (*model.Insumo, error) {
	return scanInsumo(r.db.QueryRowContext(ctx, selectInsumo+` WHERE ACTIVO = TRUE AND (CODIGO_BARRAS = ? OR CLAVE = ?)
		ORDER BY CASE WHEN CODIGO_BARRAS = ? THEN 0 ELSE 1 END FETCH FIRST 1 ROWS ONLY`, codigo, codigo, codigo))
}

// ReservarClave registra la clave en CLAVE_CATALOGO (falla si ya la usa un
// equipo o un insumo, aunque esté dado de baja).
func (r *Insumos) ReservarClave(ctx context.Context, clave string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO CLAVE_CATALOGO (CLAVE, TIPO) VALUES (?, 'INSUMO')`, clave)
	return integridad(err, indicesInsumos, nil)
}

func precioSQL(p float64) string { return strconv.FormatFloat(p, 'f', 2, 64) }

// refSQL: el id de una referencia opcional (NULL si no hay).
func refSQL(p *model.Ref) any {
	if p == nil {
		return nil
	}
	return p.ID
}

// Crear da de alta el insumo con stock 0: el stock inicial entra con Mover.
func (r *Insumos) Crear(ctx context.Context, i model.Insumo) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO INSUMO (ID, CLAVE, DESCRIPCION, UNIDAD, PRECIO, CODIGO_BARRAS, STOCK_ACTUAL, STOCK_MINIMO,
		                    TIPO_MATERIAL_ID, NOTAS, PROVEEDOR_ID, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`,
		i.ID, i.Clave, i.Descripcion, i.Unidad, precioSQL(i.Precio), nulo(i.CodigoBarras), i.StockMinimo,
		refSQL(i.TipoMaterial), nulable(i.Notas), refSQL(i.Proveedor), i.CreadoEn, i.ActualizadoEn)
	return integridad(err, indicesInsumos, nil)
}

// Actualizar cambia todo menos la clave y el stock (ese solo cambia con Mover).
func (r *Insumos) Actualizar(ctx context.Context, i model.Insumo) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE INSUMO SET DESCRIPCION = ?, UNIDAD = ?, PRECIO = ?, CODIGO_BARRAS = ?, STOCK_MINIMO = ?,
		       TIPO_MATERIAL_ID = ?, NOTAS = ?, PROVEEDOR_ID = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		i.Descripcion, i.Unidad, precioSQL(i.Precio), nulo(i.CodigoBarras), i.StockMinimo,
		refSQL(i.TipoMaterial), nulable(i.Notas), refSQL(i.Proveedor), i.ActualizadoEn, i.ID)
	if err != nil {
		return conflictoBloqueo(integridad(err, indicesInsumos, nil))
	}
	return unaFila(res)
}

func (r *Insumos) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE INSUMO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// --- Movimientos (Fase 7) ---

// Movimiento es lo que se registra; Cantidad con signo. CirugiaID y
// UsuarioID en cero se guardan como NULL.
type Movimiento struct {
	InsumoID  model.ID
	Tipo      string
	Cantidad  int
	CirugiaID model.ID
	Nota      string
	Metodo    string // solo entradas: MANUAL o ESCANEO; vacío = NULL
	UsuarioID model.ID
	Fecha     time.Time
}

// ErrSaldo: el movimiento dejaría el stock negativo o (en un ajuste que
// resta) por debajo de lo apartado en cirugías programadas.
type ErrSaldo struct {
	Descripcion               string
	Stock, Apartado, Cantidad int
}

func (e ErrSaldo) Error() string { return "saldo insuficiente" }

// Mover es la ÚNICA forma de cambiar STOCK_ACTUAL: bloquea la fila del
// insumo, calcula y valida el saldo, actualiza el stock e inserta el
// movimiento. Va dentro de la transacción de quien lo llama. Salidas y
// retornos de una cirugía proceden aunque el insumo se haya dado de baja;
// entradas y ajustes no (404). Devuelve el saldo.
func (r *Insumos) Mover(ctx context.Context, m Movimiento) (int, error) {
	var stock int
	var activo bool
	var desc string
	err := r.db.QueryRowContext(ctx, `SELECT STOCK_ACTUAL, ACTIVO, DESCRIPCION FROM INSUMO WHERE ID = ? WITH LOCK`, m.InsumoID).Scan(&stock, &activo, &desc)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !activo && (m.Tipo == model.MovEntrada || m.Tipo == model.MovAjuste)) {
		return 0, ErrNoEncontrado
	}
	if err != nil {
		return 0, conflictoBloqueo(err)
	}
	saldo, apartado := stock+m.Cantidad, 0
	if m.Tipo == model.MovAjuste && m.Cantidad < 0 {
		if err := r.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(CI.LLEVADOS), 0) FROM CIRUGIA_INSUMO CI JOIN CIRUGIA C ON C.ID = CI.CIRUGIA_ID
			WHERE CI.INSUMO_ID = ? AND C.ESTADO = 'PROGRAMADA'`, m.InsumoID).Scan(&apartado); err != nil {
			return 0, err
		}
	}
	if saldo < 0 || saldo < apartado {
		return 0, ErrSaldo{desc, stock, apartado, m.Cantidad}
	}
	if _, err := r.db.ExecContext(ctx, `UPDATE INSUMO SET STOCK_ACTUAL = ?, ACTUALIZADO_EN = ? WHERE ID = ?`, saldo, m.Fecha, m.InsumoID); err != nil {
		return 0, conflictoBloqueo(err)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO MOVIMIENTO_INSUMO (ID, INSUMO_ID, TIPO, CANTIDAD, SALDO, CIRUGIA_ID, NOTA, FECHA, USUARIO_ID, METODO)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		model.NuevoID(), m.InsumoID, m.Tipo, m.Cantidad, saldo, m.CirugiaID, nulo(m.Nota), m.Fecha, m.UsuarioID, nulo(m.Metodo))
	return saldo, conflictoBloqueo(err)
}

// FiltroMovimientos: por insumo (o todos), tipo y rango de instantes
// [Desde, Hasta); vacíos = sin filtro. Orden: fecha desc + id (keyset).
type FiltroMovimientos struct {
	InsumoID     *model.ID
	Tipo         string
	Desde, Hasta *time.Time
	Limite       int
	Despues      *Cursor
}

// Movimientos devuelve una página con clave y descripción del insumo, folio
// de la cirugía y nombre del usuario ("Sistema" si no hay), en una consulta.
func (r *Insumos) Movimientos(ctx context.Context, f FiltroMovimientos) ([]model.MovimientoInsumo, *Cursor, error) {
	where, args := ` WHERE 1 = 1`, []any{}
	if f.InsumoID != nil {
		where += ` AND M.INSUMO_ID = ?`
		args = append(args, *f.InsumoID)
	}
	if f.Tipo != "" {
		where += ` AND M.TIPO = ?`
		args = append(args, f.Tipo)
	}
	if f.Desde != nil {
		where += ` AND M.FECHA >= ?`
		args = append(args, *f.Desde)
	}
	if f.Hasta != nil {
		where += ` AND M.FECHA < ?`
		args = append(args, *f.Hasta)
	}
	if f.Despues != nil {
		where += ` AND (M.FECHA < ? OR (M.FECHA = ? AND M.ID < ?))`
		args = append(args, f.Despues.Entrega, f.Despues.Entrega, f.Despues.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT M.ID, M.INSUMO_ID, I.CLAVE, I.DESCRIPCION, M.TIPO, M.CANTIDAD, M.SALDO, M.CIRUGIA_ID, C.FOLIO, M.NOTA, M.FECHA,
		       COALESCE(U.NOMBRE, 'Sistema'), M.METODO
		FROM MOVIMIENTO_INSUMO M
		JOIN INSUMO I ON I.ID = M.INSUMO_ID
		LEFT JOIN CIRUGIA C ON C.ID = M.CIRUGIA_ID
		LEFT JOIN USUARIO U ON U.ID = M.USUARIO_ID`+where+`
		ORDER BY M.FECHA DESC, M.ID DESC
		FETCH FIRST ? ROWS ONLY`, append(args, f.Limite+1)...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]model.MovimientoInsumo, 0, f.Limite)
	var ultimo Cursor
	var hayMas bool
	for rows.Next() {
		if len(out) == f.Limite {
			hayMas = true
			break
		}
		var m model.MovimientoInsumo
		var cirugia model.ID
		var folio, nota, metodo sql.NullString
		if err := rows.Scan(&m.ID, &m.InsumoID, &m.Clave, &m.Descripcion, &m.Tipo, &m.Cantidad, &m.Saldo, &cirugia, &folio, &nota, &m.Fecha, &m.Usuario, &metodo); err != nil {
			return nil, nil, err
		}
		if !cirugia.IsZero() {
			m.CirugiaID = &cirugia
		}
		m.Folio, m.Nota, m.Metodo = textoPtr(folio), textoPtr(nota), textoPtr(metodo)
		m.Fecha = m.Fecha.UTC()
		out = append(out, m)
		ultimo = Cursor{Entrega: m.Fecha, ID: m.ID}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if hayMas {
		return out, &ultimo, nil
	}
	return out, nil, nil
}

// Resumen arma los mosaicos del inventario: activos y piezas, bajo mínimo y
// sin stock (conteo y hasta 3 claves, misma regla que el listado) y piezas
// retornadas y llevadas desde el instante desde.
func (r *Insumos) Resumen(ctx context.Context, desde time.Time) (*model.ResumenInventario, error) {
	out := &model.ResumenInventario{BajoMinimo: model.ConteoClaves{Claves: []string{}}, SinStock: model.ConteoClaves{Claves: []string{}}}
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(STOCK_ACTUAL), 0),
		       COALESCE(SUM(CASE WHEN STOCK_ACTUAL > 0 AND STOCK_ACTUAL < STOCK_MINIMO THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN STOCK_ACTUAL = 0 THEN 1 ELSE 0 END), 0)
		FROM INSUMO WHERE ACTIVO = TRUE`).Scan(&out.Insumos, &out.Piezas, &out.BajoMinimo.Total, &out.SinStock.Total)
	if err != nil {
		return nil, err
	}
	// Hasta 3 claves de cada grupo (los más faltos primero) en una consulta.
	rows, err := r.db.QueryContext(ctx, `
		SELECT G, CLAVE FROM (
		  SELECT 1 AS G, CLAVE, ROW_NUMBER() OVER (ORDER BY STOCK_ACTUAL - STOCK_MINIMO, CLAVE) AS N
		  FROM INSUMO WHERE ACTIVO = TRUE AND STOCK_ACTUAL > 0 AND STOCK_ACTUAL < STOCK_MINIMO
		  UNION ALL
		  SELECT 2, CLAVE, ROW_NUMBER() OVER (ORDER BY STOCK_MINIMO DESC, CLAVE)
		  FROM INSUMO WHERE ACTIVO = TRUE AND STOCK_ACTUAL = 0
		) WHERE N <= 3 ORDER BY G, N`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var g int
		var clave string
		if err := rows.Scan(&g, &clave); err != nil {
			return nil, err
		}
		if g == 1 {
			out.BajoMinimo.Claves = append(out.BajoMinimo.Claves, clave)
		} else {
			out.SinStock.Claves = append(out.SinStock.Claves, clave)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CASE WHEN TIPO = 'RETORNO' THEN CANTIDAD ELSE 0 END), 0),
		       -COALESCE(SUM(CASE WHEN TIPO = 'SALIDA' THEN CANTIDAD ELSE 0 END), 0)
		FROM MOVIMIENTO_INSUMO WHERE FECHA >= ? AND TIPO IN ('SALIDA', 'RETORNO')`, desde).Scan(&out.Mes.Retornadas, &out.Mes.Llevadas)
	return out, err
}

// Reactivar: clave y código de barras son únicos para siempre; el stock se
// conservó con la baja.
func (r *Insumos) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "INSUMO", id, ahora, nil)
}
