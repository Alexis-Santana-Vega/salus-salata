package service

import (
	"context"
	"database/sql"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Catalogos de solo nombre (tipos de material, categorías de gasto): CRUD con
// baja lógica. Dar de baja uno con registros ligados está permitido: lo
// conservan, pero ya no se elige en registros nuevos.
type Catalogos struct {
	db *sql.DB
	t  repository.TablaCatalogo
}

func NewTiposMaterial(db *sql.DB) *Catalogos {
	return &Catalogos{db: db, t: repository.TablaTiposMaterial}
}

func NewCategoriasGasto(db *sql.DB) *Catalogos {
	return &Catalogos{db: db, t: repository.TablaCategoriasGasto}
}

func (s *Catalogos) Listar(ctx context.Context, q repository.Consulta) ([]model.CatalogoSimple, int, error) {
	return repository.NewCatalogos(s.db, s.t).Listar(ctx, q)
}

func (s *Catalogos) Obtener(ctx context.Context, id model.ID) (*model.CatalogoSimple, error) {
	return repository.NewCatalogos(s.db, s.t).PorID(ctx, id)
}

func (s *Catalogos) Crear(ctx context.Context, nombre string) (*model.CatalogoSimple, error) {
	ahora := time.Now().UTC()
	c := model.CatalogoSimple{ID: model.NuevoID(), Nombre: limpiar(nombre), Activo: true, CreadoEn: ahora, ActualizadoEn: ahora}
	if err := repository.NewCatalogos(s.db, s.t).Crear(ctx, c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Catalogos) Actualizar(ctx context.Context, id model.ID, nombre string) (*model.CatalogoSimple, error) {
	var out *model.CatalogoSimple
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCatalogos(tx, s.t)
		if err := repo.Actualizar(ctx, model.CatalogoSimple{ID: id, Nombre: limpiar(nombre), ActualizadoEn: time.Now().UTC()}); err != nil {
			return err
		}
		var err error
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

func (s *Catalogos) Baja(ctx context.Context, id model.ID) error {
	return repository.NewCatalogos(s.db, s.t).Baja(ctx, id, time.Now().UTC())
}

// validarRef: el registro elegido debe estar activo, salvo que sea el que ya
// tenía (actual). nil = sin elegir.
func validarRef(ctx context.Context, db repository.DBTX, t repository.TablaCatalogo, id *model.ID, actual *model.Ref, campo, msg string) error {
	if id == nil || (actual != nil && actual.ID == *id) {
		return nil
	}
	ok, err := repository.NewCatalogos(db, t).Activo(ctx, *id)
	if err == nil && !ok {
		return ErrCampo{campo, msg}
	}
	return err
}

func (s *Catalogos) Reactivar(ctx context.Context, id model.ID) (*model.CatalogoSimple, error) {
	return reactivar(ctx, s.db,
		func(tx *sql.Tx, ahora time.Time) error {
			return repository.NewCatalogos(tx, s.t).Reactivar(ctx, id, ahora)
		},
		func(tx *sql.Tx) (*model.CatalogoSimple, error) {
			return repository.NewCatalogos(tx, s.t).PorID(ctx, id)
		})
}
