package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// Entregas y devoluciones (Fase 3). Mismos roles que las cirugías.

type confirmarEntregaReq struct {
	Recibe string `json:"recibe" validate:"required,nombre,max=120"`
}

type confirmarDevolucionReq struct {
	Entrega string `json:"entrega" validate:"required,nombre,max=120"`
}

type marcarItemReq struct {
	Revisado   *bool `json:"revisado" validate:"required"`
	Retornados *int  `json:"retornados"`
}

// El código se normaliza en el servicio; uno con caracteres raros no
// coincide con nada y sale como ajeno.
type escaneoReq struct {
	Codigo string `json:"codigo" validate:"required,max=200"`
}

// errorEntrega traduce los errores del flujo; lo demás como en cirugías.
func errorEntrega(err error) error {
	var faltan service.ErrFaltanRevisar
	var stock service.ErrStock
	var ajeno service.ErrCodigoAjeno
	switch {
	case errors.As(err, &faltan):
		return response.New(fiber.StatusConflict, response.CodeFaltanRevisar, faltan.Error())
	case errors.As(err, &stock):
		e := response.Conflict(stock.Error())
		for _, f := range stock.Faltantes {
			e.Details = append(e.Details, response.FieldError{Field: f.Field, Message: f.Message})
		}
		return e
	case errors.As(err, &ajeno):
		e := response.New(fiber.StatusUnprocessableEntity, response.CodeCodigoAjeno, ajeno.Error())
		e.Details = []response.FieldError{{Field: "codigo", Message: ajeno.Error()}}
		return e
	case errors.Is(err, service.ErrItemNoEncontrado):
		return response.NotFound("El elemento no está en esta revisión")
	case errors.Is(err, service.ErrEtapaNoIniciada):
		return response.NotFound("Esa revisión todavía no se ha iniciado")
	}
	return errorCirugia(err)
}

// etapaRuta lee :etapa (entrega | devolucion).
func etapaRuta(c fiber.Ctx) (string, error) {
	switch c.Params("etapa") {
	case "entrega":
		return model.EtapaEntrega, nil
	case "devolucion":
		return model.EtapaDevolucion, nil
	}
	return "", response.NotFound("La revisión pedida no existe")
}

// nombrePersona quita espacios de más del nombre ya validado.
func nombrePersona(s string) string { return strings.Join(strings.Fields(s), " ") }

// Dia: GET /api/v1/entregas-devoluciones?fecha=AAAA-MM-DD (hoy si no viene).
func (h CirugiasHandler) Dia(c fiber.Ctx) error {
	fecha := model.Hoy()
	if v := c.Query("fecha"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return response.Validation(response.FieldError{Field: "fecha", Message: "Escribe una fecha válida"})
		}
		fecha = t
	}
	items, err := h.Svc.Dia(c.Context(), fecha)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, items)
}

// IniciarEntrega: POST /api/v1/cirugias/{id}/entrega/inicio (solo PROGRAMADA).
func (h CirugiasHandler) IniciarEntrega(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	v, err := h.Svc.IniciarEntrega(c.Context(), id, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, v)
}

// IniciarDevolucion: POST /api/v1/cirugias/{id}/devolucion/inicio (solo EN_HOSPITAL; idempotente).
func (h CirugiasHandler) IniciarDevolucion(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	v, err := h.Svc.IniciarDevolucion(c.Context(), id, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, v)
}

// Revision: GET /api/v1/cirugias/{id}/revision/{etapa}
func (h CirugiasHandler) Revision(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	etapa, err := etapaRuta(c)
	if err != nil {
		return err
	}
	v, err := h.Svc.Revision(c.Context(), id, etapa)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, v)
}

// MarcarItem: PUT /api/v1/cirugias/{id}/revision/{etapa}/items/{itemId}
func (h CirugiasHandler) MarcarItem(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	etapa, err := etapaRuta(c)
	if err != nil {
		return err
	}
	item, err := model.ParseID(c.Params("itemId"))
	if err != nil {
		return response.NotFound("El elemento no está en esta revisión")
	}
	var req marcarItemReq
	if err := bind(c, &req); err != nil {
		return err
	}
	x, err := h.Svc.MarcarItem(c.Context(), id, etapa, item, *req.Revisado, req.Retornados, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, x)
}

// Escanear: POST /api/v1/cirugias/{id}/revision/{etapa}/escaneo {codigo}
// → {item, yaRevisado}. Código ajeno → 422 CODIGO_AJENO.
func (h CirugiasHandler) Escanear(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	etapa, err := etapaRuta(c)
	if err != nil {
		return err
	}
	var req escaneoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	if service.NormalizarCodigo(req.Codigo) == "" {
		return response.Validation(response.FieldError{Field: "codigo", Message: "Este campo es obligatorio"})
	}
	x, err := h.Svc.Escanear(c.Context(), id, etapa, req.Codigo, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, x)
}

// ConfirmarEntrega: POST /api/v1/cirugias/{id}/entrega/confirmacion {recibe}
func (h CirugiasHandler) ConfirmarEntrega(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	var req confirmarEntregaReq
	if err := bind(c, &req); err != nil {
		return err
	}
	x, err := h.Svc.ConfirmarEntrega(c.Context(), id, nombrePersona(req.Recibe), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, x)
}

// ConfirmarDevolucion: POST /api/v1/cirugias/{id}/devolucion/confirmacion {entrega}
func (h CirugiasHandler) ConfirmarDevolucion(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	var req confirmarDevolucionReq
	if err := bind(c, &req); err != nil {
		return err
	}
	x, err := h.Svc.ConfirmarDevolucion(c.Context(), id, nombrePersona(req.Entrega), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, x)
}

// Cerrar: POST /api/v1/cirugias/{id}/cierre (solo DEVUELTA).
func (h CirugiasHandler) Cerrar(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	x, err := h.Svc.Cerrar(c.Context(), id, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorEntrega(err)
	}
	return response.OK(c, x)
}
