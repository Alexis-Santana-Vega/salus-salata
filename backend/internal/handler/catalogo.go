package handler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// Piezas comunes de los catálogos (CRUD con baja lógica). Cada catálogo
// nuevo solo declara su petición, su handler y sus rutas.

const maxBusqueda = 100

// consulta lee ?page, ?pageSize, ?q, ?sort y ?estado con las mismas reglas
// en todos los listados. El campo de ?sort lo valida el repositorio (lista blanca).
func consulta(c fiber.Ctx) (repository.Consulta, response.Meta, error) {
	return consultaEstado(c, c.Query("estado"))
}

// consultaEstado es consulta con el ?estado ya leído (insumos lo comparte
// con el estado del stock).
func consultaEstado(c fiber.Ctx, estado string) (repository.Consulta, response.Meta, error) {
	page, size, offset, err := paginacion(c)
	if err != nil {
		return repository.Consulta{}, response.Meta{}, err
	}
	q := strings.Join(strings.Fields(c.Query("q")), " ")
	if utf8.RuneCountInString(q) > maxBusqueda {
		return repository.Consulta{}, response.Meta{}, response.Validation(
			response.FieldError{Field: "q", Message: "Usa como máximo 100 caracteres"})
	}
	estado, ok := estadoActivo(estado)
	if !ok {
		return repository.Consulta{}, response.Meta{}, response.Validation(
			response.FieldError{Field: "estado", Message: "Elige una opción de la lista"})
	}
	return repository.Consulta{Q: q, Orden: c.Query("sort"), Estado: estado, Offset: offset, Limite: size},
		response.Meta{Page: page, PageSize: size}, nil
}

// estadoActivo valida ?estado de los catálogos con baja lógica: activos
// (por omisión), inactivos o todos.
func estadoActivo(v string) (string, bool) {
	switch v {
	case "":
		return repository.EstadoActivos, true
	case repository.EstadoActivos, repository.EstadoInactivos, repository.EstadoTodos:
		return v, true
	}
	return "", false
}

// reactivar atiende POST /{recurso}/{id}/reactivar: 200 con el registro como
// en el GET por id; 404 si no existe y 409 si ya está activo o si su nombre
// (o correo) ya lo usa otro activo.
func reactivar[T any](c fiber.Ctx, fn func(context.Context, model.ID) (*T, error)) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	x, err := fn(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, x)
}

// idParam lee el {id} de la ruta. Un id mal formado es un recurso que no existe.
func idParam(c fiber.Ctx) (model.ID, error) {
	id, err := model.ParseID(c.Params("id"))
	if err != nil {
		return model.ID{}, response.NotFound("El registro no existe o ya fue dado de baja")
	}
	return id, nil
}

// Cómo se nombra cada campo único en el mensaje de duplicado.
var nombreCampoUnico = map[string]string{
	"nombre":       "este nombre",
	"clave":        "esta clave",
	"numero":       "este número",
	"codigoBarras": "este código de barras",
	"numSerie":     "este número de serie",
	"correo":       "este correo",
}

// errorCatalogo traduce los errores del repositorio al formato de la API.
func errorCatalogo(err error) error {
	var dup repository.ErrDuplicado
	var ref repository.ErrReferencia
	var regla service.ErrCampo
	var reservada service.ErrReservada
	var saldo repository.ErrSaldo
	switch {
	case errors.Is(err, repository.ErrNoEncontrado):
		return response.NotFound("El registro no existe o ya fue dado de baja")
	case errors.Is(err, repository.ErrYaActivo):
		return response.New(fiber.StatusConflict, response.CodeYaActivo, "El registro ya está activo")
	case errors.Is(err, repository.ErrOrdenInvalido):
		return response.Validation(response.FieldError{Field: "sort", Message: "No se puede ordenar por ese campo"})
	case errors.Is(err, repository.ErrConcurrencia):
		return response.Conflict("Otra persona está usando este equipo o insumo en este momento, intenta de nuevo")
	case errors.As(err, &reservada):
		return response.Conflict(reservada.Mensaje)
	case errors.As(err, &saldo):
		msg := mensajeSaldo(saldo)
		e := response.New(fiber.StatusConflict, response.CodeStockInsuficiente, msg)
		e.Details = []response.FieldError{{Field: "cantidad", Message: msg}}
		return e
	case errors.As(err, &regla):
		return response.Validation(response.FieldError{Field: regla.Campo, Message: regla.Mensaje})
	case errors.As(err, &ref):
		return response.Validation(response.FieldError{Field: ref.Campo, Message: "Elige una opción del catálogo"})
	case errors.As(err, &dup):
		texto, ok := nombreCampoUnico[dup.Campo]
		if !ok {
			texto = "ese valor"
		}
		e := response.Conflict("Ya existe un registro con esos datos")
		e.Details = []response.FieldError{{Field: dup.Campo, Message: "Ya existe un registro con " + texto}}
		return e
	}
	return err
}

// mensajeSaldo dice lo que hay y lo apartado cuando un movimiento no alcanza.
func mensajeSaldo(e repository.ErrSaldo) string {
	msg := fmt.Sprintf("No alcanza el stock de %s: hay %d", e.Descripcion, e.Stock)
	if e.Apartado > 0 {
		msg += fmt.Sprintf(" y %d están apartadas en cirugías programadas", e.Apartado)
	}
	if e.Cantidad < 0 {
		msg += fmt.Sprintf("; se quieren restar %d", -e.Cantidad)
	}
	return msg
}
