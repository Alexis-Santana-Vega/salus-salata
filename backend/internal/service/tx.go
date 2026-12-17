package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// enTx ejecuta fn en una transacción: si fn falla (o hay panic) se revierte
// todo; si no, se confirma. Toda operación que escribe en varios pasos, o que
// lee para luego escribir, va aquí: nada de datos a medias ni huérfanos.
func enTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// reactivar vuelve a activar un registro dado de baja y lo relee en la misma
// transacción (la respuesta es la del GET por id).
func reactivar[T any](ctx context.Context, db *sql.DB,
	activar func(tx *sql.Tx, ahora time.Time) error, leer func(tx *sql.Tx) (*T, error)) (*T, error) {
	var out *T
	err := enTx(ctx, db, func(tx *sql.Tx) error {
		if err := activar(tx, time.Now().UTC()); err != nil {
			return err
		}
		var err error
		out, err = leer(tx)
		return err
	})
	return out, err
}
