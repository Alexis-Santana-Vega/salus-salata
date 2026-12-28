package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
)

type Doctores struct{ db DBTX }

func NewDoctores(db DBTX) *Doctores { return &Doctores{db: db} }

var (
	ordenDoctores    = map[string]string{"nombre": "D.NOMBRE", "numero": "D.NUMERO", "correo": "D.CORREO", "municipio": "M.NOMBRE", "creadoEn": "D.CREADO_EN"}
	indicesDoctores  = map[string]string{"UQ_DOCTOR_NUMERO": "numero", "UQ_DOCTOR_CORREO": "correo"}
	foraneasDoctores = map[string]string{"FK_DOCTOR_ASENTAMIENTO": "asentamientoId"}
)

// Dirección con LEFT JOIN al catálogo: una sola consulta (sin N+1).
var selectDoctor = `
SELECT D.ID, D.NUMERO, D.NOMBRE, D.CORREO, D.TEL_PERSONAL, D.TEL_CONSULTORIO,
       ` + columnasDireccion("D") + `, D.ACTIVO, D.CREADO_EN, D.ACTUALIZADO_EN
FROM DOCTOR D` + joinDireccion("D")

func scanDoctor(s interface{ Scan(...any) error }) (*model.Doctor, error) {
	var d model.Doctor
	var numero, telP, telC sql.NullString
	var dir direccionScan
	dest := append([]any{&d.ID, &numero, &d.Nombre, &d.Correo, &telP, &telC}, dir.destinos()...)
	dest = append(dest, &d.Activo, &d.CreadoEn, &d.ActualizadoEn)
	err := s.Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	d.Numero, d.TelPersonal, d.TelConsultorio = numero.String, telP.String, telC.String
	d.Direccion = dir.modelo()
	return &d, nil
}

