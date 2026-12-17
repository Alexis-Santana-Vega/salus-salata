package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

type Proveedores struct{ db *sql.DB }

func NewProveedores(db *sql.DB) *Proveedores { return &Proveedores{db: db} }

// DatosProveedor es lo que se captura en alta y edición.
type DatosProveedor struct{ Nombre, Surte, Contacto, Telefono, Correo string }

func (d DatosProveedor) modelo(id model.ID) model.Proveedor {
	return model.Proveedor{ID: id, Nombre: limpiar(d.Nombre), Surte: d.Surte, Contacto: limpiar(d.Contacto),
		Telefono: limpiar(d.Telefono), Correo: Normalizar(d.Correo)}
}

// ligados: "2 equipos y 1 insumo".
func ligados(equipos, insumos int) string {
	plural := func(n int, uno, varios string) string {
		if n == 1 {
			return "1 " + uno
		}
		return fmt.Sprintf("%d %s", n, varios)
	}
	switch {
	case equipos > 0 && insumos > 0:
		return plural(equipos, "equipo", "equipos") + " y " + plural(insumos, "insumo", "insumos")
	case equipos > 0:
		return plural(equipos, "equipo", "equipos")
	}
	return plural(insumos, "insumo", "insumos")
}

// surteTipo: el proveedor surte ese tipo (EQUIPO o INSUMO) si es el mismo o AMBOS.
func surteTipo(surte, tipo string) bool { return surte == tipo || surte == model.SurteAmbos }

// validarProveedor revisa (con candado, dentro de la transacción del equipo
// o insumo) que el proveedor esté activo y surta ese tipo. nil = sin proveedor.
// actual es el que ya tenía el registro: conservarlo no falla aunque se haya
// dado de baja.
func validarProveedor(ctx context.Context, tx *sql.Tx, id *model.ID, tipo string, actual *model.ProveedorRef) error {
	if id == nil || (actual != nil && actual.ID == *id) {
		return nil
	}
	surte, err := repository.NewProveedores(tx).Bloquear(ctx, *id)
	if errors.Is(err, repository.ErrNoEncontrado) || (err == nil && !surteTipo(surte, tipo)) {
		que := "equipo"
		if tipo == model.SurteInsumo {
			que = "insumos"
		}
		return ErrCampo{"proveedorId", "Elige un proveedor activo que surta " + que}
	}
	return err
}

func (s *Proveedores) Listar(ctx context.Context, q repository.Consulta, surte string) ([]model.Proveedor, int, error) {
	return repository.NewProveedores(s.db).Listar(ctx, q, surte)
}

func (s *Proveedores) Obtener(ctx context.Context, id model.ID) (*model.Proveedor, error) {
	return repository.NewProveedores(s.db).PorID(ctx, id)
}

func (s *Proveedores) Crear(ctx context.Context, d DatosProveedor) (*model.Proveedor, error) {
	p := d.modelo(model.NuevoID())
	p.Activo, p.CreadoEn = true, time.Now().UTC()
	p.ActualizadoEn = p.CreadoEn
	if err := repository.NewProveedores(s.db).Crear(ctx, p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Actualizar: con candado, para que "surte" no deje fuera a equipos o
// insumos ya ligados (422 en surte). Relee en la misma transacción.
func (s *Proveedores) Actualizar(ctx context.Context, id model.ID, d DatosProveedor) (*model.Proveedor, error) {
	p := d.modelo(id)
	p.ActualizadoEn = time.Now().UTC()
	var out *model.Proveedor
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewProveedores(tx)
		if _, err := repo.Bloquear(ctx, id); err != nil {
			return err
		}
		actual, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		if !surteTipo(p.Surte, model.SurteEquipo) && actual.Equipos > 0 {
			return ErrCampo{"surte", "Está ligado a " + ligados(actual.Equipos, 0) + ": debe surtir equipo"}
		}
		if !surteTipo(p.Surte, model.SurteInsumo) && actual.Insumos > 0 {
			return ErrCampo{"surte", "Está ligado a " + ligados(0, actual.Insumos) + ": debe surtir insumos"}
		}
		if err := repo.Actualizar(ctx, p); err != nil {
			return err
		}
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

// Baja lógica (desactivar): procede aunque tenga equipo o insumos ligados;
// esos conservan su proveedor, pero ya no se puede elegir en altas ni ediciones.
func (s *Proveedores) Baja(ctx context.Context, id model.ID) error {
	return repository.NewProveedores(s.db).Baja(ctx, id, time.Now().UTC())
}

// Reactivar: vuelve a elegirse en altas y ediciones de equipo e insumos.
func (s *Proveedores) Reactivar(ctx context.Context, id model.ID) (*model.Proveedor, error) {
	return reactivar(ctx, s.db,
		func(tx *sql.Tx, ahora time.Time) error {
			return repository.NewProveedores(tx).Reactivar(ctx, id, ahora)
		},
		func(tx *sql.Tx) (*model.Proveedor, error) { return repository.NewProveedores(tx).PorID(ctx, id) })
}
