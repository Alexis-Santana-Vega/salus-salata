package handler

import (
	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/model"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type ProveedoresHandler struct{ Svc *service.Proveedores }

type proveedorReq struct {
	Nombre   string `json:"nombre" validate:"required,max=120,textogeneral"`
	Surte    string `json:"surte" validate:"required,oneof=EQUIPO INSUMO AMBOS"`
	Contacto string `json:"contacto" validate:"omitempty,max=120,nombre"`
	Telefono string `json:"telefono" validate:"omitempty,telefono"`
	Correo   string `json:"correo" validate:"omitempty,max=254,email"`
}

func (r proveedorReq) datos() service.DatosProveedor {
	return service.DatosProveedor{Nombre: r.Nombre, Surte: r.Surte, Contacto: r.Contacto, Telefono: r.Telefono, Correo: r.Correo}
}

// Listar: GET /api/v1/proveedores?page=&pageSize=&q=&sort=&surte=
// surte=EQUIPO o INSUMO incluye a los que surten AMBOS.
func (h ProveedoresHandler) Listar(c fiber.Ctx) error {
	q, meta, err := consulta(c)
	if err != nil {
		return err
	}
	surte := c.Query("surte")
	if surte != "" && surte != model.SurteEquipo && surte != model.SurteInsumo && surte != model.SurteAmbos {
		return response.Validation(response.FieldError{Field: "surte", Message: "Elige una opción de la lista"})
	}
	items, total, err := h.Svc.Listar(c.Context(), q, surte)
	if err != nil {
		return errorCatalogo(err)
	}
	meta.Total = total
	return response.List(c, items, meta)
}

// Obtener: GET /api/v1/proveedores/{id}
func (h ProveedoresHandler) Obtener(c fiber.Ctx) error {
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

// Crear: POST /api/v1/proveedores
func (h ProveedoresHandler) Crear(c fiber.Ctx) error {
	var req proveedorReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Crear(c.Context(), req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, p)
}

// Actualizar: PUT /api/v1/proveedores/{id}
func (h ProveedoresHandler) Actualizar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req proveedorReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Actualizar(c.Context(), id, req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, p)
}

// Baja: DELETE /api/v1/proveedores/{id} (baja lógica; 409 PROVEEDOR_EN_USO si tiene ligados).
func (h ProveedoresHandler) Baja(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), id); err != nil {
		return errorCatalogo(err)
	}
	return response.NoContent(c)
}

// Reactivar: POST /api/v1/proveedores/{id}/reactivar (200 con el registro).
func (h ProveedoresHandler) Reactivar(c fiber.Ctx) error { return reactivar(c, h.Svc.Reactivar) }
