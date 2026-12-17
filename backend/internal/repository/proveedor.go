package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

type Proveedores struct{ db DBTX }

func NewProveedores(db DBTX) *Proveedores { return &Proveedores{db: db} }

var (
	ordenProveedores   = map[string]string{"nombre": "NOMBRE", "surte": "SURTE", "contacto": "CONTACTO", "creadoEn": "CREADO_EN"}
	indicesProveedores = map[string]string{"UX_PROVEEDOR_NOMBRE": "nombre"}
)

// Los registros ligados salen con subconsultas en la misma consulta (sin N+1).
const selectProveedor = `
SELECT ID, NOMBRE, SURTE, CONTACTO, TELEFONO, CORREO, ACTIVO, CREADO_EN, ACTUALIZADO_EN,
       (SELECT COUNT(*) FROM EQUIPO E WHERE E.PROVEEDOR_ID = PROVEEDOR.ID AND E.ACTIVO = TRUE),
       (SELECT COUNT(*) FROM INSUMO I WHERE I.PROVEEDOR_ID = PROVEEDOR.ID AND I.ACTIVO = TRUE)
FROM PROVEEDOR`

func scanProveedor(s interface{ Scan(...any) error }) (*model.Proveedor, error) {
	var p model.Proveedor
	var contacto, tel, correo sql.NullString
	err := s.Scan(&p.ID, &p.Nombre, &p.Surte, &contacto, &tel, &correo, &p.Activo, &p.CreadoEn, &p.ActualizadoEn, &p.Equipos, &p.Insumos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	p.Contacto, p.Telefono, p.Correo = contacto.String, tel.String, correo.String
	return &p, err
}

// Listar devuelve una página de proveedores según ?estado; busca por nombre o
// contacto. surte=EQUIPO o INSUMO incluye a los que surten AMBOS.
func (r *Proveedores) Listar(ctx context.Context, q Consulta, surte string) ([]model.Proveedor, int, error) {
	orden, err := orderBy(q.Orden, ordenProveedores, "nombre", "ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "NOMBRE", "CONTACTO")
	where += filtro
	args = append(args, valores...)
	switch surte {
	case model.SurteEquipo, model.SurteInsumo:
		where += " AND SURTE IN (?, 'AMBOS')"
		args = append(args, surte)
	case model.SurteAmbos:
		where += " AND SURTE = 'AMBOS'"
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM PROVEEDOR`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, selectProveedor+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`,
		append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]model.Proveedor, 0, q.Limite)
	for rows.Next() {
		p, err := scanProveedor(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *p)
	}
	return out, total, rows.Err()
}

// PorID devuelve el proveedor aunque esté dado de baja (ver Activo).
func (r *Proveedores) PorID(ctx context.Context, id model.ID) (*model.Proveedor, error) {
	return scanProveedor(r.db.QueryRowContext(ctx, selectProveedor+` WHERE ID = ?`, id))
}

func (r *Proveedores) Crear(ctx context.Context, p model.Proveedor) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO PROVEEDOR (ID, NOMBRE, SURTE, CONTACTO, TELEFONO, CORREO, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Nombre, p.Surte, nulo(p.Contacto), nulo(p.Telefono), nulo(p.Correo), p.CreadoEn, p.ActualizadoEn)
	return duplicado(err, indicesProveedores)
}

func (r *Proveedores) Actualizar(ctx context.Context, p model.Proveedor) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE PROVEEDOR SET NOMBRE = ?, SURTE = ?, CONTACTO = ?, TELEFONO = ?, CORREO = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		p.Nombre, p.Surte, nulo(p.Contacto), nulo(p.Telefono), nulo(p.Correo), p.ActualizadoEn, p.ID)
	if err != nil {
		return conflictoBloqueo(duplicado(err, indicesProveedores))
	}
	return unaFila(res)
}

func (r *Proveedores) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE PROVEEDOR SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Reactivar: el nombre puede chocar con otro activo (409 en nombre).
func (r *Proveedores) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "PROVEEDOR", id, ahora, indicesProveedores)
}

// Bloquear toma el candado del proveedor activo y devuelve qué surte: así
// una baja o un cambio de "surte" no se cruza con un equipo o insumo que lo
// liga al mismo tiempo.
func (r *Proveedores) Bloquear(ctx context.Context, id model.ID) (string, error) {
	var surte string
	err := r.db.QueryRowContext(ctx, `SELECT SURTE FROM PROVEEDOR WHERE ID = ? AND ACTIVO = TRUE WITH LOCK`, id).Scan(&surte)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoEncontrado
	}
	return surte, conflictoBloqueo(err)
}
