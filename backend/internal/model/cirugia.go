package model

import "time"

// Estados de la cirugía: solo 5 + Cancelada.
const (
	EstadoProgramada = "PROGRAMADA"
	EstadoEnEntrega  = "EN_ENTREGA"
	EstadoEnHospital = "EN_HOSPITAL"
	EstadoDevuelta   = "DEVUELTA"
	EstadoCerrada    = "CERRADA"
	EstadoCancelada  = "CANCELADA"
)

// Cirugia es la ficha completa. Fecha en AAAA-MM-DD y horas en HH:MM de México.
type Cirugia struct {
	ID                ID                   `json:"id"`
	Folio             string               `json:"folio"`
	Estado            string               `json:"estado"`
	Fecha             string               `json:"fecha"`
	Entrega           string               `json:"entrega"`
	Inicio            string               `json:"inicio"`
	Fin               string               `json:"fin"`
	Devolucion        string               `json:"devolucion"`
	MinutosRenta      int                  `json:"minutosRenta"`
	HorasCobro        int                  `json:"horasCobro"`
	Procedimiento     CirugiaProcedimiento `json:"procedimiento"`
	Hospital          CirugiaHospital      `json:"hospital"`
	Doctor            CirugiaDoctor        `json:"doctor"`
	Personal          []CirugiaPersonal    `json:"personal"`
	Equipos           []CirugiaEquipo      `json:"equipos"`
	Insumos           []CirugiaInsumo      `json:"insumos"`
	CotizacionInicial Cotizacion           `json:"cotizacionInicial"`
	CreadoPor         string               `json:"creadoPor"`
	CreadoEn          time.Time            `json:"creadoEn"`
	ActualizadoEn     time.Time            `json:"actualizadoEn"`
}

type CirugiaProcedimiento struct {
	ID     ID     `json:"id"`
	Nombre string `json:"nombre"`
}

type CirugiaHospital struct {
	ID        ID      `json:"id"`
	Clave     string  `json:"clave"`
	Nombre    string  `json:"nombre"`
	Direccion string  `json:"direccion"` // calle núm, colonia, municipio, estado
	Contacto  *string `json:"contacto"`  // primer contacto o null
}

type CirugiaDoctor struct {
	ID     ID     `json:"id"`
	Numero string `json:"numero"`
	Nombre string `json:"nombre"`
}

type CirugiaPersonal struct {
	TecnicoID ID     `json:"tecnicoId"`
	Nombre    string `json:"nombre"`
	Puesto    string `json:"puesto"`
}

// CirugiaEquipo es un renglón por unidad; UnidadID nulo = "Sin unidad".
type CirugiaEquipo struct {
	ID          ID      `json:"id"`
	EquipoID    ID      `json:"equipoId"`
	Clave       string  `json:"clave"`
	Nombre      string  `json:"nombre"`
	UnidadID    *ID     `json:"unidadId"`
	UnidadClave *string `json:"unidadClave"`
}

type CirugiaInsumo struct {
	InsumoID    ID      `json:"insumoId"`
	Clave       string  `json:"clave"`
	Descripcion string  `json:"descripcion"`
	Unidad      string  `json:"unidad"`
	Piezas      int     `json:"piezas"`
	Precio      float64 `json:"precio"`
}

// Cotizacion: conceptos (uno por modelo de equipo y uno por insumo) y total.
type Cotizacion struct {
	Conceptos []Concepto `json:"conceptos"`
	Total     float64    `json:"total"`
}

// Concepto de cotización. Equipo: unidad HORA, cantidad = horas de cobro ×
// unidades pedidas. Insumo: unidad PIEZA, cantidad = piezas.
type Concepto struct {
	Tipo           string  `json:"tipo"` // EQUIPO o INSUMO
	EquipoID       *ID     `json:"equipoId"`
	InsumoID       *ID     `json:"insumoId"`
	Descripcion    string  `json:"descripcion"`
	Unidad         string  `json:"unidad"` // HORA o PIEZA
	Cantidad       float64 `json:"cantidad"`
	PrecioUnitario float64 `json:"precioUnitario"`
	Importe        float64 `json:"importe"`
}

// CirugiaResumen es un renglón del listado.
type CirugiaResumen struct {
	ID            ID      `json:"id"`
	Folio         string  `json:"folio"`
	Estado        string  `json:"estado"`
	Fecha         string  `json:"fecha"`
	Entrega       string  `json:"entrega"`
	Devolucion    string  `json:"devolucion"`
	Procedimiento string  `json:"procedimiento"`
	Hospital      string  `json:"hospital"`
	Doctor        string  `json:"doctor"`
	Total         float64 `json:"total"`
}

// Choque: un equipo sin unidad libre o un técnico ya ocupado.
// Field es "equipos.N" o "personal.N" (índice en la petición).
type Choque struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Previsualizacion es el cálculo en vivo (no guarda nada).
type Previsualizacion struct {
	MinutosRenta int            `json:"minutosRenta"`
	HorasCobro   int            `json:"horasCobro"`
	Equipos      []PrevEquipo   `json:"equipos"`
	Personal     []PrevPersonal `json:"personal"`
	Choques      []Choque       `json:"choques"`
	Cotizacion   Cotizacion     `json:"cotizacion"`
}

type PrevEquipo struct {
	EquipoID    ID           `json:"equipoId"`
	Clave       string       `json:"clave"`
	Nombre      string       `json:"nombre"`
	Cantidad    int          `json:"cantidad"`
	CostoHora   float64      `json:"costoHora"`
	NumUnidades int          `json:"numUnidades"`
	Unidades    []PrevUnidad `json:"unidades"` // asignadas, por clave
	SinUnidad   int          `json:"sinUnidad"`
	Choques     []string     `json:"choques"` // folios que ocupan las unidades que faltaron
}

type PrevUnidad struct {
	UnidadID ID     `json:"unidadId"`
	Clave    string `json:"clave"`
}

type PrevPersonal struct {
	TecnicoID ID       `json:"tecnicoId"`
	Nombre    string   `json:"nombre"`
	Puesto    string   `json:"puesto"`
	Choques   []string `json:"choques"` // folios donde ya está
}
