package model

import "time"

// Historial de la cirugía (docs/09 §19): un evento por operación, escrito en
// la misma transacción que la operación. El texto queda como se escribió.
const (
	HistorialAlta           = "ALTA"
	HistorialReprogramacion = "REPROGRAMACION"
	HistorialEstado         = "ESTADO" // iniciar o confirmar entrega o devolución, cerrar
	HistorialCancelacion    = "CANCELACION"
	HistorialGastoAlta      = "GASTO_ALTA"
	HistorialGastoEdicion   = "GASTO_EDICION"
	HistorialGastoBaja      = "GASTO_BAJA"
)

// EventoHistorial es un renglón del historial: qué pasó, qué cambió, quién y cuándo.
type EventoHistorial struct {
	ID       ID                `json:"id"`
	Tipo     string            `json:"tipo"`
	Detalle  string            `json:"detalle"`
	Cambios  []CambioHistorial `json:"cambios"`
	Usuario  string            `json:"usuario"`
	CreadoEn time.Time         `json:"creadoEn"`
}

// CambioHistorial: un dato con su valor antes y después, ya en texto legible
// (nulo si no tenía valor).
type CambioHistorial struct {
	Campo    string  `json:"campo"`
	Etiqueta string  `json:"etiqueta"`
	Antes    *string `json:"antes"`
	Despues  *string `json:"despues"`
}
