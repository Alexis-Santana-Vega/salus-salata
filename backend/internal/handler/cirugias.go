package handler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

type CirugiasHandler struct{ Svc *service.Cirugias }

type equipoPedidoReq struct {
	EquipoID *model.ID `json:"equipoId" validate:"required"`
	Cantidad *int      `json:"cantidad" validate:"required,gte=1,lte=20"`
}

type insumoPedidoReq struct {
	InsumoID *model.ID `json:"insumoId" validate:"required"`
	Piezas   *int      `json:"piezas" validate:"required,gte=1,lte=9999"`
}

// Mismo cuerpo en alta, reprogramación y vista previa. Procedimiento,
// hospital y doctor son obligatorios salvo en la vista previa.
type cirugiaReq struct {
	ProcedimientoID  *model.ID         `json:"procedimientoId"`
	HospitalID       *model.ID         `json:"hospitalId"`
	DoctorID         *model.ID         `json:"doctorId"`
	Fecha            string            `json:"fecha" validate:"required,datetime=2006-01-02"`
	Entrega          string            `json:"entrega" validate:"required,hora"`
	Inicio           string            `json:"inicio" validate:"required,hora"`
	Fin              string            `json:"fin" validate:"required,hora"`
	Devolucion       string            `json:"devolucion" validate:"required,hora"`
	Personal         []model.ID        `json:"personal" validate:"max=30"`
	Equipos          []equipoPedidoReq `json:"equipos" validate:"max=50,dive"`
	Insumos          []insumoPedidoReq `json:"insumos" validate:"max=200,dive"`
	ConfirmarChoques bool              `json:"confirmarChoques"`
	CirugiaID        *model.ID         `json:"cirugiaId"` // solo vista previa: la que se reprograma
}

// minutosDelDia lee "HH:MM" (ya validada) como minutos desde las 00:00.
func minutosDelDia(h string) (int, bool) {
	hh, mm, ok := strings.Cut(strings.TrimSpace(h), ":")
	if !ok {
		return 0, false
	}
	a, err1 := strconv.Atoi(hh)
	b, err2 := strconv.Atoi(mm)
	if err1 != nil || err2 != nil || a < 0 || a > 23 || b < 0 || b > 59 {
		return 0, false
	}
	return a*60 + b, true
}

