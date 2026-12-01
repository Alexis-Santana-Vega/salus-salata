package service

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

type Cirugias struct{ db *sql.DB }

func NewCirugias(db *sql.DB) *Cirugias { return &Cirugias{db: db} }

// PedidoEquipo: un modelo y cuántas unidades se piden.
type PedidoEquipo struct {
	EquipoID model.ID
	Cantidad int
}

// PedidoInsumo: un insumo y cuántas piezas se llevan.
type PedidoInsumo struct {
	InsumoID model.ID
	Piezas   int
}

// DatosCirugia es lo que se captura al programar, reprogramar o previsualizar.
// En la vista previa procedimiento, hospital y doctor pueden venir nulos.
type DatosCirugia struct {
	ProcedimientoID, HospitalID, DoctorID *model.ID
	Fecha                                 time.Time // día en México (medianoche UTC)
	Entrega, Inicio, Fin, Devolucion      int       // minutos desde las 00:00
	Personal                              []model.ID
	Equipos                               []PedidoEquipo
	Insumos                               []PedidoInsumo
}

// ErrChoque: falta alguna unidad libre o un técnico está ocupado (no se guarda).
type ErrChoque struct{ Choques []model.Choque }

func (e ErrChoque) Error() string { return "choque de horario" }

// ErrEstado: la operación no se permite en el estado actual.
type ErrEstado struct{ Mensaje string }

func (e ErrEstado) Error() string { return e.Mensaje }

// HorasCobro: la ventana es de horas completas (docs/09 §10), así que se
// cobran minutos / 60. Las fichas viejas con minutos sueltos truncan.
func HorasCobro(minutos int) int {
	if minutos <= 0 {
		return 0
	}
	return minutos / 60
}

// HorasCompletas dice si la ventana entrega → devolución dura horas exactas.
func HorasCompletas(minutos int) bool { return minutos > 0 && minutos%60 == 0 }

// Folio arma CIR-###-AA (3 dígitos mínimo; crece solo si pasa de 999).
func Folio(n, anio int) string { return fmt.Sprintf("CIR-%03d-%02d", n, anio%100) }

// OrdenHorario revisa entrega ≤ inicio < fin ≤ devolución (minutos del día)
// y que la ventana de renta sea de horas completas; devuelve un error por
// cada hora que no cumple.
func OrdenHorario(entrega, inicio, fin, devolucion int) []ErrCampo {
	var out []ErrCampo
	if inicio < entrega {
		out = append(out, ErrCampo{"inicio", "El inicio no puede ser antes de la entrega"})
	}
	if fin <= inicio {
		out = append(out, ErrCampo{"fin", "El fin debe ser después del inicio"})
	}
	if devolucion < fin {
		out = append(out, ErrCampo{"devolucion", "La devolución no puede ser antes del fin"})
	} else if !HorasCompletas(devolucion - entrega) {
		out = append(out, ErrCampo{"devolucion", "La ventana de renta debe ser de horas completas"})
	}
	return out
}

// instante convierte fecha + minutos del día (hora de México) a UTC.
func instante(fecha time.Time, minutos int) time.Time {
	y, m, d := fecha.Date()
	return time.Date(y, m, d, minutos/60, minutos%60, 0, 0, model.ZonaNegocio).UTC()
}

// asignar toma las unidades libres de un modelo (unidades ya viene sin las que
// no están disponibles por servicio): primero las que la cirugía ya tenía
// (reprogramar), luego las que no están en rojo ni con purga pendiente y al
// final esas; cada grupo por clave. Devuelve las asignadas (por clave) y los
// folios que ocupan las unidades que no se pudieron tomar.
func asignar(unidades []model.PrevUnidad, cantidad int, ocupadas map[model.ID][]string, propias map[model.ID]bool) ([]model.PrevUnidad, []string) {
	tomadas := map[model.ID]bool{}
	n := 0
	grupo := func(u model.PrevUnidad) int {
		switch {
		case propias[u.UnidadID]:
			return 0
		case !Alerta(u.SaludUnidad):
			return 1
		}
		return 2
	}
	for pasada := 0; pasada < 3; pasada++ {
		for _, u := range unidades {
			if n == cantidad {
				break
			}
			if tomadas[u.UnidadID] || grupo(u) != pasada || len(ocupadas[u.UnidadID]) > 0 {
				continue
			}
			tomadas[u.UnidadID] = true
			n++
		}
	}
	asignadas := []model.PrevUnidad{}
	folios := []string{}
	visto := map[string]bool{}
	for _, u := range unidades {
		if tomadas[u.UnidadID] {
			asignadas = append(asignadas, u)
		}
		if n < cantidad {
			for _, f := range ocupadas[u.UnidadID] {
				if !visto[f] {
					visto[f] = true
					folios = append(folios, f)
				}
			}
		}
	}
	return asignadas, folios
}

