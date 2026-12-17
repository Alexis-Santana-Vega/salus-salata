// Package repository es la única capa que escribe SQL. Siempre parametrizado.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"salus/backend/internal/model"
)

// ErrNoEncontrado se devuelve cuando la fila buscada no existe.
var ErrNoEncontrado = errors.New("no encontrado")

// DBTX lo cumplen *sql.DB y *sql.Tx: el mismo repositorio sirve dentro o
// fuera de una transacción.
type DBTX interface {
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

type Usuarios struct{ db DBTX }

func NewUsuarios(db DBTX) *Usuarios { return &Usuarios{db: db} }

var (
	ordenUsuarios = map[string]string{"usuario": "U.USUARIO", "nombre": "U.NOMBRE", "correo": "U.CORREO",
		"rol": "R.CLAVE", "ultimoAcceso": "U.ULTIMO_ACCESO", "creadoEn": "U.CREADO_EN"}
	indicesUsuarios  = map[string]string{"UQ_USUARIO_USUARIO": "usuario", "UQ_USUARIO_CORREO": "correo", "UX_USUARIO_DOCTOR": "doctorId"}
	foraneasUsuarios = map[string]string{"FK_USUARIO_DOCTOR": "doctorId"}
)

// El rol y el doctor vinculado se traen con JOIN en la misma consulta (sin N+1).
const selectUsuario = `
SELECT U.ID, U.USUARIO, U.CORREO, U.NOMBRE, R.CLAVE, U.ACTIVO,
       U.DEBE_CAMBIAR_CONTRASENA, U.ULTIMO_ACCESO, U.CREADO_EN, U.HASH_CONTRASENA,
       U.DOCTOR_ID, D.NUMERO, D.NOMBRE
FROM USUARIO U
JOIN ROL R ON R.ID = U.ROL_ID
LEFT JOIN DOCTOR D ON D.ID = U.DOCTOR_ID`

func scanUsuario(s interface{ Scan(...any) error }) (*model.Usuario, error) {
	var u model.Usuario
	var ultimo sql.NullTime
	var doctor model.ID
	var numero, nombre sql.NullString
	err := s.Scan(&u.ID, &u.Usuario, &u.Correo, &u.Nombre, &u.Rol, &u.Activo,
		&u.DebeCambiarContrasena, &ultimo, &u.CreadoEn, &u.HashContrasena, &doctor, &numero, &nombre)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	u.Rol = strings.TrimSpace(u.Rol)
	if ultimo.Valid {
		u.UltimoAcceso = &ultimo.Time
	}
	if !doctor.IsZero() {
		u.Doctor = &model.UsuarioDoctor{ID: doctor, Numero: numero.String, Nombre: nombre.String}
	}
	return &u, nil
}

// PorIdentificador busca por usuario o correo (ya normalizados en minúsculas).
func (r *Usuarios) PorIdentificador(ctx context.Context, ident string) (*model.Usuario, error) {
	return scanUsuario(r.db.QueryRowContext(ctx,
		selectUsuario+` WHERE U.USUARIO = ? OR U.CORREO = ?`, ident, ident))
}

// PorID devuelve el usuario aunque esté dado de baja (la sesión lo revisa).
func (r *Usuarios) PorID(ctx context.Context, id model.ID) (*model.Usuario, error) {
	return scanUsuario(r.db.QueryRowContext(ctx, selectUsuario+` WHERE U.ID = ?`, id))
}

// Listar devuelve una página de usuarios según ?estado; busca por usuario, nombre o
// correo. OFFSET porque la tabla de usuarios es pequeña (docs/09 §4).
func (r *Usuarios) Listar(ctx context.Context, q Consulta) ([]model.Usuario, int, error) {
	orden, err := orderBy(q.Orden, ordenUsuarios, "nombre", "U.ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "U.ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "U.USUARIO", "U.NOMBRE", "U.CORREO")
	where += filtro
	args = append(args, valores...)

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM USUARIO U`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx,
		selectUsuario+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`, append(args, q.Offset, q.Limite)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]model.Usuario, 0, q.Limite)
	for rows.Next() {
		u, err := scanUsuario(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *u)
	}
	return out, total, rows.Err()
}

