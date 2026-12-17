package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

type Tecnicos struct{ db DBTX }

func NewTecnicos(db DBTX) *Tecnicos { return &Tecnicos{db: db} }

var (
	ordenTecnicos   = map[string]string{"nombre": "NOMBRE", "puesto": "PUESTO", "correo": "CORREO", "creadoEn": "CREADO_EN"}
	indicesTecnicos = map[string]string{"UX_TECNICO_CORREO": "correo"}
)

const selectTecnico = `SELECT ID, NOMBRE, PUESTO, TELEFONO, CORREO, ACTIVO, CREADO_EN, ACTUALIZADO_EN FROM TECNICO`

func scanTecnico(s interface{ Scan(...any) error }) (*model.Tecnico, error) {
	var t model.Tecnico
	var tel, correo sql.NullString
	err := s.Scan(&t.ID, &t.Nombre, &t.Puesto, &tel, &correo, &t.Activo, &t.CreadoEn, &t.ActualizadoEn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	t.Telefono, t.Correo = tel.String, correo.String
	return &t, err
}

// Listar devuelve una página de técnicos según ?estado; busca por nombre, teléfono o correo.
func (r *Tecnicos) Listar(ctx context.Context, q Consulta) ([]model.Tecnico, int, error) {
	orden, err := orderBy(q.Orden, ordenTecnicos, "nombre", "ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "NOMBRE", "TELEFONO", "CORREO")
	where += filtro
	args = append(args, valores...)

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM TECNICO`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx,
		selectTecnico+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`,
		append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]model.Tecnico, 0, q.Limite)
	for rows.Next() {
		t, err := scanTecnico(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *t)
	}
	return out, total, rows.Err()
}

// PorID devuelve el técnico aunque esté dado de baja (ver Activo).
func (r *Tecnicos) PorID(ctx context.Context, id model.ID) (*model.Tecnico, error) {
	return scanTecnico(r.db.QueryRowContext(ctx, selectTecnico+` WHERE ID = ?`, id))
}

func (r *Tecnicos) Crear(ctx context.Context, t model.Tecnico) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO TECNICO (ID, NOMBRE, PUESTO, TELEFONO, CORREO, CREADO_EN, ACTUALIZADO_EN) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Nombre, t.Puesto, nulo(t.Telefono), nulo(t.Correo), t.CreadoEn, t.ActualizadoEn)
	return duplicado(err, indicesTecnicos)
}

func (r *Tecnicos) Actualizar(ctx context.Context, t model.Tecnico) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE TECNICO SET NOMBRE = ?, PUESTO = ?, TELEFONO = ?, CORREO = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		t.Nombre, t.Puesto, nulo(t.Telefono), nulo(t.Correo), t.ActualizadoEn, t.ID)
	if err != nil {
		return duplicado(err, indicesTecnicos)
	}
	return unaFila(res)
}

func (r *Tecnicos) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE TECNICO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return err
	}
	return unaFila(res)
}

// Reactivar: el correo puede chocar con otro activo (409 en correo).
func (r *Tecnicos) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "TECNICO", id, ahora, indicesTecnicos)
}