// mensajeChoqueEquipo explica por qué faltan unidades del modelo (sinServicio:
// unidades en mantenimiento o fuera de servicio en la ventana).
func mensajeChoqueEquipo(nombre string, faltan int, folios []string, sinServicio int) string {
	switch {
	case len(folios) == 0 && sinServicio > 0:
		return nombre + ": sin unidad libre (en mantenimiento o fuera de servicio)"
	case len(folios) == 0:
		return nombre + ": no tiene unidades suficientes"
	case faltan == 1:
		return fmt.Sprintf("%s: sin unidad libre (ocupada en %s)", nombre, strings.Join(folios, ", "))
	}
	return fmt.Sprintf("%s: faltan %d unidades libres (ocupadas en %s)", nombre, faltan, strings.Join(folios, ", "))
}

func pesos(c int64) float64 { return float64(c) / 100 }

// plan es el cálculo completo: lo que se muestra y lo que se guardaría.
type plan struct {
	prev    model.Previsualizacion
	detalle repository.Detalle
	ventana repository.Ventana
	// faltaStock: insumos que piden más piezas de las que hay (no bloquea la vista previa).
	faltaStock []ErrCampo
}

// mensajeStock dice cuántas piezas hay disponibles y cuántas están apartadas.
func mensajeStock(ref repository.InsumoRef) string {
	disp := max(ref.Stock-ref.Apartado, 0)
	if ref.Apartado == 0 {
		return fmt.Sprintf("Solo hay %d disponibles de %s", disp, ref.Descripcion)
	}
	return fmt.Sprintf("Solo hay %d disponibles de %s (%d apartadas en otras cirugías)", disp, ref.Descripcion, ref.Apartado)
}

