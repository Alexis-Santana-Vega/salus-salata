package model

import "time"

// Ref es un registro de catálogo como sale dentro de otro (id y nombre). Si
// el catálogo se dio de baja, el registro lo conserva con su nombre.
type Ref struct {
	ID     ID     `json:"id"`
	Nombre string `json:"nombre"`
}

// CatalogoSimple: catálogo de solo nombre con baja lógica (tipos de
// material, categorías de gasto). Ligados son los registros activos que lo
// usan (insumos o gastos).
type CatalogoSimple struct {
	ID            ID        `json:"id"`
	Nombre        string    `json:"nombre"`
	Ligados       int       `json:"ligados"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creadoEn"`
	ActualizadoEn time.Time `json:"actualizadoEn"`
}
