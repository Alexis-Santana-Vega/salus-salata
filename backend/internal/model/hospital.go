package model

import "time"

// Hospital es el destino de la renta.
type Hospital struct {
	ID            ID         `json:"id"`
	Clave         string     `json:"clave"`
	Nombre        string     `json:"nombre"`
	Telefono      string     `json:"telefono"`
	Direccion     Direccion  `json:"direccion"`
	Latitud       *float64   `json:"latitud"`
	Longitud      *float64   `json:"longitud"`
	LigaMapa      string     `json:"ligaMapa"`
	Foto          *FotoRef   `json:"foto"` // null = sin foto; la imagen va en /hospitales/{id}/foto
	Contactos     []Contacto `json:"contactos"`
	Activo        bool       `json:"activo"`
	CreadoEn      time.Time  `json:"creadoEn"`
	ActualizadoEn time.Time  `json:"actualizadoEn"`
}

// FotoRef describe la foto guardada (sin los bytes).
type FotoRef struct {
	Tipo          string    `json:"tipo"`
	Tamano        int       `json:"tamano"`
	ActualizadaEn time.Time `json:"actualizadaEn"`
}

// Contacto es una persona en el hospital para coordinar entregas y devoluciones.
type Contacto struct {
	Nombre   string `json:"nombre"`
	Puesto   string `json:"puesto"`
	Telefono string `json:"telefono"`
}

// FichaHospital: datos, mosaicos y la primera página de sus cirugías (docs/09 §20).
type FichaHospital struct {
	Hospital    Hospital        `json:"hospital"`
	CirugiasMes MosaicoCirugias `json:"cirugiasMes"`
	EquipoAhora []UnidadAqui    `json:"equipoAhora"`
	Doctores    []Ref           `json:"doctores"`
	Cirugias    PaginaCirugias  `json:"cirugias"`
}

// MosaicoCirugias: cirugías no canceladas del mes en curso (México).
type MosaicoCirugias struct {
	Mes    string       `json:"mes"` // AAAA-MM
	Total  int          `json:"total"`
	Folios []CirugiaRef `json:"folios"`
}

// UnidadAqui: unidad que hoy está En hospital (regla del tablero).
type UnidadAqui struct {
	UnidadID     ID     `json:"unidadId"`
	Clave        string `json:"clave"`
	EquipoID     ID     `json:"equipoId"`
	EquipoNombre string `json:"equipoNombre"`
	CirugiaID    ID     `json:"cirugiaId"`
	Folio        string `json:"folio"`
}

// CirugiaDeHospital es un renglón de "Cirugías en este hospital".
type CirugiaDeHospital struct {
	ID            ID       `json:"id"`
	Folio         string   `json:"folio"`
	Estado        string   `json:"estado"`
	Fecha         string   `json:"fecha"`   // AAAA-MM-DD
	Entrega       string   `json:"entrega"` // HH:MM (México)
	Procedimiento string   `json:"procedimiento"`
	Doctor        Ref      `json:"doctor"`
	Equipos       []string `json:"equipos"` // nombres de modelo, sin repetir
}

// PaginaCirugias: una página por cursor (nextCursor nulo al final).
type PaginaCirugias struct {
	Data       []CirugiaDeHospital `json:"data"`
	NextCursor *string             `json:"nextCursor"`
}
