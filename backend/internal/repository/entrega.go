package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"salus/backend/internal/model"
)

// --- Entregas y devoluciones (Fase 3) ---

// Flujo es el estado de la cirugía y qué etapas ya se iniciaron.
type Flujo struct {
	Estado                              string
	EntregaIniciada, DevolucionIniciada bool
}

// LeerFlujo devuelve el estado y las etapas iniciadas; con bloquear toma el
// candado de la fila hasta que termine la transacción.
func (r *Cirugias) LeerFlujo(ctx context.Context, id model.ID, bloquear bool) (Flujo, error) {
	q := `SELECT ESTADO, ENTREGA_INICIADA_EN, DEVOLUCION_INICIADA_EN FROM CIRUGIA WHERE ID = ?`
	if bloquear {
		q += ` WITH LOCK`
	}
	var f Flujo
	var ent, dev sql.NullTime
	err := r.db.QueryRowContext(ctx, q, id).Scan(&f.Estado, &ent, &dev)
	if errors.Is(err, sql.ErrNoRows) {
		return f, ErrNoEncontrado
	}
	f.EntregaIniciada, f.DevolucionIniciada = ent.Valid, dev.Valid
	return f, conflictoBloqueo(err)
}

// SinUnidad cuenta los renglones de equipo "Sin unidad" de la cirugía.
func (r *Cirugias) SinUnidad(ctx context.Context, id model.ID) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM CIRUGIA_EQUIPO WHERE CIRUGIA_ID = ? AND UNIDAD_ID IS NULL`, id).Scan(&n)
	return n, err
}

// Llevado es un insumo de la cirugía con las piezas que se llevan.
type Llevado struct {
	InsumoID    model.ID
	Descripcion string
	Llevados    int
}

// InsumosLlevados devuelve los insumos de la cirugía en su orden.
func (r *Cirugias) InsumosLlevados(ctx context.Context, id model.ID) ([]Llevado, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT I.ID, I.DESCRIPCION, CI.LLEVADOS FROM CIRUGIA_INSUMO CI JOIN INSUMO I ON I.ID = CI.INSUMO_ID
		WHERE CI.CIRUGIA_ID = ? ORDER BY CI.ORDEN`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Llevado{}
	for rows.Next() {
		var l Llevado
		if err := rows.Scan(&l.InsumoID, &l.Descripcion, &l.Llevados); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// BloquearStock toma el candado de los insumos y devuelve su stock actual.
func (r *Cirugias) BloquearStock(ctx context.Context, ids []model.ID) (map[model.ID]int, error) {
	out := map[model.ID]int{}
	if len(ids) == 0 {
		return out, nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `SELECT ID, STOCK_ACTUAL FROM INSUMO WHERE ID IN (`+in+`) WITH LOCK`, args...)
	if err != nil {
		return nil, conflictoBloqueo(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, conflictoBloqueo(err)
		}
		out[id] = n
	}
	return out, conflictoBloqueo(rows.Err())
}

// Renglon es un renglón de la cirugía que entra a la revisión.
type Renglon struct {
	Tipo string
	ID   model.ID
}

// Renglones devuelve unidades, insumos y personal de la cirugía en ese orden
// (y cada grupo por su ORDEN). Una consulta.
func (r *Cirugias) Renglones(ctx context.Context, id model.ID, conPersonal bool) ([]Renglon, error) {
	q := `
		SELECT 1, 'EQUIPO', ID, ORDEN FROM CIRUGIA_EQUIPO WHERE CIRUGIA_ID = ?
		UNION ALL SELECT 2, 'INSUMO', ID, ORDEN FROM CIRUGIA_INSUMO WHERE CIRUGIA_ID = ?`
	args := []any{id, id}
	if conPersonal {
		q += ` UNION ALL SELECT 3, 'PERSONAL', ID, ORDEN FROM CIRUGIA_PERSONAL WHERE CIRUGIA_ID = ?`
		args = append(args, id)
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY 1, 4`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Renglon{}
	for rows.Next() {
		var g, orden int
		var x Renglon
		if err := rows.Scan(&g, &x.Tipo, &x.ID, &orden); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// CrearItems inserta la revisión de la etapa. En la devolución los insumos
// empiezan con 0 retornados.
func (r *Cirugias) CrearItems(ctx context.Context, cirugia model.ID, etapa string, renglones []Renglon) error {
	for i, x := range renglones {
		var eq, ins, per model.ID
		var retornados any
		switch x.Tipo {
		case model.ItemEquipo:
			eq = x.ID
		case model.ItemInsumo:
			ins = x.ID
			if etapa == model.EtapaDevolucion {
				retornados = 0
			}
		default:
			per = x.ID
		}
		if _, err := r.db.ExecContext(ctx, `
			INSERT INTO CHECKLIST_ITEM (ID, CIRUGIA_ID, ETAPA, TIPO, CIRUGIA_EQUIPO_ID, CIRUGIA_INSUMO_ID, CIRUGIA_PERSONAL_ID,
			                            ORDEN, REVISADO, RETORNADOS)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, FALSE, ?)`,
			model.NuevoID(), cirugia, etapa, x.Tipo, eq, ins, per, i, retornados); err != nil {
			return conflictoBloqueo(err)
		}
	}
	return nil
}

// IniciarEntrega pasa a EN_ENTREGA y guarda quién y cuándo.
func (r *Cirugias) IniciarEntrega(ctx context.Context, id, usuario model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA SET ESTADO = 'EN_ENTREGA', ENTREGA_INICIADA_EN = ?, ENTREGA_INICIADA_POR = ?, ACTUALIZADO_EN = ?
		WHERE ID = ?`, ahora, usuario, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// IniciarDevolucion guarda quién y cuándo (sigue EN_HOSPITAL).
func (r *Cirugias) IniciarDevolucion(ctx context.Context, id, usuario model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA SET DEVOLUCION_INICIADA_EN = ?, DEVOLUCION_INICIADA_POR = ?, ACTUALIZADO_EN = ? WHERE ID = ?`,
		ahora, usuario, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// FaltanRevisar cuenta los elementos sin revisar de la etapa.
func (r *Cirugias) FaltanRevisar(ctx context.Context, id model.ID, etapa string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM CHECKLIST_ITEM WHERE CIRUGIA_ID = ? AND ETAPA = ? AND REVISADO = FALSE`, id, etapa).Scan(&n)
	return n, err
}

// ConfirmarEntrega marca cada unidad como entregada y pasa a EN_HOSPITAL.
func (r *Cirugias) ConfirmarEntrega(ctx context.Context, id, usuario model.ID, recibe string, ahora time.Time) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE CIRUGIA_EQUIPO SET ENTREGADO = ? WHERE CIRUGIA_ID = ?`, ahora, id); err != nil {
		return conflictoBloqueo(err)
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA SET ESTADO = 'EN_HOSPITAL', ENTREGA_CONFIRMADA_EN = ?, ENTREGA_CONFIRMADA_POR = ?, RECIBE_NOMBRE = ?,
		       ACTUALIZADO_EN = ?
		WHERE ID = ?`, ahora, usuario, recibe, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Retornados devuelve, por insumo, las piezas retornadas capturadas en la
// revisión de la devolución.
func (r *Cirugias) Retornados(ctx context.Context, id model.ID) (map[model.ID]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT CI.INSUMO_ID, COALESCE(K.RETORNADOS, 0)
		FROM CHECKLIST_ITEM K JOIN CIRUGIA_INSUMO CI ON CI.ID = K.CIRUGIA_INSUMO_ID
		WHERE K.CIRUGIA_ID = ? AND K.ETAPA = 'DEVOLUCION'`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.ID]int{}
	for rows.Next() {
		var ins model.ID
		var n int
		if err := rows.Scan(&ins, &n); err != nil {
			return nil, err
		}
		out[ins] = n
	}
	return out, rows.Err()
}

// ConfirmarDevolucion guarda los retornados en cada insumo, marca cada
// unidad como devuelta y pasa a DEVUELTA.
func (r *Cirugias) ConfirmarDevolucion(ctx context.Context, id, usuario model.ID, entrega string, ahora time.Time) error {
	if _, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA_INSUMO CI SET RETORNADOS = COALESCE((SELECT K.RETORNADOS FROM CHECKLIST_ITEM K
		                                   WHERE K.CIRUGIA_INSUMO_ID = CI.ID AND K.ETAPA = 'DEVOLUCION'), 0)
		WHERE CI.CIRUGIA_ID = ?`, id); err != nil {
		return conflictoBloqueo(err)
	}
	if _, err := r.db.ExecContext(ctx, `UPDATE CIRUGIA_EQUIPO SET DEVUELTO = ? WHERE CIRUGIA_ID = ?`, ahora, id); err != nil {
		return conflictoBloqueo(err)
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA SET ESTADO = 'DEVUELTA', DEVOLUCION_CONFIRMADA_EN = ?, DEVOLUCION_CONFIRMADA_POR = ?,
		       ENTREGA_NOMBRE = ?, ACTUALIZADO_EN = ?
		WHERE ID = ?`, ahora, usuario, entrega, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Cerrar pasa a CERRADA y guarda quién y cuándo.
func (r *Cirugias) Cerrar(ctx context.Context, id, usuario model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE CIRUGIA SET ESTADO = 'CERRADA', CERRADA_EN = ?, CERRADA_POR = ?, ACTUALIZADO_EN = ? WHERE ID = ?`,
		ahora, usuario, ahora, id)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Conceptos devuelve los conceptos de una etapa de la cotización en centavos.
func (r *Cirugias) Conceptos(ctx context.Context, id model.ID, etapa string) ([]ConceptoFila, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT TIPO, EQUIPO_ID, INSUMO_ID, DESCRIPCION, UNIDAD, CANTIDAD, PRECIO_UNITARIO, IMPORTE
		FROM COTIZACION_CONCEPTO WHERE CIRUGIA_ID = ? AND ETAPA = ? ORDER BY ORDEN`, id, etapa)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConceptoFila{}
	for rows.Next() {
		var k ConceptoFila
		var cant, precio, importe string
		if err := rows.Scan(&k.Tipo, &k.EquipoID, &k.InsumoID, &k.Descripcion, &k.Unidad, &cant, &precio, &importe); err != nil {
			return nil, err
		}
		k.Cantidad = centavos(cant) / 100
		k.PrecioUnitario, k.Importe = centavos(precio), centavos(importe)
		out = append(out, k)
	}
	return out, rows.Err()
}

// GuardarConceptos inserta los conceptos de una etapa (INICIAL o FINAL).
func (r *Cirugias) GuardarConceptos(ctx context.Context, id model.ID, etapa string, cs []ConceptoFila) error {
	for i, c := range cs {
		if _, err := r.db.ExecContext(ctx, `
			INSERT INTO COTIZACION_CONCEPTO (ID, CIRUGIA_ID, ETAPA, TIPO, EQUIPO_ID, INSUMO_ID, DESCRIPCION, UNIDAD,
			                                 CANTIDAD, PRECIO_UNITARIO, IMPORTE, ORDEN)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			model.NuevoID(), id, etapa, c.Tipo, c.EquipoID, c.InsumoID, c.Descripcion, c.Unidad,
			strconv.FormatInt(c.Cantidad, 10), importeSQL(c.PrecioUnitario), importeSQL(c.Importe), i); err != nil {
			return conflictoBloqueo(err)
		}
	}
	return nil
}

