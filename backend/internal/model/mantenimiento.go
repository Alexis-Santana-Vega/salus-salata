package model

import "time"

// Servicio de una unidad (docs/09 §12).
const (
	ServicioActiva        = "ACTIVA"
	ServicioMantenimiento = "MANTENIMIENTO"
	ServicioFuera         = "FUERA"
)

// Tipos de mantenimiento.
const (
	MantPreventivo = "PREVENTIVO"
	MantCorrectivo = "CORRECTIVO"
	MantPurga      = "PURGA"
)

// Semáforo del ciclo de uso.
const (
	SemaforoVerde    = "VERDE"
	SemaforoAmarillo = "AMARILLO"
	SemaforoRojo     = "ROJO"
)

// SaludUnidad: ciclo y purga de una unidad, para avisar al asignarla.
type SaludUnidad struct {
	Semaforo       string `json:"semaforo"`
	CicloUsos      int    `json:"cicloUsos"`
	CicloMax       int    `json:"cicloMax"`
	PurgaPendiente bool   `json:"purgaPendiente"`
}

// Mantenimiento es un registro del historial de la unidad.
type Mantenimiento struct {
	ID          ID        `json:"id"`
	Tipo        string    `json:"tipo"`
	Fecha       string    `json:"fecha"` // AAAA-MM-DD
	UsoNumero   int       `json:"usoNumero"`
	Responsable string    `json:"responsable"`
	Costo       *float64  `json:"costo"`
	Notas       *string   `json:"notas"`
	CreadoPor   string    `json:"creadoPor"`
	CreadoEn    time.Time `json:"creadoEn"`
}

// FichaEquipo: el modelo, el resumen por estado y sus unidades.
type FichaEquipo struct {
	Equipo   FichaModelo   `json:"equipo"`
	Resumen  ResumenFicha  `json:"resumen"`
	Unidades []FichaUnidad `json:"unidades"`
}

type FichaModelo struct {
	ID            ID            `json:"id"`
	Clave         string        `json:"clave"`
	Nombre        string        `json:"nombre"`
	MarcaModelo   string        `json:"marcaModelo"`
	CostoHora     float64       `json:"costoHora"`
	CicloMax      int           `json:"cicloMax"`
	RequierePurga bool          `json:"requierePurga"`
	PurgaCada     *int          `json:"purgaCada"`
	Notas         *string       `json:"notas"`
	NumUnidades   int           `json:"numUnidades"`
	Proveedor     *ProveedorRef `json:"proveedor"`
}

// ResumenFicha: en uso = en tránsito + en hospital; reservado cuenta como disponible.
type ResumenFicha struct {
	Disponibles   int `json:"disponibles"`
	EnUso         int `json:"enUso"`
	Mantenimiento int `json:"mantenimiento"`
	Fuera         int `json:"fuera"`
}

type FichaUnidad struct {
	ID                  ID                   `json:"id"`
	Clave               string               `json:"clave"`
	NumSerie            string               `json:"numSerie"`
	FechaAlta           string               `json:"fechaAlta"`
	UsosPrevios         int                  `json:"usosPrevios"`
	Usos                int                  `json:"usos"`
	Ciclo               CicloUnidad          `json:"ciclo"`
	Purga               *PurgaUnidad         `json:"purga"` // null si el equipo no requiere purga
	Servicio            ServicioUnidad       `json:"servicio"`
	Estado              string               `json:"estado"` // el del tablero
	Hospital            *HospitalRef         `json:"hospital"`
	CirugiaActual       *CirugiaRef          `json:"cirugiaActual"`
	LibreDesde          *time.Time           `json:"libreDesde"`
	ProximaReserva      *ProximaReserva      `json:"proximaReserva"`
	UltimoMantenimiento *UltimoMantenimiento `json:"ultimoMantenimiento"`
}

type CicloUnidad struct {
	Usos     int    `json:"usos"`
	Max      int    `json:"max"`
	Semaforo string `json:"semaforo"`
}

type PurgaUnidad struct {
	Cada      int  `json:"cada"`
	Desde     int  `json:"desde"`
	Pendiente bool `json:"pendiente"`
}

type ServicioUnidad struct {
	Estado          string     `json:"estado"`
	Desde           *time.Time `json:"desde"`
	RegresoEstimado *string    `json:"regresoEstimado"` // AAAA-MM-DD
	Motivo          *string    `json:"motivo"`
}

type UltimoMantenimiento struct {
	Tipo      string `json:"tipo"`
	Fecha     string `json:"fecha"`
	UsoNumero int    `json:"usoNumero"`
}

// UsoCirugia: una cirugía (no cancelada) en que estuvo la unidad.
type UsoCirugia struct {
	CirugiaID  ID     `json:"cirugiaId"`
	Folio      string `json:"folio"`
	Estado     string `json:"estado"`
	Fecha      string `json:"fecha"`
	Entrega    string `json:"entrega"`
	Devolucion string `json:"devolucion"`
	Hospital   string `json:"hospital"`
	Doctor     string `json:"doctor"`
	Horas      int    `json:"horas"`
}

// CambioServicio: la unidad tras el cambio y los folios que pasaron a otra unidad.
type CambioServicio struct {
	Unidad      FichaUnidad `json:"unidad"`
	Reasignadas []string    `json:"reasignadas"`
}