// calcular valida referencias, asigna unidades, detecta choques y cotiza.
// excluir es la cirugía que se reprograma (cero en un alta).
func calcular(ctx context.Context, db repository.DBTX, d DatosCirugia, excluir model.ID) (*plan, error) {
	ahora := time.Now().UTC()
	repo := repository.NewCirugias(db)
	p := &plan{ventana: repository.Ventana{
		Entrega: instante(d.Fecha, d.Entrega), Devolucion: instante(d.Fecha, d.Devolucion), Excluir: excluir}}

	// Catálogos: deben existir y estar activos.
	for _, ref := range []struct {
		id           *model.ID
		tabla, campo string
	}{{d.ProcedimientoID, "PROCEDIMIENTO", "procedimientoId"}, {d.HospitalID, "HOSPITAL", "hospitalId"}, {d.DoctorID, "DOCTOR", "doctorId"}} {
		if ref.id == nil {
			continue
		}
		ok, err := repo.Activo(ctx, ref.tabla, *ref.id)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrCampo{ref.campo, "Elige una opción del catálogo"}
		}
	}
	tecIDs := d.Personal
	eqIDs := make([]model.ID, len(d.Equipos))
	for i, e := range d.Equipos {
		eqIDs[i] = e.EquipoID
	}
	insIDs := make([]model.ID, len(d.Insumos))
	for i, x := range d.Insumos {
		insIDs[i] = x.InsumoID
	}
	tecnicos, err := repo.Tecnicos(ctx, tecIDs)
	if err != nil {
		return nil, err
	}
	for i, t := range tecIDs {
		if _, ok := tecnicos[t]; !ok {
			return nil, ErrCampo{fmt.Sprintf("personal[%d]", i), "Elige un técnico del catálogo"}
		}
	}
	equipos, err := repo.Equipos(ctx, eqIDs, d.Fecha)
	if err != nil {
		return nil, err
	}
	for i, e := range eqIDs {
		if _, ok := equipos[e]; !ok {
			return nil, ErrCampo{fmt.Sprintf("equipos[%d].equipoId", i), "Elige un equipo del catálogo"}
		}
	}
	insumos, err := repo.Insumos(ctx, insIDs, excluir)
	if err != nil {
		return nil, err
	}
	for i, x := range insIDs {
		if _, ok := insumos[x]; !ok {
			return nil, ErrCampo{fmt.Sprintf("insumos[%d].insumoId", i), "Elige un insumo del catálogo"}
		}
	}

	// Ocupación en la ventana (sin contar la propia cirugía).
	ocupadas, err := repo.UnidadesOcupadas(ctx, eqIDs, p.ventana)
	if err != nil {
		return nil, err
	}
	tecOcupados, err := repo.TecnicosOcupados(ctx, tecIDs, p.ventana)
	if err != nil {
		return nil, err
	}
	propias := map[model.ID]bool{}
	if !excluir.IsZero() {
		if propias, err = repo.UnidadesDe(ctx, excluir); err != nil {
			return nil, err
		}
	}

	minutos := d.Devolucion - d.Entrega
	horas := HorasCobro(minutos)
	p.prev = model.Previsualizacion{MinutosRenta: minutos, HorasCobro: horas,
		Equipos: []model.PrevEquipo{}, Personal: []model.PrevPersonal{}, Choques: []model.Choque{},
		Cotizacion: model.Cotizacion{Conceptos: []model.Concepto{}}}
	p.detalle = repository.Detalle{Personal: tecIDs}
	var total int64

	for i, pe := range d.Equipos {
		ref := equipos[pe.EquipoID]
		// Solo cuentan las disponibles por servicio en la ventana (docs/09 §12).
		libres, sinServicio := []model.PrevUnidad{}, 0
		for _, u := range ref.Unidades {
			if DisponiblePorServicio(u.Servicio, u.Regreso, p.ventana.Entrega, ahora) {
				libres = append(libres, prevUnidad(u))
			} else {
				sinServicio++
			}
		}
		asignadas, folios := asignar(libres, pe.Cantidad, ocupadas, propias)
		sin := pe.Cantidad - len(asignadas)
		pv := model.PrevEquipo{EquipoID: pe.EquipoID, Clave: ref.Clave, Nombre: ref.Nombre, Cantidad: pe.Cantidad,
			CostoHora: pesos(ref.CostoHora), NumUnidades: len(ref.Unidades), Unidades: asignadas, SinUnidad: sin, Choques: []string{},
			Avisos: avisosAsignadas(asignadas)}
		if sin > 0 {
			pv.Choques = folios
			p.prev.Choques = append(p.prev.Choques, model.Choque{Field: fmt.Sprintf("equipos.%d", i),
				Message: mensajeChoqueEquipo(ref.Nombre, sin, folios, sinServicio)})
		}
		p.prev.Equipos = append(p.prev.Equipos, pv)
		for _, u := range asignadas {
			p.detalle.Equipos = append(p.detalle.Equipos, repository.RenglonEquipo{EquipoID: pe.EquipoID, UnidadID: u.UnidadID})
		}
		cant := int64(horas * pe.Cantidad)
		k := repository.ConceptoFila{Tipo: "EQUIPO", EquipoID: pe.EquipoID, Descripcion: ref.Nombre, Unidad: "HORA",
			Cantidad: cant, PrecioUnitario: ref.CostoHora, Importe: cant * ref.CostoHora}
		p.detalle.Conceptos = append(p.detalle.Conceptos, k)
		total += k.Importe
	}

	for i, t := range tecIDs {
		ref := tecnicos[t]
		folios := tecOcupados[t]
		if folios == nil {
			folios = []string{}
		}
		p.prev.Personal = append(p.prev.Personal, model.PrevPersonal{TecnicoID: t, Nombre: ref.Nombre, Puesto: ref.Puesto, Choques: folios})
		if len(folios) > 0 {
			p.prev.Choques = append(p.prev.Choques, model.Choque{Field: fmt.Sprintf("personal.%d", i),
				Message: fmt.Sprintf("%s ya está en %s", ref.Nombre, strings.Join(folios, ", "))})
		}
	}

	for i, x := range d.Insumos {
		ref := insumos[x.InsumoID]
		// Disponible = stock − apartado en otras cirugías programadas.
		if disp := ref.Stock - ref.Apartado; x.Piezas > disp {
			p.faltaStock = append(p.faltaStock, ErrCampo{fmt.Sprintf("insumos[%d].piezas", i), mensajeStock(ref)})
		}
		p.detalle.Insumos = append(p.detalle.Insumos, repository.RenglonInsumo{InsumoID: x.InsumoID, Piezas: x.Piezas})
		k := repository.ConceptoFila{Tipo: "INSUMO", InsumoID: x.InsumoID, Descripcion: ref.Descripcion, Unidad: "PIEZA",
			Cantidad: int64(x.Piezas), PrecioUnitario: ref.Precio, Importe: int64(x.Piezas) * ref.Precio}
		p.detalle.Conceptos = append(p.detalle.Conceptos, k)
		total += k.Importe
	}

	for _, k := range p.detalle.Conceptos {
		c := model.Concepto{Tipo: k.Tipo, Descripcion: k.Descripcion, Unidad: k.Unidad,
			Cantidad: float64(k.Cantidad), PrecioUnitario: pesos(k.PrecioUnitario), Importe: pesos(k.Importe)}
		if k.Tipo == "EQUIPO" {
			id := k.EquipoID
			c.EquipoID = &id
		} else {
			id := k.InsumoID
			c.InsumoID = &id
		}
		p.prev.Cotizacion.Conceptos = append(p.prev.Cotizacion.Conceptos, c)
	}
	p.prev.Cotizacion.Total = pesos(total)
	return p, nil
}

