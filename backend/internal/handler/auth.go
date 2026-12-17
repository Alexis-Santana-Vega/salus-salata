package handler

import (
	"errors"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// Cookie del refresh token: httpOnly (JS no la lee), SameSite=Strict (no
// viaja desde otros sitios) y limitada a las rutas de /auth.
const (
	cookieRefresh = "salus_refresh"
	cookiePath    = "/api/v1/auth"
)

type AuthHandler struct {
	Svc          *service.Auth
	CookieSegura bool // true en producción (solo HTTPS)
}

type loginReq struct {
	Usuario    string `json:"usuario" validate:"required,max=254"`
	Contrasena string `json:"contrasena" validate:"required,max=128"`
}

type cambioReq struct {
	ContrasenaActual string `json:"contrasenaActual" validate:"required,max=128"`
	ContrasenaNueva  string `json:"contrasenaNueva" validate:"required,max=128"`
}

// sesionResp es la respuesta de login, refresh y cambio de contraseña.
// El refresh token NO va aquí: viaja solo en la cookie.
type sesionResp struct {
	AccessToken string        `json:"accessToken"`
	TokenType   string        `json:"tokenType"`
	ExpiresIn   int           `json:"expiresIn"` // segundos
	Usuario     model.Usuario `json:"usuario"`
}

// Login: POST /api/v1/auth/login
func (h AuthHandler) Login(c fiber.Ctx) error {
	var req loginReq
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.Svc.Login(c.Context(), req.Usuario, req.Contrasena, origen(c))
	if err != nil {
		return traducir(err)
	}
	return h.responderSesion(c, s)
}

// Refresh: POST /api/v1/auth/refresh (usa la cookie, sin cuerpo).
func (h AuthHandler) Refresh(c fiber.Ctx) error {
	s, err := h.Svc.Refresh(c.Context(), c.Cookies(cookieRefresh), origen(c))
	if err != nil {
		h.borrarCookie(c)
		return traducir(err)
	}
	return h.responderSesion(c, s)
}

// Logout: POST /api/v1/auth/logout → 204 siempre (idempotente).
func (h AuthHandler) Logout(c fiber.Ctx) error {
	if err := h.Svc.Logout(c.Context(), c.Cookies(cookieRefresh), origen(c)); err != nil {
		return err
	}
	h.borrarCookie(c)
	return response.NoContent(c)
}

// Me: GET /api/v1/auth/me → usuario de la sesión.
func (h AuthHandler) Me(c fiber.Ctx) error {
	u, err := h.Svc.Usuario(c.Context(), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return traducir(err)
	}
	return response.OK(c, u)
}

// CambiarContrasena: PUT /api/v1/auth/contrasena → nueva sesión.
func (h AuthHandler) CambiarContrasena(c fiber.Ctx) error {
	var req cambioReq
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.Svc.CambiarContrasena(c.Context(), middleware.Sesion(c).UsuarioID,
		req.ContrasenaActual, req.ContrasenaNueva, origen(c))
	if err != nil {
		var debil service.ErrContrasenaDebil
		switch {
		case errors.As(err, &debil):
			return response.Validation(response.FieldError{Field: "contrasenaNueva", Message: debil.Motivo})
		case errors.Is(err, service.ErrCredenciales):
			return response.Validation(response.FieldError{Field: "contrasenaActual", Message: "La contraseña actual no es correcta"})
		}
		return traducir(err)
	}
	return h.responderSesion(c, s)
}

// El token llega en el cuerpo (nunca en la URL: no queda en logs). Cualquier
// forma inválida responde igual que un token vencido.
type consultaActivacionReq struct {
	Token string `json:"token"`
}

type activacionReq struct {
	Token      string `json:"token"`
	Contrasena string `json:"contrasena" validate:"required,max=128"`
}

type datosActivacionResp struct {
	Usuario      string    `json:"usuario"`
	Nombre       string    `json:"nombre"`
	Correo       string    `json:"correo"`
	PrimerAcceso bool      `json:"primerAcceso"`
	ExpiraEn     time.Time `json:"expiraEn"`
}

// tokenValido: 64 caracteres hexadecimales en minúsculas (RandomHex(32)).
func tokenValido(t string) bool {
	if len(t) != 64 {
		return false
	}
	for i := 0; i < len(t); i++ {
		if !(t[i] >= '0' && t[i] <= '9' || t[i] >= 'a' && t[i] <= 'f') {
			return false
		}
	}
	return true
}

// ConsultarActivacion: POST /api/v1/auth/activacion/consulta → a quién
// pertenece el enlace (para mostrar su usuario antes de elegir contraseña).
func (h AuthHandler) ConsultarActivacion(c fiber.Ctx) error {
	var req consultaActivacionReq
	if err := bind(c, &req); err != nil {
		return err
	}
	if !tokenValido(req.Token) {
		return traducir(service.ErrEnlaceInvalido)
	}
	d, err := h.Svc.ConsultarActivacion(c.Context(), req.Token)
	if err != nil {
		return traducir(err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.OK(c, datosActivacionResp{Usuario: d.Usuario, Nombre: d.Nombre, Correo: d.Correo,
		PrimerAcceso: d.PrimerAcceso, ExpiraEn: d.ExpiraEn})
}

// Activar: POST /api/v1/auth/activacion → guarda la contraseña elegida y
// abre sesión (misma respuesta que el login).
func (h AuthHandler) Activar(c fiber.Ctx) error {
	var req activacionReq
	if err := bind(c, &req); err != nil {
		return err
	}
	if !tokenValido(req.Token) {
		return traducir(service.ErrEnlaceInvalido)
	}
	s, err := h.Svc.Activar(c.Context(), req.Token, req.Contrasena, origen(c))
	if err != nil {
		var debil service.ErrContrasenaDebil
		if errors.As(err, &debil) {
			return response.Validation(response.FieldError{Field: "contrasena", Message: debil.Motivo})
		}
		return traducir(err)
	}
	return h.responderSesion(c, s)
}

func (h AuthHandler) responderSesion(c fiber.Ctx, s *service.Sesion) error {
	c.Cookie(&fiber.Cookie{
		Name: cookieRefresh, Value: s.RefreshToken, Path: cookiePath,
		Expires: s.RefreshExpira, HTTPOnly: true, Secure: h.CookieSegura, SameSite: fiber.CookieSameSiteStrictMode,
	})
	c.Set(fiber.HeaderCacheControl, "no-store") // los tokens no se cachean
	return response.OK(c, sesionResp{
		AccessToken: s.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(time.Until(s.AccessExpira).Seconds()),
		Usuario:     s.Usuario,
	})
}

func (h AuthHandler) borrarCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name: cookieRefresh, Value: "", Path: cookiePath, MaxAge: -1,
		Expires: time.Unix(0, 0), HTTPOnly: true, Secure: h.CookieSegura, SameSite: fiber.CookieSameSiteStrictMode,
	})
}

