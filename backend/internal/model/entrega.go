package model

import "time"

// Etapas de la revisión, tipos de elemento y situación en la lista del día.
const (
	EtapaEntrega    = "ENTREGA"
	EtapaDevolucion = "DEVOLUCION"

	ItemEquipo   = "EQUIPO"
	ItemInsumo   = "INSUMO"
	ItemPersonal = "PERSONAL"

	SituacionPendiente  = "PENDIENTE"
	SituacionEnCurso    = "EN_CURSO"
	SituacionConfirmada = "CONFIRMADA"

	// Método de captura: check en pantalla o lector (CHECKLIST_ITEM y entradas de insumo).
	MetodoManual  = "MANUAL"
	MetodoEscaneo = "ESCANEO"
)

// MovimientoDia es un renglón de la lista de entregas y devoluciones.
type MovimientoDia struct {
	Tipo          string `json:"tipo"` // ENTREGA o DEVOLUCION
	CirugiaID     ID     `json:"cirugiaId"`
	Folio         string `json:"folio"`
	Procedimiento string `json:"procedimiento"`
	Hospital      string `json:"hospital"`
	Hora          string `json:"hora"` // HH:MM de México (entrega o devolución)
	Fecha         string `json:"fecha"`
	Estado        string `json:"estado"` // de la cirugía
	Situacion     string `json:"situacion"`
	Atrasada      bool   `json:"atrasada"`
	Revisados     int    `json:"revisados"`
	Total         int    `json:"total"`
}

// Revision es la pantalla de revisión de una etapa.
type Revision struct {
	CirugiaID     ID               `json:"cirugiaId"`
	Folio         string           `json:"folio"`
	Etapa         string           `json:"etapa"`
	Estado        string           `json:"estado"`
	Procedimiento string           `json:"procedimiento"`
	Hospital      RevisionHospital `json:"hospital"`
	Hora          string           `json:"hora"`
	Fecha         string           `json:"fecha"`
	IniciadaEn    *time.Time       `json:"iniciadaEn"`
	ConfirmadaEn  *time.Time       `json:"confirmadaEn"`
	Persona       *string          `json:"persona"` // quién recibe (entrega) o entrega (devolución)
	Confirmable   bool             `json:"confirmable"`
	Revisados     int              `json:"revisados"`
	Total         int              `json:"total"`
	Items         []ItemRevision   `json:"items"`
}

type RevisionHospital struct {
	ID        ID               `json:"id"`
	Nombre    string           `json:"nombre"`
	Contactos []ContactoNombre `json:"contactos"`
}

type ContactoNombre struct {
	Nombre   string  `json:"nombre"`
	Telefono *string `json:"telefono"`
}

// ItemRevision: una unidad, un insumo o una persona. Clave es la de la
// unidad o el insumo (null en personal); detalle, el modelo del equipo, la
// unidad de medida del insumo o el puesto del técnico.
type ItemRevision struct {
	ID         ID         `json:"id"`
	Tipo       string     `json:"tipo"`
	Nombre     string     `json:"nombre"`
	Clave      *string    `json:"clave"`
	Detalle    string     `json:"detalle"`
	Llevados   *int       `json:"llevados"`   // solo insumos
	Retornados *int       `json:"retornados"` // solo insumos en la devolución
	Revisado   bool       `json:"revisado"`
	RevisadoEn *time.Time `json:"revisadoEn"`
	Metodo     *string    `json:"metodo"` // MANUAL o ESCANEO; null sin revisar
}

// Escaneo: resultado de leer un código en la revisión. YaRevisado indica
// que el elemento ya estaba revisado y no se cambió.
type Escaneo struct {
	Item       ItemRevision `json:"item"`
	YaRevisado bool         `json:"yaRevisado"`
}
