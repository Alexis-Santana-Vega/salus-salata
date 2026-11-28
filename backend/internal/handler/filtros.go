package handler

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
)

// filtros junta los errores de los parámetros de un listado para responder
// un solo 422 con todos (mismas reglas que el listado de cirugías).
type filtros struct {
	c        fiber.Ctx
	detalles []response.FieldError
}

func (f *filtros) mal(campo, msg string) {
	f.detalles = append(f.detalles, response.FieldError{Field: campo, Message: msg})
}

// cursor lee ?pageSize (1–100, 20 por defecto) y ?cursor (opaco).
func (f *filtros) cursor() (int, *repository.Cursor) {
	limite := pageSizeDefault
	if v := f.c.Query("pageSize"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > pageSizeMax {
			f.mal("pageSize", "Debe estar entre 1 y "+strconv.Itoa(pageSizeMax))
		} else {
			limite = n
		}
	}
	var k *repository.Cursor
	if v := f.c.Query("cursor"); v != "" {
		var ok bool
		if k, ok = decodificarCursor(v); !ok {
			f.mal("cursor", "La página pedida no es válida; vuelve a cargar el listado")
		}
	}
	return limite, k
}

// fecha lee AAAA-MM-DD (nil si no viene).
func (f *filtros) fecha(campo string) *time.Time {
	v := f.c.Query(campo)
	if v == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		f.mal(campo, "Escribe una fecha válida")
		return nil
	}
	return &t
}

// rango lee desde/hasta y valida el orden.
func (f *filtros) rango() (desde, hasta *time.Time) {
	desde, hasta = f.fecha("desde"), f.fecha("hasta")
	if desde != nil && hasta != nil && hasta.Before(*desde) {
		f.mal("hasta", "La fecha final no puede ser antes de la inicial")
	}
	return desde, hasta
}

// lista lee un valor que debe estar en la lista ("" si no viene).
func (f *filtros) lista(campo string, validos ...string) string {
	v := f.c.Query(campo)
	if v == "" {
		return ""
	}
	for _, x := range validos {
		if v == x {
			return v
		}
	}
	f.mal(campo, "Elige una opción de la lista")
	return ""
}

// id lee un id opcional.
func (f *filtros) id(campo string) *model.ID {
	v := f.c.Query(campo)
	if v == "" {
		return nil
	}
	x, err := model.ParseID(v)
	if err != nil {
		f.mal(campo, "Elige una opción del catálogo")
		return nil
	}
	return &x
}

// booleano lee true/false (nil si no viene).
func (f *filtros) booleano(campo string) *bool {
	switch f.c.Query(campo) {
	case "":
		return nil
	case "true":
		v := true
		return &v
	case "false":
		v := false
		return &v
	}
	f.mal(campo, "Usa true o false")
	return nil
}

// texto lee ?q sin espacios de más (máx. 100).
func (f *filtros) texto() string {
	q := strings.Join(strings.Fields(f.c.Query("q")), " ")
	if utf8.RuneCountInString(q) > maxBusqueda {
		f.mal("q", "Usa como máximo 100 caracteres")
	}
	return q
}

func (f *filtros) err() error {
	if len(f.detalles) > 0 {
		return response.Validation(f.detalles...)
	}
	return nil
}

// listaCursor responde la página con su nextCursor (nulo al final).
func listaCursor(c fiber.Ctx, items any, limite int, sig *repository.Cursor) error {
	meta := response.CursorMeta{PageSize: limite}
	if sig != nil {
		s := codificarCursor(*sig)
		meta.NextCursor = &s
	}
	return response.ListCursor(c, items, meta)
}

// diaMexico: el inicio del día (fecha de negocio) como instante UTC.
func diaMexico(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, model.ZonaNegocio).UTC()
}
