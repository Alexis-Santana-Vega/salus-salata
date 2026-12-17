package model

import "time"

// Procedimiento es el tipo de cirugía (Holep, Artroscopia…) con su plantilla
// base de material (opcional), que se precarga al programar.
type Procedimiento struct {
	ID            ID                   `json:"id"`
	Nombre        string               `json:"nombre"`
	DuracionHoras *int                 `json:"duracionHoras"` // duración típica (1 a 24 h) o null
	Descripcion   string               `json:"descripcion"`
	NumElementos  int                  `json:"numElementos"`        // renglones de la plantilla
	Plantilla     *[]ElementoPlantilla `json:"plantilla,omitempty"` // solo en el detalle (siempre, aunque esté vacía)
	Activo        bool                 `json:"activo"`
	CreadoEn      time.Time            `json:"creadoEn"`
	ActualizadoEn time.Time            `json:"actualizadoEn"`
}

// Kit es una lista reutilizable de equipo e insumos (accesorios,
// instrumental) que se suma al programar. Clave KIT-001 generada.
type Kit struct {
	ID            ID                   `json:"id"`
	Clave         string               `json:"clave"`
	Nombre        string               `json:"nombre"`
	NumElementos  int                  `json:"numElementos"`
	Elementos     *[]ElementoPlantilla `json:"elementos,omitempty"` // solo en el detalle
	Activo        bool                 `json:"activo"`
	CreadoEn      time.Time            `json:"creadoEn"`
	ActualizadoEn time.Time            `json:"actualizadoEn"`
}

// Tipos de elemento de una plantilla.
const (
	ElementoEquipo = "EQUIPO"
	ElementoInsumo = "INSUMO"
)

// ElementoPlantilla es un renglón de la plantilla de un procedimiento o de
// un kit: un modelo de equipo o un insumo con su cantidad. Activo = false si
// el equipo o insumo se dio de baja (no se precarga al programar).
type ElementoPlantilla struct {
	Tipo     string `json:"tipo"`
	EquipoID *ID    `json:"equipoId"`
	InsumoID *ID    `json:"insumoId"`
	Clave    string `json:"clave"`
	Nombre   string `json:"nombre"` // nombre del equipo o descripción del insumo
	Cantidad int    `json:"cantidad"`
	Activo   bool   `json:"activo"`
}
