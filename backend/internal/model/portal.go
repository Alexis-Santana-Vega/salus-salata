package model

import "time"

// Portal Doctor (docs/09 §14): lo que ve el doctor de SUS cirugías. Sin
// costos internos (costo por hora, precio unitario, gastos) ni claves de
// unidad: el material va por modelo con cantidad y estado.

// Estado del material para el doctor, según el estado de la cirugía.
const (
	MaterialConfirmado = "CONFIRMADO" // programada
	MaterialEnCamino   = "EN_CAMINO"  // en entrega
	MaterialEntregado  = "ENTREGADO"  // en hospital
	MaterialDevuelto   = "DEVUELTO"   // devuelta o cerrada
)

type MiPerfil struct {
	Usuario string         `json:"usuario"`
	Nombre  string         `json:"nombre"`
	Correo  string         `json:"correo"`
	Doctor  MiPerfilDoctor `json:"doctor"`
}

type MiPerfilDoctor struct {
	ID             ID     `json:"id"`
	Numero         string `json:"numero"`
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	TelPersonal    string `json:"telPersonal"`
	TelConsultorio string `json:"telConsultorio"`
}

// MiAgenda: una cirugía no cancelada del doctor en su agenda.
type MiAgenda struct {
	ID            ID     `json:"id"`
	Folio         string `json:"folio"`
	Estado        string `json:"estado"`
	Procedimiento string `json:"procedimiento"`
	Hospital      string `json:"hospital"`
	Fecha         string `json:"fecha"`
	Entrega       string `json:"entrega"`
	Inicio        string `json:"inicio"`
	Fin           string `json:"fin"`
	Devolucion    string `json:"devolucion"`
}

// MiCirugia es el detalle de una cirugía del doctor.
type MiCirugia struct {
	ID                ID            `json:"id"`
	Folio             string        `json:"folio"`
	Estado            string        `json:"estado"`
	Procedimiento     string        `json:"procedimiento"`
	Doctor            string        `json:"doctor"` // su nombre, para la cotización impresa
	Fecha             string        `json:"fecha"`
	Entrega           string        `json:"entrega"`
	Inicio            string        `json:"inicio"`
	Fin               string        `json:"fin"`
	Devolucion        string        `json:"devolucion"`
	Hospital          MiHospital    `json:"hospital"`
	Personal          []MiPersonal  `json:"personal"`
	Equipos           []MiEquipo    `json:"equipos"`
	Insumos           []MiInsumo    `json:"insumos"`
	CotizacionInicial MiCotizacion  `json:"cotizacionInicial"`
	CotizacionFinal   *MiCotizacion `json:"cotizacionFinal"` // null hasta confirmar la devolución
}

type MiHospital struct {
	Nombre    string  `json:"nombre"`
	Direccion string  `json:"direccion"`
	Contacto  *string `json:"contacto"` // primer contacto o null
	Telefono  *string `json:"telefono"` // del primer contacto o, si no tiene, del hospital
}

type MiPersonal struct {
	Nombre   string  `json:"nombre"`
	Puesto   string  `json:"puesto"`
	Telefono *string `json:"telefono"`
	Correo   *string `json:"correo"`
}

// MiEquipo: un modelo con cuántas unidades lleva la cirugía.
type MiEquipo struct {
	Nombre      string `json:"nombre"`
	MarcaModelo string `json:"marcaModelo"`
	Cantidad    int    `json:"cantidad"`
	Estado      string `json:"estado"`
}

// MiInsumo: retornados y cobrados son null hasta confirmar la devolución.
type MiInsumo struct {
	Descripcion string `json:"descripcion"`
	Unidad      string `json:"unidad"`
	Piezas      int    `json:"piezas"`
	Retornados  *int   `json:"retornados"`
	Cobrados    *int   `json:"cobrados"`
}

type MiCotizacion struct {
	Conceptos []MiConcepto `json:"conceptos"`
	Total     float64      `json:"total"`
}

// MiConcepto: sin precio unitario (costo interno).
type MiConcepto struct {
	Descripcion string  `json:"descripcion"`
	Cantidad    float64 `json:"cantidad"`
	Unidad      string  `json:"unidad"`
	Importe     float64 `json:"importe"`
}

// MiSeguimiento: avance por los 5 estados (sin Cancelada; esa va en la bandera).
type MiSeguimiento struct {
	Folio     string       `json:"folio"`
	Estado    string       `json:"estado"`
	Pasos     []PasoAvance `json:"pasos"`
	Cancelada bool         `json:"cancelada"`
}

// PasoAvance: cuándo y quién (usuario de SALUS) llevó la cirugía a ese
// estado; detalle dice quién recibió o entregó en el hospital.
type PasoAvance struct {
	Estado  string     `json:"estado"`
	Hecho   bool       `json:"hecho"`
	En      *time.Time `json:"en"`
	Por     *string    `json:"por"`
	Detalle *string    `json:"detalle"`
}
