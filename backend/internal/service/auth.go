// Package service contiene las reglas de negocio. No conoce HTTP: recibe
// datos ya validados en forma y devuelve modelos o errores de dominio.
package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/security"
)

// Política anti fuerza bruta (ventana deslizante sobre AUDITORIA_ACCESO).
const (
	VentanaIntentos      = 15 * time.Minute
	MaxFallidosPorCuenta = 5  // por usuario/correo (exista o no)
	MaxFallidosPorIP     = 20 // por IP, sumando todas las cuentas
	MinLargoContrasena   = 12
	MaxLargoContrasena   = 128 // tope para que argon2 no se use como DoS
)

// Errores de dominio; el handler los traduce a respuestas HTTP.
var (
	ErrCredenciales       = errors.New("credenciales inválidas")
	ErrDemasiadosIntentos = errors.New("demasiados intentos")
	ErrSesionInvalida     = errors.New("sesión inválida")
)

// ErrBloqueo: demasiados intentos; Minutos es cuánto falta para reintentar.
// errors.Is(err, ErrDemasiadosIntentos) sigue siendo cierto.
type ErrBloqueo struct{ Minutos int }

func (e ErrBloqueo) Error() string        { return ErrDemasiadosIntentos.Error() }
func (e ErrBloqueo) Is(target error) bool { return target == ErrDemasiadosIntentos }

// revisarBloqueo aplica los límites por cuenta y por IP sobre la ventana
// deslizante. Si hay bloqueo, lo audita y calcula cuándo vence: cuando el
// intento que lo provoca sale de la ventana.
func (a *Auth) revisarBloqueo(ctx context.Context, uid model.ID, ident string, o model.Origen, ahora time.Time) error {
	auditoria := repository.NewAuditoria(a.db)
	desde := ahora.Add(-VentanaIntentos)
	porIdent, porIP, err := auditoria.FallidosDesde(ctx, ident, o.IP, desde)
	if err != nil {
		return err
	}
	if porIdent < MaxFallidosPorCuenta && porIP < MaxFallidosPorIP {
		return nil
	}
	a.auditar(ctx, model.EventoLoginBloqueado, uid, ident, o)
	vence := ahora
	for _, l := range []struct {
		ip           bool
		valor        string
		cuenta, tope int
	}{{false, ident, porIdent, MaxFallidosPorCuenta}, {true, o.IP, porIP, MaxFallidosPorIP}} {
		if l.cuenta < l.tope {
			continue
		}
		f, err := auditoria.FallidoN(ctx, l.ip, l.valor, desde, l.cuenta-l.tope)
		if err != nil {
			return err
		}
		if v := f.Add(VentanaIntentos); v.After(vence) {
			vence = v
		}
	}
	minutos := int(vence.Sub(ahora).Minutes()) + 1 // redondeo hacia arriba
	if minutos > int(VentanaIntentos.Minutes()) {
		minutos = int(VentanaIntentos.Minutes())
	}
	return ErrBloqueo{Minutos: minutos}
}

// ErrContrasenaDebil describe por qué una contraseña no cumple la política.
type ErrContrasenaDebil struct{ Motivo string }

func (e ErrContrasenaDebil) Error() string { return e.Motivo }

// Sesion es lo que recibe el cliente al iniciar sesión o renovarla.
type Sesion struct {
	AccessToken   string
	AccessExpira  time.Time
	RefreshToken  string // va en cookie httpOnly, nunca en el cuerpo
	RefreshExpira time.Time
	Usuario       model.Usuario
}

type Auth struct {
	db          *sql.DB
	tokens      *security.Tokens
	refreshVida time.Duration
	hashFalso   string // para igualar tiempos cuando el usuario no existe
	log         *slog.Logger
	ahora       func() time.Time
}

