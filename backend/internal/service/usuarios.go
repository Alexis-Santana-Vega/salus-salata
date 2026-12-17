package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/security"
)

type Usuarios struct {
	db  *sql.DB
	log *slog.Logger
}

func NewUsuarios(db *sql.DB, log *slog.Logger) *Usuarios { return &Usuarios{db: db, log: log} }

// DatosUsuario es lo que captura el Sysadmin. Usuario solo cuenta en el alta.
type DatosUsuario struct {
	Usuario, Nombre, Correo, Rol string
	DoctorID                     *model.ID
}

func (d DatosUsuario) normalizar() DatosUsuario {
	d.Usuario, d.Correo, d.Nombre = Normalizar(d.Usuario), Normalizar(d.Correo), limpiar(d.Nombre)
	return d
}

// ErrConflicto: la operación choca con una regla de los usuarios (409).
type ErrConflicto struct{ Mensaje string }

func (e ErrConflicto) Error() string { return e.Mensaje }

// ReglaRolDoctor: el doctor es obligatorio con el rol Doctor y no va en otro rol.
func ReglaRolDoctor(rol string, doctor *model.ID) *ErrCampo {
	switch {
	case rol == model.RolDoctor && (doctor == nil || doctor.IsZero()):
		return &ErrCampo{"doctorId", "Elige el doctor de este usuario"}
	case rol != model.RolDoctor && doctor != nil && !doctor.IsZero():
		return &ErrCampo{"doctorId", "Solo un usuario con rol Doctor se vincula a un doctor"}
	}
	return nil
}

// ReglaCambio revisa una edición o baja (baja = rolNuevo vacío): nadie se da
// de baja ni se cambia el rol a sí mismo, y siempre queda un Sysadmin activo.
// sysadmins es cuántos Sysadmin activos hay ahora (incluido el usuario).
func ReglaCambio(actor, usuario model.ID, rolActual, rolNuevo string, sysadmins int) *ErrConflicto {
	baja := rolNuevo == ""
	switch {
	case actor == usuario && baja:
		return &ErrConflicto{"No puedes darte de baja a ti mismo"}
	case actor == usuario && rolNuevo != rolActual:
		return &ErrConflicto{"No puedes cambiar tu propio rol"}
	case rolActual == model.RolSysadmin && (baja || rolNuevo != model.RolSysadmin) && sysadmins <= 1:
		return &ErrConflicto{"Debe quedar al menos un Sysadmin activo"}
	}
	return nil
}

func (s *Usuarios) Listar(ctx context.Context, q repository.Consulta) ([]model.Usuario, int, error) {
	return repository.NewUsuarios(s.db).Listar(ctx, q)
}

// activo devuelve el usuario si existe y no está dado de baja.
func activo(ctx context.Context, repo *repository.Usuarios, id model.ID) (*model.Usuario, error) {
	u, err := repo.PorID(ctx, id)
	if err == nil && !u.Activo {
		return nil, repository.ErrNoEncontrado
	}
	return u, err
}

// Obtener devuelve el usuario aunque esté dado de baja (ver Activo).
func (s *Usuarios) Obtener(ctx context.Context, id model.ID) (*model.Usuario, error) {
	return repository.NewUsuarios(s.db).PorID(ctx, id)
}

// validarDoctor: con rol Doctor, el doctor existe, está activo y no tiene ya
// otro usuario activo (excluir = el usuario que se edita).
func validarDoctor(ctx context.Context, tx *sql.Tx, d DatosUsuario, excluir model.ID) error {
	if d.Rol != model.RolDoctor {
		return nil
	}
	ok, err := repository.NewCirugias(tx).Activo(ctx, "DOCTOR", *d.DoctorID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrCampo{"doctorId", "Elige un doctor del catálogo"}
	}
	tiene, err := repository.NewUsuarios(tx).DoctorConUsuario(ctx, *d.DoctorID, excluir)
	if err != nil {
		return err
	}
	if tiene {
		return repository.ErrDuplicado{Campo: "doctorId"}
	}
	return nil
}

func doctorRef(id *model.ID) *model.UsuarioDoctor {
	if id == nil || id.IsZero() {
		return nil
	}
	return &model.UsuarioDoctor{ID: *id}
}

