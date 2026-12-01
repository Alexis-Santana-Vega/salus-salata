package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Entregas y devoluciones (docs/09 §11): iniciar entrega (sale el material),
// confirmar entrega, iniciar devolución, confirmar devolución (regresa lo
// retornado y se guarda la cotización final) y cerrar. Cada paso bloquea la
// fila de la cirugía y valida su estado de origen dentro de la transacción.

// ErrFaltanRevisar: no se confirma con elementos sin revisar.
type ErrFaltanRevisar struct{ N int }

func (e ErrFaltanRevisar) Error() string {
	if e.N == 1 {
		return "Falta 1 elemento por revisar"
	}
	return fmt.Sprintf("Faltan %d elementos por revisar", e.N)
}

// ErrStock: no alcanza el stock de uno o más insumos al iniciar la entrega.
type ErrStock struct{ Faltantes []model.Choque }

func (e ErrStock) Error() string {
	if len(e.Faltantes) == 1 {
		return e.Faltantes[0].Message
	}
	return fmt.Sprintf("No hay stock suficiente de %d insumos", len(e.Faltantes))
}

// ErrItemNoEncontrado: el elemento no es de esa revisión.
var ErrItemNoEncontrado = errors.New("elemento no encontrado")

// ErrEtapaNoIniciada: se pide la revisión de una etapa que no ha empezado.
var ErrEtapaNoIniciada = errors.New("etapa no iniciada")

var nombresEstado = map[string]string{
	model.EstadoProgramada: "Programada", model.EstadoEnEntrega: "En entrega", model.EstadoEnHospital: "En hospital",
	model.EstadoDevuelta: "Devuelta", model.EstadoCerrada: "Cerrada", model.EstadoCancelada: "Cancelada",
}

// NombreEstado es el estado como lo lee el usuario.
func NombreEstado(e string) string {
	if n, ok := nombresEstado[e]; ok {
		return n
	}
	return e
}

func errEstado(estado, accion string) ErrEstado {
	return ErrEstado{fmt.Sprintf("La cirugía está %s: no se puede %s", NombreEstado(estado), accion)}
}

// SituacionEntrega: Programada → pendiente, En entrega → en curso, después → confirmada.
func SituacionEntrega(estado string) string {
	switch estado {
	case model.EstadoProgramada, model.EstadoCancelada:
		return model.SituacionPendiente
	case model.EstadoEnEntrega:
		return model.SituacionEnCurso
	}
	return model.SituacionConfirmada
}

// SituacionDevolucion: Devuelta/Cerrada → confirmada; iniciada → en curso; si no, pendiente.
func SituacionDevolucion(estado string, iniciada bool) string {
	switch {
	case estado == model.EstadoDevuelta || estado == model.EstadoCerrada:
		return model.SituacionConfirmada
	case iniciada:
		return model.SituacionEnCurso
	}
	return model.SituacionPendiente
}

// MovimientosDia arma la lista del día: por cada cirugía de la fecha su
// entrega y su devolución; de días anteriores (solo vienen si la fecha es
// hoy) las entregas sin confirmar y las devoluciones de cirugías en hospital,
// como atrasadas. Ordenada por fecha y hora.
func MovimientosDia(filas []repository.FilaDia, fecha time.Time) []model.MovimientoDia {
	type mov struct {
		m  model.MovimientoDia
		en time.Time
	}
	var movs []mov
	dia := fecha.Format("2006-01-02")
	for _, f := range filas {
		base := model.MovimientoDia{CirugiaID: f.CirugiaID, Folio: f.Folio, Procedimiento: f.Procedimiento,
			Hospital: f.Hospital, Fecha: f.Fecha.Format("2006-01-02"), Estado: f.Estado}
		atrasada := base.Fecha < dia
		ent := base
		ent.Tipo, ent.Hora, ent.Atrasada = model.EtapaEntrega, f.Entrega.In(model.ZonaNegocio).Format("15:04"), atrasada
		ent.Situacion = SituacionEntrega(f.Estado)
		ent.Revisados, ent.Total = f.RevEntrega, f.TotEntrega
		if f.TotEntrega == 0 {
			ent.Total = f.Equipos + f.Insumos + f.Personal
		}
		dev := base
		dev.Tipo, dev.Hora, dev.Atrasada = model.EtapaDevolucion, f.Devolucion.In(model.ZonaNegocio).Format("15:04"), atrasada
		dev.Situacion = SituacionDevolucion(f.Estado, f.DevolucionIniciada)
		dev.Revisados, dev.Total = f.RevDevolucion, f.TotDevolucion
		if f.TotDevolucion == 0 {
			dev.Total = f.Equipos + f.Insumos
		}
		if !atrasada || f.Estado == model.EstadoProgramada || f.Estado == model.EstadoEnEntrega {
			movs = append(movs, mov{ent, f.Entrega})
		}
		if !atrasada || f.Estado == model.EstadoEnHospital {
			movs = append(movs, mov{dev, f.Devolucion})
		}
	}
	sort.SliceStable(movs, func(i, j int) bool { return movs[i].en.Before(movs[j].en) })
	out := make([]model.MovimientoDia, len(movs))
	for i, x := range movs {
		out[i] = x.m
	}
	return out
}