// leerCirugia decodifica y valida el cuerpo; junta todos los errores por campo.
func leerCirugia(c fiber.Ctx, previa bool) (service.DatosCirugia, *model.ID, error) {
	var req cirugiaReq
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return service.DatosCirugia{}, nil, response.BadRequest("El cuerpo de la petición no es un JSON válido")
	}
	detalles, err := validar(&req)
	if err != nil {
		return service.DatosCirugia{}, nil, err
	}
	falta := func(campo string) {
		detalles = append(detalles, response.FieldError{Field: campo, Message: "Este campo es obligatorio"})
	}
	if !previa {
		if req.ProcedimientoID == nil {
			falta("procedimientoId")
		}
		if req.HospitalID == nil {
			falta("hospitalId")
		}
		if req.DoctorID == nil {
			falta("doctorId")
		}
	}
	// El orden de las horas solo se revisa si las cuatro son válidas.
	var mins [4]int
	todas := true
	for i, h := range []string{req.Entrega, req.Inicio, req.Fin, req.Devolucion} {
		var ok bool
		if mins[i], ok = minutosDelDia(h); !ok {
			todas = false
		}
	}
	if todas {
		for _, e := range service.OrdenHorario(mins[0], mins[1], mins[2], mins[3]) {
			detalles = append(detalles, response.FieldError{Field: e.Campo, Message: e.Mensaje})
		}
	}
	// Nada repetido en las listas.
	vistos := map[model.ID]bool{}
	for i, t := range req.Personal {
		if vistos[t] {
			detalles = append(detalles, response.FieldError{Field: fmt.Sprintf("personal[%d]", i), Message: "Este técnico ya está en la lista"})
		}
		vistos[t] = true
	}
	vistos = map[model.ID]bool{}
	for i, e := range req.Equipos {
		if e.EquipoID != nil {
			if vistos[*e.EquipoID] {
				detalles = append(detalles, response.FieldError{Field: fmt.Sprintf("equipos[%d].equipoId", i), Message: "Este equipo ya está en la lista"})
			}
			vistos[*e.EquipoID] = true
		}
	}
	vistos = map[model.ID]bool{}
	for i, x := range req.Insumos {
		if x.InsumoID != nil {
			if vistos[*x.InsumoID] {
				detalles = append(detalles, response.FieldError{Field: fmt.Sprintf("insumos[%d].insumoId", i), Message: "Este insumo ya está en la lista"})
			}
			vistos[*x.InsumoID] = true
		}
	}
	if len(detalles) > 0 {
		return service.DatosCirugia{}, nil, response.Validation(detalles...)
	}

	fecha, _ := time.Parse("2006-01-02", req.Fecha) // ya validada
	d := service.DatosCirugia{ProcedimientoID: req.ProcedimientoID, HospitalID: req.HospitalID, DoctorID: req.DoctorID,
		Fecha: fecha, Entrega: mins[0], Inicio: mins[1], Fin: mins[2], Devolucion: mins[3],
		Personal: req.Personal, ConfirmarChoques: req.ConfirmarChoques}
	if d.Personal == nil {
		d.Personal = []model.ID{}
	}
	for _, e := range req.Equipos {
		d.Equipos = append(d.Equipos, service.PedidoEquipo{EquipoID: *e.EquipoID, Cantidad: *e.Cantidad})
	}
	for _, x := range req.Insumos {
		d.Insumos = append(d.Insumos, service.PedidoInsumo{InsumoID: *x.InsumoID, Piezas: *x.Piezas})
	}
	return d, req.CirugiaID, nil
}

// errorCirugia traduce choques y estados; lo demás como en los catálogos.
func errorCirugia(err error) error {
	var choque service.ErrChoque
	var estado service.ErrEstado
	switch {
	case errors.As(err, &choque):
		e := response.New(fiber.StatusConflict, response.CodeChoque,
			"Hay equipo o personal ocupado en ese horario. Revisa los avisos y confirma para programar de todos modos.")
		for _, ch := range choque.Choques {
			e.Details = append(e.Details, response.FieldError{Field: ch.Field, Message: ch.Message})
		}
		return e
	case errors.As(err, &estado):
		return response.Conflict(estado.Mensaje)
	case errors.Is(err, repository.ErrNoEncontrado):
		return response.NotFound("La cirugía no existe")
	}
	return errorCatalogo(err)
}

// Previsualizar: POST /api/v1/cirugias/previsualizacion (no guarda nada).
func (h CirugiasHandler) Previsualizar(c fiber.Ctx) error {
	d, cirugia, err := leerCirugia(c, true)
	if err != nil {
		return err
	}
	p, err := h.Svc.Previsualizar(c.Context(), d, cirugia)
	if err != nil {
		return errorCirugia(err)
	}
	return response.OK(c, p)
}

// Crear: POST /api/v1/cirugias
func (h CirugiasHandler) Crear(c fiber.Ctx) error {
	d, _, err := leerCirugia(c, false)
	if err != nil {
		return err
	}
	x, err := h.Svc.Crear(c.Context(), d, middleware.Sesion(c).UsuarioID)
	if err != nil {
		return errorCirugia(err)
	}
	return response.Created(c, x)
}

// Obtener: GET /api/v1/cirugias/{id}
func (h CirugiasHandler) Obtener(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	x, err := h.Svc.Obtener(c.Context(), id)
	if err != nil {
		return errorCirugia(err)
	}
	return response.OK(c, x)
}

// Reprogramar: PUT /api/v1/cirugias/{id} (solo PROGRAMADA).
func (h CirugiasHandler) Reprogramar(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	d, _, err := leerCirugia(c, false)
	if err != nil {
		return err
	}
	x, err := h.Svc.Reprogramar(c.Context(), id, d)
	if err != nil {
		return errorCirugia(err)
	}
	return response.OK(c, x)
}

