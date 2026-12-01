package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// LineaTiempo: GET /api/v1/equipos/{id}/linea-tiempo?desde=&hasta=
// (fechas obligatorias, máx. 42 días).
func (h TablerosHandler) LineaTiempo(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	fl := filtros{c: c}
	desde, hasta := fl.fecha("desde"), fl.fecha("hasta")
	if c.Query("desde") == "" {
		fl.mal("desde", "Este campo es obligatorio")
	}
	if c.Query("hasta") == "" {
		fl.mal("hasta", "Este campo es obligatorio")
	}
	if desde != nil && hasta != nil {
		ordenado, dentro := service.RangoValido(*desde, *hasta, service.LineaTiempoMaxDias)
		switch {
		case !ordenado:
			fl.mal("hasta", "La fecha final no puede ser antes de la inicial")
		case !dentro:
			fl.mal("hasta", "El rango es de máximo "+strconv.Itoa(service.LineaTiempoMaxDias)+" días")
		}
	}
	if err := fl.err(); err != nil {
		return err
	}
	l, err := h.Svc.LineaTiempo(c.Context(), id, *desde, *hasta)
	if errors.Is(err, repository.ErrNoEncontrado) {
		return response.NotFound("El equipo no existe o ya fue dado de baja")
	}
	if err != nil {
		return err
	}
	return response.OK(c, l)
}

// Reporte: GET /api/v1/reportes/resumen?desde=&hasta= (por defecto el mes en
// curso; si solo viene una fecha, su mes; máx. 366 días).
func (h TablerosHandler) Reporte(c fiber.Ctx) error {
	fl := filtros{c: c}
	desde, hasta := fl.rango()
	if err := fl.err(); err != nil {
		return err
	}
	switch {
	case desde == nil && hasta == nil:
		d, a := service.MesDe(model.Hoy())
		desde, hasta = &d, &a
	case desde == nil:
		d, _ := service.MesDe(*hasta)
		desde = &d
	case hasta == nil:
		_, a := service.MesDe(*desde)
		hasta = &a
	}
	if _, dentro := service.RangoValido(*desde, *hasta, service.ReporteMaxDias); !dentro {
		fl.mal("hasta", "El rango es de máximo "+strconv.Itoa(service.ReporteMaxDias)+" días")
		return fl.err()
	}
	r, err := h.Svc.Reporte(c.Context(), *desde, *hasta)
	if err != nil {
		return err
	}
	return response.OK(c, r)
}
