package handler

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// MantenimientoHandler: ficha del equipo, historiales de la unidad,
// mantenimientos y cambios de servicio (docs/09 §12).
type MantenimientoHandler struct{ Svc *service.Mantenimiento }

type mantenimientoReq struct {
	Tipo        string   `json:"tipo" validate:"required,oneof=PREVENTIVO CORRECTIVO PURGA"`
	Fecha       string   `json:"fecha" validate:"required,datetime=2006-01-02"`
	Responsable string   `json:"responsable" validate:"required,max=120,textogeneral"`
	Costo       *float64 `json:"costo" validate:"omitempty,gte=0,lte=9999999999,dosdecimales"`
	Notas       string   `json:"notas" validate:"omitempty,max=500,textogeneral"`
}

type envioMantenimientoReq struct {
	RegresoEstimado string `json:"regresoEstimado" validate:"required,datetime=2006-01-02"`
	Motivo          string `json:"motivo" validate:"omitempty,max=200,textogeneral"`
}

type fueraServicioReq struct {
	Motivo string `json:"motivo" validate:"required,max=200,textogeneral"`
}

func idUnidad(c fiber.Ctx) (model.ID, error) {
	id, err := model.ParseID(c.Params("id"))
	if err != nil {
		return model.ID{}, response.NotFound("La unidad no existe o ya fue dada de baja")
	}
	return id, nil
}

// errorMantenimiento traduce reservas sin otra unidad, estados de servicio y
// unidades inexistentes; lo demás como en los catálogos.
func errorMantenimiento(err error) error {
	var choque service.ErrChoque
	var estado service.ErrEstado
	switch {
	case errors.As(err, &choque):
		e := response.New(fiber.StatusConflict, response.CodeChoque,
			"Hay cirugías programadas con esta unidad y no hay otra unidad libre para ellas. Reprográmalas o elige otra fecha de regreso.")
		for _, ch := range choque.Choques {
			e.Details = append(e.Details, response.FieldError{Field: ch.Field, Message: ch.Message})
		}
		return e
	case errors.As(err, &estado):
		return response.Conflict(estado.Mensaje)
	case errors.Is(err, repository.ErrNoEncontrado):
		return response.NotFound("La unidad no existe o ya fue dada de baja")
	}
	return errorCatalogo(err)
}

// Ficha: GET /api/v1/equipos/{id}/ficha
func (h MantenimientoHandler) Ficha(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	f, err := h.Svc.Ficha(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, f)
}

// Usos: GET /api/v1/unidades/{id}/usos
func (h MantenimientoHandler) Usos(c fiber.Ctx) error {
	id, err := idUnidad(c)
	if err != nil {
		return err
	}
	items, err := h.Svc.Usos(c.Context(), id)
	if err != nil {
		return errorMantenimiento(err)
	}
	return response.OK(c, items)
}

// Historial: GET /api/v1/unidades/{id}/mantenimientos
func (h MantenimientoHandler) Historial(c fiber.Ctx) error {
	id, err := idUnidad(c)
	if err != nil {
		return err
	}
	items, err := h.Svc.Historial(c.Context(), id)
	if err != nil {
		return errorMantenimiento(err)
	}
	return response.OK(c, items)
}

// Registrar: POST /api/v1/unidades/{id}/mantenimientos
func (h MantenimientoHandler) Registrar(c fiber.Ctx) error {
	id, err := idUnidad(c)
	if err != nil {
		return err
	}
	var req mantenimientoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	fecha, _ := time.Parse("2006-01-02", req.Fecha) // ya validada
	m, err := h.Svc.Registrar(c.Context(), id, service.DatosMantenimiento{Tipo: req.Tipo, Fecha: fecha,
		Responsable: req.Responsable, Costo: req.Costo, Notas: req.Notas}, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorMantenimiento(err)
	}
	return response.Created(c, m)
}

// EnviarMantenimiento: POST /api/v1/unidades/{id}/envio-mantenimiento
func (h MantenimientoHandler) EnviarMantenimiento(c fiber.Ctx) error {
	id, err := idUnidad(c)
	if err != nil {
		return err
	}
	var req envioMantenimientoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	regreso, _ := time.Parse("2006-01-02", req.RegresoEstimado) // ya validada
	x, err := h.Svc.EnviarMantenimiento(c.Context(), id, regreso, req.Motivo)
	if err != nil {
		return errorMantenimiento(err)
	}
	return response.OK(c, x)
}

// FueraDeServicio: POST /api/v1/unidades/{id}/fuera-de-servicio
func (h MantenimientoHandler) FueraDeServicio(c fiber.Ctx) error {
	id, err := idUnidad(c)
	if err != nil {
		return err
	}
	var req fueraServicioReq
	if err := bind(c, &req); err != nil {
		return err
	}
	x, err := h.Svc.FueraDeServicio(c.Context(), id, req.Motivo)
	if err != nil {
		return errorMantenimiento(err)
	}
	return response.OK(c, x)
}

// RegresarServicio: POST /api/v1/unidades/{id}/regreso-a-servicio
func (h MantenimientoHandler) RegresarServicio(c fiber.Ctx) error {
	id, err := idUnidad(c)
	if err != nil {
		return err
	}
	x, err := h.Svc.RegresarServicio(c.Context(), id)
	if err != nil {
		return errorMantenimiento(err)
	}
	return response.OK(c, x)
}