// Previsualizar calcula horas, unidades, choques y cotización sin guardar.
// cirugia (opcional) es la que se reprograma: no choca consigo misma.
func (s *Cirugias) Previsualizar(ctx context.Context, d DatosCirugia, cirugia *model.ID) (*model.Previsualizacion, error) {
	var excluir model.ID
	if cirugia != nil {
		excluir = *cirugia
	}
	p, err := calcular(ctx, s.db, d, excluir)
	if err != nil {
		return nil, err
	}
	// Al reprogramar, los gastos cobrables de la cirugía también suman.
	if cirugia != nil {
		gastos, err := repository.NewGastos(s.db).DeCirugia(ctx, *cirugia)
		if err != nil {
			return nil, err
		}
		for _, k := range repository.CotizacionDe(repository.ConceptosGasto(gastos)).Conceptos {
			p.prev.Cotizacion.Conceptos = append(p.prev.Cotizacion.Conceptos, k)
			p.prev.Cotizacion.Total = pesos(int64(math.Round(p.prev.Cotizacion.Total*100)) + int64(math.Round(k.Importe*100)))
		}
	}
	return &p.prev, nil
}

func (s *Cirugias) Obtener(ctx context.Context, id model.ID) (*model.Cirugia, error) {
	c, err := repository.NewCirugias(s.db).PorID(ctx, id)
	if err != nil {
		return nil, err
	}
	c.HorasCobro = HorasCobro(c.MinutosRenta)
	e := Economico(c)
	c.Economico = &e
	c.AceptaGastos = AceptaGastos(c.Estado)
	return c, nil
}

func (s *Cirugias) Listar(ctx context.Context, f repository.FiltroCirugias) ([]model.CirugiaResumen, *repository.Cursor, error) {
	return repository.NewCirugias(s.db).Listar(ctx, f)
}

func (d DatosCirugia) fila(id model.ID, ahora time.Time) repository.Fila {
	return repository.Fila{ID: id, ProcedimientoID: *d.ProcedimientoID, HospitalID: *d.HospitalID, DoctorID: *d.DoctorID,
		Fecha: d.Fecha, Entrega: instante(d.Fecha, d.Entrega), Inicio: instante(d.Fecha, d.Inicio),
		Fin: instante(d.Fecha, d.Fin), Devolucion: instante(d.Fecha, d.Devolucion), Ahora: ahora}
}

// equiposPedidos son los modelos a bloquear antes de asignar unidades.
func (d DatosCirugia) equiposPedidos() []model.ID {
	ids := make([]model.ID, len(d.Equipos))
	for i, e := range d.Equipos {
		ids[i] = e.EquipoID
	}
	return ids
}

// insumosPedidos son los insumos a bloquear antes de calcular lo apartado.
func (d DatosCirugia) insumosPedidos() []model.ID {
	ids := make([]model.ID, len(d.Insumos))
	for i, x := range d.Insumos {
		ids[i] = x.InsumoID
	}
	return ids
}