// Crear da de alta al usuario sin contraseña válida y con un enlace de
// activación para que la elija. Devuelve el enlace UNA sola vez.
func (s *Usuarios) Crear(ctx context.Context, actor model.ID, d DatosUsuario, o model.Origen) (*model.Usuario, *EnlaceActivacion, error) {
	d = d.normalizar()
	if e := ReglaRolDoctor(d.Rol, d.DoctorID); e != nil {
		return nil, nil, *e
	}
	hash, err := hashInutilizable()
	if err != nil {
		return nil, nil, err
	}
	ahora := time.Now().UTC()
	enlace, err := nuevoToken(ahora)
	if err != nil {
		return nil, nil, err
	}
	var out *model.Usuario
	err = enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewUsuarios(tx)
		if err := validarDoctor(ctx, tx, d, model.ID{}); err != nil {
			return err
		}
		id, err := repo.Crear(ctx, model.Usuario{Usuario: d.Usuario, Correo: d.Correo, Nombre: d.Nombre,
			HashContrasena: hash, Rol: d.Rol, Doctor: doctorRef(d.DoctorID), Activo: true, DebeCambiarContrasena: true}, ahora)
		if err != nil {
			return err
		}
		if err := guardarEnlace(ctx, tx, id, enlace, ahora); err != nil {
			return err
		}
		if err := auditarAdmin(ctx, tx, model.EventoUsuarioAlta, id, actor, o, ahora); err != nil {
			return err
		}
		out, err = repo.PorID(ctx, id)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return out, &enlace, nil
}

// Actualizar cambia nombre, correo, rol y doctor. Si cambia el rol o el
// doctor, se cierran sus sesiones (el token lleva el rol).
func (s *Usuarios) Actualizar(ctx context.Context, actor, id model.ID, d DatosUsuario) (*model.Usuario, error) {
	d = d.normalizar()
	if e := ReglaRolDoctor(d.Rol, d.DoctorID); e != nil {
		return nil, *e
	}
	ahora := time.Now().UTC()
	var out *model.Usuario
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewUsuarios(tx)
		u, err := activo(ctx, repo, id)
		if err != nil {
			return err
		}
		if err := s.revisarCambio(ctx, repo, actor, u, d.Rol); err != nil {
			return err
		}
		if err := validarDoctor(ctx, tx, d, id); err != nil {
			return err
		}
		nuevo := model.Usuario{ID: id, Nombre: d.Nombre, Correo: d.Correo, Rol: d.Rol, Doctor: doctorRef(d.DoctorID)}
		if err := repo.Actualizar(ctx, nuevo, ahora); err != nil {
			return err
		}
		if u.Rol != d.Rol || u.DoctorID() != nuevo.DoctorID() {
			if err := repository.NewSesiones(tx).RevocarDeUsuario(ctx, id, ahora); err != nil {
				return err
			}
		}
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

// revisarCambio aplica ReglaCambio; solo si el usuario es Sysadmin y deja de
// serlo se bloquean y cuentan los Sysadmin activos.
func (s *Usuarios) revisarCambio(ctx context.Context, repo *repository.Usuarios, actor model.ID, u *model.Usuario, rolNuevo string) error {
	sysadmins := 0
	if u.Rol == model.RolSysadmin && rolNuevo != model.RolSysadmin {
		var err error
		if sysadmins, err = repo.BloquearSysadmins(ctx); err != nil {
			return err
		}
	}
	if e := ReglaCambio(actor, u.ID, u.Rol, rolNuevo, sysadmins); e != nil {
		return *e
	}
	return nil
}

// Restablecer anula la contraseña actual, cierra todas las sesiones del
// usuario y genera un enlace nuevo (los anteriores dejan de servir).
// Devuelve el enlace UNA sola vez.
func (s *Usuarios) Restablecer(ctx context.Context, actor, id model.ID, o model.Origen) (*EnlaceActivacion, error) {
	if _, err := activo(ctx, repository.NewUsuarios(s.db), id); err != nil {
		return nil, err
	}
	hash, err := hashInutilizable()
	if err != nil {
		return nil, err
	}
	ahora := time.Now().UTC()
	enlace, err := nuevoToken(ahora)
	if err != nil {
		return nil, err
	}
	err = enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewUsuarios(tx)
		if _, err := activo(ctx, repo, id); err != nil {
			return err
		}
		if err := repo.CambiarHash(ctx, id, hash, true, ahora); err != nil {
			return err
		}
		if err := repository.NewSesiones(tx).RevocarDeUsuario(ctx, id, ahora); err != nil {
			return err
		}
		if err := guardarEnlace(ctx, tx, id, enlace, ahora); err != nil {
			return err
		}
		return auditarAdmin(ctx, tx, model.EventoRestablecer, id, actor, o, ahora)
	})
	if err != nil {
		return nil, err
	}
	return &enlace, nil
}

