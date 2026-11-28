package model

// Dashboard es el resumen de la pantalla de inicio (docs/09 §13).
type Dashboard struct {
	Semana           Semana        `json:"semana"`
	Equipos          DashEquipos   `json:"equipos"`
	CirugiasSemana   DashCirugias  `json:"cirugiasSemana"`
	Ciclo            DashCiclo     `json:"ciclo"`
	PurgasPendientes []DashPurga   `json:"purgasPendientes"`
	Insumos          DashInsumos   `json:"insumos"`
	Proximas         []DashProxima `json:"proximas"`
}

// Semana: de lunes a domingo (AAAA-MM-DD).
type Semana struct {
	Desde string `json:"desde"`
	Hasta string `json:"hasta"`
}

// DashEquipos: unidades activas por estado del tablero.
type DashEquipos struct {
	Total     int            `json:"total"`
	PorEstado map[string]int `json:"porEstado"`
}

type DashCirugias struct {
	Total      int       `json:"total"`
	PorDia     []DashDia `json:"porDia"`
	Hospitales []string  `json:"hospitales"`
}

type DashDia struct {
	Fecha  string   `json:"fecha"`
	Total  int      `json:"total"`
	Folios []string `json:"folios"`
}

type DashCiclo struct {
	Alerta   int               `json:"alerta"` // unidades en amarillo o rojo
	Unidades []DashCicloUnidad `json:"unidades"`
}

type DashCicloUnidad struct {
	UnidadID  ID               `json:"unidadId"`
	Clave     string           `json:"clave"`
	EquipoID  ID               `json:"equipoId"`
	Equipo    string           `json:"equipo"`
	CicloUsos int              `json:"cicloUsos"`
	CicloMax  int              `json:"cicloMax"`
	Semaforo  string           `json:"semaforo"`
	Purga     *DashPurgaEstado `json:"purga"` // null si el modelo no requiere purga
}

type DashPurgaEstado struct {
	Desde     int  `json:"desde"`
	Cada      int  `json:"cada"`
	Pendiente bool `json:"pendiente"`
}

type DashPurga struct {
	UnidadID ID     `json:"unidadId"`
	Clave    string `json:"clave"`
	EquipoID ID     `json:"equipoId"`
	Equipo   string `json:"equipo"`
	Desde    int    `json:"desde"`
	Cada     int    `json:"cada"`
}

type DashInsumos struct {
	Total      int          `json:"total"`
	BajoMinimo int          `json:"bajoMinimo"`
	Lista      []DashInsumo `json:"lista"`
}

type DashInsumo struct {
	InsumoID    ID     `json:"insumoId"`
	Clave       string `json:"clave"`
	Descripcion string `json:"descripcion"`
	StockActual int    `json:"stockActual"`
	StockMinimo int    `json:"stockMinimo"`
	Disponible  int    `json:"disponible"`
}

type DashProxima struct {
	ID            ID     `json:"id"`
	Folio         string `json:"folio"`
	Procedimiento string `json:"procedimiento"`
	Doctor        string `json:"doctor"`
	Hospital      string `json:"hospital"`
	Fecha         string `json:"fecha"`
	Entrega       string `json:"entrega"`
	Devolucion    string `json:"devolucion"`
	Estado        string `json:"estado"`
}

// AgendaCirugia: una cirugía no cancelada en la agenda.
type AgendaCirugia struct {
	ID            ID             `json:"id"`
	Folio         string         `json:"folio"`
	Estado        string         `json:"estado"`
	Procedimiento string         `json:"procedimiento"`
	Doctor        string         `json:"doctor"`
	Hospital      string         `json:"hospital"`
	Fecha         string         `json:"fecha"`
	Entrega       string         `json:"entrega"`
	Inicio        string         `json:"inicio"`
	Fin           string         `json:"fin"`
	Devolucion    string         `json:"devolucion"`
	Equipos       []AgendaEquipo `json:"equipos"`
	Personal      []string       `json:"personal"`
}

// AgendaEquipo: un modelo que lleva la cirugía.
type AgendaEquipo struct {
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
}
