package repository

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"salus/backend/internal/model"
)

// --- Foto del hospital (HOSPITAL_FOTO, 1:1) ---

// Activo dice si el hospital existe y no está dado de baja; con bloquear,
// toma su fila (WITH LOCK) para escribir su foto dentro de la transacción.
func (r *Hospitales) Activo(ctx context.Context, id model.ID, bloquear bool) error {
	q := `SELECT ID FROM HOSPITAL WHERE ID = ? AND ACTIVO = TRUE`
	if bloquear {
		q += ` WITH LOCK`
	}
	var x model.ID
	err := r.db.QueryRowContext(ctx, q, id).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoEncontrado
	}
	return conflictoBloqueo(err)
}

// GuardarFoto pone o reemplaza la foto.
func (r *Hospitales) GuardarFoto(ctx context.Context, id model.ID, tipo string, datos []byte, ahora time.Time, usuario model.ID) error {
	var por any
	if !usuario.IsZero() {
		por = usuario
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE OR INSERT INTO HOSPITAL_FOTO (HOSPITAL_ID, TIPO, TAMANO, CONTENIDO, ACTUALIZADO_EN, ACTUALIZADO_POR)
		VALUES (?, ?, ?, ?, ?, ?) MATCHING (HOSPITAL_ID)`, id, tipo, len(datos), datos, ahora, por)
	return err
}

// QuitarFoto borra la foto (si no había, no pasa nada).
func (r *Hospitales) QuitarFoto(ctx context.Context, id model.ID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM HOSPITAL_FOTO WHERE HOSPITAL_ID = ?`, id)
	return err
}

// Foto devuelve tipo, bytes y fecha de la foto de un hospital activo.
func (r *Hospitales) Foto(ctx context.Context, id model.ID) (string, []byte, time.Time, error) {
	var tipo string
	var datos []byte
	var en time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT F.TIPO, F.CONTENIDO, F.ACTUALIZADO_EN FROM HOSPITAL_FOTO F
		JOIN HOSPITAL H ON H.ID = F.HOSPITAL_ID
		WHERE F.HOSPITAL_ID = ? AND H.ACTIVO = TRUE`, id).Scan(&tipo, &datos, &en)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, time.Time{}, ErrNoEncontrado
	}
	return tipo, datos, en, err
}

// --- Ficha ---

// CirugiasDelMes: folios de las cirugías no canceladas del hospital con
// fecha en [desde, hasta], por fecha y folio.
func (r *Hospitales) CirugiasDelMes(ctx context.Context, id model.ID, desde, hasta time.Time) ([]model.CirugiaRef, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO FROM CIRUGIA C
		WHERE C.HOSPITAL_ID = ? AND C.ESTADO <> 'CANCELADA' AND C.FECHA BETWEEN ? AND ?
		ORDER BY C.FECHA, C.ENTREGA, C.FOLIO`, id, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.CirugiaRef{}
	for rows.Next() {
		var x model.CirugiaRef
		if err := rows.Scan(&x.CirugiaID, &x.Folio); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// DoctoresQueOperan: doctores activos ligados al hospital (DOCTOR_HOSPITAL) o
// con alguna cirugía no cancelada en él, por nombre. Una consulta.
func (r *Hospitales) DoctoresQueOperan(ctx context.Context, id model.ID) ([]model.Ref, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT D.ID, D.NOMBRE FROM DOCTOR D
		WHERE D.ACTIVO = TRUE AND (
		  EXISTS (SELECT 1 FROM DOCTOR_HOSPITAL DH WHERE DH.DOCTOR_ID = D.ID AND DH.HOSPITAL_ID = ?)
		  OR EXISTS (SELECT 1 FROM CIRUGIA C WHERE C.DOCTOR_ID = D.ID AND C.HOSPITAL_ID = ? AND C.ESTADO <> 'CANCELADA'))
		ORDER BY D.NOMBRE, D.ID`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Ref{}
	for rows.Next() {
		var x model.Ref
		if err := rows.Scan(&x.ID, &x.Nombre); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// CirugiasDeHospital: una página (entrega más reciente primero, así las
// próximas quedan arriba) con el cursor de la siguiente (nil al final). Los
// modelos de equipo de toda la página van en un solo IN (sin N+1).
func (r *Hospitales) CirugiasDeHospital(ctx context.Context, id model.ID, limite int, despues *Cursor) ([]model.CirugiaDeHospital, *Cursor, error) {
	where, args := ` WHERE C.HOSPITAL_ID = ?`, []any{id}
	if despues != nil {
		where += ` AND (C.ENTREGA < ? OR (C.ENTREGA = ? AND C.ID < ?))`
		args = append(args, despues.Entrega, despues.Entrega, despues.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT C.ID, C.FOLIO, C.ESTADO, C.FECHA, C.ENTREGA, P.NOMBRE, D.ID, D.NOMBRE
		FROM CIRUGIA C
		JOIN PROCEDIMIENTO P ON P.ID = C.PROCEDIMIENTO_ID
		JOIN DOCTOR D ON D.ID = C.DOCTOR_ID`+where+`
		ORDER BY C.ENTREGA DESC, C.ID DESC
		FETCH FIRST ? ROWS ONLY`, append(args, limite+1)...)
	if err != nil {
		return nil, nil, err
	}
	out := make([]model.CirugiaDeHospital, 0, limite)
	var ultimo Cursor
	hayMas := false
	for rows.Next() {
		if len(out) == limite {
			hayMas = true
			break
		}
		var x model.CirugiaDeHospital
		var fecha, entrega time.Time
		if err := rows.Scan(&x.ID, &x.Folio, &x.Estado, &fecha, &entrega, &x.Procedimiento, &x.Doctor.ID, &x.Doctor.Nombre); err != nil {
			rows.Close()
			return nil, nil, err
		}
		x.Fecha, x.Entrega, x.Equipos = fechaTexto(fecha), horaTexto(entrega), []string{}
		out = append(out, x)
		ultimo = Cursor{Entrega: entrega.UTC(), ID: x.ID}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if err := r.cargarEquipos(ctx, out); err != nil {
		return nil, nil, err
	}
	if hayMas {
		return out, &ultimo, nil
	}
	return out, nil, nil
}

// cargarEquipos llena los modelos de equipo (sin repetir, en su orden) de
// varias cirugías con un solo IN.
func (r *Hospitales) cargarEquipos(ctx context.Context, cs []model.CirugiaDeHospital) error {
	if len(cs) == 0 {
		return nil
	}
	pos := make(map[model.ID]int, len(cs))
	args := make([]any, len(cs))
	for i, c := range cs {
		pos[c.ID] = i
		args[i] = c.ID
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT CE.CIRUGIA_ID, E.NOMBRE FROM CIRUGIA_EQUIPO CE
		JOIN EQUIPO E ON E.ID = CE.EQUIPO_ID
		WHERE CE.CIRUGIA_ID IN (?`+strings.Repeat(", ?", len(cs)-1)+`)
		ORDER BY CE.CIRUGIA_ID, CE.ORDEN`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		var nombre string
		if err := rows.Scan(&id, &nombre); err != nil {
			return err
		}
		c := &cs[pos[id]]
		if !slices.Contains(c.Equipos, nombre) {
			c.Equipos = append(c.Equipos, nombre)
		}
	}
	return rows.Err()
}
