package repository

import (
	"context"
	"database/sql"
	"errors"

	"salus/backend/internal/model"
)

// Consultas propias del portal Doctor: lo que la ficha interna no trae
// (contactos y material por modelo) y sin datos internos.

// DoctorPerfil devuelve los datos de contacto del doctor (aunque esté dado de
// baja: su usuario puede seguir viendo su historial).
func (r *Cirugias) DoctorPerfil(ctx context.Context, id model.ID) (*model.MiPerfilDoctor, error) {
	var d model.MiPerfilDoctor
	var numero, telP, telC sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT ID, NUMERO, NOMBRE, CORREO, TEL_PERSONAL, TEL_CONSULTORIO FROM DOCTOR WHERE ID = ?`, id).
		Scan(&d.ID, &numero, &d.Nombre, &d.Correo, &telP, &telC)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	d.Numero, d.TelPersonal, d.TelConsultorio = numero.String, telP.String, telC.String
	return &d, nil
}

// TelefonoHospital: el del primer contacto o, si no tiene, el del hospital.
func (r *Cirugias) TelefonoHospital(ctx context.Context, hospital model.ID) (*string, error) {
	var tel sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE((SELECT FIRST 1 K.TELEFONO FROM CONTACTO_HOSPITAL K
		                  WHERE K.HOSPITAL_ID = H.ID ORDER BY K.ORDEN), H.TELEFONO)
		FROM HOSPITAL H WHERE H.ID = ?`, hospital).Scan(&tel)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return textoPtr(tel), err
}

// PersonalContacto: el personal de la cirugía con teléfono y correo, por orden.
func (r *Cirugias) PersonalContacto(ctx context.Context, cirugia model.ID) ([]model.MiPersonal, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT T.NOMBRE, T.PUESTO, T.TELEFONO, T.CORREO
		FROM CIRUGIA_PERSONAL CP JOIN TECNICO T ON T.ID = CP.TECNICO_ID
		WHERE CP.CIRUGIA_ID = ? ORDER BY CP.ORDEN`, cirugia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MiPersonal{}
	for rows.Next() {
		var p model.MiPersonal
		var tel, correo sql.NullString
		if err := rows.Scan(&p.Nombre, &p.Puesto, &tel, &correo); err != nil {
			return nil, err
		}
		p.Telefono, p.Correo = textoPtr(tel), textoPtr(correo)
		out = append(out, p)
	}
	return out, rows.Err()
}

// MaterialPorModelo: los modelos de equipo de la cirugía con cuántas
// unidades lleva cada uno, en el orden en que se pidieron (sin claves).
func (r *Cirugias) MaterialPorModelo(ctx context.Context, cirugia model.ID) ([]model.MiEquipo, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT E.NOMBRE, E.MARCA_MODELO, COUNT(*)
		FROM CIRUGIA_EQUIPO CE JOIN EQUIPO E ON E.ID = CE.EQUIPO_ID
		WHERE CE.CIRUGIA_ID = ?
		GROUP BY E.ID, E.NOMBRE, E.MARCA_MODELO
		ORDER BY MIN(CE.ORDEN)`, cirugia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MiEquipo{}
	for rows.Next() {
		var e model.MiEquipo
		if err := rows.Scan(&e.Nombre, &e.MarcaModelo, &e.Cantidad); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
