package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

type Insumos struct{ db *sql.DB }

func NewInsumos(db *sql.DB) *Insumos { return &Insumos{db: db} }

// DatosInsumo es lo que se captura en alta y edición. StockActual solo
// cuenta en el alta (entra como "Carga inicial"); en la edición se ignora.
type DatosInsumo struct {
	Descripcion, Unidad, CodigoBarras string
	Precio                            float64
	StockActual, StockMinimo          int
	Notas                             string    // opcional
	TipoMaterialID, ProveedorID       *model.ID // opcionales
}

func (d DatosInsumo) modelo(id model.ID) model.Insumo {
	i := model.Insumo{ID: id, Descripcion: limpiar(d.Descripcion),
		Unidad: d.Unidad, Precio: d.Precio, CodigoBarras: strings.ToUpper(limpiar(d.CodigoBarras)),
		StockMinimo: d.StockMinimo}
	if d.TipoMaterialID != nil {
		i.TipoMaterial = &model.Ref{ID: *d.TipoMaterialID}
	}
	if n := limpiar(d.Notas); n != "" {
		i.Notas = &n
	}
	if d.ProveedorID != nil {
		i.Proveedor = &model.ProveedorRef{ID: *d.ProveedorID}
	}
	return i
}

// NotaCargaInicial: nota de la entrada con el stock del alta (y de la migración 0026).
const NotaCargaInicial = "Carga inicial"

func (s *Insumos) Listar(ctx context.Context, q repository.Consulta, f repository.FiltroInsumos) ([]model.Insumo, int, error) {
	return repository.NewInsumos(s.db).Listar(ctx, q, f)
}

func (s *Insumos) Obtener(ctx context.Context, id model.ID) (*model.Insumo, error) {
	return repository.NewInsumos(s.db).PorID(ctx, id)
}

// PorCodigo: insumo activo por código de barras o clave (lector, docs/09 §17).
func (s *Insumos) PorCodigo(ctx context.Context, codigo string) (*model.Insumo, error) {
	return repository.NewInsumos(s.db).PorCodigo(ctx, NormalizarCodigo(codigo))
}

// Crear genera la clave (INS-0001), la reserva en CLAVE_CATALOGO, da de alta
// el insumo y, si trae stock, su entrada "Carga inicial", en UNA transacción.
func (s *Insumos) Crear(ctx context.Context, d DatosInsumo, usuario model.ID) (*model.Insumo, error) {
	i := d.modelo(model.NuevoID())
	i.CreadoEn = time.Now().UTC()
	i.ActualizadoEn = i.CreadoEn
	var out *model.Insumo
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewInsumos(tx)
		if err := validarInsumo(ctx, tx, d, nil); err != nil {
			return err
		}
		n, err := repository.Siguiente(ctx, tx, "INSUMO")
		if err != nil {
			return err
		}
		i.Clave = fmt.Sprintf("INS-%04d", n)
		if err := repo.ReservarClave(ctx, i.Clave); err != nil {
			return err
		}
		if err := repo.Crear(ctx, i); err != nil {
			return err
		}
		if d.StockActual > 0 {
			if _, err := repo.Mover(ctx, repository.Movimiento{InsumoID: i.ID, Tipo: model.MovEntrada, Cantidad: d.StockActual,
				Nota: NotaCargaInicial, UsuarioID: usuario, Fecha: i.CreadoEn}); err != nil {
				return err
			}
		}
		out, err = repo.PorID(ctx, i.ID)
		return err
	})
	return out, err
}

