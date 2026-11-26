package handler

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/model"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type DisponibilidadHandler struct{ Svc *service.Disponibilidad }

// formatoInstante: fecha y hora de México sin zona (AAAA-MM-DDTHH:MM).
const formatoInstante = "2006-01-02T15:04"

// leerRango lee ?desde, ?hasta (hora de México) y ?cirugiaId; desde < hasta.
func leerRango(c fiber.Ctx) (service.Rango, error) {
	var r service.Rango
	var detalles []response.FieldError
	instante := func(campo string) (time.Time, bool) {
		v := strings.TrimSpace(c.Query(campo))
		if v == "" {
			detalles = append(detalles, response.FieldError{Field: campo, Message: "Este campo es obligatorio"})
			return time.Time{}, false
		}
		t, err := time.ParseInLocation(formatoInstante, v, model.ZonaNegocio)
		if err != nil {
			detalles = append(detalles, response.FieldError{Field: campo, Message: "Escribe una fecha y hora válidas (AAAA-MM-DDTHH:MM)"})
			return time.Time{}, false
		}
		return t.UTC(), true
	}
	desde, ok1 := instante("desde")
	hasta, ok2 := instante("hasta")
	if ok1 && ok2 && !desde.Before(hasta) {
		detalles = append(detalles, response.FieldError{Field: "hasta", Message: "El final debe ser después del inicio"})
	}
	r.Desde, r.Hasta = desde, hasta
	if v := c.Query("cirugiaId"); v != "" {
		id, err := model.ParseID(v)
		if err != nil {
			detalles = append(detalles, response.FieldError{Field: "cirugiaId", Message: "La cirugía no es válida"})
		}
		r.Excluir = id
	}
	if len(detalles) > 0 {
		return r, response.Validation(detalles...)
	}
	return r, nil
}

// Equipos: GET /api/v1/disponibilidad/equipos?desde=&hasta=&cirugiaId=
func (h DisponibilidadHandler) Equipos(c fiber.Ctx) error {
	r, err := leerRango(c)
	if err != nil {
		return err
	}
	items, err := h.Svc.Equipos(c.Context(), r)
	if err != nil {
		return err
	}
	return response.OK(c, items)
}

// Tecnicos: GET /api/v1/disponibilidad/tecnicos?desde=&hasta=&cirugiaId=
func (h DisponibilidadHandler) Tecnicos(c fiber.Ctx) error {
	r, err := leerRango(c)
	if err != nil {
		return err
	}
	items, err := h.Svc.Tecnicos(c.Context(), r)
	if err != nil {
		return err
	}
	return response.OK(c, items)
}

var estadosUnidad = map[string]bool{
	model.UnidadDisponible: true, model.UnidadReservado: true, model.UnidadEnTransito: true, model.UnidadEnHospital: true,
	model.UnidadMantenimiento: true, model.UnidadFuera: true,
}

// Unidades: GET /api/v1/disponibilidad/unidades?estado=&q= (tablero).
func (h DisponibilidadHandler) Unidades(c fiber.Ctx) error {
	var detalles []response.FieldError
	estado := c.Query("estado")
	if estado != "" && !estadosUnidad[estado] {
		detalles = append(detalles, response.FieldError{Field: "estado", Message: "Elige una opción de la lista"})
	}
	q := strings.Join(strings.Fields(c.Query("q")), " ")
	if utf8.RuneCountInString(q) > maxBusqueda {
		detalles = append(detalles, response.FieldError{Field: "q", Message: "Usa como máximo 100 caracteres"})
	}
	if len(detalles) > 0 {
		return response.Validation(detalles...)
	}
	items, err := h.Svc.Unidades(c.Context(), estado, q)
	if err != nil {
		return err
	}
	return response.OK(c, items)
}
