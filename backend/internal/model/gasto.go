package model

import "time"

// Gasto de una cirugía. Los cobrables se suman a la cotización.
type Gasto struct {
	ID            ID        `json:"id"`
	CirugiaID     ID        `json:"cirugiaId"`
	Folio         string    `json:"folio"`
	Procedimiento string    `json:"procedimiento"`
	EstadoCirugia string    `json:"estadoCirugia"`
	Concepto      string    `json:"concepto"`
	Categoria     Ref       `json:"categoria"`
	Monto         float64   `json:"monto"`
	Fecha         string    `json:"fecha"` // AAAA-MM-DD
	Cobrable      bool      `json:"cobrable"`
	RegistradoPor string    `json:"registradoPor"`
	CreadoEn      time.Time `json:"creadoEn"`
	ActualizadoEn time.Time `json:"actualizadoEn"`
}

// ResumenGastos: total del periodo y su reparto por cirugía (mayor primero).
type ResumenGastos struct {
	Desde      string         `json:"desde"`
	Hasta      string         `json:"hasta"`
	Total      float64        `json:"total"`
	Numero     int            `json:"numero"`
	PorCirugia []GastoCirugia `json:"porCirugia"`
}

type GastoCirugia struct {
	CirugiaID     ID      `json:"cirugiaId"`
	Folio         string  `json:"folio"`
	Procedimiento string  `json:"procedimiento"`
	Total         float64 `json:"total"`
	Numero        int     `json:"numero"`
	Porcentaje    float64 `json:"porcentaje"` // del total del periodo, 1 decimal
}

// Tipo de ganancia: estimada con la cotización inicial, neta con la final.
const (
	GananciaEstimada = "ESTIMADA"
	GananciaNeta     = "NETA"
)

// Economico es el resumen de la ficha: cotización (final si existe, si no
// inicial; ya trae los cobrables), gastos y ganancia = cotización − gastos.
type Economico struct {
	Cotizacion float64 `json:"cotizacion"`
	Gastos     float64 `json:"gastos"`
	Cobrables  float64 `json:"cobrables"`
	Ganancia   float64 `json:"ganancia"`
	Tipo       string  `json:"tipo"`
}

// Renglón de gasto cobrable en la cotización: tipo GASTO, unidad SERVICIO.
const (
	ItemGasto      = "GASTO"
	UnidadServicio = "SERVICIO"
)
