package handler

import (
	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type ProcedimientosHandler struct{ Svc *service.Procedimientos }

type procedimientoReq struct {
	Nombre string `json:"nombre" validate:"required,max=120,textogeneral"`
	// float para responder 422 (no 400) si llega con decimales.
	DuracionHoras *float64      `json:"duracionHoras" validate:"omitnil,entero,gte=1,lte=24"`
	Descripcion   string        `json:"descripcion" validate:"omitempty,max=500,textogeneral"`
	Plantilla     []elementoReq `json:"plantilla" validate:"max=100,dive"` // omitida = no se toca
}

func (r procedimientoReq) datos() service.DatosProcedimiento {
	d := service.DatosProcedimiento{Nombre: r.Nombre, Descripcion: r.Descripcion, Plantilla: elementos(r.Plantilla)}
	if r.DuracionHoras != nil {
		h := int(*r.DuracionHoras)
		d.DuracionHoras = &h
	}
	return d
}

// Listar: GET /api/v1/procedimientos?page=&pageSize=&q=&sort=
func (h ProcedimientosHandler) Listar(c fiber.Ctx) error {
	q, meta, err := consulta(c)
	if err != nil {
		return err
	}
	items, total, err := h.Svc.Listar(c.Context(), q)
	if err != nil {
		return errorCatalogo(err)
	}
	meta.Total = total
	return response.List(c, items, meta)
}

// Obtener: GET /api/v1/procedimientos/{id}
func (h ProcedimientosHandler) Obtener(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	p, err := h.Svc.Obtener(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, p)
}

// Crear: POST /api/v1/procedimientos
func (h ProcedimientosHandler) Crear(c fiber.Ctx) error {
	var req procedimientoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Crear(c.Context(), req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, p)
}

// Actualizar: PUT /api/v1/procedimientos/{id}
func (h ProcedimientosHandler) Actualizar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req procedimientoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Actualizar(c.Context(), id, req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, p)
}

// Baja: DELETE /api/v1/procedimientos/{id} (baja lógica).
func (h ProcedimientosHandler) Baja(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), id); err != nil {
		return errorCatalogo(err)
	}
	return response.NoContent(c)
}

// Reactivar: POST /api/v1/procedimientos/{id}/reactivar (200 con el registro).
func (h ProcedimientosHandler) Reactivar(c fiber.Ctx) error { return reactivar(c, h.Svc.Reactivar) }
