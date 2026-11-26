package model

import "time"

// Estados derivados de una unidad en el tablero (docs/09 §10 y §12).
const (
	UnidadDisponible    = "DISPONIBLE"
	UnidadReservado     = "RESERVADO"
	UnidadEnTransito    = "EN_TRANSITO"
	UnidadEnHospital    = "EN_HOSPITAL"
	UnidadMantenimiento = "MANTENIMIENTO"
	UnidadFuera         = "FUERA"
)

// DispEquipo: un modelo activo con sus unidades libres y ocupadas en una ventana.
type DispEquipo struct {
	EquipoID       ID            `json:"equipoId"`
	Clave          string        `json:"clave"`
	Nombre         string        `json:"nombre"`
	MarcaModelo    string        `json:"marcaModelo"`
	NumUnidades    int           `json:"numUnidades"`
	Libres         int           `json:"libres"`
	UnidadesLibres []PrevUnidad  `json:"unidadesLibres"`
	Ocupadas       []DispOcupada `json:"ocupadas"` // una por unidad y cirugía que la ocupa
}

// DispOcupada: unidad ocupada por una cirugía (folio y cirugiaId) o no
// disponible por servicio (folio y cirugiaId nulos, con motivo).
type DispOcupada struct {
	UnidadID  ID      `json:"unidadId"`
	Clave     string  `json:"clave"`
	Folio     *string `json:"folio"`
	CirugiaID *ID     `json:"cirugiaId"`
	Motivo    *string `json:"motivo"`
	SaludUnidad
}

// DispTecnico: un técnico activo y los folios que lo ocupan en la ventana.
type DispTecnico struct {
	TecnicoID ID       `json:"tecnicoId"`
	Nombre    string   `json:"nombre"`
	Puesto    string   `json:"puesto"`
	Libre     bool     `json:"libre"`
	Folios    []string `json:"folios"`
}

// TableroUnidad es un renglón del tablero de unidades.
type TableroUnidad struct {
	UnidadID       ID              `json:"unidadId"`
	Clave          string          `json:"clave"`
	EquipoID       ID              `json:"equipoId"`
	EquipoClave    string          `json:"equipoClave"`
	EquipoNombre   string          `json:"equipoNombre"`
	Posicion       int             `json:"posicion"`    // n.º de la unidad dentro de su modelo
	NumUnidades    int             `json:"numUnidades"` // unidades activas del modelo
	Estado         string          `json:"estado"`
	Hospital       *HospitalRef    `json:"hospital"`
	CirugiaActual  *CirugiaRef     `json:"cirugiaActual"`
	LibreDesde     *time.Time      `json:"libreDesde"` // null = ahora
	ProximaReserva *ProximaReserva `json:"proximaReserva"`
}

// HospitalRef: un hospital referido desde otro registro.
type HospitalRef struct {
	ID     ID     `json:"id"`
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
}

type CirugiaRef struct {
	CirugiaID ID     `json:"cirugiaId"`
	Folio     string `json:"folio"`
}

type ProximaReserva struct {
	CirugiaID ID        `json:"cirugiaId"`
	Folio     string    `json:"folio"`
	Entrega   time.Time `json:"entrega"`
	Hospital  string    `json:"hospital"`
}
