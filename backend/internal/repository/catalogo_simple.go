package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

// TablaCatalogo describe un catálogo de solo nombre. Todo viene del código,
// nunca de la petición. Ligados cuenta los registros activos que lo usan
// (subconsulta sobre la fila T, sin N+1).
type TablaCatalogo struct{ Tabla, Indice, Ligados string }

var (
	TablaTiposMaterial = TablaCatalogo{"TIPO_MATERIAL", "UX_TIPO_MATERIAL_NOMBRE",
		`(SELECT COUNT(*) FROM INSUMO X WHERE X.TIPO_MATERIAL_ID = T.ID AND X.ACTIVO = TRUE)`}
	TablaCategoriasGasto = TablaCatalogo{"CATEGORIA_GASTO", "UX_CATEGORIA_GASTO_NOMBRE",
		`(SELECT COUNT(*) FROM GASTO X WHERE X.CATEGORIA_ID = T.ID AND X.ACTIVO = TRUE)`}
)

type Catalogos struct {
	db DBTX
	t  TablaCatalogo
}

func NewCatalogos(db DBTX, t TablaCatalogo) *Catalogos { return &Catalogos{db: db, t: t} }

var ordenCatalogo = map[string]string{"nombre": "T.NOMBRE", "creadoEn": "T.CREADO_EN"}

func (r *Catalogos) selectSQL() string {
	return `SELECT T.ID, T.NOMBRE, ` + r.t.Ligados + `, T.ACTIVO, T.CREADO_EN, T.ACTUALIZADO_EN FROM ` + r.t.Tabla + ` T`
}

func scanCatalogo(s interface{ Scan(...any) error }) (*model.CatalogoSimple, error) {
	var c model.CatalogoSimple
	err := s.Scan(&c.ID, &c.Nombre, &c.Ligados, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	return &c, err
}

// Listar: página según ?estado; busca por nombre.
func (r *Catalogos) Listar(ctx context.Context, q Consulta) ([]model.CatalogoSimple, int, error) {
	orden, err := orderBy(q.Orden, ordenCatalogo, "nombre", "T.ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "T.ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "T.NOMBRE")
	where += filtro
	args = append(args, valores...)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+r.t.Tabla+` T`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, r.selectSQL()+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`, append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]model.CatalogoSimple, 0, q.Limite)
	for rows.Next() {
		c, err := scanCatalogo(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *c)
	}
	return out, total, rows.Err()
}

func (r *Catalogos) PorID(ctx context.Context, id model.ID) (*model.CatalogoSimple, error) {
	return scanCatalogo(r.db.QueryRowContext(ctx, r.selectSQL()+` WHERE T.ID = ?`, id))
}

func (r *Catalogos) Crear(ctx context.Context, c model.CatalogoSimple) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO `+r.t.Tabla+` (ID, NOMBRE, CREADO_EN, ACTUALIZADO_EN) VALUES (?, ?, ?, ?)`,
		c.ID, c.Nombre, c.CreadoEn, c.ActualizadoEn)
	return duplicado(err, map[string]string{r.t.Indice: "nombre"})
}

func (r *Catalogos) Actualizar(ctx context.Context, c model.CatalogoSimple) error {
	res, err := r.db.ExecContext(ctx, `UPDATE `+r.t.Tabla+` SET NOMBRE = ?, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`,
		c.Nombre, c.ActualizadoEn, c.ID)
	if err != nil {
		return conflictoBloqueo(duplicado(err, map[string]string{r.t.Indice: "nombre"}))
	}
	return unaFila(res)
}

// Baja lógica: los registros ligados lo conservan.
func (r *Catalogos) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `UPDATE `+r.t.Tabla+` SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Reactivar: el nombre puede chocar con otro activo (409 en nombre).
func (r *Catalogos) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, r.t.Tabla, id, ahora, map[string]string{r.t.Indice: "nombre"})
}

// Activo dice si el registro existe y no está dado de baja.
func (r *Catalogos) Activo(ctx context.Context, id model.ID) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+r.t.Tabla+` WHERE ID = ? AND ACTIVO = TRUE`, id).Scan(&n)
	return n > 0, err
}