// Cancelar: POST /api/v1/cirugias/{id}/cancelacion (solo PROGRAMADA).
func (h CirugiasHandler) Cancelar(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	x, err := h.Svc.Cancelar(c.Context(), id)
	if err != nil {
		return errorCirugia(err)
	}
	return response.OK(c, x)
}

func idCirugia(c fiber.Ctx) (model.ID, error) {
	id, err := model.ParseID(c.Params("id"))
	if err != nil {
		return model.ID{}, response.NotFound("La cirugía no existe")
	}
	return id, nil
}

var estadosCirugia = map[string]bool{
	model.EstadoProgramada: true, model.EstadoEnEntrega: true, model.EstadoEnHospital: true,
	model.EstadoDevuelta: true, model.EstadoCerrada: true, model.EstadoCancelada: true,
}

// codificarCursor / decodificarCursor: cursor opaco = base64url("entrega|id").
func codificarCursor(k repository.Cursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(k.Entrega.UTC().Format(time.RFC3339Nano) + "|" + k.ID.String()))
}

func decodificarCursor(s string) (*repository.Cursor, bool) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, false
	}
	t, id, ok := strings.Cut(string(b), "|")
	if !ok {
		return nil, false
	}
	entrega, err1 := time.Parse(time.RFC3339Nano, t)
	uid, err2 := model.ParseID(id)
	if err1 != nil || err2 != nil {
		return nil, false
	}
	return &repository.Cursor{Entrega: entrega.UTC(), ID: uid}, true
}

// Listar: GET /api/v1/cirugias?pageSize=&cursor=&estado=&desde=&hasta=&hospitalId=&doctorId=&q=
// Paginación por cursor: la entrega más reciente primero.
func (h CirugiasHandler) Listar(c fiber.Ctx) error {
	f := repository.FiltroCirugias{Limite: pageSizeDefault}
	var detalles []response.FieldError
	mal := func(campo, msg string) { detalles = append(detalles, response.FieldError{Field: campo, Message: msg}) }

	if v := c.Query("pageSize"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > pageSizeMax {
			mal("pageSize", "Debe estar entre 1 y "+strconv.Itoa(pageSizeMax))
		}
		f.Limite = n
	}
	if v := c.Query("cursor"); v != "" {
		k, ok := decodificarCursor(v)
		if !ok {
			mal("cursor", "La página pedida no es válida; vuelve a cargar el listado")
		}
		f.Despues = k
	}
	if v := c.Query("estado"); v != "" {
		if !estadosCirugia[v] {
			mal("estado", "Elige una opción de la lista")
		}
		f.Estado = v
	}
	fecha := func(campo string) *time.Time {
		v := c.Query(campo)
		if v == "" {
			return nil
		}
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			mal(campo, "Escribe una fecha válida")
			return nil
		}
		return &t
	}
	f.Desde, f.Hasta = fecha("desde"), fecha("hasta")
	if f.Desde != nil && f.Hasta != nil && f.Hasta.Before(*f.Desde) {
		mal("hasta", "La fecha final no puede ser antes de la inicial")
	}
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
	f.HospitalID, f.DoctorID = id("hospitalId"), id("doctorId")
	f.Q = strings.Join(strings.Fields(c.Query("q")), " ")
	if utf8.RuneCountInString(f.Q) > maxBusqueda {
		mal("q", "Usa como máximo 100 caracteres")
	}
	if len(detalles) > 0 {
		return response.Validation(detalles...)
	}

	items, sig, err := h.Svc.Listar(c.Context(), f)
	if err != nil {
		return errorCirugia(err)
	}
	meta := response.CursorMeta{PageSize: f.Limite}
	if sig != nil {
		s := codificarCursor(*sig)
		meta.NextCursor = &s
	}
	return response.ListCursor(c, items, meta)
}
