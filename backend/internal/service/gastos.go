package service

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Gastos por cirugía (docs/09 §15): se capturan mientras la cirugía está
// Programada o En entrega; desde que se confirma la entrega (En hospital,
// Devuelta, Cerrada, Cancelada) quedan fijos (409) y la cotización congelada.
// Los cobrables se suman a la cotización al leerla.

type Gastos struct{ db *sql.DB }

func NewGastos(db *sql.DB) *Gastos { return &Gastos{db: db} }

// DatosGasto es lo que se captura (Monto en centavos). CirugiaID solo
// cuenta en el alta.
type DatosGasto struct {
	CirugiaID   model.ID
	CategoriaID model.ID
	Concepto    string
	Monto       int64
	Fecha       time.Time
	Cobrable    bool
}

// ErrGastosCerrados: la cirugía ya no acepta gastos (cotización congelada).
type ErrGastosCerrados struct{ Estado string }

func (e ErrGastosCerrados) Error() string {
	return "La cirugía está " + NombreEstado(e.Estado) + ": sus gastos ya no se pueden cambiar (la cotización está congelada)"
}

// AceptaGastos: solo Programada o En entrega.
func AceptaGastos(estado string) bool {
	return estado == model.EstadoProgramada || estado == model.EstadoEnEntrega
}

// bloquearCirugia toma el candado de la cirugía (el cierre no se cruza con
// un gasto) y revisa que acepte gastos.
func bloquearCirugia(ctx context.Context, tx *sql.Tx, id model.ID, campo string) error {
	estado, err := repository.NewCirugias(tx).BloquearCirugia(ctx, id)
	if errors.Is(err, repository.ErrNoEncontrado) && campo != "" {
		return ErrCampo{campo, "Elige una cirugía del listado"}
	}
	if err != nil {
		return err
	}
	if !AceptaGastos(estado) {
		return ErrGastosCerrados{estado}
	}
	return nil
}

func (d DatosGasto) fila(id, usuario model.ID, ahora time.Time) repository.FilaGasto {
	return repository.FilaGasto{ID: id, CirugiaID: d.CirugiaID, CreadoPor: usuario, Concepto: limpiar(d.Concepto),
		CategoriaID: d.CategoriaID, Monto: d.Monto, Fecha: d.Fecha, Cobrable: d.Cobrable, Ahora: ahora}
}

func (s *Gastos) Crear(ctx context.Context, d DatosGasto, usuario model.ID) (*model.Gasto, error) {
	var out *model.Gasto
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := bloquearCirugia(ctx, tx, d.CirugiaID, "cirugiaId"); err != nil {
			return err
		}
		if err := validarRef(ctx, tx, repository.TablaCategoriasGasto, &d.CategoriaID, nil, "categoriaId", msgCategoria); err != nil {
			return err
		}
		repo := repository.NewGastos(tx)
		g := d.fila(model.NuevoID(), usuario, time.Now().UTC())
		if err := repo.Crear(ctx, g); err != nil {
			return err
		}
		var err error
		if out, err = repo.PorID(ctx, g.ID); err != nil {
			return err
		}
		return registrar(ctx, tx, d.CirugiaID, model.HistorialGastoAlta, "Gasto registrado: "+textoGasto(out), nil, usuario, g.Ahora)
	})
	return out, err
}

// Actualizar: el gasto sigue en su cirugía (CirugiaID se ignora).
func (s *Gastos) Actualizar(ctx context.Context, id model.ID, d DatosGasto, usuario model.ID) (*model.Gasto, error) {
	var out *model.Gasto
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewGastos(tx)
		actual, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		if err := bloquearCirugia(ctx, tx, actual.CirugiaID, ""); err != nil {
			return err
		}
		if err := validarRef(ctx, tx, repository.TablaCategoriasGasto, &d.CategoriaID, &actual.Categoria, "categoriaId", msgCategoria); err != nil {
			return err
		}
		g := d.fila(id, model.ID{}, time.Now().UTC())
		if err := repo.Actualizar(ctx, g); err != nil {
			return err
		}
		if out, err = repo.PorID(ctx, id); err != nil {
			return err
		}
		return registrar(ctx, tx, actual.CirugiaID, model.HistorialGastoEdicion, "Gasto editado: "+out.Concepto,
			CambiosGasto(actual, out), usuario, g.Ahora)
	})
	return out, err
}

// Baja lógica del gasto.
func (s *Gastos) Baja(ctx context.Context, id, usuario model.ID) error {
	return enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewGastos(tx)
		actual, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		if err := bloquearCirugia(ctx, tx, actual.CirugiaID, ""); err != nil {
			return err
		}
		ahora := time.Now().UTC()
		if err := repo.Baja(ctx, id, ahora); err != nil {
			return err
		}
		return registrar(ctx, tx, actual.CirugiaID, model.HistorialGastoBaja, "Gasto borrado: "+textoGasto(actual), nil, usuario, ahora)
	})
}

func (s *Gastos) Listar(ctx context.Context, f repository.FiltroGastos) ([]model.Gasto, *repository.Cursor, error) {
	return repository.NewGastos(s.db).Listar(ctx, f)
}

// ResumenGastos arma el total del periodo y el reparto por cirugía con su
// porcentaje (1 decimal).
func ResumenGastos(desde, hasta time.Time, filas []repository.TotalCirugia) model.ResumenGastos {
	out := model.ResumenGastos{Desde: desde.Format("2006-01-02"), Hasta: hasta.Format("2006-01-02"), PorCirugia: []model.GastoCirugia{}}
	var total int64
	for _, f := range filas {
		total += f.Total
		out.Numero += f.Numero
	}
	out.Total = pesos(total)
	for _, f := range filas {
		p := 0.0
		if total > 0 {
			p = math.Round(float64(f.Total)*1000/float64(total)) / 10
		}
		out.PorCirugia = append(out.PorCirugia, model.GastoCirugia{CirugiaID: f.CirugiaID, Folio: f.Folio,
			Procedimiento: f.Procedimiento, Total: pesos(f.Total), Numero: f.Numero, Porcentaje: p})
	}
	return out
}

func (s *Gastos) Resumen(ctx context.Context, desde, hasta time.Time) (*model.ResumenGastos, error) {
	filas, err := repository.NewGastos(s.db).PorCirugia(ctx, desde, hasta)
	if err != nil {
		return nil, err
	}
	r := ResumenGastos(desde, hasta, filas)
	return &r, nil
}

// Economico: cotización final si existe (NETA), si no la inicial (ESTIMADA);
// las dos ya traen los cobrables. Ganancia = cotización − todos los gastos.
func Economico(c *model.Cirugia) model.Economico {
	cent := func(x float64) int64 { return int64(math.Round(x * 100)) }
	e := model.Economico{Tipo: model.GananciaEstimada}
	cot := cent(c.CotizacionInicial.Total)
	if c.CotizacionFinal != nil {
		cot, e.Tipo = cent(c.CotizacionFinal.Total), model.GananciaNeta
	}
	var gastos, cobrables int64
	for _, g := range c.Gastos {
		gastos += cent(g.Monto)
		if g.Cobrable {
			cobrables += cent(g.Monto)
		}
	}
	e.Cotizacion, e.Gastos, e.Cobrables, e.Ganancia = pesos(cot), pesos(gastos), pesos(cobrables), pesos(cot-gastos)
	return e
}

const msgCategoria = "Elige una categoría de gasto activa"
