package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"salus/backend/internal/model"
)

type Cirugias struct{ db DBTX }

func NewCirugias(db DBTX) *Cirugias { return &Cirugias{db: db} }

// Estados que ocupan unidades y bloquean la baja del equipo.
const estadosVigentes = `('PROGRAMADA', 'EN_ENTREGA', 'EN_HOSPITAL')`

// marcas devuelve "?, ?, ?" para un IN y los ids como argumentos.
func marcas(ids []model.ID) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return "?" + strings.Repeat(", ?", len(ids)-1), args
}

// centavos lee un NUMERIC (llega como texto) en centavos enteros.
func centavos(s string) int64 {
	f, _ := strconv.ParseFloat(s, 64)
	return int64(math.Round(f * 100))
}

// importeSQL escribe centavos como NUMERIC con 2 decimales.
func importeSQL(c int64) string { return fmt.Sprintf("%d.%02d", c/100, c%100) }

// Horario de negocio: fecha AAAA-MM-DD y horas HH:MM en México.
func fechaTexto(t time.Time) string { return t.Format("2006-01-02") }
func horaTexto(t time.Time) string  { return t.In(model.ZonaNegocio).Format("15:04") }

// ErrConcurrencia: otra transacción tiene bloqueadas las mismas filas.
var ErrConcurrencia = errors.New("conflicto de concurrencia")

// conflictoBloqueo traduce los errores de bloqueo de Firebird (o la creación
// simultánea del consecutivo del año) a ErrConcurrencia.
func conflictoBloqueo(err error) error {
	if err == nil {
		return nil
	}
	m := strings.ToLower(err.Error())
	for _, s := range []string{"deadlock", "update conflicts with concurrent update", "lock conflict", "concurrent transaction", "pk_consecutivo"} {
		if strings.Contains(m, s) {
			return ErrConcurrencia
		}
	}
	return err
}

// --- Lectura para programar ---

