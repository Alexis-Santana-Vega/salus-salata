package handler

import (
	"io"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// paginaCursor lee ?pageSize (1–100, 20 por defecto) y ?cursor.
func paginaCursor(c fiber.Ctx) (int, *repository.Cursor, error) {
	limite := pageSizeDefault
	var detalles []response.FieldError
	if v := c.Query("pageSize"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > pageSizeMax {
			detalles = append(detalles, response.FieldError{Field: "pageSize", Message: "Debe estar entre 1 y " + strconv.Itoa(pageSizeMax)})
		}
		limite = n
	}
	var despues *repository.Cursor
	if v := c.Query("cursor"); v != "" {
		k, ok := decodificarCursor(v)
		if !ok {
			detalles = append(detalles, response.FieldError{Field: "cursor", Message: "La página pedida no es válida; vuelve a cargar el listado"})
		}
		despues = k
	}
	if len(detalles) > 0 {
		return 0, nil, response.Validation(detalles...)
	}
	return limite, despues, nil
}

func cursorTexto(k *repository.Cursor) *string {
	if k == nil {
		return nil
	}
	s := codificarCursor(*k)
	return &s
}

// Ficha: GET /api/v1/hospitales/{id}/ficha?pageSize= (datos, mosaicos y la
// primera página de sus cirugías; las siguientes en /cirugias).
func (h HospitalesHandler) Ficha(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	limite, _, err := paginaCursor(c)
	if err != nil {
		return err
	}
	f, sig, err := h.Svc.Ficha(c.Context(), id, limite)
	if err != nil {
		return errorCatalogo(err)
	}
	f.Cirugias.NextCursor = cursorTexto(sig)
	return response.OK(c, f)
}

// Cirugias: GET /api/v1/hospitales/{id}/cirugias?pageSize=&cursor= (entrega
// más reciente primero).
func (h HospitalesHandler) Cirugias(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	limite, despues, err := paginaCursor(c)
	if err != nil {
		return err
	}
	items, sig, err := h.Svc.Cirugias(c.Context(), id, limite, despues)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.ListCursor(c, items, response.CursorMeta{PageSize: limite, NextCursor: cursorTexto(sig)})
}

// SubirFoto: PUT /api/v1/hospitales/{id}/foto (multipart, campo "foto").
// El tipo se decide por los bytes, no por el Content-Type ni la extensión.
func (h HospitalesHandler) SubirFoto(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	fh, err := c.FormFile("foto")
	if err != nil {
		return errorCatalogo(service.ErrFotoVacia)
	}
	if fh.Size > service.FotoMaxBytes {
		return errorCatalogo(service.ErrFotoTamano)
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, service.FotoMaxBytes+1))
	if err != nil {
		return err
	}
	x, err := h.Svc.GuardarFoto(c.Context(), id, datos, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, x)
}

// QuitarFoto: DELETE /api/v1/hospitales/{id}/foto.
func (h HospitalesHandler) QuitarFoto(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.QuitarFoto(c.Context(), id); err != nil {
		return errorCatalogo(err)
	}
	return response.NoContent(c)
}

// Foto: GET /api/v1/hospitales/{id}/foto. Responde la imagen con su tipo
// (único caso sin JSON); 404 si no hay. El front pide ?v=<actualizadaEn>
// para no tomar una copia vieja de la caché privada.
func (h HospitalesHandler) Foto(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	tipo, datos, _, err := h.Svc.Foto(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	c.Set(fiber.HeaderContentType, tipo)
	c.Set(fiber.HeaderCacheControl, "private, max-age=86400")
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderContentDisposition, "inline")
	return c.Status(fiber.StatusOK).Send(datos)
}