// traducir convierte errores de dominio en respuestas con mensaje amigable.
func traducir(err error) error {
	var bloqueo service.ErrBloqueo
	switch {
	case errors.As(err, &bloqueo):
		return response.TooManyRequests(fmt.Sprintf("Demasiados intentos fallidos. Reintente en %s.", minutos(bloqueo.Minutos)))
	case errors.Is(err, service.ErrEnlaceInvalido):
		return response.New(fiber.StatusGone, response.CodeEnlaceInvalido,
			"El enlace ya no es válido. Pida uno nuevo al administrador.")
	case errors.Is(err, service.ErrCredenciales):
		return response.New(fiber.StatusUnauthorized, response.CodeInvalidCredentials, "Usuario o contraseña incorrectos")
	case errors.Is(err, service.ErrDemasiadosIntentos):
		return response.TooManyRequests("Demasiados intentos fallidos. Espera 15 minutos e intenta de nuevo.")
	case errors.Is(err, service.ErrSesionInvalida):
		return response.Unauthorized("Tu sesión terminó. Inicia sesión de nuevo.")
	}
	return err
}

func minutos(n int) string {
	if n == 1 {
		return "1 minuto"
	}
	return fmt.Sprintf("%d minutos", n)
}

func origen(c fiber.Ctx) model.Origen {
	return model.Origen{IP: c.IP(), UserAgent: c.Get(fiber.HeaderUserAgent)}
}