// Actualizar cambia los datos (ni la clave ni el stock cambian) y relee en
// UNA transacción.
func (s *Insumos) Actualizar(ctx context.Context, id model.ID, d DatosInsumo) (*model.Insumo, error) {
	i := d.modelo(id)
	i.ActualizadoEn = time.Now().UTC()
	var out *model.Insumo
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewInsumos(tx)
		actual, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		if !actual.Activo {
			return repository.ErrNoEncontrado
		}
		if err := validarInsumo(ctx, tx, d, actual); err != nil {
			return err
		}
		if err := repo.Actualizar(ctx, i); err != nil {
			return err
		}
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

// Baja lógica: la clave sigue reservada (no se reusa).
func (s *Insumos) Baja(ctx context.Context, id model.ID) error {
	return repository.NewInsumos(s.db).Baja(ctx, id, time.Now().UTC())
}

// mover registra un movimiento manual (entrada o ajuste) y devuelve el insumo.
func (s *Insumos) mover(ctx context.Context, m repository.Movimiento) (*model.Insumo, error) {
	m.Fecha = time.Now().UTC()
	var out *model.Insumo
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewInsumos(tx)
		if _, err := repo.Mover(ctx, m); err != nil {
			return err
		}
		var err error
		out, err = repo.PorID(ctx, m.InsumoID)
		return err
	})
	return out, err
}

// Entrada suma piezas al stock (cantidad ≥ 1, nota opcional) con el método
// de captura (MANUAL si viene vacío, o ESCANEO).
func (s *Insumos) Entrada(ctx context.Context, id model.ID, cantidad int, nota, metodo string, usuario model.ID) (*model.Insumo, error) {
	if metodo == "" {
		metodo = model.MetodoManual
	}
	return s.mover(ctx, repository.Movimiento{InsumoID: id, Tipo: model.MovEntrada, Cantidad: cantidad, Nota: limpiar(nota), Metodo: metodo, UsuarioID: usuario})
}

// Ajuste suma o resta piezas con un motivo; no deja el stock negativo ni
// por debajo de lo apartado (repository.ErrSaldo).
func (s *Insumos) Ajuste(ctx context.Context, id model.ID, cantidad int, motivo string, usuario model.ID) (*model.Insumo, error) {
	return s.mover(ctx, repository.Movimiento{InsumoID: id, Tipo: model.MovAjuste, Cantidad: cantidad, Nota: limpiar(motivo), UsuarioID: usuario})
}

// Movimientos: del insumo (que debe existir) o de todos si InsumoID es nil.
func (s *Insumos) Movimientos(ctx context.Context, f repository.FiltroMovimientos) ([]model.MovimientoInsumo, *repository.Cursor, error) {
	repo := repository.NewInsumos(s.db)
	if f.InsumoID != nil {
		if _, err := repo.PorID(ctx, *f.InsumoID); err != nil {
			return nil, nil, err
		}
	}
	return repo.Movimientos(ctx, f)
}

// InicioMes: el día 1 del mes en curso (México) como instante.
func InicioMes(hoy time.Time) time.Time {
	return time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, model.ZonaNegocio).UTC()
}

// Resumen: mosaicos del inventario, con lo movido en el mes en curso.
func (s *Insumos) Resumen(ctx context.Context) (*model.ResumenInventario, error) {
	hoy := model.Hoy()
	r, err := repository.NewInsumos(s.db).Resumen(ctx, InicioMes(hoy))
	if err != nil {
		return nil, err
	}
	r.Mes.Desde = time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	return r, nil
}

// validarInsumo: proveedor y tipo de material activos (o los que ya tenía).
func validarInsumo(ctx context.Context, tx *sql.Tx, d DatosInsumo, actual *model.Insumo) error {
	var prov, tipo *model.Ref
	if actual != nil {
		prov, tipo = actual.Proveedor, actual.TipoMaterial
	}
	if err := validarProveedor(ctx, tx, d.ProveedorID, model.SurteInsumo, prov); err != nil {
		return err
	}
	return validarRef(ctx, tx, repository.TablaTiposMaterial, d.TipoMaterialID, tipo, "tipoMaterialId", "Elige un tipo de material activo")
}

// Reactivar: vuelve con el stock que tenía (la baja no lo toca).
func (s *Insumos) Reactivar(ctx context.Context, id model.ID) (*model.Insumo, error) {
	return reactivar(ctx, s.db,
		func(tx *sql.Tx, ahora time.Time) error { return repository.NewInsumos(tx).Reactivar(ctx, id, ahora) },
		func(tx *sql.Tx) (*model.Insumo, error) { return repository.NewInsumos(tx).PorID(ctx, id) })
}