func NewAuth(db *sql.DB, tokens *security.Tokens, refreshVida time.Duration, log *slog.Logger) (*Auth, error) {
	falso, err := security.HashPassword("hash-falso-para-igualar-tiempos")
	if err != nil {
		return nil, err
	}
	return &Auth{db: db, tokens: tokens, refreshVida: refreshVida, hashFalso: falso, log: log,
		ahora: func() time.Time { return time.Now().UTC() }}, nil
}

// Normalizar deja usuario/correo en minúsculas y sin espacios.
func Normalizar(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Login valida credenciales con límites por cuenta y por IP. Ante usuario
// inexistente, contraseña incorrecta o cuenta inactiva responde lo mismo, y
// tarda lo mismo, para no revelar qué cuentas existen.
func (a *Auth) Login(ctx context.Context, ident, contrasena string, o model.Origen) (*Sesion, error) {
	ident = Normalizar(ident)
	ahora := a.ahora()
	usuarios := repository.NewUsuarios(a.db)

	// 1. ¿Se superó el límite de intentos fallidos recientes?
	if err := a.revisarBloqueo(ctx, model.ID{}, ident, o, ahora); err != nil {
		return nil, err
	}

	// 2. Buscar y verificar. Si no existe, se verifica contra un hash falso
	//    para que la respuesta tarde lo mismo.
	u, err := usuarios.PorIdentificador(ctx, ident)
	if err != nil && !errors.Is(err, repository.ErrNoEncontrado) {
		return nil, err
	}
	hash := a.hashFalso
	if u != nil {
		hash = u.HashContrasena
	}
	ok, err := security.VerifyPassword(contrasena, hash)
	if err != nil {
		return nil, fmt.Errorf("verificar contraseña: %w", err)
	}
	if u == nil || !ok || !u.Activo {
		var uid model.ID
		if u != nil {
			uid = u.ID
		}
		a.auditar(ctx, model.EventoLoginFallido, uid, ident, o)
		return nil, ErrCredenciales
	}

	// 3. Lo lento (argon2, aleatorios) se calcula antes de abrir la transacción.
	//    Si los parámetros de argon2 cambiaron, se aprovecha para rehashear.
	var nuevoHash string
	if security.NeedsRehash(u.HashContrasena) {
		if nuevoHash, err = security.HashPassword(contrasena); err != nil {
			return nil, err
		}
	}
	familia, err := security.RandomHex(16)
	if err != nil {
		return nil, err
	}

	// 4. Sesión nueva, último acceso y auditoría: todo o nada.
	var s *Sesion
	err = enTx(ctx, a.db, func(tx *sql.Tx) error {
		usuarios, sesiones := repository.NewUsuarios(tx), repository.NewSesiones(tx)
		if nuevoHash != "" {
			if err := usuarios.CambiarHash(ctx, u.ID, nuevoHash, u.DebeCambiarContrasena, ahora); err != nil {
				return err
			}
		}
		if err := sesiones.BorrarVencidas(ctx, u.ID, ahora); err != nil {
			return err
		}
		var err error
		if s, err = a.emitir(ctx, sesiones, u, familia, o, ahora); err != nil {
			return err
		}
		if err := usuarios.RegistrarAcceso(ctx, u.ID, ahora); err != nil {
			return err
		}
		return repository.NewAuditoria(tx).Registrar(ctx, model.EventoLoginOK, u.ID, ident, o, ahora)
	})
	return s, err
}

// Refresh rota el refresh token: el usado se revoca y se emite otro de la
// misma familia. Si llega un token ya revocado, alguien lo copió: se cierra
// toda la familia (el ladrón y el usuario legítimo deben volver a entrar).
func (a *Auth) Refresh(ctx context.Context, refresh string, o model.Origen) (*Sesion, error) {
	if refresh == "" {
		return nil, ErrSesionInvalida
	}
	ahora := a.ahora()

	// Leer, revocar y emitir en una sola transacción: si algo falla, el token
	// usado sigue vigente y no queda una sesión a medias.
	var s *Sesion
	var reuso *model.Sesion
	err := enTx(ctx, a.db, func(tx *sql.Tx) error {
		sesiones := repository.NewSesiones(tx)
		actual, err := sesiones.PorTokenHash(ctx, security.HashToken(refresh))
		if errors.Is(err, repository.ErrNoEncontrado) {
			return ErrSesionInvalida
		}
		if err != nil {
			return err
		}
		if actual.RevocadaEn != nil {
			reuso = actual
			return ErrSesionInvalida
		}
		if !ahora.Before(actual.ExpiraEn) {
			return ErrSesionInvalida
		}
		u, err := repository.NewUsuarios(tx).PorID(ctx, actual.UsuarioID)
		if err != nil || !u.Activo {
			return ErrSesionInvalida
		}
		// Revocar solo si sigue vigente: si otra petición lo rotó primero, esta pierde.
		revocada, err := sesiones.Revocar(ctx, actual.ID, ahora)
		if err != nil {
			return err
		}
		if !revocada {
			return ErrSesionInvalida
		}
		s, err = a.emitir(ctx, sesiones, u, actual.Familia, o, ahora)
		return err
	})

	// Reuso detectado: alguien copió el token. Se cierra la familia completa
	// y se audita, juntos, en su propia transacción.
	if reuso != nil {
		if errTx := enTx(ctx, a.db, func(tx *sql.Tx) error {
			if err := repository.NewSesiones(tx).RevocarFamilia(ctx, reuso.Familia, ahora); err != nil {
				return err
			}
			return repository.NewAuditoria(tx).Registrar(ctx, model.EventoRefreshReuso, reuso.UsuarioID, "", o, ahora)
		}); errTx != nil {
			a.log.Error("no se pudo revocar la familia reusada", "error", errTx)
		}
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Logout revoca la sesión del refresh token (si existe). Es idempotente.
func (a *Auth) Logout(ctx context.Context, refresh string, o model.Origen) error {
	if refresh == "" {
		return nil
	}
	ahora := a.ahora()
	return enTx(ctx, a.db, func(tx *sql.Tx) error {
		sesiones := repository.NewSesiones(tx)
		s, err := sesiones.PorTokenHash(ctx, security.HashToken(refresh))
		if errors.Is(err, repository.ErrNoEncontrado) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := sesiones.Revocar(ctx, s.ID, ahora); err != nil {
			return err
		}
		return repository.NewAuditoria(tx).Registrar(ctx, model.EventoLogout, s.UsuarioID, "", o, ahora)
	})
}

// CambiarContrasena verifica la actual, guarda la nueva, cierra todas las
// sesiones del usuario y abre una nueva para el dispositivo actual.
func (a *Auth) CambiarContrasena(ctx context.Context, usuarioID model.ID, actual, nueva string, o model.Origen) (*Sesion, error) {
	ahora := a.ahora()
	usuarios := repository.NewUsuarios(a.db)
	u, err := usuarios.PorID(ctx, usuarioID)
	if err != nil || !u.Activo {
		return nil, ErrSesionInvalida
	}

	// Mismo bloqueo que el login: con un token robado no se puede adivinar
	// la contraseña actual a fuerza de intentos.
	if err := a.revisarBloqueo(ctx, u.ID, u.Usuario, o, ahora); err != nil {
		return nil, err
	}

	ok, err := security.VerifyPassword(actual, u.HashContrasena)
	if err != nil {
		return nil, err
	}
	if !ok {
		// Cuenta como intento fallido de la cuenta (comparte el contador del login).
		a.auditar(ctx, model.EventoLoginFallido, u.ID, u.Usuario, o)
		return nil, ErrCredenciales
	}
	if err := ValidarContrasena(nueva, u.Usuario, u.Correo); err != nil {
		return nil, err
	}
	if nueva == actual {
		return nil, ErrContrasenaDebil{Motivo: "La contraseña nueva debe ser distinta de la actual"}
	}

	hash, err := security.HashPassword(nueva)
	if err != nil {
		return nil, err
	}
	familia, err := security.RandomHex(16)
	if err != nil {
		return nil, err
	}

	// Contraseña nueva, cierre de sesiones, sesión nueva y auditoría: todo o
	// nada (no puede quedar la contraseña cambiada con las sesiones viejas vivas).
	var s *Sesion
	err = enTx(ctx, a.db, func(tx *sql.Tx) error {
		sesiones := repository.NewSesiones(tx)
		if err := repository.NewUsuarios(tx).CambiarHash(ctx, u.ID, hash, false, ahora); err != nil {
			return err
		}
		if err := sesiones.RevocarDeUsuario(ctx, u.ID, ahora); err != nil {
			return err
		}
		u.DebeCambiarContrasena = false
		var err error
		if s, err = a.emitir(ctx, sesiones, u, familia, o, ahora); err != nil {
			return err
		}
		return repository.NewAuditoria(tx).Registrar(ctx, model.EventoCambioClave, u.ID, "", o, ahora)
	})
	return s, err
}

// Usuario devuelve el usuario de la sesión actual.
func (a *Auth) Usuario(ctx context.Context, id model.ID) (*model.Usuario, error) {
	u, err := repository.NewUsuarios(a.db).PorID(ctx, id)
	if errors.Is(err, repository.ErrNoEncontrado) || (err == nil && !u.Activo) {
		return nil, ErrSesionInvalida
	}
	return u, err
}

// emitir crea el refresh token (guardando solo su hash) y firma el de acceso.
func (a *Auth) emitir(ctx context.Context, sesiones *repository.Sesiones, u *model.Usuario, familia string, o model.Origen, ahora time.Time) (*Sesion, error) {
	refresh, err := security.RandomHex(32)
	if err != nil {
		return nil, err
	}
	expira := ahora.Add(a.refreshVida)
	if err := sesiones.Crear(ctx, model.Sesion{
		UsuarioID: u.ID, Familia: familia, TokenHash: security.HashToken(refresh),
		CreadaEn: ahora, ExpiraEn: expira,
	}, o); err != nil {
		return nil, err
	}
	access, err := a.tokens.Firmar(u.ID, u.Rol, u.DebeCambiarContrasena, ahora)
	if err != nil {
		return nil, err
	}
	return &Sesion{
		AccessToken: access, AccessExpira: ahora.Add(a.tokens.Vida()),
		RefreshToken: refresh, RefreshExpira: expira, Usuario: *u,
	}, nil
}

// auditar registra el evento; si falla, solo se anota en el log para no
// romper el acceso del usuario por un problema de bitácora.
func (a *Auth) auditar(ctx context.Context, evento string, usuarioID model.ID, ident string, o model.Origen) {
	if err := repository.NewAuditoria(a.db).Registrar(ctx, evento, usuarioID, ident, o, a.ahora()); err != nil {
		a.log.Error("no se pudo auditar", "evento", evento, "error", err)
	}
}

// ValidarContrasena aplica la política: largo 12–128 y que no contenga el
// usuario ni el correo. Sigue NIST 800-63B: largo antes que reglas raras.
func ValidarContrasena(c, usuario, correo string) error {
	n := utf8.RuneCountInString(c)
	switch {
	case n < MinLargoContrasena:
		return ErrContrasenaDebil{Motivo: fmt.Sprintf("Mínimo %d caracteres", MinLargoContrasena)}
	case n > MaxLargoContrasena:
		return ErrContrasenaDebil{Motivo: fmt.Sprintf("Máximo %d caracteres", MaxLargoContrasena)}
	case strings.TrimSpace(c) == "":
		return ErrContrasenaDebil{Motivo: "No puede ser solo espacios"}
	}
	baja := strings.ToLower(c)
	if (usuario != "" && strings.Contains(baja, strings.ToLower(usuario))) ||
		(correo != "" && strings.Contains(baja, strings.ToLower(correo))) {
		return ErrContrasenaDebil{Motivo: "No debe incluir usuario ni correo"}
	}
	return nil
}
