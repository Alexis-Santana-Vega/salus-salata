package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/security"
)

// VidaActivacion: vigencia del enlace para elegir contraseña (docs/09 §25).
const VidaActivacion = 24 * time.Hour

// ErrEnlaceInvalido: token inexistente, vencido, ya usado o de un usuario
// inactivo. Un solo error para todos: no revela cuál de los casos fue.
var ErrEnlaceInvalido = errors.New("enlace inválido")

// EnlaceActivacion es el token en claro: sale UNA sola vez hacia el Sysadmin.
type EnlaceActivacion struct {
	Token    string
	ExpiraEn time.Time
}

// DatosActivacion es lo que ve quien abre el enlace antes de elegir contraseña.
type DatosActivacion struct {
	Usuario, Nombre, Correo string
	PrimerAcceso            bool
	ExpiraEn                time.Time
}

// hashInutilizable: hash de un valor aleatorio que nadie conoce. Deja la
// cuenta sin contraseña válida hasta que se active el enlace.
func hashInutilizable() (string, error) {
	r, err := security.RandomHex(32)
	if err != nil {
		return "", err
	}
	return security.HashPassword(r)
}

// nuevoToken genera el token (256 bits) fuera de la transacción.
func nuevoToken(ahora time.Time) (EnlaceActivacion, error) {
	t, err := security.RandomHex(32)
	return EnlaceActivacion{Token: t, ExpiraEn: ahora.Add(VidaActivacion)}, err
}

// guardarEnlace invalida los enlaces anteriores del usuario y guarda el nuevo.
func guardarEnlace(ctx context.Context, tx *sql.Tx, usuarioID model.ID, e EnlaceActivacion, ahora time.Time) error {
	repo := repository.NewActivaciones(tx)
	if err := repo.BorrarDeUsuario(ctx, usuarioID); err != nil {
		return err
	}
	return repo.Crear(ctx, usuarioID, security.HashToken(e.Token), ahora, e.ExpiraEn)
}

// ConsultarActivacion devuelve a quién pertenece un enlace vigente.
func (a *Auth) ConsultarActivacion(ctx context.Context, token string) (*DatosActivacion, error) {
	act, err := repository.NewActivaciones(a.db).Vigente(ctx, security.HashToken(token), a.ahora())
	if errors.Is(err, repository.ErrNoEncontrado) {
		return nil, ErrEnlaceInvalido
	}
	if err != nil {
		return nil, err
	}
	u, err := repository.NewUsuarios(a.db).PorID(ctx, act.UsuarioID)
	if err != nil {
		return nil, err
	}
	return &DatosActivacion{Usuario: u.Usuario, Nombre: u.Nombre, Correo: u.Correo,
		PrimerAcceso: u.UltimoAcceso == nil, ExpiraEn: act.ExpiraEn}, nil
}

// Activar usa el enlace: guarda la contraseña elegida, cierra las sesiones
// previas y abre una nueva. Todo o nada; el enlace sirve una sola vez.
func (a *Auth) Activar(ctx context.Context, token, contrasena string, o model.Origen) (*Sesion, error) {
	ahora := a.ahora()
	hashToken := security.HashToken(token)
	act, err := repository.NewActivaciones(a.db).Vigente(ctx, hashToken, ahora)
	if errors.Is(err, repository.ErrNoEncontrado) {
		return nil, ErrEnlaceInvalido
	}
	if err != nil {
		return nil, err
	}
	u, err := repository.NewUsuarios(a.db).PorID(ctx, act.UsuarioID)
	if err != nil {
		return nil, err
	}
	if err := ValidarContrasena(contrasena, u.Usuario, u.Correo); err != nil {
		return nil, err
	}

	// Lo lento (argon2, aleatorios) antes de abrir la transacción.
	hash, err := security.HashPassword(contrasena)
	if err != nil {
		return nil, err
	}
	familia, err := security.RandomHex(16)
	if err != nil {
		return nil, err
	}

	var s *Sesion
	err = enTx(ctx, a.db, func(tx *sql.Tx) error {
		// Se vuelve a leer dentro: el usuario pudo darse de baja o el enlace
		// reemplazarse mientras tanto. Usar() decide quién gana una carrera.
		act, err := repository.NewActivaciones(tx).Vigente(ctx, hashToken, ahora)
		if errors.Is(err, repository.ErrNoEncontrado) {
			return ErrEnlaceInvalido
		}
		if err != nil {
			return err
		}
		ok, err := repository.NewActivaciones(tx).Usar(ctx, act.ID, ahora)
		if err != nil {
			return err
		}
		if !ok {
			return ErrEnlaceInvalido
		}
		usuarios, sesiones := repository.NewUsuarios(tx), repository.NewSesiones(tx)
		// Rol y datos al día para el token que se emite.
		if u, err = usuarios.PorID(ctx, act.UsuarioID); err != nil {
			return err
		}
		if err := usuarios.CambiarHash(ctx, u.ID, hash, false, ahora); err != nil {
			return err
		}
		if err := sesiones.RevocarDeUsuario(ctx, u.ID, ahora); err != nil {
			return err
		}
		u.DebeCambiarContrasena = false
		if s, err = a.emitir(ctx, sesiones, u, familia, o, ahora); err != nil {
			return err
		}
		if err := usuarios.RegistrarAcceso(ctx, u.ID, ahora); err != nil {
			return err
		}
		return repository.NewAuditoria(tx).Registrar(ctx, model.EventoActivacion, u.ID, u.Usuario, o, ahora)
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}
