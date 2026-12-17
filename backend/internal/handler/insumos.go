package handler

import (
	"errors"
	"net/url"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type InsumosHandler struct{ Svc *service.Insumos }

// stockActual solo cuenta en el alta (obligatorio ahí); en la edición se
// ignora: el stock cambia con entradas, ajustes y el flujo de la cirugía.
type insumoReq struct {
	Descripcion    string    `json:"descripcion" validate:"required,max=200,textogeneral"`
	Unidad         string    `json:"unidad" validate:"required,oneof=PIEZA CAJA PAQUETE"`
	Precio         *float64  `json:"precio" validate:"required,gte=0,lte=9999999999,dosdecimales"`
	CodigoBarras   string    `json:"codigoBarras" validate:"omitempty,max=64,codigo"`
	StockActual    *int      `json:"stockActual" validate:"omitempty,gte=0,lte=1000000"`
	StockMinimo    *int      `json:"stockMinimo" validate:"required,gte=0,lte=1000000"`
	TipoMaterialID *model.ID `json:"tipoMaterialId"`
	Notas          string    `json:"notas" validate:"omitempty,max=500,textogeneral"`
	ProveedorID    *model.ID `json:"proveedorId"`
}

func (r insumoReq) datos() service.DatosInsumo {
	d := service.DatosInsumo{Descripcion: r.Descripcion, Unidad: r.Unidad, Precio: *r.Precio,
		CodigoBarras: r.CodigoBarras, StockMinimo: *r.StockMinimo,
		TipoMaterialID: r.TipoMaterialID, Notas: r.Notas, ProveedorID: r.ProveedorID}
	if r.StockActual != nil {
		d.StockActual = *r.StockActual
	}
	return d
}

type entradaReq struct {
	Cantidad *int   `json:"cantidad" validate:"required,gte=1,lte=1000000"`
	Nota     string `json:"nota" validate:"omitempty,max=200,textogeneral"`
	Metodo   string `json:"metodo" validate:"omitempty,oneof=MANUAL ESCANEO"`
}

type ajusteReq struct {
	Cantidad *int   `json:"cantidad" validate:"required,ne=0,gte=-1000000,lte=1000000"`
	Motivo   string `json:"motivo" validate:"required,max=200,textogeneral"`
}

// Listar: GET /api/v1/insumos?page=&pageSize=&q=&sort=&estado=&stock=&tipoMaterialId=
func (h InsumosHandler) Listar(c fiber.Ctx) error {
	// ?estado de insumos ya era el del stock (SIN, BAJO, OK) y se respeta; el
	// de activos/inactivos/todos usa otros valores. ?stock permite combinarlos.
	estado := c.Query("estado")
	fl := filtros{c: c}
	stock := fl.lista("stock", model.StockSin, model.StockBajo, model.StockOK)
	if estado == model.StockSin || estado == model.StockBajo || estado == model.StockOK {
		if stock == "" {
			stock = estado
		}
		estado = ""
	}
	q, meta, err := consultaEstado(c, estado)
	if err != nil {
		return err
	}
	f := repository.FiltroInsumos{
		Estado:         stock,
		TipoMaterialID: fl.id("tipoMaterialId"),
	}
	if err := fl.err(); err != nil {
		return err
	}
	items, total, err := h.Svc.Listar(c.Context(), q, f)
	if err != nil {
		return errorCatalogo(err)
	}
	meta.Total = total
	return response.List(c, items, meta)
}

// Obtener: GET /api/v1/insumos/{id}
func (h InsumosHandler) Obtener(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	p, err := h.Svc.Obtener(c.Context(), id)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, p)
}

// PorCodigo: GET /api/v1/insumos/por-codigo/{codigo} (código de barras o clave, activos).
func (h InsumosHandler) PorCodigo(c fiber.Ctx) error {
	crudo, err := url.PathUnescape(c.Params("codigo"))
	if err != nil {
		return response.NotFound("No hay un insumo con ese código")
	}
	codigo := service.NormalizarCodigo(crudo)
	if codigo == "" || len(codigo) > 64 {
		return response.NotFound("No hay un insumo con ese código")
	}
	p, err := h.Svc.PorCodigo(c.Context(), codigo)
	if errors.Is(err, repository.ErrNoEncontrado) {
		return response.NotFound("No hay un insumo con ese código")
	}
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, p)
}