// RetornadosValidos: de 0 a las piezas llevadas.
func RetornadosValidos(retornados, llevados int) bool {
	return retornados >= 0 && retornados <= llevados
}

// FaltantesStock revisa que el stock alcance para cada insumo llevado; el
// campo es "insumos.N" (orden en la cirugía).
func FaltantesStock(llevados []repository.Llevado, stock map[model.ID]int) []model.Choque {
	var out []model.Choque
	for i, l := range llevados {
		if hay := stock[l.InsumoID]; hay < l.Llevados {
			out = append(out, model.Choque{Field: fmt.Sprintf("insumos.%d", i),
				Message: fmt.Sprintf("Stock insuficiente de %s: hay %d, se llevan %d", l.Descripcion, hay, l.Llevados)})
		}
	}
	return out
}

// CotizacionFinal: el equipo igual que la inicial; cada insumo por las piezas
// consumidas (llevadas − retornadas) al precio de la inicial. Un insumo sin
// consumo conserva su renglón con importe 0.
func CotizacionFinal(inicial []repository.ConceptoFila, retornados map[model.ID]int) []repository.ConceptoFila {
	out := make([]repository.ConceptoFila, 0, len(inicial))
	for _, k := range inicial {
		if k.Tipo == model.ItemInsumo {
			k.Cantidad -= int64(retornados[k.InsumoID])
			if k.Cantidad < 0 {
				k.Cantidad = 0
			}
			k.Importe = k.Cantidad * k.PrecioUnitario
		}
		out = append(out, k)
	}
	return out
}

// etapaAbierta: la entrega se revisa En entrega; la devolución En hospital ya iniciada.
func etapaAbierta(f repository.Flujo, etapa string) bool {
	if etapa == model.EtapaEntrega {
		return f.Estado == model.EstadoEnEntrega
	}
	return f.Estado == model.EstadoEnHospital && f.DevolucionIniciada
}

// Dia: lista de entregas y devoluciones de la fecha (con atrasadas si es hoy).
func (s *Cirugias) Dia(ctx context.Context, fecha time.Time) ([]model.MovimientoDia, error) {
	filas, err := repository.NewCirugias(s.db).Dia(ctx, fecha, fecha.Equal(model.Hoy()))
	if err != nil {
		return nil, err
	}
	return MovimientosDia(filas, fecha), nil
}

// revision arma la revisión de la etapa con sus elementos.
func revision(ctx context.Context, db repository.DBTX, id model.ID, etapa string) (*model.Revision, error) {
	repo := repository.NewCirugias(db)
	f, err := repo.LeerFlujo(ctx, id, false)
	if err != nil {
		return nil, err
	}
	v, err := repo.Revision(ctx, id, etapa)
	if errors.Is(err, repository.ErrNoEncontrado) {
		return nil, ErrEtapaNoIniciada
	}
	if err != nil {
		return nil, err
	}
	if v.Items, err = repo.Items(ctx, id, etapa, model.ID{}); err != nil {
		return nil, err
	}
	v.Total = len(v.Items)
	for _, x := range v.Items {
		if x.Revisado {
			v.Revisados++
		}
	}
	v.Confirmable = etapaAbierta(f, etapa) && v.Revisados == v.Total
	return v, nil
}