// Baja lógica: conserva el historial, cierra todas sus sesiones e invalida
// sus enlaces de activación pendientes.
func (s *Usuarios) Baja(ctx context.Context, actor, id model.ID, o model.Origen) error {
	ahora := time.Now().UTC()
	return enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewUsuarios(tx)
		u, err := activo(ctx, repo, id)
		if err != nil {
			return err
		}
		if err := s.revisarCambio(ctx, repo, actor, u, ""); err != nil {
			return err
		}
		if err := repo.Baja(ctx, id, ahora); err != nil {
			return err
		}
		if err := repository.NewSesiones(tx).RevocarDeUsuario(ctx, id, ahora); err != nil {
			return err
		}
		if err := repository.NewActivaciones(tx).BorrarDeUsuario(ctx, id); err != nil {
			return err
		}
		return auditarAdmin(ctx, tx, model.EventoUsuarioBaja, id, actor, o, ahora)
	})
}

// Reactivar vuelve a activar al usuario. Solo cambia ACTIVO: sus sesiones
// siguen revocadas (inicia sesión de nuevo) y la contraseña no se toca. Con
// rol Doctor, su doctor debe estar activo y sin otro usuario activo.
func (s *Usuarios) Reactivar(ctx context.Context, actor, id model.ID, o model.Origen) (*model.Usuario, error) {
	ahora := time.Now().UTC()
	var out *model.Usuario
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewUsuarios(tx)
		u, err := repo.PorID(ctx, id)
		if err != nil {
			return err
		}
		if u.Rol == model.RolDoctor && !u.Activo {
			ok, err := repository.NewCirugias(tx).Activo(ctx, "DOCTOR", u.DoctorID())
			if err != nil {
				return err
			}
			if !ok {
				return ErrConflicto{"Su doctor está dado de baja: reactive primero al doctor"}
			}
		}
		if err := repo.Reactivar(ctx, id, ahora); err != nil {
			return err
		}
		if err := auditarAdmin(ctx, tx, model.EventoUsuarioReactivado, id, actor, o, ahora); err != nil {
			return err
		}
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

// auditarAdmin registra en AUDITORIA_ACCESO una acción del Sysadmin sobre un
// usuario: el afectado en USUARIO_ID y el usuario del Sysadmin como
// identificador. Nunca la contraseña.
func auditarAdmin(ctx context.Context, tx *sql.Tx, evento string, usuario, actor model.ID, o model.Origen, ahora time.Time) error {
	a, err := repository.NewUsuarios(tx).PorID(ctx, actor)
	if err != nil && !errors.Is(err, repository.ErrNoEncontrado) {
		return err
	}
	ident := ""
	if a != nil {
		ident = a.Usuario
	}
	return repository.NewAuditoria(tx).Registrar(ctx, evento, usuario, ident, o, ahora)
}

// SysadminInicial son los datos del primer Sysadmin (variables INITIAL_ADMIN_*).
type SysadminInicial struct {
	Usuario, Correo, Nombre, Contrasena string
}

// AsegurarSysadmin crea el primer Sysadmin solo si no existe ninguno activo.
// Queda marcado para cambiar la contraseña en su primer acceso. La
// contraseña nunca se escribe en el log.
func (s *Usuarios) AsegurarSysadmin(ctx context.Context, ini SysadminInicial) error {
	hay, err := repository.NewUsuarios(s.db).HaySysadminActivo(ctx)
	if err != nil || hay {
		return err
	}
	if ini.Usuario == "" || ini.Contrasena == "" {
		s.log.Warn("no hay ningún Sysadmin; define INITIAL_ADMIN_* en .env para crearlo")
		return nil
	}
	if err := ValidarContrasena(ini.Contrasena, ini.Usuario, ini.Correo); err != nil {
		return err
	}
	hash, err := security.HashPassword(ini.Contrasena)
	if err != nil {
		return err
	}

	// Se vuelve a comprobar dentro de la transacción: dos arranques a la vez
	// no crean dos Sysadmin (el segundo choca con el UNIQUE y se revierte).
	creado := false
	err = enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewUsuarios(tx)
		hay, err := repo.HaySysadminActivo(ctx)
		if err != nil || hay {
			return err
		}
		_, err = repo.Crear(ctx, model.Usuario{
			Usuario: Normalizar(ini.Usuario), Correo: Normalizar(ini.Correo), Nombre: ini.Nombre,
			HashContrasena: hash, Rol: model.RolSysadmin, Activo: true, DebeCambiarContrasena: true,
		}, time.Now().UTC())
		creado = err == nil
		return err
	})
	if creado {
		s.log.Info("Sysadmin inicial creado; debe cambiar su contraseña al entrar", "usuario", Normalizar(ini.Usuario))
	}
	return err
}
