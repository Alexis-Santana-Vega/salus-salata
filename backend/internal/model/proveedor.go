package model

import "time"

// Qué surte un proveedor (lista cerrada, igual al CHECK de PROVEEDOR).
const (
	SurteEquipo = "EQUIPO"
	SurteInsumo = "INSUMO"
	SurteAmbos  = "AMBOS"
)

// Proveedor de equipo, de insumos o de ambos. Equipos e Insumos son los
// registros activos ligados (calculados).
type Proveedor struct {
	ID            ID        `json:"id"`
	Nombre        string    `json:"nombre"`
	Surte         string    `json:"surte"`
	Contacto      string    `json:"contacto"`
	Telefono      string    `json:"telefono"`
	Correo        string    `json:"correo"`
	Equipos       int       `json:"equipos"`
	Insumos       int       `json:"insumos"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creadoEn"`
	ActualizadoEn time.Time `json:"actualizadoEn"`
}

// ProveedorRef es el proveedor como sale en el equipo o el insumo.
type ProveedorRef = Ref