// Revision: GET de la revisión de una etapa (404 si no se ha iniciado).
func (s *Cirugias) Revision(ctx context.Context, id model.ID, etapa string) (*model.Revision, error) {
	return revision(ctx, s.db, id, etapa)
}

// IniciarEntrega: solo Programada y con todas las unidades asignadas. Valida
// y descuenta el stock de los insumos, crea la revisión (unidades, insumos y
// personal) y pasa a En entrega. Todo o nada.
func (s *Cirugias) IniciarEntrega(ctx context.Context, id, usuario model.ID) (*model.Revision, error) {
	ahora := time.Now().UTC()
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		f, err := repo.LeerFlujo(ctx, id, true)
		if err != nil {
			return err
		}
		if f.Estado != model.EstadoProgramada {
			return errEstado(f.Estado, "iniciar la entrega")
		}
		sin, err := repo.SinUnidad(ctx, id)
		if err != nil {
			return err
		}
		if sin > 0 {
			return ErrEstado{"Hay equipo sin unidad asignada: reprograma la cirugía antes de iniciar la entrega"}
		}
		llevados, err := repo.InsumosLlevados(ctx, id)
		if err != nil {
			return err
		}
		ids := make([]model.ID, len(llevados))
		for i, l := range llevados {
			ids[i] = l.InsumoID
		}
		stock, err := repo.BloquearStock(ctx, ids)
		if err != nil {
			return err
		}
		if faltan := FaltantesStock(llevados, stock); len(faltan) > 0 {
			return ErrStock{faltan}
		}
		// Una SALIDA por insumo, con la cirugía (el stock solo cambia con un movimiento).
		ins := repository.NewInsumos(tx)
		for _, l := range llevados {
			if _, err := ins.Mover(ctx, repository.Movimiento{InsumoID: l.InsumoID, Tipo: model.MovSalida, Cantidad: -l.Llevados,
				CirugiaID: id, UsuarioID: usuario, Fecha: ahora}); err != nil {
				return err
			}
		}
		renglones, err := repo.Renglones(ctx, id, true)
		if err != nil {
			return err
		}
		if err := repo.CrearItems(ctx, id, model.EtapaEntrega, renglones); err != nil {
			return err
		}
		if err := repo.IniciarEntrega(ctx, id, usuario, ahora); err != nil {
			return err
		}
		return registrar(ctx, tx, id, model.HistorialEstado, "Entrega iniciada: el material salió del almacén",
			CambioEstado(model.EstadoProgramada, model.EstadoEnEntrega), usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Revision(ctx, id, model.EtapaEntrega)
}

// IniciarDevolucion: solo En hospital. Si ya se inició, devuelve la misma
// revisión. Crea la revisión de unidades e insumos (0 retornados).
func (s *Cirugias) IniciarDevolucion(ctx context.Context, id, usuario model.ID) (*model.Revision, error) {
	ahora := time.Now().UTC()
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		f, err := repo.LeerFlujo(ctx, id, true)
		if err != nil {
			return err
		}
		if f.Estado != model.EstadoEnHospital {
			return errEstado(f.Estado, "iniciar la devolución")
		}
		if f.DevolucionIniciada {
			return nil
		}
		renglones, err := repo.Renglones(ctx, id, false)
		if err != nil {
			return err
		}
		if err := repo.CrearItems(ctx, id, model.EtapaDevolucion, renglones); err != nil {
			return err
		}
		if err := repo.IniciarDevolucion(ctx, id, usuario, ahora); err != nil {
			return err
		}
		return registrar(ctx, tx, id, model.HistorialEstado, "Devolución iniciada", nil, usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Revision(ctx, id, model.EtapaDevolucion)
}

// abrirRevision bloquea la cirugía y valida que la etapa esté iniciada y
// abierta (404 si no se inició; 409 con el estado si ya no se puede cambiar).
func abrirRevision(ctx context.Context, repo *repository.Cirugias, id model.ID, etapa string) error {
	f, err := repo.LeerFlujo(ctx, id, true)
	if err != nil {
		return err
	}
	iniciada := f.EntregaIniciada
	if etapa == model.EtapaDevolucion {
		iniciada = f.DevolucionIniciada
	}
	if !iniciada {
		return ErrEtapaNoIniciada
	}
	if !etapaAbierta(f, etapa) {
		accion := "cambiar la revisión de la entrega"
		if etapa == model.EtapaDevolucion {
			accion = "cambiar la revisión de la devolución"
		}
		return errEstado(f.Estado, accion)
	}
	return nil
}

// itemRevision relee un elemento con la forma del GET de la revisión.
func itemRevision(ctx context.Context, repo *repository.Cirugias, id model.ID, etapa string, item model.ID) (*model.ItemRevision, error) {
	items, err := repo.Items(ctx, id, etapa, item)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrItemNoEncontrado
	}
	return &items[0], nil
}

// MarcarItem guarda el check de un elemento (y los retornados de un insumo
// en la devolución) mientras la etapa está abierta.
func (s *Cirugias) MarcarItem(ctx context.Context, id model.ID, etapa string, item model.ID, revisado bool, retornados *int, usuario model.ID) (*model.ItemRevision, error) {
	var out *model.ItemRevision
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		if err := abrirRevision(ctx, repo, id, etapa); err != nil {
			return err
		}
		x, err := repo.ItemDe(ctx, id, etapa, item)
		if errors.Is(err, repository.ErrNoEncontrado) {
			return ErrItemNoEncontrado
		}
		if err != nil {
			return err
		}
		if retornados != nil {
			if x.Tipo != model.ItemInsumo || etapa != model.EtapaDevolucion {
				return ErrCampo{"retornados", "Las piezas retornadas solo se capturan en los insumos de la devolución"}
			}
			if !RetornadosValidos(*retornados, x.Llevados) {
				return ErrCampo{"retornados", fmt.Sprintf("Debe estar entre 0 y %d", x.Llevados)}
			}
		}
		if err := repo.MarcarItem(ctx, item, revisado, retornados, model.MetodoManual, usuario, time.Now().UTC()); err != nil {
			return err
		}
		out, err = itemRevision(ctx, repo, id, etapa, item)
		return err
	})
	return out, err
}