// Listar devuelve una página de doctores según ?estado; busca por nombre, número o correo.
func (r *Doctores) Listar(ctx context.Context, q Consulta) ([]model.Doctor, int, error) {
	orden, err := orderBy(q.Orden, ordenDoctores, "nombre", "D.ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "D.ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "D.NOMBRE", "D.NUMERO", "D.CORREO")
	where += filtro
	args = append(args, valores...)

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM DOCTOR D`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx,
		selectDoctor+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`,
		append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.Doctor, 0, q.Limite)
	for rows.Next() {
		d, err := scanDoctor(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		out = append(out, *d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	// Hospitales de toda la página en una sola consulta (sin N+1).
	ids := make([]model.ID, len(out))
	for i, d := range out {
		ids[i] = d.ID
	}
	hosp, err := r.HospitalesDe(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	usuarios, err := NewUsuarios(r.db).UsuariosDeDoctores(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range out {
		out[i].Hospitales = hosp[out[i].ID]
		out[i].Usuario = usuarios[out[i].ID]
	}
	return out, total, nil
}

// PorID devuelve el doctor (aunque esté dado de baja) con sus hospitales.
func (r *Doctores) PorID(ctx context.Context, id model.ID) (*model.Doctor, error) {
	d, err := scanDoctor(r.db.QueryRowContext(ctx, selectDoctor+` WHERE D.ID = ?`, id))
	if err != nil {
		return nil, err
	}
	hosp, err := r.HospitalesDe(ctx, []model.ID{id})
	if err != nil {
		return nil, err
	}
	d.Hospitales = hosp[id]
	usuarios, err := NewUsuarios(r.db).UsuariosDeDoctores(ctx, []model.ID{id})
	if err != nil {
		return nil, err
	}
	d.Usuario = usuarios[id]
	return d, nil
}

// campos editables en el orden de las columnas.
func camposDoctor(d model.Doctor) []any {
	return append([]any{d.Nombre, d.Correo, nulo(d.TelPersonal), nulo(d.TelConsultorio)},
		valoresDireccion(d.Direccion)...)
}

func (r *Doctores) Crear(ctx context.Context, d model.Doctor) error {
	args := append([]any{d.ID}, camposDoctor(d)...)
	args = append(args, d.CreadoEn, d.ActualizadoEn)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO DOCTOR (ID, NUMERO, NOMBRE, CORREO, TEL_PERSONAL, TEL_CONSULTORIO,
		                    CALLE, NUM_EXTERIOR, NUM_INTERIOR, ASENTAMIENTO_ID, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, 'DOC-' || LPAD(CAST(NEXT VALUE FOR SEQ_DOCTOR_NUMERO AS VARCHAR(10)), 4, '0'),
		        ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, args...)
	return integridad(err, indicesDoctores, foraneasDoctores)
}

func (r *Doctores) Actualizar(ctx context.Context, d model.Doctor) error {
	args := append(camposDoctor(d), d.ActualizadoEn, d.ID)
	res, err := r.db.ExecContext(ctx, `
		UPDATE DOCTOR SET NOMBRE = ?, CORREO = ?, TEL_PERSONAL = ?, TEL_CONSULTORIO = ?,
		       CALLE = ?, NUM_EXTERIOR = ?, NUM_INTERIOR = ?, ASENTAMIENTO_ID = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`, args...)
	if err != nil {
		return integridad(err, indicesDoctores, foraneasDoctores)
	}
	return unaFila(res)
}

func (r *Doctores) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE DOCTOR SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return err
	}
	return unaFila(res)
}

// HospitalesDe devuelve los hospitales activos de cada doctor, por nombre, en
// una sola consulta. Todo doctor pedido trae su lista (vacía si no tiene).
func (r *Doctores) HospitalesDe(ctx context.Context, doctores []model.ID) (map[model.ID][]model.HospitalRef, error) {
	out := make(map[model.ID][]model.HospitalRef, len(doctores))
	for _, id := range doctores {
		out[id] = []model.HospitalRef{}
	}
	if len(doctores) == 0 {
		return out, nil
	}
	in, args := marcas(doctores)
	rows, err := r.db.QueryContext(ctx, `
		SELECT DH.DOCTOR_ID, H.ID, H.CLAVE, H.NOMBRE
		FROM DOCTOR_HOSPITAL DH JOIN HOSPITAL H ON H.ID = DH.HOSPITAL_ID
		WHERE H.ACTIVO = TRUE AND DH.DOCTOR_ID IN (`+in+`)
		ORDER BY H.NOMBRE, H.ID`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var doc model.ID
		var h model.HospitalRef
		if err := rows.Scan(&doc, &h.ID, &h.Clave, &h.Nombre); err != nil {
			return nil, err
		}
		out[doc] = append(out[doc], h)
	}
	return out, rows.Err()
}

// HospitalesActivos dice cuáles de los ids son hospitales activos.
func (r *Doctores) HospitalesActivos(ctx context.Context, ids []model.ID) (map[model.ID]bool, error) {
	out := map[model.ID]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `SELECT ID FROM HOSPITAL WHERE ACTIVO = TRUE AND ID IN (`+in+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// ReemplazarHospitales deja esos hospitales activos al doctor. Los vínculos con
// hospitales dados de baja no se ven en el formulario ni pueden venir en la
// petición, así que se conservan: vuelven solos al reactivar el hospital.
func (r *Doctores) ReemplazarHospitales(ctx context.Context, doctor model.ID, hospitales []model.ID) error {
	if _, err := r.db.ExecContext(ctx, `
		DELETE FROM DOCTOR_HOSPITAL
		WHERE DOCTOR_ID = ? AND HOSPITAL_ID IN (SELECT ID FROM HOSPITAL WHERE ACTIVO = TRUE)`, doctor); err != nil {
		return err
	}
	for _, h := range hospitales {
		if _, err := r.db.ExecContext(ctx, `INSERT INTO DOCTOR_HOSPITAL (ID, DOCTOR_ID, HOSPITAL_ID) VALUES (?, ?, ?)`,
			model.NuevoID(), doctor, h); err != nil {
			return err
		}
	}
	return nil
}

// Reactivar: el correo puede chocar con otro doctor activo (409 en correo).
// Su usuario del portal sigue dado de baja: se reactiva aparte.
func (r *Doctores) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "DOCTOR", id, ahora, indicesDoctores)
}