// Crear: POST /api/v1/insumos (el stock inicial entra como "Carga inicial").
func (h InsumosHandler) Crear(c fiber.Ctx) error {
	var req insumoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	if req.StockActual == nil {
		return response.Validation(response.FieldError{Field: "stockActual", Message: "Este campo es obligatorio"})
	}
	p, err := h.Svc.Crear(c.Context(), req.datos(), middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, p)
}

// Actualizar: PUT /api/v1/insumos/{id} (stockActual se ignora).
func (h InsumosHandler) Actualizar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req insumoReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Actualizar(c.Context(), id, req.datos())
	if err != nil {
		return errorCatalogo(err)
	}
	return response.OK(c, p)
}

// Baja: DELETE /api/v1/insumos/{id} (baja lógica).
func (h InsumosHandler) Baja(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), id); err != nil {
		return errorCatalogo(err)
	}
	return response.NoContent(c)
}

// Entrada: POST /api/v1/insumos/{id}/entradas {cantidad, nota?, metodo?} → el insumo.
func (h InsumosHandler) Entrada(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req entradaReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Entrada(c.Context(), id, *req.Cantidad, req.Nota, req.Metodo, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, p)
}

// Ajuste: POST /api/v1/insumos/{id}/ajustes {cantidad (con signo, ≠ 0), motivo} → el insumo.
func (h InsumosHandler) Ajuste(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req ajusteReq
	if err := bind(c, &req); err != nil {
		return err
	}
	p, err := h.Svc.Ajuste(c.Context(), id, *req.Cantidad, req.Motivo, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorCatalogo(err)
	}
	return response.Created(c, p)
}

var tiposMovimiento = []string{model.MovEntrada, model.MovSalida, model.MovRetorno, model.MovAjuste}

// movimientos lee cursor y filtros (tipo, desde, hasta en fechas de México).
func (h InsumosHandler) movimientos(c fiber.Ctx, insumo *model.ID) error {
	fl := filtros{c: c}
	f := repository.FiltroMovimientos{InsumoID: insumo, Tipo: fl.lista("tipo", tiposMovimiento...)}
	f.Limite, f.Despues = fl.cursor()
	desde, hasta := fl.rango()
	if err := fl.err(); err != nil {
		return err
	}
	if desde != nil {
		d := diaMexico(*desde)
		f.Desde = &d
	}
	if hasta != nil {
		d := diaMexico(hasta.AddDate(0, 0, 1)) // hasta incluido
		f.Hasta = &d
	}
	items, sig, err := h.Svc.Movimientos(c.Context(), f)
	if err != nil {
		return errorCatalogo(err)
	}
	return listaCursor(c, items, f.Limite, sig)
}

// Movimientos: GET /api/v1/insumos/{id}/movimientos?pageSize=&cursor=&tipo=&desde=&hasta=
func (h InsumosHandler) Movimientos(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	return h.movimientos(c, &id)
}

// UltimosMovimientos: GET /api/v1/movimientos-insumo?pageSize=&cursor=&tipo=&desde=&hasta=
func (h InsumosHandler) UltimosMovimientos(c fiber.Ctx) error { return h.movimientos(c, nil) }

// Resumen: GET /api/v1/inventario/resumen
func (h InsumosHandler) Resumen(c fiber.Ctx) error {
	r, err := h.Svc.Resumen(c.Context())
	if err != nil {
		return err
	}
	return response.OK(c, r)
}

// Reactivar: POST /api/v1/insumos/{id}/reactivar (200 con el registro).
func (h InsumosHandler) Reactivar(c fiber.Ctx) error { return reactivar(c, h.Svc.Reactivar) }
