package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type TablerosHandler struct{ Svc *service.Tableros }

// Dashboard: GET /api/v1/dashboard
func (h TablerosHandler) Dashboard(c fiber.Ctx) error {
	d, err := h.Svc.Dashboard(c.Context())
	if err != nil {
		return err
	}
	return response.OK(c, d)
}

// leerAgenda valida ?desde y ?hasta (obligatorios, desde ≤ hasta, máx. 42
// días) y los ids opcionales de hospital, doctor y equipo.
func leerAgenda(c fiber.Ctx) (repository.FiltroAgenda, error) {
	var f repository.FiltroAgenda
	var detalles []response.FieldError
	mal := func(campo, msg string) { detalles = append(detalles, response.FieldError{Field: campo, Message: msg}) }
	fecha := func(campo string) (time.Time, bool) {
		v := strings.TrimSpace(c.Query(campo))
		if v == "" {
			mal(campo, "Este campo es obligatorio")
			return time.Time{}, false
		}
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			mal(campo, "Escribe una fecha válida")
			return time.Time{}, false
		}
		return t, true
	}
	desde, ok1 := fecha("desde")
	hasta, ok2 := fecha("hasta")
	if ok1 && ok2 {
		ordenado, dentro := service.RangoAgendaValido(desde, hasta)
		switch {
		case !ordenado:
			mal("hasta", "La fecha final no puede ser antes de la inicial")
		case !dentro:
			mal("hasta", "El rango es de máximo "+strconv.Itoa(service.AgendaMaxDias)+" días")
		}
	}
	f.Desde, f.Hasta = desde, hasta
	id := func(campo string) *model.ID {
		v := c.Query(campo)
		if v == "" {
			return nil
		}
		x, err := model.ParseID(v)
		if err != nil {
			mal(campo, "Elige una opción del catálogo")
			return nil
		}
		return &x
	}
	f.HospitalID, f.DoctorID, f.EquipoID = id("hospitalId"), id("doctorId"), id("equipoId")
	if len(detalles) > 0 {
		return f, response.Validation(detalles...)
	}
	return f, nil
}

// Agenda: GET /api/v1/agenda?desde=&hasta=&hospitalId=&doctorId=&equipoId=
func (h TablerosHandler) Agenda(c fiber.Ctx) error {
	f, err := leerAgenda(c)
	if err != nil {
		return err
	}
	items, err := h.Svc.Agenda(c.Context(), f)
	if err != nil {
		return err
	}
	return response.OK(c, items)
}
