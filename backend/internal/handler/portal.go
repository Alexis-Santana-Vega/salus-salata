package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// PortalHandler: rutas /api/v1/mi/… del rol Doctor (docs/09 §14).
type PortalHandler struct{ Svc *service.Portal }

const msgCirugiaNoExiste = "La cirugía no existe o no es tuya"

func errorPortal(err error) error {
	switch {
	case errors.Is(err, service.ErrSinDoctor):
		return response.Forbidden("Tu usuario no está vinculado a un doctor. Pide ayuda al administrador.")
	case errors.Is(err, repository.ErrNoEncontrado):
		return response.NotFound(msgCirugiaNoExiste)
	}
	return err
}

// Perfil: GET /api/v1/mi/perfil
func (h PortalHandler) Perfil(c fiber.Ctx) error {
	p, err := h.Svc.Perfil(c.Context(), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorPortal(err)
	}
	return response.OK(c, p)
}

// Agenda: GET /api/v1/mi/agenda?desde=&hasta= (mismas reglas que /agenda;
// los filtros de hospital, doctor y equipo no aplican aquí).
func (h PortalHandler) Agenda(c fiber.Ctx) error {
	f, err := leerAgenda(c)
	if err != nil {
		return err
	}
	items, err := h.Svc.Agenda(c.Context(), middleware.Sesion(c).UsuarioID, f.Desde, f.Hasta)
	if err != nil {
		return errorPortal(err)
	}
	return response.OK(c, items)
}

// Cirugia: GET /api/v1/mi/cirugias/{id} (otra cirugía → 404).
func (h PortalHandler) Cirugia(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return response.NotFound(msgCirugiaNoExiste)
	}
	x, err := h.Svc.Cirugia(c.Context(), middleware.Sesion(c).UsuarioID, id)
	if err != nil {
		return errorPortal(err)
	}
	return response.OK(c, x)
}

// Seguimiento: GET /api/v1/mi/cirugias/{id}/seguimiento
func (h PortalHandler) Seguimiento(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return response.NotFound(msgCirugiaNoExiste)
	}
	x, err := h.Svc.Seguimiento(c.Context(), middleware.Sesion(c).UsuarioID, id)
	if err != nil {
		return errorPortal(err)
	}
	return response.OK(c, x)
}
