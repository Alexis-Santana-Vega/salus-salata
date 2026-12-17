// Package model contiene las entidades del dominio tal como viajan entre capas.
package model

import "time"

// Roles del sistema (tabla ROL). Solo estos tres existen; User SALUS y
// User Doc están fuera de alcance.
const (
	RolSysadmin = "SYSADMIN"
	RolAdmin    = "ADMIN"
	RolDoctor   = "DOCTOR"
)

type Usuario struct {
	ID                    ID         `json:"id"`
	Usuario               string     `json:"usuario"`
	Correo                string     `json:"correo"`
	Nombre                string     `json:"nombre"`
	Rol                   string     `json:"rol"`
	Activo                bool       `json:"activo"`
	DebeCambiarContrasena bool       `json:"debeCambiarContrasena"`
	UltimoAcceso          *time.Time `json:"ultimoAcceso"`
	CreadoEn              time.Time  `json:"creadoEn"`
	// Doctor del catálogo vinculado (solo rol Doctor; null en los demás).
	Doctor         *UsuarioDoctor `json:"doctor"`
	HashContrasena string         `json:"-"` // nunca sale en JSON
}

// UsuarioDoctor es el doctor vinculado a un usuario con rol Doctor.
type UsuarioDoctor struct {
	ID     ID     `json:"id"`
	Numero string `json:"numero"`
	Nombre string `json:"nombre"`
}

// DoctorID devuelve el id del doctor vinculado (cero si no tiene).
func (u Usuario) DoctorID() ID {
	if u.Doctor == nil {
		return ID{}
	}
	return u.Doctor.ID
}

// Sesion es un refresh token emitido a un dispositivo.
type Sesion struct {
	ID         ID
	UsuarioID  ID
	Familia    string
	TokenHash  string
	CreadaEn   time.Time
	ExpiraEn   time.Time
	RevocadaEn *time.Time
}

// Eventos de AUDITORIA_ACCESO.
const (
	EventoLoginOK        = "LOGIN_OK"
	EventoLoginFallido   = "LOGIN_FALLIDO"
	EventoLoginBloqueado = "LOGIN_BLOQUEADO"
	EventoLogout         = "LOGOUT"
	EventoRefreshReuso   = "REFRESH_REUSO"
	EventoCambioClave    = "CAMBIO_CONTRASENA"
	EventoActivacion     = "CUENTA_ACTIVADA" // contraseña elegida con el enlace
	// Administración de usuarios (Sysadmin): el usuario afectado va en
	// USUARIO_ID y el usuario del Sysadmin en IDENTIFICADOR.
	EventoUsuarioAlta       = "USUARIO_ALTA"
	EventoRestablecer       = "CONTRASENA_RESTABLECIDA"
	EventoUsuarioBaja       = "USUARIO_BAJA"
	EventoUsuarioReactivado = "USUARIO_REACTIVADO"
)

// Origen describe desde dónde llega una petición (para auditoría).
type Origen struct {
	IP        string
	UserAgent string
}