// --- Revisión ---

// ItemFila es lo que hace falta de un elemento para marcarlo.
type ItemFila struct {
	Tipo     string
	Llevados int // solo insumos
}

// ItemDe devuelve el elemento de la revisión de esa cirugía y etapa.
func (r *Cirugias) ItemDe(ctx context.Context, cirugia model.ID, etapa string, item model.ID) (ItemFila, error) {
	var x ItemFila
	var llevados sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT K.TIPO, CI.LLEVADOS FROM CHECKLIST_ITEM K LEFT JOIN CIRUGIA_INSUMO CI ON CI.ID = K.CIRUGIA_INSUMO_ID
		WHERE K.ID = ? AND K.CIRUGIA_ID = ? AND K.ETAPA = ?`, item, cirugia, etapa).Scan(&x.Tipo, &llevados)
	if errors.Is(err, sql.ErrNoRows) {
		return x, ErrNoEncontrado
	}
	x.Llevados = int(llevados.Int64)
	return x, err
}

// ItemPorCodigo busca en la revisión el elemento con ese código (ya
// normalizado): unidad por clave (es también el QR) o serie; insumo por
// clave o código de barras. El personal no tiene código. Si hubiera más de
// uno, primero el pendiente. Devuelve su id y si ya estaba revisado.
func (r *Cirugias) ItemPorCodigo(ctx context.Context, cirugia model.ID, etapa, codigo string) (model.ID, bool, error) {
	var id model.ID
	var revisado bool
	err := r.db.QueryRowContext(ctx, `
		SELECT K.ID, K.REVISADO FROM CHECKLIST_ITEM K
		LEFT JOIN CIRUGIA_EQUIPO CE ON CE.ID = K.CIRUGIA_EQUIPO_ID
		LEFT JOIN EQUIPO_UNIDAD U ON U.ID = CE.UNIDAD_ID
		LEFT JOIN CIRUGIA_INSUMO CI ON CI.ID = K.CIRUGIA_INSUMO_ID
		LEFT JOIN INSUMO I ON I.ID = CI.INSUMO_ID
		WHERE K.CIRUGIA_ID = ? AND K.ETAPA = ?
		  AND ((K.TIPO = 'EQUIPO' AND (UPPER(U.CLAVE) = ? OR UPPER(U.NUM_SERIE) = ?))
		    OR (K.TIPO = 'INSUMO' AND (UPPER(I.CLAVE) = ? OR UPPER(I.CODIGO_BARRAS) = ?)))
		ORDER BY K.REVISADO, K.ORDEN
		FETCH FIRST 1 ROWS ONLY`, cirugia, etapa, codigo, codigo, codigo, codigo).Scan(&id, &revisado)
	if errors.Is(err, sql.ErrNoRows) {
		return id, false, ErrNoEncontrado
	}
	return id, revisado, err
}

// MarcarItem guarda el check con su método (MANUAL o ESCANEO) y, si viene,
// los retornados. Al desmarcar se borran la hora, el usuario y el método.
func (r *Cirugias) MarcarItem(ctx context.Context, item model.ID, revisado bool, retornados *int, metodo string, usuario model.ID, ahora time.Time) error {
	var en, por, met any
	if revisado {
		en, por, met = ahora, usuario, metodo
	}
	q := `UPDATE CHECKLIST_ITEM SET REVISADO = ?, REVISADO_EN = ?, REVISADO_POR = ?, METODO = ?`
	args := []any{revisado, en, por, met}
	if retornados != nil {
		q += `, RETORNADOS = ?`
		args = append(args, *retornados)
	}
	res, err := r.db.ExecContext(ctx, q+` WHERE ID = ?`, append(args, item)...)
	if err != nil {
		return conflictoBloqueo(err)
	}
	return unaFila(res)
}

// Revision devuelve la cabecera de la revisión (sin los elementos): la
// cirugía con sus catálogos en una consulta y los contactos en otra.
func (r *Cirugias) Revision(ctx context.Context, id model.ID, etapa string) (*model.Revision, error) {
	v := model.Revision{CirugiaID: id, Etapa: etapa, Items: []model.ItemRevision{}}
	var fecha, entrega, devolucion time.Time
	var eIni, eConf, dIni, dConf sql.NullTime
	var recibe, entregaNombre sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT C.FOLIO, C.ESTADO, P.NOMBRE, H.ID, H.NOMBRE, C.FECHA, C.ENTREGA, C.DEVOLUCION,
		       C.ENTREGA_INICIADA_EN, C.ENTREGA_CONFIRMADA_EN, C.RECIBE_NOMBRE,
		       C.DEVOLUCION_INICIADA_EN, C.DEVOLUCION_CONFIRMADA_EN, C.ENTREGA_NOMBRE
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID
		WHERE C.ID = ?`, id).Scan(&v.Folio, &v.Estado, &v.Procedimiento, &v.Hospital.ID, &v.Hospital.Nombre,
		&fecha, &entrega, &devolucion, &eIni, &eConf, &recibe, &dIni, &dConf, &entregaNombre)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	v.Fecha = fechaTexto(fecha)
	ini, conf, persona := eIni, eConf, recibe
	v.Hora = horaTexto(entrega)
	if etapa == model.EtapaDevolucion {
		ini, conf, persona = dIni, dConf, entregaNombre
		v.Hora = horaTexto(devolucion)
	}
	if !ini.Valid {
		return nil, ErrNoEncontrado // la etapa no se ha iniciado
	}
	v.IniciadaEn, v.ConfirmadaEn = utcPtr(ini), utcPtr(conf)
	if persona.Valid {
		v.Persona = &persona.String
	}

	rows, err := r.db.QueryContext(ctx, `SELECT NOMBRE, TELEFONO FROM CONTACTO_HOSPITAL WHERE HOSPITAL_ID = ? ORDER BY ORDEN`, v.Hospital.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	v.Hospital.Contactos = []model.ContactoNombre{}
	for rows.Next() {
		var k model.ContactoNombre
		var tel sql.NullString
		if err := rows.Scan(&k.Nombre, &tel); err != nil {
			return nil, err
		}
		if tel.Valid {
			k.Telefono = &tel.String
		}
		v.Hospital.Contactos = append(v.Hospital.Contactos, k)
	}
	return &v, rows.Err()
}

