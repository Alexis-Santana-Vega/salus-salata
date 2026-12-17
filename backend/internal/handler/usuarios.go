package handler

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/repository"
	"salus/backend/internal/response"
	"salus/backend/internal/service"
)

// UsuariosHandler: administración de usuarios (solo Sysadmin, docs/09 §14).
type UsuariosHandler struct{ Svc *service.Usuarios }

type usuarioAltaReq struct {
	Usuario  string    `json:"usuario" validate:"required,min=3,max=50,usuario"`
	Nombre   string    `json:"nombre" validate:"required,max=120,nombre"`
	Correo   string    `json:"correo" validate:"required,max=254,email"`
	Rol      string    `json:"rol" validate:"required,oneof=SYSADMIN ADMIN DOCTOR"`
	DoctorID *model.ID `json:"doctorId"`
}

// En la edición el usuario no cambia (si llega, se ignora).
type usuarioEdicionReq struct {
	Nombre   string    `json:"nombre" validate:"required,max=120,nombre"`
	Correo   string    `json:"correo" validate:"required,max=254,email"`
	Rol      string    `json:"rol" validate:"required,oneof=SYSADMIN ADMIN DOCTOR"`
	DoctorID *model.ID `json:"doctorId"`
}

// activacionResp: el token del enlace sale una sola vez (docs/09 §25). El
// front arma la liga /activar#<token>.
type activacionResp struct {
	Token    string    `json:"token"`
	ExpiraEn time.Time `json:"expiraEn"`
}

func nuevaActivacionResp(e *service.EnlaceActivacion) activacionResp {
	return activacionResp{Token: e.Token, ExpiraEn: e.ExpiraEn}
}

type altaResp struct {
	Usuario    *model.Usuario `json:"usuario"`
	Activacion activacionResp `json:"activacion"`
}

type restablecimientoResp struct {
	Activacion activacionResp `json:"activacion"`
}

// Mensajes de los únicos de usuarios.
var mensajeUnicoUsuario = map[string]string{
	"usuario":  "Ya existe un usuario con ese nombre de acceso",
	"correo":   "Ya existe un usuario con este correo",
	"doctorId": "Este doctor ya tiene un usuario de acceso",
}

// errorUsuario traduce los errores propios de usuarios y deja el resto al
// traductor común de catálogos.
func errorUsuario(err error) error {
	var dup repository.ErrDuplicado
	var conflicto service.ErrConflicto
	switch {
	case errors.As(err, &conflicto):
		return response.Conflict(conflicto.Mensaje)
	case errors.Is(err, repository.ErrConcurrencia):
		return response.Conflict("Otra persona está cambiando los usuarios en este momento, intenta de nuevo")
	case errors.As(err, &dup):
		if msg, ok := mensajeUnicoUsuario[dup.Campo]; ok {
			e := response.Conflict("Ya existe un registro con esos datos")
			e.Details = []response.FieldError{{Field: dup.Campo, Message: msg}}
			return e
		}
	}
	return errorCatalogo(err)
}

// sinCache: el enlace de activación no se guarda en ninguna caché.
func sinCache(c fiber.Ctx) { c.Set(fiber.HeaderCacheControl, "no-store") }

// Listar: GET /api/v1/usuarios?page=&pageSize=&q=&sort=&estado= (activos por omisión).
func (h UsuariosHandler) Listar(c fiber.Ctx) error {
	q, meta, err := consulta(c)
	if err != nil {
		return err
	}
	items, total, err := h.Svc.Listar(c.Context(), q)
	if err != nil {
		return errorUsuario(err)
	}
	meta.Total = total
	return response.List(c, items, meta)
}

// Obtener: GET /api/v1/usuarios/{id}
func (h UsuariosHandler) Obtener(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	u, err := h.Svc.Obtener(c.Context(), id)
	if err != nil {
		return errorUsuario(err)
	}
	return response.OK(c, u)
}

// Crear: POST /api/v1/usuarios → 201 con el enlace de activación.
func (h UsuariosHandler) Crear(c fiber.Ctx) error {
	var req usuarioAltaReq
	if err := bind(c, &req); err != nil {
		return err
	}
	u, enlace, err := h.Svc.Crear(c.Context(), middleware.Sesion(c).UsuarioID, service.DatosUsuario{
		Usuario: req.Usuario, Nombre: req.Nombre, Correo: req.Correo, Rol: req.Rol, DoctorID: req.DoctorID}, origen(c))
	if err != nil {
		return errorUsuario(err)
	}
	sinCache(c)
	return response.Created(c, altaResp{Usuario: u, Activacion: nuevaActivacionResp(enlace)})
}

// Actualizar: PUT /api/v1/usuarios/{id}
func (h UsuariosHandler) Actualizar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var req usuarioEdicionReq
	if err := bind(c, &req); err != nil {
		return err
	}
	u, err := h.Svc.Actualizar(c.Context(), middleware.Sesion(c).UsuarioID, id, service.DatosUsuario{
		Nombre: req.Nombre, Correo: req.Correo, Rol: req.Rol, DoctorID: req.DoctorID})
	if err != nil {
		return errorUsuario(err)
	}
	return response.OK(c, u)
}

// Restablecer: POST /api/v1/usuarios/{id}/restablecimiento → enlace nuevo;
// anula la contraseña y cierra todas sus sesiones.
func (h UsuariosHandler) Restablecer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	enlace, err := h.Svc.Restablecer(c.Context(), middleware.Sesion(c).UsuarioID, id, origen(c))
	if err != nil {
		return errorUsuario(err)
	}
	sinCache(c)
	return response.OK(c, restablecimientoResp{Activacion: nuevaActivacionResp(enlace)})
}

// Baja: DELETE /api/v1/usuarios/{id} (baja lógica, cierra sus sesiones).
func (h UsuariosHandler) Baja(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.Svc.Baja(c.Context(), middleware.Sesion(c).UsuarioID, id, origen(c)); err != nil {
		return errorUsuario(err)
	}
	return response.NoContent(c)
}

// Reactivar: POST /api/v1/usuarios/{id}/reactivar (200 con el usuario). Sus
// sesiones siguen cerradas y la contraseña no cambia.
func (h UsuariosHandler) Reactivar(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	u, err := h.Svc.Reactivar(c.Context(), middleware.Sesion(c).UsuarioID, id, origen(c))
	if err != nil {
		return errorUsuario(err)
	}
	return response.OK(c, u)
}
