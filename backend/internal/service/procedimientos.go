package service

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

type Procedimientos struct{ db *sql.DB }

func NewProcedimientos(db *sql.DB) *Procedimientos { return &Procedimientos{db: db} }

// DatosProcedimiento es lo que se puede capturar en alta y edición.
type DatosProcedimiento struct {
	Nombre        string
	DuracionHoras *int // nil = sin duración típica
	Descripcion   string
	Plantilla     []DatosElemento // lista completa; nil = no se toca (en el alta, vacía)
}

func (d DatosProcedimiento) modelo(id model.ID, ahora time.Time) model.Procedimiento {
	return model.Procedimiento{ID: id, Nombre: limpiar(d.Nombre), DuracionHoras: d.DuracionHoras,
		Descripcion: strings.TrimSpace(d.Descripcion), CreadoEn: ahora, ActualizadoEn: ahora}
}

func (s *Procedimientos) Listar(ctx context.Context, q repository.Consulta) ([]model.Procedimiento, int, error) {
	return repository.NewProcedimientos(s.db).Listar(ctx, q)
}

func (s *Procedimientos) Obtener(ctx context.Context, id model.ID) (*model.Procedimiento, error) {
	return obtenerProcedimiento(ctx, s.db, id)
}

// obtenerProcedimiento lee el procedimiento con su plantilla.
func obtenerProcedimiento(ctx context.Context, db repository.DBTX, id model.ID) (*model.Procedimiento, error) {
	p, err := repository.NewProcedimientos(db).PorID(ctx, id)
	if err != nil {
		return nil, err
	}
	pl, err := repository.NewPlantillas(db).De(ctx, repository.DuenoProcedimiento(id))
	if err != nil {
		return nil, err
	}
	p.Plantilla = &pl
	return p, nil
}

// Crear guarda el procedimiento y su plantilla en una transacción.
func (s *Procedimientos) Crear(ctx context.Context, d DatosProcedimiento) (*model.Procedimiento, error) {
	p := d.modelo(model.NuevoID(), time.Now().UTC())
	var out *model.Procedimiento
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := repository.NewProcedimientos(tx).Crear(ctx, p); err != nil {
			return err
		}
		if err := guardarPlantilla(ctx, tx, repository.DuenoProcedimiento(p.ID), "plantilla", d.Plantilla); err != nil {
			return err
		}
		var err error
		out, err = obtenerProcedimiento(ctx, tx, p.ID)
		return err
	})
	return out, err
}

// Actualizar cambia los datos y, si llega, reemplaza la plantilla; relee en
// la misma transacción: se devuelve justo lo guardado.
func (s *Procedimientos) Actualizar(ctx context.Context, id model.ID, d DatosProcedimiento) (*model.Procedimiento, error) {
	var out *model.Procedimiento
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := repository.NewProcedimientos(tx).Actualizar(ctx, d.modelo(id, time.Now().UTC())); err != nil {
			return err
		}
		if d.Plantilla != nil {
			if err := guardarPlantilla(ctx, tx, repository.DuenoProcedimiento(id), "plantilla", d.Plantilla); err != nil {
				return err
			}
		}
		var err error
		out, err = obtenerProcedimiento(ctx, tx, id)
		return err
	})
	return out, err
}

func (s *Procedimientos) Baja(ctx context.Context, id model.ID) error {
	return repository.NewProcedimientos(s.db).Baja(ctx, id, time.Now().UTC())
}

// limpiar quita espacios de los extremos y deja uno solo entre palabras.
func limpiar(s string) string { return strings.Join(strings.Fields(s), " ") }

// Reactivar: vuelve con la plantilla que tenía (se conservó con la baja).
func (s *Procedimientos) Reactivar(ctx context.Context, id model.ID) (*model.Procedimiento, error) {
	return reactivar(ctx, s.db,
		func(tx *sql.Tx, ahora time.Time) error {
			return repository.NewProcedimientos(tx).Reactivar(ctx, id, ahora)
		},
		func(tx *sql.Tx) (*model.Procedimiento, error) { return obtenerProcedimiento(ctx, tx, id) })
}