// Items devuelve los elementos de la revisión por tipo y orden; si item no
// es cero, solo ese. Una consulta con LEFT JOIN a cada tipo de renglón.
func (r *Cirugias) Items(ctx context.Context, cirugia model.ID, etapa string, item model.ID) ([]model.ItemRevision, error) {
	q := `
		SELECT K.ID, K.TIPO, K.REVISADO, K.REVISADO_EN, K.METODO, K.RETORNADOS,
		       E.NOMBRE, E.MARCA_MODELO, U.CLAVE,
		       I.DESCRIPCION, I.CLAVE, I.UNIDAD, CI.LLEVADOS,
		       T.NOMBRE, T.PUESTO
		FROM CHECKLIST_ITEM K
		LEFT JOIN CIRUGIA_EQUIPO CE ON CE.ID = K.CIRUGIA_EQUIPO_ID
		LEFT JOIN EQUIPO E ON E.ID = CE.EQUIPO_ID
		LEFT JOIN EQUIPO_UNIDAD U ON U.ID = CE.UNIDAD_ID
		LEFT JOIN CIRUGIA_INSUMO CI ON CI.ID = K.CIRUGIA_INSUMO_ID
		LEFT JOIN INSUMO I ON I.ID = CI.INSUMO_ID
		LEFT JOIN CIRUGIA_PERSONAL CP ON CP.ID = K.CIRUGIA_PERSONAL_ID
		LEFT JOIN TECNICO T ON T.ID = CP.TECNICO_ID
		WHERE K.CIRUGIA_ID = ? AND K.ETAPA = ?`
	args := []any{cirugia, etapa}
	if !item.IsZero() {
		q += ` AND K.ID = ?`
		args = append(args, item)
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY K.ORDEN`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.ItemRevision{}
	for rows.Next() {
		var x model.ItemRevision
		var en sql.NullTime
		var ret, llevados sql.NullInt64
		var metodo, eNombre, eModelo, uClave, iDesc, iClave, iUnidad, tNombre, tPuesto sql.NullString
		if err := rows.Scan(&x.ID, &x.Tipo, &x.Revisado, &en, &metodo, &ret, &eNombre, &eModelo, &uClave,
			&iDesc, &iClave, &iUnidad, &llevados, &tNombre, &tPuesto); err != nil {
			return nil, err
		}
		x.RevisadoEn, x.Metodo = utcPtr(en), textoPtr(metodo)
		switch x.Tipo {
		case model.ItemEquipo:
			x.Nombre, x.Detalle = eNombre.String, eModelo.String
			if uClave.Valid {
				x.Clave = &uClave.String
			}
		case model.ItemInsumo:
			x.Nombre, x.Detalle = iDesc.String, iUnidad.String
			x.Clave = &iClave.String
			n := int(llevados.Int64)
			x.Llevados = &n
			if ret.Valid {
				m := int(ret.Int64)
				x.Retornados = &m
			}
		default:
			x.Nombre, x.Detalle = tNombre.String, tPuesto.String
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func utcPtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	u := t.Time.UTC()
	return &u
}

// --- Lista del día ---

// FilaDia es una cirugía que entra a la lista del día con sus conteos.
type FilaDia struct {
	CirugiaID                      model.ID
	Folio, Procedimiento, Hospital string
	Estado                         string
	Fecha, Entrega, Devolucion     time.Time
	DevolucionIniciada             bool
	// Elementos revisados y totales de cada revisión (0 si no se ha creado)
	// y cuántos renglones tiene la cirugía (para el total previsto).
	RevEntrega, TotEntrega, RevDevolucion, TotDevolucion int
	Equipos, Insumos, Personal                           int
}

// Dia devuelve las cirugías no canceladas de la fecha y, si conAtrasadas,
// también las de días anteriores que siguen programadas, en entrega o en
// hospital. Una consulta (los conteos son subconsultas por fila).
func (r *Cirugias) Dia(ctx context.Context, fecha time.Time, conAtrasadas bool) ([]FilaDia, error) {
	where := ` WHERE C.ESTADO <> 'CANCELADA' AND (C.FECHA = ?`
	args := []any{fecha}
	if conAtrasadas {
		where += ` OR (C.FECHA < ? AND C.ESTADO IN ('PROGRAMADA', 'EN_ENTREGA', 'EN_HOSPITAL'))`
		args = append(args, fecha)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, P.NOMBRE, H.NOMBRE, C.ESTADO, C.FECHA, C.ENTREGA, C.DEVOLUCION, C.DEVOLUCION_INICIADA_EN,
		       (SELECT COUNT(*) FROM CHECKLIST_ITEM K WHERE K.CIRUGIA_ID = C.ID AND K.ETAPA = 'ENTREGA' AND K.REVISADO = TRUE),
		       (SELECT COUNT(*) FROM CHECKLIST_ITEM K WHERE K.CIRUGIA_ID = C.ID AND K.ETAPA = 'ENTREGA'),
		       (SELECT COUNT(*) FROM CHECKLIST_ITEM K WHERE K.CIRUGIA_ID = C.ID AND K.ETAPA = 'DEVOLUCION' AND K.REVISADO = TRUE),
		       (SELECT COUNT(*) FROM CHECKLIST_ITEM K WHERE K.CIRUGIA_ID = C.ID AND K.ETAPA = 'DEVOLUCION'),
		       (SELECT COUNT(*) FROM CIRUGIA_EQUIPO X WHERE X.CIRUGIA_ID = C.ID),
		       (SELECT COUNT(*) FROM CIRUGIA_INSUMO X WHERE X.CIRUGIA_ID = C.ID),
		       (SELECT COUNT(*) FROM CIRUGIA_PERSONAL X WHERE X.CIRUGIA_ID = C.ID)
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN HOSPITAL H ON H.ID = C.HOSPITAL_ID`+where+`)
		ORDER BY C.FECHA, C.ENTREGA, C.FOLIO`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FilaDia{}
	for rows.Next() {
		var f FilaDia
		var dev sql.NullTime
		if err := rows.Scan(&f.CirugiaID, &f.Folio, &f.Procedimiento, &f.Hospital, &f.Estado, &f.Fecha, &f.Entrega, &f.Devolucion,
			&dev, &f.RevEntrega, &f.TotEntrega, &f.RevDevolucion, &f.TotDevolucion, &f.Equipos, &f.Insumos, &f.Personal); err != nil {
			return nil, err
		}
		f.DevolucionIniciada = dev.Valid
		out = append(out, f)
	}
	return out, rows.Err()
}

// --- Momentos en la ficha ---

// columnasMomentos y joinMomentos traen las horas y los nombres de quien
// inició y confirmó cada momento (LEFT JOIN a USUARIO por columna).
const columnasMomentos = `C.ENTREGA_INICIADA_EN, UEI.NOMBRE, C.ENTREGA_CONFIRMADA_EN, UEC.NOMBRE, C.RECIBE_NOMBRE,
		       C.DEVOLUCION_INICIADA_EN, UDI.NOMBRE, C.DEVOLUCION_CONFIRMADA_EN, UDC.NOMBRE, C.ENTREGA_NOMBRE,
		       C.CERRADA_EN, UCE.NOMBRE`

const joinMomentos = `LEFT JOIN USUARIO UEI ON UEI.ID = C.ENTREGA_INICIADA_POR
		LEFT JOIN USUARIO UEC ON UEC.ID = C.ENTREGA_CONFIRMADA_POR
		LEFT JOIN USUARIO UDI ON UDI.ID = C.DEVOLUCION_INICIADA_POR
		LEFT JOIN USUARIO UDC ON UDC.ID = C.DEVOLUCION_CONFIRMADA_POR
		LEFT JOIN USUARIO UCE ON UCE.ID = C.CERRADA_POR`

type momentosScan struct {
	eIni, eConf, dIni, dConf, cerrada                     sql.NullTime
	eIniPor, eConfPor, recibe, dIniPor, dConfPor, entrega sql.NullString
	cerradaPor                                            sql.NullString
}

func (m *momentosScan) destinos() []any {
	return []any{&m.eIni, &m.eIniPor, &m.eConf, &m.eConfPor, &m.recibe,
		&m.dIni, &m.dIniPor, &m.dConf, &m.dConfPor, &m.entrega, &m.cerrada, &m.cerradaPor}
}

func textoPtr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}

// aplicar llena los registros de entrega y devolución (null si no empezaron).
func (m *momentosScan) aplicar(c *model.Cirugia) {
	if m.eIni.Valid {
		c.RegistroEntrega = &model.RegistroEntrega{Momento: model.Momento{
			IniciadaEn: utcPtr(m.eIni), IniciadaPor: textoPtr(m.eIniPor),
			ConfirmadaEn: utcPtr(m.eConf), ConfirmadaPor: textoPtr(m.eConfPor)}, Recibe: textoPtr(m.recibe)}
	}
	if m.dIni.Valid {
		c.RegistroDevolucion = &model.RegistroDevolucion{Momento: model.Momento{
			IniciadaEn: utcPtr(m.dIni), IniciadaPor: textoPtr(m.dIniPor),
			ConfirmadaEn: utcPtr(m.dConf), ConfirmadaPor: textoPtr(m.dConfPor)}, Entrega: textoPtr(m.entrega)}
	}
	c.CerradaEn, c.CerradaPor = utcPtr(m.cerrada), textoPtr(m.cerradaPor)
}
