package handler

import (
	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type KitsHandler struct{ Svc *service.Kits }

type kitReq struct {
	Nombre    string        `json:"nombre" validate:"required,max=120,textogeneral"`
	Elementos []elementoReq `json:"elementos" validate:"max=100,dive"`
}

func (r kitReq) datos() service.DatosKit {
	return service.DatosKit{Nombre: r.Nombre, Elementos: elementos(r.Elementos)}
}

// Listar: GET /api/v1/kits?page=&pageSize=&q=&sort=
func (h KitsHandler) Listar(c fiber.Ctx) error {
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

// Obtener: GET /api/v1/kits/{id} (con sus elementos)
func (h KitsHandler) Obtener(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	k, err := h.Svc.Obtener(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, k)
}

// Crear: POST /api/v1/kits
func (h KitsHandler) Crear(c fiber.Ctx) error {
	var req kitReq
	if err := bind(c, &req); err != nil {
		return err
	}
	k, err := h.Svc.Crear(c.Context(), req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, k)
}

// Actualizar: PUT /api/v1/kits/{id}
func (h KitsHandler) Actualizar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req kitReq
	if err := bind(c, &req); err != nil {
		return err
	}
	k, err := h.Svc.Actualizar(c.Context(), id, req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, k)
}

// Baja: DELETE /api/v1/kits/{id} (baja lógica).
func (h KitsHandler) Baja(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), id); err != nil {
		return errorCatalogo(err)
	}
	return response.NoContent(c)
}

// Reactivar: POST /api/v1/kits/{id}/reactivar (200 con el registro).
func (h KitsHandler) Reactivar(c fiber.Ctx) error { return reactivar(c, h.Svc.Reactivar) }
