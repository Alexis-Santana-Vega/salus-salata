package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"salus/backend/internal/model"
)

// Historial de la cirugía (docs/09 §19). Se escribe en la transacción de
// cada operación y no se edita ni se borra.
type Historial struct{ db DBTX }

func NewHistorial(db DBTX) *Historial { return &Historial{db: db} }

// FilaHistorial es un evento por guardar.
type FilaHistorial struct {
	CirugiaID model.ID
	Tipo      string
	Detalle   string
	Cambios   []model.CambioHistorial
	UsuarioID model.ID
	Ahora     time.Time
}

// maxCambios es el tamaño de la columna CAMBIOS (caracteres).
const maxCambios = 8000

// recortarCambios deja cada valor en n caracteres como máximo.
func recortarCambios(cs []model.CambioHistorial, n int) []model.CambioHistorial {
	out := make([]model.CambioHistorial, len(cs))
	corta := func(s *string) *string {
		if s == nil {
			return nil
		}
		r := []rune(*s)
		if len(r) <= n {
			return s
		}
		x := string(r[:n-1]) + "…"
		return &x
	}
	for i, c := range cs {
		out[i] = model.CambioHistorial{Campo: c.Campo, Etiqueta: c.Etiqueta, Antes: corta(c.Antes), Despues: corta(c.Despues)}
	}
	return out
}

// Registrar inserta el evento. Si la lista de cambios no cabe, se recortan
// los valores largos (material con muchos renglones).
func (r *Historial) Registrar(ctx context.Context, f FilaHistorial) error {
	var cambios any
	if len(f.Cambios) > 0 {
		b, err := json.Marshal(f.Cambios)
		if err != nil {
			return err
		}
		for n := 400; len([]rune(string(b))) > maxCambios && n > 20; n /= 2 {
			if b, err = json.Marshal(recortarCambios(f.Cambios, n)); err != nil {
				return err
			}
		}
		cambios = string(b)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO HISTORIAL_CIRUGIA (ID, CIRUGIA_ID, TIPO, DETALLE, CAMBIOS, USUARIO_ID, CREADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		model.NuevoID(), f.CirugiaID, f.Tipo, recortar(f.Detalle, 300), cambios, f.UsuarioID, f.Ahora)
	return err
}

// ExisteCirugia: 404 del historial si la cirugía no existe.
func (r *Historial) ExisteCirugia(ctx context.Context, id model.ID) error {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT 1 FROM CIRUGIA WHERE ID = ?`, id).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoEncontrado
	}
	return err
}

// DeCirugia devuelve una página del historial (lo más reciente primero) y el
// cursor de la siguiente (nil al final). Cursor.Entrega es CREADO_EN.
func (r *Historial) DeCirugia(ctx context.Context, cirugia model.ID, limite int, despues *Cursor) ([]model.EventoHistorial, *Cursor, error) {
	where, args := ` WHERE HC.CIRUGIA_ID = ?`, []any{cirugia}
	if despues != nil {
		where += ` AND (HC.CREADO_EN < ? OR (HC.CREADO_EN = ? AND HC.ID < ?))`
		args = append(args, despues.Entrega, despues.Entrega, despues.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT HC.ID, HC.TIPO, HC.DETALLE, HC.CAMBIOS, U.NOMBRE, HC.CREADO_EN
		FROM HISTORIAL_CIRUGIA HC JOIN USUARIO U ON U.ID = HC.USUARIO_ID`+where+`
		ORDER BY HC.CREADO_EN DESC, HC.ID DESC
		FETCH FIRST ? ROWS ONLY`, append(args, limite+1)...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]model.EventoHistorial, 0, limite)
	var ultimo Cursor
	var hayMas bool
	for rows.Next() {
		if len(out) == limite {
			hayMas = true
			break
		}
		var e model.EventoHistorial
		var cambios sql.NullString
		if err := rows.Scan(&e.ID, &e.Tipo, &e.Detalle, &cambios, &e.Usuario, &e.CreadoEn); err != nil {
			return nil, nil, err
		}
		e.CreadoEn = e.CreadoEn.UTC()
		e.Cambios = []model.CambioHistorial{}
		if cambios.Valid && cambios.String != "" {
			if err := json.Unmarshal([]byte(cambios.String), &e.Cambios); err != nil {
				return nil, nil, err
			}
		}
		out = append(out, e)
		ultimo = Cursor{Entrega: e.CreadoEn, ID: e.ID}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if hayMas {
		return out, &ultimo, nil
	}
	return out, nil, nil
}
