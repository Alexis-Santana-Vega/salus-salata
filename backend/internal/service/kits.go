package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

type Kits struct{ db *sql.DB }

func NewKits(db *sql.DB) *Kits { return &Kits{db: db} }

// DatosKit es lo que se captura en alta y edición. La clave la pone el sistema.
type DatosKit struct {
	Nombre    string
	Elementos []DatosElemento // lista completa; nil en la edición = no se toca
}

// ClaveKit: KIT-001 (3 dígitos mínimo; crece solo si pasa de 999).
func ClaveKit(n int) string { return fmt.Sprintf("KIT-%03d", n) }

// errSinElementos: un kit es su lista; no se guarda vacío.
var errSinElementos = ErrCampo{"elementos", "Agregue al menos un elemento"}

func (s *Kits) Listar(ctx context.Context, q repository.Consulta) ([]model.Kit, int, error) {
	return repository.NewKits(s.db).Listar(ctx, q)
}

func (s *Kits) Obtener(ctx context.Context, id model.ID) (*model.Kit, error) {
	return obtenerKit(ctx, s.db, id)
}

func obtenerKit(ctx context.Context, db repository.DBTX, id model.ID) (*model.Kit, error) {
	k, err := repository.NewKits(db).PorID(ctx, id)
	if err != nil {
		return nil, err
	}
	els, err := repository.NewPlantillas(db).De(ctx, repository.DuenoKit(id))
	if err != nil {
		return nil, err
	}
	k.Elementos = &els
	return k, nil
}

// Crear: clave del consecutivo "KIT" y elementos en la misma transacción
// (si el alta falla, el número no se consume).
func (s *Kits) Crear(ctx context.Context, d DatosKit) (*model.Kit, error) {
	if len(d.Elementos) == 0 {
		return nil, errSinElementos
	}
	ahora := time.Now().UTC()
	k := model.Kit{ID: model.NuevoID(), Nombre: limpiar(d.Nombre), CreadoEn: ahora, ActualizadoEn: ahora}
	var out *model.Kit
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		n, err := repository.Siguiente(ctx, tx, "KIT")
		if err != nil {
			return err
		}
		k.Clave = ClaveKit(n)
		if err := repository.NewKits(tx).Crear(ctx, k); err != nil {
			return err
		}
		if err := guardarPlantilla(ctx, tx, repository.DuenoKit(k.ID), "elementos", d.Elementos); err != nil {
			return err
		}
		out, err = obtenerKit(ctx, tx, k.ID)
		return err
	})
	return out, err
}

func (s *Kits) Actualizar(ctx context.Context, id model.ID, d DatosKit) (*model.Kit, error) {
	if d.Elementos != nil && len(d.Elementos) == 0 {
		return nil, errSinElementos
	}
	var out *model.Kit
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := repository.NewKits(tx).Actualizar(ctx, model.Kit{ID: id, Nombre: limpiar(d.Nombre), ActualizadoEn: time.Now().UTC()}); err != nil {
			return err
		}
		if d.Elementos != nil {
			if err := guardarPlantilla(ctx, tx, repository.DuenoKit(id), "elementos", d.Elementos); err != nil {
				return err
			}
		}
		var err error
		out, err = obtenerKit(ctx, tx, id)
		return err
	})
	return out, err
}

func (s *Kits) Baja(ctx context.Context, id model.ID) error {
	return repository.NewKits(s.db).Baja(ctx, id, time.Now().UTC())
}

// Reactivar: vuelve con sus elementos (se conservaron con la baja).
func (s *Kits) Reactivar(ctx context.Context, id model.ID) (*model.Kit, error) {
	return reactivar(ctx, s.db,
		func(tx *sql.Tx, ahora time.Time) error { return repository.NewKits(tx).Reactivar(ctx, id, ahora) },
		func(tx *sql.Tx) (*model.Kit, error) { return obtenerKit(ctx, tx, id) })
}
