package handler

import (
	"salus/backend/internal/model"
	"salus/backend/internal/service"
)

// elementoReq es un renglón de plantilla o de kit: equipoId o insumoId (uno
// de los dos, lo revisa el servicio) y cantidad entera ≥ 1.
type elementoReq struct {
	EquipoID *model.ID `json:"equipoId"`
	InsumoID *model.ID `json:"insumoId"`
	// float para responder 422 (no 400) si llega con decimales.
	Cantidad *float64 `json:"cantidad" validate:"required,entero,gte=1,lte=9999"`
}

// elementos convierte la lista; nil (omitida) sigue siendo nil.
func elementos(rs []elementoReq) []service.DatosElemento {
	if rs == nil {
		return nil
	}
	out := make([]service.DatosElemento, len(rs))
	for i, r := range rs {
		out[i] = service.DatosElemento{EquipoID: r.EquipoID, InsumoID: r.InsumoID, Cantidad: int(*r.Cantidad)}
	}
	return out
}