// BloquearEquipos toma el candado de las filas EQUIPO pedidas hasta que la
// transacción termine: dos programaciones del mismo modelo no se cruzan.
func (r *Cirugias) BloquearEquipos(ctx context.Context, ids []model.ID) error {
	if len(ids) == 0 {
		return nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `SELECT ID FROM EQUIPO WHERE ID IN (`+in+`) WITH LOCK`, args...)
	if err != nil {
		return conflictoBloqueo(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	return conflictoBloqueo(rows.Err())
}

// BloquearInsumos toma el candado de los insumos pedidos: dos programaciones
// no apartan el mismo stock a la vez.
func (r *Cirugias) BloquearInsumos(ctx context.Context, ids []model.ID) error {
	if len(ids) == 0 {
		return nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `SELECT ID FROM INSUMO WHERE ID IN (`+in+`) WITH LOCK`, args...)
	if err != nil {
		return conflictoBloqueo(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	return conflictoBloqueo(rows.Err())
}

// BloquearCirugia toma el candado de la cirugía y devuelve su estado.
func (r *Cirugias) BloquearCirugia(ctx context.Context, id model.ID) (string, error) {
	var estado string
	err := r.db.QueryRowContext(ctx, `SELECT ESTADO FROM CIRUGIA WHERE ID = ? WITH LOCK`, id).Scan(&estado)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoEncontrado
	}
	return estado, conflictoBloqueo(err)
}

// Activo dice si el registro existe y no está dado de baja. tabla viene del
// código (PROCEDIMIENTO, HOSPITAL, DOCTOR), nunca de la petición.
func (r *Cirugias) Activo(ctx context.Context, tabla string, id model.ID) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tabla+` WHERE ID = ? AND ACTIVO = TRUE`, id).Scan(&n)
	return n > 0, err
}

// TecnicoRef es lo que hace falta del técnico para programar.
type TecnicoRef struct{ Nombre, Puesto string }

// Tecnicos devuelve los técnicos activos de la lista.
func (r *Cirugias) Tecnicos(ctx context.Context, ids []model.ID) (map[model.ID]TecnicoRef, error) {
	out := map[model.ID]TecnicoRef{}
	if len(ids) == 0 {
		return out, nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `SELECT ID, NOMBRE, PUESTO FROM TECNICO WHERE ACTIVO = TRUE AND ID IN (`+in+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		var t TecnicoRef
		if err := rows.Scan(&id, &t.Nombre, &t.Puesto); err != nil {
			return nil, err
		}
		out[id] = t
	}
	return out, rows.Err()
}

// EquipoRef: modelo con su tarifa en la fecha y sus unidades activas por clave.
type EquipoRef struct {
	Clave, Nombre string
	CostoHora     int64 // centavos
	Unidades      []UnidadInfo
}

// Equipos devuelve los modelos activos de la lista con la tarifa vigente en
// la fecha (si la fecha es anterior a la primera, la primera) y sus unidades
// activas. Dos consultas en total.
func (r *Cirugias) Equipos(ctx context.Context, ids []model.ID, fecha time.Time) (map[model.ID]*EquipoRef, error) {
	out := map[model.ID]*EquipoRef{}
	if len(ids) == 0 {
		return out, nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `
		SELECT E.ID, E.CLAVE, E.NOMBRE,
		       COALESCE((SELECT FIRST 1 T.COSTO_HORA FROM TARIFA_EQUIPO T
		                  WHERE T.EQUIPO_ID = E.ID AND T.VIGENTE_DESDE <= ? ORDER BY T.VIGENTE_DESDE DESC),
		                (SELECT FIRST 1 T.COSTO_HORA FROM TARIFA_EQUIPO T
		                  WHERE T.EQUIPO_ID = E.ID ORDER BY T.VIGENTE_DESDE), 0)
		FROM EQUIPO E WHERE E.ACTIVO = TRUE AND E.ID IN (`+in+`)`, append([]any{fecha}, args...)...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id model.ID
		var e EquipoRef
		var costo string
		if err := rows.Scan(&id, &e.Clave, &e.Nombre, &costo); err != nil {
			rows.Close()
			return nil, err
		}
		e.CostoHora, e.Unidades = centavos(costo), []UnidadInfo{}
		out[id] = &e
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	unidades, err := NewMantenimientos(r.db).Unidades(ctx, ids)
	if err != nil {
		return nil, err
	}
	for eq, us := range unidades {
		if e, ok := out[eq]; ok {
			e.Unidades = us
		}
	}
	return out, nil
}

// InsumoRef es lo que hace falta del insumo para cotizar.
type InsumoRef struct {
	Clave, Descripcion, Unidad string
	Precio                     int64 // centavos
	Stock                      int
	Apartado                   int // piezas en otras cirugías programadas
}

// Insumos devuelve los insumos activos de la lista con lo apartado en
// cirugías programadas, sin contar la cirugía excluir (la que se reprograma).
func (r *Cirugias) Insumos(ctx context.Context, ids []model.ID, excluir model.ID) (map[model.ID]InsumoRef, error) {
	out := map[model.ID]InsumoRef{}
	if len(ids) == 0 {
		return out, nil
	}
	in, args := marcas(ids)
	// Un ID cero viaja como NULL: la condición solo va si hay a quién excluir.
	sinPropia, pre := ``, []any{}
	if !excluir.IsZero() {
		sinPropia, pre = ` AND C.ID <> ?`, []any{excluir}
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT I.ID, I.CLAVE, I.DESCRIPCION, I.UNIDAD, I.PRECIO, I.STOCK_ACTUAL,
		       (SELECT COALESCE(SUM(CI.LLEVADOS), 0) FROM CIRUGIA_INSUMO CI JOIN CIRUGIA C ON C.ID = CI.CIRUGIA_ID
		         WHERE CI.INSUMO_ID = I.ID AND C.ESTADO = 'PROGRAMADA'`+sinPropia+`)
		FROM INSUMO I WHERE I.ACTIVO = TRUE AND I.ID IN (`+in+`)`, append(pre, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		var i InsumoRef
		var precio string
		if err := rows.Scan(&id, &i.Clave, &i.Descripcion, &i.Unidad, &precio, &i.Stock, &i.Apartado); err != nil {
			return nil, err
		}
		i.Precio = centavos(precio)
		out[id] = i
	}
	return out, rows.Err()
}

// Ventana es el intervalo entrega → devolución (UTC) y la cirugía que se
// excluye (la propia al reprogramar; cero = ninguna).
type Ventana struct {
	Entrega, Devolucion time.Time
	Excluir             model.ID
}

// traslape: otra cirugía no cancelada cuya ventana se cruza (tocarse no cuenta).
func (v Ventana) traslape() (string, []any) {
	sqlTxt := ` AND C.ESTADO <> 'CANCELADA' AND C.ENTREGA < ? AND C.DEVOLUCION > ?`
	args := []any{v.Devolucion, v.Entrega}
	if !v.Excluir.IsZero() {
		sqlTxt += ` AND C.ID <> ?`
		args = append(args, v.Excluir)
	}
	return sqlTxt, args
}

// ocupados ejecuta una consulta (llave, folio) y agrupa los folios por llave.
func (r *Cirugias) ocupados(ctx context.Context, q string, args []any) (map[model.ID][]string, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.ID][]string{}
	for rows.Next() {
		var id model.ID
		var folio string
		if err := rows.Scan(&id, &folio); err != nil {
			return nil, err
		}
		out[id] = append(out[id], folio)
	}
	return out, rows.Err()
}

// UnidadesOcupadas: unidades de los modelos dados ocupadas en la ventana, con
// los folios que las ocupan.
func (r *Cirugias) UnidadesOcupadas(ctx context.Context, equipos []model.ID, v Ventana) (map[model.ID][]string, error) {
	if len(equipos) == 0 {
		return map[model.ID][]string{}, nil
	}
	in, args := marcas(equipos)
	cond, cargs := v.traslape()
	return r.ocupados(ctx, `
		SELECT CE.UNIDAD_ID, C.FOLIO FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		WHERE CE.UNIDAD_ID IS NOT NULL AND CE.EQUIPO_ID IN (`+in+`)`+cond+` ORDER BY C.ENTREGA, C.FOLIO`, append(args, cargs...))
}

// TecnicosOcupados: técnicos dados que ya están en otra cirugía de la ventana.
func (r *Cirugias) TecnicosOcupados(ctx context.Context, tecnicos []model.ID, v Ventana) (map[model.ID][]string, error) {
	if len(tecnicos) == 0 {
		return map[model.ID][]string{}, nil
	}
	in, args := marcas(tecnicos)
	cond, cargs := v.traslape()
	return r.ocupados(ctx, `
		SELECT CP.TECNICO_ID, C.FOLIO FROM CIRUGIA_PERSONAL CP JOIN CIRUGIA C ON C.ID = CP.CIRUGIA_ID
		WHERE CP.TECNICO_ID IN (`+in+`)`+cond+` ORDER BY C.ENTREGA, C.FOLIO`, append(args, cargs...))
}

// UnidadesDe devuelve las unidades que hoy tiene asignadas la cirugía.
func (r *Cirugias) UnidadesDe(ctx context.Context, cirugia model.ID) (map[model.ID]bool, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT UNIDAD_ID FROM CIRUGIA_EQUIPO WHERE CIRUGIA_ID = ? AND UNIDAD_ID IS NOT NULL`, cirugia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.ID]bool{}
	for rows.Next() {
		var id model.ID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// ReservaVigente devuelve el folio de una cirugía vigente (programada, en
// entrega o en hospital) que lleva el equipo; si unidades no es nil, solo
// cuenta esas unidades. "" si no hay.
func (r *Cirugias) ReservaVigente(ctx context.Context, equipo model.ID, unidades []model.ID) (string, error) {
	q := `SELECT FIRST 1 C.FOLIO FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		WHERE CE.EQUIPO_ID = ? AND C.ESTADO IN ` + estadosVigentes
	args := []any{equipo}
	if unidades != nil {
		if len(unidades) == 0 {
			return "", nil
		}
		in, uargs := marcas(unidades)
		q += ` AND CE.UNIDAD_ID IN (` + in + `)`
		args = append(args, uargs...)
	}
	var folio string
	err := r.db.QueryRowContext(ctx, q+` ORDER BY C.ENTREGA`, args...).Scan(&folio)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return folio, err
}

// --- Escritura ---

// SiguienteFolio toma el número del consecutivo "CIRUGIA:<AA>" dentro de la
// transacción del alta (si el alta falla no se consume).
func (r *Cirugias) SiguienteFolio(ctx context.Context, anio int) (int, error) {
	n, err := Siguiente(ctx, r.db, fmt.Sprintf("CIRUGIA:%02d", anio%100))
	return n, conflictoBloqueo(err)
}

// Fila son las columnas propias de CIRUGIA.
type Fila struct {
	ID, ProcedimientoID, HospitalID, DoctorID, CreadoPor model.ID
	Folio                                                string
	Fecha                                                time.Time
	Entrega, Inicio, Fin, Devolucion                     time.Time
	Ahora                                                time.Time
}

// RenglonEquipo: una unidad (o "Sin unidad" si UnidadID es cero).
type RenglonEquipo struct{ EquipoID, UnidadID model.ID }

// RenglonInsumo: insumo y piezas llevadas.
type RenglonInsumo struct {
	InsumoID model.ID
	Piezas   int
}

// ConceptoFila: concepto de cotización en centavos.
type ConceptoFila struct {
	Tipo               string
	EquipoID, InsumoID model.ID
	Descripcion        string
	Unidad             string
	Cantidad           int64 // horas × unidades o piezas
	PrecioUnitario     int64
	Importe            int64
}

// Detalle es todo lo que cuelga de la cirugía al programar o reprogramar.
type Detalle struct {
	Personal  []model.ID
	Equipos   []RenglonEquipo
	Insumos   []RenglonInsumo
	Conceptos []ConceptoFila
}

func (r *Cirugias) Crear(ctx context.Context, f Fila) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO CIRUGIA (ID, FOLIO, PROCEDIMIENTO_ID, HOSPITAL_ID, DOCTOR_ID, FECHA, ENTREGA, INICIO, FIN, DEVOLUCION,
		                     ESTADO, CREADO_POR, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'PROGRAMADA', ?, ?, ?)`,
		f.ID, f.Folio, f.ProcedimientoID, f.HospitalID, f.DoctorID, f.Fecha, f.Entrega, f.Inicio, f.Fin, f.Devolucion,
		f.CreadoPor, f.Ahora, f.Ahora)
	return conflictoBloqueo(err)
}

// Reprogramar cambia datos y horario (folio, estado y autor no cambian).
func (r *Cirugias) Reprogramar(ctx context.Context, f Fila) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA SET PROCEDIMIENTO_ID = ?, HOSPITAL_ID = ?, DOCTOR_ID = ?, FECHA = ?, ENTREGA = ?, INICIO = ?,
		       FIN = ?, DEVOLUCION = ?, ACTUALIZADO_EN = ?
		WHERE ID = ?`,
		f.ProcedimientoID, f.HospitalID, f.DoctorID, f.Fecha, f.Entrega, f.Inicio, f.Fin, f.Devolucion, f.Ahora, f.ID)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// CambiarEstado fija el estado de la cirugía.
func (r *Cirugias) CambiarEstado(ctx context.Context, id model.ID, estado string, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `UPDATE CIRUGIA SET ESTADO = ?, ACTUALIZADO_EN = ? WHERE ID = ?`, estado, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// BorrarDetalle quita personal, equipo, insumos y cotización INICIAL (al reprogramar).
func (r *Cirugias) BorrarDetalle(ctx context.Context, id model.ID) error {
	for _, q := range []string{
		`DELETE FROM CIRUGIA_PERSONAL WHERE CIRUGIA_ID = ?`,
		`DELETE FROM CIRUGIA_EQUIPO WHERE CIRUGIA_ID = ?`,
		`DELETE FROM CIRUGIA_INSUMO WHERE CIRUGIA_ID = ?`,
		`DELETE FROM COTIZACION_CONCEPTO WHERE CIRUGIA_ID = ? AND ETAPA = 'INICIAL'`,
	} {
		if _, err := r.db.ExecContext(ctx, q, id); err != nil {
			return conflictoBloqueo(err)
		}
	}
	return nil
}

// GuardarDetalle inserta personal, renglones de equipo, insumos y conceptos INICIAL.
func (r *Cirugias) GuardarDetalle(ctx context.Context, id model.ID, d Detalle) error {
	for i, t := range d.Personal {
		if _, err := r.db.ExecContext(ctx, `
			INSERT INTO CIRUGIA_PERSONAL (ID, CIRUGIA_ID, TECNICO_ID, ORDEN) VALUES (?, ?, ?, ?)`,
			model.NuevoID(), id, t, i); err != nil {
			return conflictoBloqueo(err)
		}
	}
	for i, e := range d.Equipos {
		if _, err := r.db.ExecContext(ctx, `
			INSERT INTO CIRUGIA_EQUIPO (ID, CIRUGIA_ID, EQUIPO_ID, UNIDAD_ID, ORDEN) VALUES (?, ?, ?, ?, ?)`,
			model.NuevoID(), id, e.EquipoID, e.UnidadID, i); err != nil {
			return conflictoBloqueo(err)
		}
	}
	for i, x := range d.Insumos {
		if _, err := r.db.ExecContext(ctx, `
			INSERT INTO CIRUGIA_INSUMO (ID, CIRUGIA_ID, INSUMO_ID, LLEVADOS, ORDEN) VALUES (?, ?, ?, ?, ?)`,
			model.NuevoID(), id, x.InsumoID, x.Piezas, i); err != nil {
			return conflictoBloqueo(err)
		}
	}
	return r.GuardarConceptos(ctx, id, "INICIAL", d.Conceptos)
}

// --- Ficha ---

// PorID devuelve la ficha completa: la cirugía con sus catálogos en una
// consulta y cada lista de detalle en otra (sin N+1).
func (r *Cirugias) PorID(ctx context.Context, id model.ID) (*model.Cirugia, error) {
	var c model.Cirugia
	var fecha, entrega, inicio, fin, devolucion time.Time
	var dir direccionScan
	var contacto, numero sql.NullString
	var m momentosScan
	dest := []any{&c.ID, &c.Folio, &c.Estado, &fecha, &entrega, &inicio, &fin, &devolucion,
		&c.Procedimiento.ID, &c.Procedimiento.Nombre, &c.Hospital.ID, &c.Hospital.Clave, &c.Hospital.Nombre}
	dest = append(dest, dir.destinos()...)
	dest = append(dest, &contacto, &c.Doctor.ID, &numero, &c.Doctor.Nombre, &c.CreadoPor, &c.CreadoEn, &c.ActualizadoEn)
	dest = append(dest, m.destinos()...)
	err := r.db.QueryRowContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, C.ENTREGA, C.INICIO, C.FIN, C.DEVOLUCION,
		       P.ID, P.NOMBRE, H.ID, H.CLAVE, H.NOMBRE, `+columnasDireccion("H")+`,
		       (SELECT FIRST 1 K.NOMBRE FROM CONTACTO_HOSPITAL K WHERE K.HOSPITAL_ID = H.ID ORDER BY K.ORDEN),
		       D.ID, D.NUMERO, D.NOMBRE, U.NOMBRE, C.CREADO_EN, C.ACTUALIZADO_EN, `+columnasMomentos+`
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID`+joinDireccion("H")+`
		JOIN DOCTOR D ON D.ID = C.DOCTOR_ID
		JOIN USUARIO U ON U.ID = C.CREADO_POR
		`+joinMomentos+`
		WHERE C.ID = ?`, id).Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	c.Fecha = fechaTexto(fecha)
	c.Entrega, c.Inicio, c.Fin, c.Devolucion = horaTexto(entrega), horaTexto(inicio), horaTexto(fin), horaTexto(devolucion)
	c.MinutosRenta = int(devolucion.Sub(entrega).Minutes())
	c.Hospital.Direccion = direccionTexto(dir.modelo())
	if contacto.Valid {
		c.Hospital.Contacto = &contacto.String
	}
	c.Doctor.Numero = numero.String
	m.aplicar(&c)
	if err := r.cargarDetalle(ctx, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// direccionTexto arma "calle núm, colonia, municipio, estado".
func direccionTexto(d model.Direccion) string {
	calle := strings.TrimSpace(d.Calle + " " + d.NumExterior)
	if d.NumInterior != "" {
		calle += " int. " + d.NumInterior
	}
	partes := []string{}
	for _, p := range []string{calle, d.Colonia, d.Municipio, d.EstadoNombre} {
		if p != "" {
			partes = append(partes, p)
		}
	}
	return strings.Join(partes, ", ")
}

func (r *Cirugias) cargarDetalle(ctx context.Context, c *model.Cirugia) error {
	// Retornados, consumidos y cotización final solo tras confirmar la devolución.
	devuelta := c.RegistroDevolucion != nil && c.RegistroDevolucion.ConfirmadaEn != nil
	c.Personal, c.Equipos, c.Insumos = []model.CirugiaPersonal{}, []model.CirugiaEquipo{}, []model.CirugiaInsumo{}
	c.CotizacionInicial = model.Cotizacion{Conceptos: []model.Concepto{}}

	rows, err := r.db.QueryContext(ctx, `
		SELECT T.ID, T.NOMBRE, T.PUESTO FROM CIRUGIA_PERSONAL CP JOIN TECNICO T ON T.ID = CP.TECNICO_ID
		WHERE CP.CIRUGIA_ID = ? ORDER BY CP.ORDEN`, c.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var p model.CirugiaPersonal
		if err := rows.Scan(&p.TecnicoID, &p.Nombre, &p.Puesto); err != nil {
			rows.Close()
			return err
		}
		c.Personal = append(c.Personal, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT CE.ID, E.ID, E.CLAVE, E.NOMBRE, CE.UNIDAD_ID, U.CLAVE, CE.ENTREGADO, CE.DEVUELTO
		FROM CIRUGIA_EQUIPO CE JOIN EQUIPO E ON E.ID = CE.EQUIPO_ID
		LEFT JOIN EQUIPO_UNIDAD U ON U.ID = CE.UNIDAD_ID
		WHERE CE.CIRUGIA_ID = ? ORDER BY CE.ORDEN`, c.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var e model.CirugiaEquipo
		var unidad model.ID
		var clave sql.NullString
		var entregado, devuelto sql.NullTime
		if err := rows.Scan(&e.ID, &e.EquipoID, &e.Clave, &e.Nombre, &unidad, &clave, &entregado, &devuelto); err != nil {
			rows.Close()
			return err
		}
		if !unidad.IsZero() {
			e.UnidadID, e.UnidadClave = &unidad, &clave.String
		}
		e.EntregadoEn, e.DevueltoEn = utcPtr(entregado), utcPtr(devuelto)
		c.Equipos = append(c.Equipos, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT I.ID, I.CLAVE, I.DESCRIPCION, I.UNIDAD, CI.LLEVADOS, I.PRECIO, CI.RETORNADOS
		FROM CIRUGIA_INSUMO CI JOIN INSUMO I ON I.ID = CI.INSUMO_ID
		WHERE CI.CIRUGIA_ID = ? ORDER BY CI.ORDEN`, c.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var i model.CirugiaInsumo
		var precio string
		var ret sql.NullInt64
		if err := rows.Scan(&i.InsumoID, &i.Clave, &i.Descripcion, &i.Unidad, &i.Piezas, &precio, &ret); err != nil {
			rows.Close()
			return err
		}
		i.Precio = float64(centavos(precio)) / 100
		if devuelta && ret.Valid {
			n, k := int(ret.Int64), i.Piezas-int(ret.Int64)
			i.Retornados, i.Consumidos = &n, &k
		}
		c.Insumos = append(c.Insumos, i)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	// Los gastos cobrables se suman a las dos cotizaciones al leer (no se guardan).
	if c.Gastos, err = NewGastos(r.db).DeCirugia(ctx, c.ID); err != nil {
		return err
	}
	cobrables := ConceptosGasto(c.Gastos)
	ini, err := r.Conceptos(ctx, c.ID, "INICIAL")
	if err != nil {
		return err
	}
	c.CotizacionInicial = CotizacionDe(append(ini, cobrables...))
	if devuelta {
		fin, err := r.Conceptos(ctx, c.ID, "FINAL")
		if err != nil {
			return err
		}
		k := CotizacionDe(append(fin, cobrables...))
		c.CotizacionFinal = &k
	}
	return nil
}

// CotizacionDe convierte los conceptos en centavos a la respuesta.
func CotizacionDe(cs []ConceptoFila) model.Cotizacion {
	out := model.Cotizacion{Conceptos: []model.Concepto{}}
	var total int64
	for _, k := range cs {
		c := model.Concepto{Tipo: k.Tipo, Descripcion: k.Descripcion, Unidad: k.Unidad, Cantidad: float64(k.Cantidad),
			PrecioUnitario: float64(k.PrecioUnitario) / 100, Importe: float64(k.Importe) / 100}
		if !k.EquipoID.IsZero() {
			id := k.EquipoID
			c.EquipoID = &id
		}
		if !k.InsumoID.IsZero() {
			id := k.InsumoID
			c.InsumoID = &id
		}
		total += k.Importe
		out.Conceptos = append(out.Conceptos, c)
	}
	out.Total = float64(total) / 100
	return out
}

// --- Listado por cursor ---

// Cursor es la posición en el listado: la última entrega y su id.
type Cursor struct {
	Entrega time.Time
	ID      model.ID
}

// FiltroCirugias son los filtros del listado (vacíos = sin filtro).
type FiltroCirugias struct {
	Estado               string
	Desde, Hasta         *time.Time
	HospitalID, DoctorID *model.ID
	Q                    string
	Limite               int
	Despues              *Cursor
}

// Listar devuelve una página (entrega más reciente primero) y el cursor de la
// siguiente (nil si ya no hay). Una sola consulta con JOIN.
func (r *Cirugias) Listar(ctx context.Context, f FiltroCirugias) ([]model.CirugiaResumen, *Cursor, error) {
	where, args := ` WHERE 1 = 1`, []any{}
	if f.Estado != "" {
		where += ` AND C.ESTADO = ?`
		args = append(args, f.Estado)
	}
	if f.Desde != nil {
		where += ` AND C.FECHA >= ?`
		args = append(args, *f.Desde)
	}
	if f.Hasta != nil {
		where += ` AND C.FECHA <= ?`
		args = append(args, *f.Hasta)
	}
	if f.HospitalID != nil {
		where += ` AND C.HOSPITAL_ID = ?`
		args = append(args, *f.HospitalID)
	}
	if f.DoctorID != nil {
		where += ` AND C.DOCTOR_ID = ?`
		args = append(args, *f.DoctorID)
	}
	filtro, valores := buscar(f.Q, "C.FOLIO", "P.NOMBRE", "H.NOMBRE", "D.NOMBRE")
	where += filtro
	args = append(args, valores...)
	if f.Despues != nil {
		where += ` AND (C.ENTREGA < ? OR (C.ENTREGA = ? AND C.ID < ?))`
		args = append(args, f.Despues.Entrega, f.Despues.Entrega, f.Despues.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, C.ENTREGA, C.DEVOLUCION, P.NOMBRE, H.NOMBRE, D.NOMBRE,
		       (SELECT COALESCE(SUM(K.IMPORTE), 0) FROM COTIZACION_CONCEPTO K WHERE K.CIRUGIA_ID = C.ID AND K.ETAPA = 'INICIAL')
		       + (SELECT COALESCE(SUM(G.MONTO), 0) FROM GASTO G WHERE G.CIRUGIA_ID = C.ID AND G.ACTIVO = TRUE AND G.COBRABLE = TRUE)
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		JOIN DOCTOR D ON D.ID = C.DOCTOR_ID`+where+`
		ORDER BY C.ENTREGA DESC, C.ID DESC
		FETCH FIRST ? ROWS ONLY`, append(args, f.Limite+1)...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]model.CirugiaResumen, 0, f.Limite)
	var ultimo Cursor
	var hayMas bool
	for rows.Next() {
		if len(out) == f.Limite {
			hayMas = true
			break
		}
		var x model.CirugiaResumen
		var fecha, entrega, devolucion time.Time
		var total string
		if err := rows.Scan(&x.ID, &x.Folio, &x.Estado, &fecha, &entrega, &devolucion, &x.Procedimiento, &x.Hospital, &x.Doctor, &total); err != nil {
			return nil, nil, err
		}
		x.Fecha, x.Entrega, x.Devolucion = fechaTexto(fecha), horaTexto(entrega), horaTexto(devolucion)
		x.Total = float64(centavos(total)) / 100
		out = append(out, x)
		ultimo = Cursor{Entrega: entrega.UTC(), ID: x.ID}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if hayMas {
		return out, &ultimo, nil
	}
	return out, nil, nil
}
