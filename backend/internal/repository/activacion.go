package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

// Activaciones: enlaces de un solo uso para elegir contraseña (docs/09 §25).
type Activaciones struct{ db DBTX }

func NewActivaciones(db DBTX) *Activaciones { return &Activaciones{db: db} }

// Activacion es un enlace vigente junto con su usuario.
type Activacion struct {
	ID        model.ID
	UsuarioID model.ID
	ExpiraEn  time.Time
}

// Crear guarda solo el hash del token.
func (r *Activaciones) Crear(ctx context.Context, usuarioID model.ID, tokenHash string, ahora, expira time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ACTIVACION (ID, USUARIO_ID, TOKEN_HASH, CREADA_EN, EXPIRA_EN)
		VALUES (?, ?, ?, ?, ?)`, model.NuevoID(), usuarioID, tokenHash, ahora, expira)
	return err
}

// BorrarDeUsuario invalida sus enlaces pendientes (y limpia los usados).
func (r *Activaciones) BorrarDeUsuario(ctx context.Context, usuarioID model.ID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM ACTIVACION WHERE USUARIO_ID = ?`, usuarioID)
	return err
}

// Vigente busca un enlace sin usar y sin vencer, de un usuario activo.
// Cualquier otro caso es ErrNoEncontrado (el llamador no distingue).
func (r *Activaciones) Vigente(ctx context.Context, tokenHash string, ahora time.Time) (*Activacion, error) {
	var a Activacion
	err := r.db.QueryRowContext(ctx, `
		SELECT A.ID, A.USUARIO_ID, A.EXPIRA_EN
		FROM ACTIVACION A JOIN USUARIO U ON U.ID = A.USUARIO_ID
		WHERE A.TOKEN_HASH = ? AND A.USADA_EN IS NULL AND A.EXPIRA_EN > ? AND U.ACTIVO = TRUE`,
		tokenHash, ahora).Scan(&a.ID, &a.UsuarioID, &a.ExpiraEn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	return &a, err
}

// Usar marca el enlace como usado solo si sigue vigente: de dos envíos
// simultáneos, solo uno afecta la fila.
func (r *Activaciones) Usar(ctx context.Context, id model.ID, ahora time.Time) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ACTIVACION SET USADA_EN = ?
		WHERE ID = ? AND USADA_EN IS NULL AND EXPIRA_EN > ?`, ahora, id, ahora)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