// Crear programa la cirugía en UNA transacción: bloquea los modelos pedidos,
// asigna unidades, rechaza choques (409), genera el folio y guarda todo con su
// cotización inicial. Si algo falla no se consume el folio.
func (s *Cirugias) Crear(ctx context.Context, d DatosCirugia, usuario model.ID) (*model.Cirugia, error) {
	id, ahora := model.NuevoID(), time.Now().UTC()
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		if err := repo.BloquearEquipos(ctx, d.equiposPedidos()); err != nil {
			return err
		}
		if err := repo.BloquearInsumos(ctx, d.insumosPedidos()); err != nil {
			return err
		}
		p, err := calcular(ctx, tx, d, model.ID{})
		if err != nil {
			return err
		}
		if len(p.prev.Choques) > 0 {
			return ErrChoque{p.prev.Choques}
		}
		if len(p.faltaStock) > 0 {
			return p.faltaStock[0]
		}
		anio := ahora.In(model.ZonaNegocio).Year()
		n, err := repo.SiguienteFolio(ctx, anio)
		if err != nil {
			return err
		}
		f := d.fila(id, ahora)
		f.Folio, f.CreadoPor = Folio(n, anio), usuario
		if err := repo.Crear(ctx, f); err != nil {
			return err
		}
		if err := repo.GuardarDetalle(ctx, id, p.detalle); err != nil {
			return err
		}
		var total int64
		for _, k := range p.detalle.Conceptos {
			total += k.Importe
		}
		return registrar(ctx, tx, id, model.HistorialAlta, "Cirugía programada · cotización inicial "+Dinero(total), nil, usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Obtener(ctx, id)
}

// Reprogramar cambia datos, horario, personal, equipo e insumos de una
// cirugía PROGRAMADA y recalcula unidades y cotización (UNA transacción).
// Conserva sus unidades si siguen libres. Folio y estado no cambian.
func (s *Cirugias) Reprogramar(ctx context.Context, id model.ID, d DatosCirugia, usuario model.ID) (*model.Cirugia, error) {
	ahora := time.Now().UTC()
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		estado, err := repo.BloquearCirugia(ctx, id)
		if err != nil {
			return err
		}
		if estado != model.EstadoProgramada {
			return ErrEstado{"Solo se puede reprogramar una cirugía programada"}
		}
		// La ficha antes del cambio, para el historial (antes → después).
		antes, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		if err := repo.BloquearEquipos(ctx, d.equiposPedidos()); err != nil {
			return err
		}
		if err := repo.BloquearInsumos(ctx, d.insumosPedidos()); err != nil {
			return err
		}
		p, err := calcular(ctx, tx, d, id)
		if err != nil {
			return err
		}
		if len(p.prev.Choques) > 0 {
			return ErrChoque{p.prev.Choques}
		}
		if len(p.faltaStock) > 0 {
			return p.faltaStock[0]
		}
		if err := repo.Reprogramar(ctx, d.fila(id, ahora)); err != nil {
			return err
		}
		if err := repo.BorrarDetalle(ctx, id); err != nil {
			return err
		}
		if err := repo.GuardarDetalle(ctx, id, p.detalle); err != nil {
			return err
		}
		despues, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		return registrar(ctx, tx, id, model.HistorialReprogramacion, "Cirugía reprogramada", CambiosReprogramacion(antes, despues), usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Obtener(ctx, id)
}

// Cancelar pasa una cirugía PROGRAMADA a CANCELADA: deja de ocupar unidades
// y técnicos (los renglones quedan como historial).
func (s *Cirugias) Cancelar(ctx context.Context, id, usuario model.ID) (*model.Cirugia, error) {
	ahora := time.Now().UTC()
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewCirugias(tx)
		estado, err := repo.BloquearCirugia(ctx, id)
		if err != nil {
			return err
		}
		if estado != model.EstadoProgramada {
			return ErrEstado{"Solo se puede cancelar una cirugía programada"}
		}
		if err := repo.CambiarEstado(ctx, id, model.EstadoCancelada, ahora); err != nil {
			return err
		}
		return registrar(ctx, tx, id, model.HistorialCancelacion, "Cirugía cancelada",
			CambioEstado(model.EstadoProgramada, model.EstadoCancelada), usuario, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s.Obtener(ctx, id)
}
