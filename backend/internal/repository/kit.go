package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

type Kits struct{ db DBTX }

func NewKits(db DBTX) *Kits { return &Kits{db: db} }

var (
	ordenKits   = map[string]string{"clave": "CLAVE", "nombre": "NOMBRE", "creadoEn": "CREADO_EN"}
	indicesKits = map[string]string{"UX_KIT_NOMBRE": "nombre", "UQ_KIT_CLAVE": "clave"}
)

var selectKit = `SELECT ID, CLAVE, NOMBRE, ACTIVO, CREADO_EN, ACTUALIZADO_EN, ` + numElementos("KIT_ID", "KIT") + ` FROM KIT`

func scanKit(s interface{ Scan(...any) error }) (*model.Kit, error) {
	var k model.Kit
	err := s.Scan(&k.ID, &k.Clave, &k.Nombre, &k.Activo, &k.CreadoEn, &k.ActualizadoEn, &k.NumElementos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	return &k, err
}

// Listar devuelve una página de kits según ?estado; busca por clave o nombre.
func (r *Kits) Listar(ctx context.Context, q Consulta) ([]model.Kit, int, error) {
	orden, err := orderBy(q.Orden, ordenKits, "nombre", "ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "NOMBRE", "CLAVE")
	where += filtro
	args = append(args, valores...)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM KIT`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, selectKit+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`,
		append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]model.Kit, 0, q.Limite)
	for rows.Next() {
		k, err := scanKit(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *k)
	}
	return out, total, rows.Err()
}

// PorID devuelve el kit aunque esté dado de baja (ver Activo).
func (r *Kits) PorID(ctx context.Context, id model.ID) (*model.Kit, error) {
	return scanKit(r.db.QueryRowContext(ctx, selectKit+` WHERE ID = ?`, id))
}

func (r *Kits) Crear(ctx context.Context, k model.Kit) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO KIT (ID, CLAVE, NOMBRE, CREADO_EN, ACTUALIZADO_EN) VALUES (?, ?, ?, ?, ?)`,
		k.ID, k.Clave, k.Nombre, k.CreadoEn, k.ActualizadoEn)
	return duplicado(err, indicesKits)
}

// Actualizar cambia el nombre (la clave no cambia); ErrNoEncontrado si no existe.
func (r *Kits) Actualizar(ctx context.Context, k model.Kit) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE KIT SET NOMBRE = ?, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`,
		k.Nombre, k.ActualizadoEn, k.ID)
	if err != nil {
		return conflictoBloqueo(duplicado(err, indicesKits))
	}
	return unaFila(res)
}

// Baja lógica: los elementos se conservan con el kit.
func (r *Kits) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE KIT SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Reactivar: el nombre puede chocar con otro activo (409 en nombre); la
// clave es única para siempre y los elementos se conservaron con la baja.
func (r *Kits) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "KIT", id, ahora, indicesKits)
}
