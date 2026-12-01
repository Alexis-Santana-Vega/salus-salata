package handler

import (
	"errors"
	"math"
	"time"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// Gastos por cirugía (Fase 7). Sysadmin y Admin.

type GastosHandler struct{ Svc *service.Gastos }

// cirugiaId solo cuenta en el alta (obligatorio ahí); al editar se ignora.
type gastoReq struct {
	CirugiaID   *model.ID `json:"cirugiaId"`
	Concepto    string    `json:"concepto" validate:"required,max=200,textogeneral"`
	CategoriaID *model.ID `json:"categoriaId" validate:"required"`
	Monto       *float64  `json:"monto" validate:"required,gt=0,lte=9999999999,dosdecimales"`
	Fecha       string    `json:"fecha" validate:"required,datetime=2006-01-02"`
	Cobrable    bool      `json:"cobrable"`
}

func (r gastoReq) datos() service.DatosGasto {
	fecha, _ := time.Parse("2006-01-02", r.Fecha) // ya validada
	d := service.DatosGasto{Concepto: r.Concepto, CategoriaID: *r.CategoriaID, Monto: int64(math.Round(*r.Monto * 100)),
		Fecha: fecha, Cobrable: r.Cobrable}
	if r.CirugiaID != nil {
		d.CirugiaID = *r.CirugiaID
	}
	return d
}

// errorGasto: cirugía cerrada o cancelada → 409 GASTOS_CERRADOS.
func errorGasto(err error) error {
	var cerrados service.ErrGastosCerrados
	switch {
	case errors.As(err, &cerrados):
		return response.New(fiber.StatusConflict, response.CodeGastosCerrados, cerrados.Error())
	case errors.Is(err, repository.ErrNoEncontrado):
		return response.NotFound("El gasto no existe o ya fue borrado")
	}
	return errorCatalogo(err)
}

func idGasto(c fiber.Ctx) (model.ID, error) {
	id, err := model.ParseID(c.Params("id"))
	if err != nil {
		return model.ID{}, response.NotFound("El gasto no existe o ya fue borrado")
	}
	return id, nil
}

// Listar: GET /api/v1/gastos?pageSize=&cursor=&q=&desde=&hasta=&categoriaId=&cobrable=&cirugiaId=
// q busca en el folio o el concepto; la fecha del gasto más reciente primero.
func (h GastosHandler) Listar(c fiber.Ctx) error {
	fl := filtros{c: c}
	f := repository.FiltroGastos{Q: fl.texto(), CategoriaID: fl.id("categoriaId"),
		Cobrable: fl.booleano("cobrable"), CirugiaID: fl.id("cirugiaId")}
	f.Limite, f.Despues = fl.cursor()
	f.Desde, f.Hasta = fl.rango()
	if err := fl.err(); err != nil {
		return err
	}
	items, sig, err := h.Svc.Listar(c.Context(), f)
	if err != nil {
		return errorGasto(err)
	}
	return listaCursor(c, items, f.Limite, sig)
}

// Resumen: GET /api/v1/gastos/resumen?desde=&hasta= (fechas del gasto; sin
// ellas, el mes en curso).
func (h GastosHandler) Resumen(c fiber.Ctx) error {
	fl := filtros{c: c}
	desde, hasta := fl.rango()
	if err := fl.err(); err != nil {
		return err
	}
	hoy := model.Hoy()
	if desde == nil {
		d := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC)
		if hasta != nil && hasta.Before(d) {
			d = time.Date(hasta.Year(), hasta.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
		desde = &d
	}
	if hasta == nil {
		fin := desde.AddDate(0, 1, -desde.Day()) // fin del mes de "desde"
		hasta = &fin
	}
	r, err := h.Svc.Resumen(c.Context(), *desde, *hasta)
	if err != nil {
		return errorGasto(err)
	}
	return response.OK(c, r)
}

// Crear: POST /api/v1/gastos {cirugiaId, concepto, categoriaId, monto, fecha, cobrable}
func (h GastosHandler) Crear(c fiber.Ctx) error {
	var req gastoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	if req.CirugiaID == nil {
		return response.Validation(response.FieldError{Field: "cirugiaId", Message: "Este campo es obligatorio"})
	}
	g, err := h.Svc.Crear(c.Context(), req.datos(), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorGasto(err)
	}
	return response.Created(c, g)
}

// Actualizar: PUT /api/v1/gastos/{id}
func (h GastosHandler) Actualizar(c fiber.Ctx) error {
	id, err := idGasto(c)
	if err != nil {
		return err
	}
	var req gastoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	g, err := h.Svc.Actualizar(c.Context(), id, req.datos(), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorGasto(err)
	}
	return response.OK(c, g)
}

// Baja: DELETE /api/v1/gastos/{id} (baja lógica).
func (h GastosHandler) Baja(c fiber.Ctx) error {
	id, err := idGasto(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), id, middleware.Sesion(c).UsuarioID); err != nil {
		return errorGasto(err)
	}
	return response.NoContent(c)
}