// HaySysadminActivo indica si ya existe al menos un Sysadmin activo.
func (r *Usuarios) HaySysadminActivo(ctx context.Context) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM USUARIO U JOIN ROL R ON R.ID = U.ROL_ID
		WHERE R.CLAVE = ? AND U.ACTIVO`, model.RolSysadmin).Scan(&n)
	return n > 0, err
}

// BloquearSysadmins toma el candado de los Sysadmin activos y dice cuántos
// son: dos bajas (o cambios de rol) simultáneas no dejan la cuenta en cero.
func (r *Usuarios) BloquearSysadmins(ctx context.Context) (int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ID FROM USUARIO
		WHERE ACTIVO = TRUE AND ROL_ID = (SELECT ID FROM ROL WHERE CLAVE = ?) WITH LOCK`, model.RolSysadmin)
	if err != nil {
		return 0, conflictoBloqueo(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	return n, conflictoBloqueo(rows.Err())
}

// DoctorConUsuario dice si el doctor ya tiene un usuario activo distinto de excluir.
func (r *Usuarios) DoctorConUsuario(ctx context.Context, doctor, excluir model.ID) (bool, error) {
	// Un ID cero viaja como NULL: la condición solo va si hay a quién excluir.
	q, args := `SELECT COUNT(*) FROM USUARIO WHERE DOCTOR_ID = ? AND ACTIVO = TRUE`, []any{doctor}
	if !excluir.IsZero() {
		q, args = q+` AND ID <> ?`, append(args, excluir)
	}
	var n int
	err := r.db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n > 0, err
}

// doctorArg guarda el doctor vinculado (NULL si no tiene).
func doctorArg(u model.Usuario) any {
	if u.Doctor == nil {
		return nil
	}
	return u.Doctor.ID
}

// Crear inserta el usuario con un id nuevo y lo devuelve.
func (r *Usuarios) Crear(ctx context.Context, u model.Usuario, ahora time.Time) (model.ID, error) {
	id := u.ID
	if id.IsZero() {
		id = model.NuevoID()
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO USUARIO (ID, USUARIO, CORREO, NOMBRE, HASH_CONTRASENA, ROL_ID, DOCTOR_ID, ACTIVO,
		                     DEBE_CAMBIAR_CONTRASENA, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, (SELECT ID FROM ROL WHERE CLAVE = ?), ?, ?, ?, ?, ?)`,
		id, u.Usuario, u.Correo, u.Nombre, u.HashContrasena, u.Rol, doctorArg(u), u.Activo,
		u.DebeCambiarContrasena, ahora, ahora)
	return id, integridad(err, indicesUsuarios, foraneasUsuarios)
}

// Actualizar cambia nombre, correo, rol y doctor de un usuario activo (el
// usuario no cambia nunca).
func (r *Usuarios) Actualizar(ctx context.Context, u model.Usuario, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE USUARIO SET NOMBRE = ?, CORREO = ?, ROL_ID = (SELECT ID FROM ROL WHERE CLAVE = ?), DOCTOR_ID = ?,
		       ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		u.Nombre, u.Correo, u.Rol, doctorArg(u), ahora, u.ID)
	if err != nil {
		return integridad(err, indicesUsuarios, foraneasUsuarios)
	}
	return unaFila(res)
}

// Baja lógica: el usuario se conserva para el historial (cirugías, bitácora).
func (r *Usuarios) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE USUARIO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return err
	}
	return unaFila(res)
}

func (r *Usuarios) RegistrarAcceso(ctx context.Context, id model.ID, ahora time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE USUARIO SET ULTIMO_ACCESO = ? WHERE ID = ?`, ahora, id)
	return err
}

// CambiarHash guarda un hash nuevo (cambio de contraseña o rehash por
// parámetros nuevos) y fija si debe cambiarla en el siguiente acceso.
func (r *Usuarios) CambiarHash(ctx context.Context, id model.ID, hash string, debeCambiar bool, ahora time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE USUARIO SET HASH_CONTRASENA = ?, DEBE_CAMBIAR_CONTRASENA = ?, ACTUALIZADO_EN = ?
		WHERE ID = ?`, hash, debeCambiar, ahora, id)
	return err
}

// UsuariosDeDoctores devuelve el usuario activo de cada doctor (si tiene),
// en una sola consulta.
func (r *Usuarios) UsuariosDeDoctores(ctx context.Context, doctores []model.ID) (map[model.ID]*model.DoctorUsuario, error) {
	out := map[model.ID]*model.DoctorUsuario{}
	if len(doctores) == 0 {
		return out, nil
	}
	in, args := marcas(doctores)
	rows, err := r.db.QueryContext(ctx, `
		SELECT DOCTOR_ID, ID, USUARIO FROM USUARIO WHERE ACTIVO = TRUE AND DOCTOR_ID IN (`+in+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var doc model.ID
		var u model.DoctorUsuario
		if err := rows.Scan(&doc, &u.ID, &u.Usuario); err != nil {
			return nil, err
		}
		out[doc] = &u
	}
	return out, rows.Err()
}

// BajaDeDoctor da de baja al usuario activo vinculado al doctor, cierra sus
// sesiones e invalida sus enlaces (se llama dentro de la transacción de la baja del doctor).
func (r *Usuarios) BajaDeDoctor(ctx context.Context, doctor model.ID, ahora time.Time) error {
	if _, err := r.db.ExecContext(ctx, `
		UPDATE SESION SET REVOCADA_EN = ?
		WHERE REVOCADA_EN IS NULL AND USUARIO_ID IN (SELECT ID FROM USUARIO WHERE DOCTOR_ID = ? AND ACTIVO = TRUE)`,
		ahora, doctor); err != nil {
		return err
	}
	// Sus enlaces de activación pendientes dejan de servir (docs/09 §25).
	if _, err := r.db.ExecContext(ctx, `
		DELETE FROM ACTIVACION
		WHERE USUARIO_ID IN (SELECT ID FROM USUARIO WHERE DOCTOR_ID = ? AND ACTIVO = TRUE)`, doctor); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE USUARIO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE DOCTOR_ID = ? AND ACTIVO = TRUE`, ahora, doctor)
	return err
}

// Reactivar solo vuelve a poner ACTIVO: las sesiones siguen revocadas y la
// contraseña no cambia. Usuario y correo son únicos para siempre; el doctor
// vinculado puede tener ya otro usuario activo (409 en doctorId).
func (r *Usuarios) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "USUARIO", id, ahora, indicesUsuarios)
}
