package handler

import (
	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// CatalogoSimpleHandler: CRUD de los catálogos de solo nombre (tipos de
// material y categorías de gasto).
type CatalogoSimpleHandler struct{ Svc *service.Catalogos }

type catalogoSimpleReq struct {
	Nombre string `json:"nombre" validate:"required,max=80,textogeneral"`
}

// Listar: GET ?page=&pageSize=&q=&sort= (nombre, creadoEn)
func (h CatalogoSimpleHandler) Listar(c fiber.Ctx) error {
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

func (h CatalogoSimpleHandler) Obtener(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	x, err := h.Svc.Obtener(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, x)
}

func (h CatalogoSimpleHandler) Crear(c fiber.Ctx) error {
	var req catalogoSimpleReq
	if err := bind(c, &req); err != nil {
		return err
	}
	x, err := h.Svc.Crear(c.Context(), req.Nombre)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, x)
}

func (h CatalogoSimpleHandler) Actualizar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req catalogoSimpleReq
	if err := bind(c, &req); err != nil {
		return err
	}
	x, err := h.Svc.Actualizar(c.Context(), id, req.Nombre)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, x)
}

// Baja lógica (204), también con registros ligados: lo conservan.
func (h CatalogoSimpleHandler) Baja(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), id); err != nil {
		return errorCatalogo(err)
	}
	return response.NoContent(c)
}

// Reactivar: POST /api/v1/tipos-material|categorias-gasto/{id}/reactivar (200 con el registro).
func (h CatalogoSimpleHandler) Reactivar(c fiber.Ctx) error { return reactivar(c, h.Svc.Reactivar) }