// ErrCodigoAjeno: el código leído no es de ningún elemento de la revisión.
type ErrCodigoAjeno struct{ Codigo, Etapa string }

func (e ErrCodigoAjeno) Error() string {
	if e.Etapa == model.EtapaDevolucion {
		return fmt.Sprintf("El código %s no pertenece a esta devolución", e.Codigo)
	}
	return fmt.Sprintf("El código %s no pertenece a esta entrega", e.Codigo)
}

// NormalizarCodigo: el código leído sin espacios alrededor y en mayúsculas.
func NormalizarCodigo(codigo string) string { return strings.ToUpper(strings.TrimSpace(codigo)) }

// Escanear marca por escaneo el elemento de la revisión con ese código
// (docs/09 §17). Si ya estaba revisado no cambia nada y lo avisa. Misma
// transacción y validaciones que el check manual.
func (s *Cirugias) Escanear(ctx context.Context, id model.ID, etapa, codigo string, usuario model.ID) (*model.Escaneo, error) {
	codigo = NormalizarCodigo(codigo)
	out := &model.Escaneo{}
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		if err := abrirRevision(ctx, repo, id, etapa); err != nil {
			return err
		}
		item, revisado, err := repo.ItemPorCodigo(ctx, id, etapa, codigo)
		if errors.Is(err, repository.ErrNoEncontrado) {
			return ErrCodigoAjeno{codigo, etapa}
		}
		if err != nil {
			return err
		}
		out.YaRevisado = revisado
		if !revisado {
			if err := repo.MarcarItem(ctx, item, true, nil, model.MetodoEscaneo, usuario, time.Now().UTC()); err != nil {
				return err
			}
		}
		x, err := itemRevision(ctx, repo, id, etapa, item)
		if err != nil {
			return err
		}
		out.Item = *x
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ConfirmarEntrega: solo En entrega y con todo revisado. Marca las unidades
// como entregadas, guarda quién recibe y pasa a En hospital.
func (s *Cirugias) ConfirmarEntrega(ctx context.Context, id model.ID, recibe string, usuario model.ID) (*model.Cirugia, error) {
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		f, err := repo.LeerFlujo(ctx, id, true)
		if err != nil {
			return err
		}
		if f.Estado != model.EstadoEnEntrega {
			return errEstado(f.Estado, "confirmar la entrega")
		}
		n, err := repo.FaltanRevisar(ctx, id, model.EtapaEntrega)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrFaltanRevisar{n}
		}
		ahora := time.Now().UTC()
		if err := repo.ConfirmarEntrega(ctx, id, usuario, recibe, ahora); err != nil {
			return err
		}
		return registrar(ctx, tx, id, model.HistorialEstado, "Entrega confirmada · recibió "+recibe,
			CambioEstado(model.EstadoEnEntrega, model.EstadoEnHospital), usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Obtener(ctx, id)
}

// ConfirmarDevolucion: solo En hospital con la devolución iniciada y todo
// revisado. Guarda los retornados, los regresa al stock, marca las unidades
// como devueltas, guarda la cotización final y pasa a Devuelta.
func (s *Cirugias) ConfirmarDevolucion(ctx context.Context, id model.ID, entrega string, usuario model.ID) (*model.Cirugia, error) {
	ahora := time.Now().UTC()
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		f, err := repo.LeerFlujo(ctx, id, true)
		if err != nil {
			return err
		}
		if f.Estado != model.EstadoEnHospital {
			return errEstado(f.Estado, "confirmar la devolución")
		}
		if !f.DevolucionIniciada {
			return ErrEstado{"Primero inicia la devolución"}
		}
		n, err := repo.FaltanRevisar(ctx, id, model.EtapaDevolucion)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrFaltanRevisar{n}
		}
		retornados, err := repo.Retornados(ctx, id)
		if err != nil {
			return err
		}
		// Un RETORNO por insumo con piezas retornadas, en orden estable.
		ids := make([]model.ID, 0, len(retornados))
		for ins, r := range retornados {
			if r > 0 {
				ids = append(ids, ins)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
		insumos := repository.NewInsumos(tx)
		for _, ins := range ids {
			if _, err := insumos.Mover(ctx, repository.Movimiento{InsumoID: ins, Tipo: model.MovRetorno, Cantidad: retornados[ins],
				CirugiaID: id, UsuarioID: usuario, Fecha: ahora}); err != nil {
				return err
			}
		}
		inicial, err := repo.Conceptos(ctx, id, "INICIAL")
		if err != nil {
			return err
		}
		final := CotizacionFinal(inicial, retornados)
		if err := repo.GuardarConceptos(ctx, id, "FINAL", final); err != nil {
			return err
		}
		if err := repo.ConfirmarDevolucion(ctx, id, usuario, entrega, ahora); err != nil {
			return err
		}
		// Total de la final con los gastos cobrables, como se lee en la ficha.
		gastos, err := repository.NewGastos(tx).DeCirugia(ctx, id)
		if err != nil {
			return err
		}
		var total int64
		for _, k := range append(final, repository.ConceptosGasto(gastos)...) {
			total += k.Importe
		}
		return registrar(ctx, tx, id, model.HistorialEstado, "Devolución confirmada · entregó "+entrega+" · cotización final "+Dinero(total),
			CambioEstado(model.EstadoEnHospital, model.EstadoDevuelta), usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Obtener(ctx, id)
}

// Cerrar: solo Devuelta → Cerrada (cuenta un uso por unidad).
func (s *Cirugias) Cerrar(ctx context.Context, id, usuario model.ID) (*model.Cirugia, error) {
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		f, err := repo.LeerFlujo(ctx, id, true)
		if err != nil {
			return err
		}
		if f.Estado != model.EstadoDevuelta {
			return errEstado(f.Estado, "cerrar")
		}
		ahora := time.Now().UTC()
		if err := repo.Cerrar(ctx, id, usuario, ahora); err != nil {
			return err
		}
		return registrar(ctx, tx, id, model.HistorialEstado, "Cirugía cerrada",
			CambioEstado(model.EstadoDevuelta, model.EstadoCerrada), usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Obtener(ctx, id)
}
