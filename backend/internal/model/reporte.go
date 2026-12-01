package model

// --- Línea de tiempo por equipo (RF-21, docs/09 §21) ---

// LineaTiempo: las unidades activas de un modelo con sus ventanas de renta,
// su servicio y sus mantenimientos dentro del periodo.
type LineaTiempo struct {
	Desde    string        `json:"desde"`
	Hasta    string        `json:"hasta"`
	Equipo   EquipoRef     `json:"equipo"`
	Unidades []LineaUnidad `json:"unidades"`
}

// EquipoRef: el modelo de la línea de tiempo.
type EquipoRef struct {
	ID     ID     `json:"id"`
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
}

// LineaUnidad: una unidad con sus barras.
type LineaUnidad struct {
	ID             ID                   `json:"id"`
	Clave          string               `json:"clave"`
	Servicio       LineaServicio        `json:"servicio"`
	Rentas         []LineaRenta         `json:"rentas"`
	Mantenimientos []LineaMantenimiento `json:"mantenimientos"`
}

// LineaServicio: estado de servicio actual. Desde y regreso en AAAA-MM-DD de
// México (nulos si está ACTIVA; regreso solo en MANTENIMIENTO).
type LineaServicio struct {
	Estado  string  `json:"estado"`
	Desde   *string `json:"desde"`
	Regreso *string `json:"regreso"`
	Motivo  *string `json:"motivo"`
}

// LineaRenta: una cirugía no cancelada con la unidad; ventana entrega →
// devolución en hora de México (AAAA-MM-DDTHH:MM).
type LineaRenta struct {
	CirugiaID  ID     `json:"cirugiaId"`
	Folio      string `json:"folio"`
	Estado     string `json:"estado"`
	Hospital   string `json:"hospital"`
	Entrega    string `json:"entrega"`
	Devolucion string `json:"devolucion"`
}

// LineaMantenimiento: un mantenimiento registrado en el periodo.
type LineaMantenimiento struct {
	ID    ID     `json:"id"`
	Tipo  string `json:"tipo"`
	Fecha string `json:"fecha"`
}

// --- Reportes por periodo (RF-91, docs/09 §21) ---

// Reporte: uso por equipo, cirugías por hospital y doctor, y cotización,
// gastos y ganancia de las cirugías del periodo.
type Reporte struct {
	Desde       string           `json:"desde"`
	Hasta       string           `json:"hasta"`
	UsoEquipo   []UsoModelo      `json:"usoEquipo"`
	Cirugias    ConteoCirugias   `json:"cirugias"`
	PorHospital []ConteoGrupo    `json:"porHospital"`
	PorDoctor   []ConteoGrupo    `json:"porDoctor"`
	Economico   ReporteEconomico `json:"economico"`
}

// UsoModelo: un modelo con sus usos (unidad × cirugía), las cirugías
// distintas y las horas rentadas (suma de las ventanas de cada unidad).
type UsoModelo struct {
	EquipoID ID                 `json:"equipoId"`
	Clave    string             `json:"clave"`
	Nombre   string             `json:"nombre"`
	Cirugias int                `json:"cirugias"`
	Usos     int                `json:"usos"`
	Horas    float64            `json:"horas"`
	Unidades []UsoUnidadReporte `json:"unidades"`
}

// UsoUnidadReporte: una unidad con sus usos y horas rentadas.
type UsoUnidadReporte struct {
	UnidadID ID      `json:"unidadId"`
	Clave    string  `json:"clave"`
	Usos     int     `json:"usos"`
	Horas    float64 `json:"horas"`
}

// ConteoCirugias: cirugías por estado; total sin canceladas.
type ConteoCirugias struct {
	PorEstado  map[string]int `json:"porEstado"`
	Total      int            `json:"total"`
	Canceladas int            `json:"canceladas"`
}

// ConteoGrupo: el conteo de un hospital o de un doctor.
type ConteoGrupo struct {
	ID     ID     `json:"id"`
	Nombre string `json:"nombre"`
	ConteoCirugias
}

// ReporteEconomico: totales del periodo y renglón por cirugía no cancelada.
type ReporteEconomico struct {
	Cotizacion float64            `json:"cotizacion"`
	Gastos     float64            `json:"gastos"`
	Cobrables  float64            `json:"cobrables"`
	Ganancia   float64            `json:"ganancia"`
	Estimadas  int                `json:"estimadas"`
	Netas      int                `json:"netas"`
	PorCirugia []EconomicoCirugia `json:"porCirugia"`
}

// EconomicoCirugia: el resumen económico de una cirugía (como su ficha).
type EconomicoCirugia struct {
	CirugiaID     ID      `json:"cirugiaId"`
	Folio         string  `json:"folio"`
	Fecha         string  `json:"fecha"`
	Estado        string  `json:"estado"`
	Procedimiento string  `json:"procedimiento"`
	Hospital      string  `json:"hospital"`
	Cotizacion    float64 `json:"cotizacion"`
	Gastos        float64 `json:"gastos"`
	Cobrables     float64 `json:"cobrables"`
	Ganancia      float64 `json:"ganancia"`
	Tipo          string  `json:"tipo"`
}
