// Package router declara todas las rutas de la API en un solo lugar.
package router

import (
	"database/sql"

	"github.com/gofiber/fiber/v3"

	"salus/backend/internal/config"
	"salus/backend/internal/docs"
	"salus/backend/internal/handler"
	"salus/backend/internal/middleware"
	"salus/backend/internal/model"
	"salus/backend/internal/response"
	"salus/backend/internal/security"
	"salus/backend/internal/service"
)

type Deps struct {
	Config   config.Config
	DB       *sql.DB
	Version  string
	Tokens   *security.Tokens
	Auth     *service.Auth
	Usuarios *service.Usuarios

	Procedimientos *service.Procedimientos
	Kits           *service.Kits
	Tecnicos       *service.Tecnicos
	Doctores       *service.Doctores
	Direcciones    *service.Direcciones
	Hospitales     *service.Hospitales
	Insumos        *service.Insumos
	Equipos        *service.Equipos
	Cirugias       *service.Cirugias
	Disponibilidad *service.Disponibilidad
	Mantenimiento  *service.Mantenimiento
	Tableros       *service.Tableros
	Portal         *service.Portal
	Proveedores    *service.Proveedores
	Gastos         *service.Gastos
	TiposMaterial  *service.Catalogos
	Categorias     *service.Catalogos
}

func Setup(app *fiber.App, d Deps) {
	if d.Config.DocsEnabled {
		docs.Register(app)
	}

	v1 := app.Group("/api/v1")

	health := handler.HealthHandler{DB: d.DB, Version: d.Version}
	v1.Get("/health", health.Get)

	// --- Autenticación ---
	auth := handler.AuthHandler{Svc: d.Auth, CookieSegura: d.Config.IsProduction()}
	sesion := middleware.RequireAuth(d.Tokens, false)         // sesión normal
	sesionPendiente := middleware.RequireAuth(d.Tokens, true) // admite "debe cambiar contraseña"

	v1.Post("/auth/login", middleware.LoginLimiter(), auth.Login)
	v1.Post("/auth/refresh", auth.Refresh)
	v1.Post("/auth/logout", auth.Logout)
	v1.Get("/auth/me", sesionPendiente, auth.Me)
	v1.Put("/auth/contrasena", middleware.LoginLimiter(), sesionPendiente, auth.CambiarContrasena)
	// Enlace de activación (público; el token va en el cuerpo, docs/09 §25).
	v1.Post("/auth/activacion/consulta", middleware.LoginLimiter(), auth.ConsultarActivacion)
	v1.Post("/auth/activacion", middleware.LoginLimiter(), auth.Activar)

	// --- Usuarios (solo Sysadmin) ---
	usg := crud(v1, "/usuarios", []any{sesion, middleware.RequireRole(model.RolSysadmin)}, handler.UsuariosHandler{Svc: d.Usuarios})
	usg.Post("/:id/restablecimiento", handler.UsuariosHandler{Svc: d.Usuarios}.Restablecer)

	// --- Catálogos (Sysadmin y Admin) ---
	// Cada catálogo es un grupo con su propia sesión y rol: así una ruta
	// inexistente sigue respondiendo 404 y no 401.
	admin := []any{sesion, middleware.RequireRole(model.RolSysadmin, model.RolAdmin)}
	crud(v1, "/procedimientos", admin, handler.ProcedimientosHandler{Svc: d.Procedimientos})
	crud(v1, "/kits", admin, handler.KitsHandler{Svc: d.Kits})
	crud(v1, "/tecnicos", admin, handler.TecnicosHandler{Svc: d.Tecnicos})
	crud(v1, "/doctores", admin, handler.DoctoresHandler{Svc: d.Doctores})
	hos := handler.HospitalesHandler{Svc: d.Hospitales}
	hg := crud(v1, "/hospitales", admin, hos)
	hg.Get("/:id/ficha", hos.Ficha)
	hg.Get("/:id/cirugias", hos.Cirugias)
	hg.Get("/:id/foto", hos.Foto)
	hg.Put("/:id/foto", hos.SubirFoto) // multipart: única escritura sin JSON (middleware.SubidaArchivo)
	hg.Delete("/:id/foto", hos.QuitarFoto)
	ins := handler.InsumosHandler{Svc: d.Insumos}
	// Antes del crud: /por-codigo/:codigo no debe caer en /:id/... .
	v1.Group("/insumos/por-codigo", admin...).Get("/:codigo", ins.PorCodigo)
	ig := crud(v1, "/insumos", admin, ins)
	eg := crud(v1, "/equipos", admin, handler.EquiposHandler{Svc: d.Equipos})
	crud(v1, "/proveedores", admin, handler.ProveedoresHandler{Svc: d.Proveedores})
	crud(v1, "/tipos-material", admin, handler.CatalogoSimpleHandler{Svc: d.TiposMaterial})
	crud(v1, "/categorias-gasto", admin, handler.CatalogoSimpleHandler{Svc: d.Categorias})

	// --- Inventario: movimientos de insumo y resumen (Sysadmin y Admin) ---
	ig.Post("/:id/entradas", ins.Entrada)
	ig.Post("/:id/ajustes", ins.Ajuste)
	ig.Get("/:id/movimientos", ins.Movimientos)
	v1.Group("/movimientos-insumo", admin...).Get("", ins.UltimosMovimientos)
	v1.Group("/inventario", admin...).Get("/resumen", ins.Resumen)

	// --- Gastos por cirugía (Sysadmin y Admin; /resumen antes de /:id) ---
	gas := handler.GastosHandler{Svc: d.Gastos}
	gg := v1.Group("/gastos", admin...)
	gg.Get("", gas.Listar)
	gg.Get("/resumen", gas.Resumen)
	gg.Post("", gas.Crear)
	gg.Put("/:id", gas.Actualizar)
	gg.Delete("/:id", gas.Baja)

	// --- Mantenimiento y semáforo (Sysadmin y Admin) ---
	mant := handler.MantenimientoHandler{Svc: d.Mantenimiento}
	eg.Get("/:id/ficha", mant.Ficha)
	ug := v1.Group("/unidades", admin...)
	ug.Get("/:id/usos", mant.Usos)
	ug.Get("/:id/mantenimientos", mant.Historial)
	ug.Post("/:id/mantenimientos", mant.Registrar)
	ug.Post("/:id/envio-mantenimiento", mant.EnviarMantenimiento)
	ug.Post("/:id/fuera-de-servicio", mant.FueraDeServicio)
	ug.Post("/:id/regreso-a-servicio", mant.RegresarServicio)

	// --- Cirugías (Sysadmin y Admin; sin DELETE: se cancelan) ---
	cir := handler.CirugiasHandler{Svc: d.Cirugias}
	cg := v1.Group("/cirugias", admin...)
	cg.Get("", cir.Listar)
	cg.Post("", cir.Crear)
	cg.Post("/previsualizacion", cir.Previsualizar)
	cg.Get("/:id", cir.Obtener)
	cg.Put("/:id", cir.Reprogramar)
	cg.Post("/:id/cancelacion", cir.Cancelar)
	cg.Get("/:id/historial", cir.Historial)

	// --- Entregas y devoluciones (Sysadmin y Admin) ---
	cg.Post("/:id/entrega/inicio", cir.IniciarEntrega)
	cg.Post("/:id/entrega/confirmacion", cir.ConfirmarEntrega)
	cg.Post("/:id/devolucion/inicio", cir.IniciarDevolucion)
	cg.Post("/:id/devolucion/confirmacion", cir.ConfirmarDevolucion)
	cg.Post("/:id/cierre", cir.Cerrar)
	cg.Get("/:id/revision/:etapa", cir.Revision)
	cg.Put("/:id/revision/:etapa/items/:itemId", cir.MarcarItem)
	cg.Post("/:id/revision/:etapa/escaneo", cir.Escanear)
	v1.Group("/entregas-devoluciones", admin...).Get("", cir.Dia)

	// --- Disponibilidad y tablero de unidades (Sysadmin y Admin) ---
	disp := handler.DisponibilidadHandler{Svc: d.Disponibilidad}
	dg := v1.Group("/disponibilidad", admin...)
	dg.Get("/equipos", disp.Equipos)
	dg.Get("/tecnicos", disp.Tecnicos)
	dg.Get("/unidades", disp.Unidades)

	// --- Dashboard y agenda (Sysadmin y Admin) ---
	tab := handler.TablerosHandler{Svc: d.Tableros}
	v1.Group("/dashboard", admin...).Get("", tab.Dashboard)
	v1.Group("/agenda", admin...).Get("", tab.Agenda)

	// --- Línea de tiempo y reportes (Sysadmin y Admin, docs/09 §21) ---
	eg.Get("/:id/linea-tiempo", tab.LineaTiempo)
	v1.Group("/reportes", admin...).Get("/resumen", tab.Reporte)

	// --- Portal Doctor (solo rol Doctor; sus cirugías) ---
	portal := handler.PortalHandler{Svc: d.Portal}
	mi := v1.Group("/mi", sesion, middleware.RequireRole(model.RolDoctor))
	mi.Get("/perfil", portal.Perfil)
	mi.Get("/agenda", portal.Agenda)
	mi.Get("/cirugias/:id", portal.Cirugia)
	mi.Get("/cirugias/:id/seguimiento", portal.Seguimiento)

	// --- Catálogo de direcciones (cualquier sesión) ---
	direcciones := handler.DireccionesHandler{Svc: d.Direcciones}
	v1.Get("/codigos-postales/:cp", sesion, direcciones.PorCP)

	// Cualquier otra ruta responde 404 con el formato único.
	app.Use(func(c fiber.Ctx) error {
		return response.NotFound("La ruta " + c.Method() + " " + c.Path() + " no existe")
	})
}

// Recurso es lo que implementa cada catálogo con baja lógica (y reactivación).
type recurso interface {
	Listar(fiber.Ctx) error
	Obtener(fiber.Ctx) error
	Crear(fiber.Ctx) error
	Actualizar(fiber.Ctx) error
	Baja(fiber.Ctx) error
	Reactivar(fiber.Ctx) error
}

// crud registra las seis rutas estándar de un catálogo bajo su grupo y lo
// devuelve (para rutas propias del recurso).
func crud(r fiber.Router, ruta string, mw []any, h recurso) fiber.Router {
	g := r.Group(ruta, mw...)
	g.Get("", h.Listar)
	g.Post("", h.Crear)
	g.Get("/:id", h.Obtener)
	g.Put("/:id", h.Actualizar)
	g.Delete("/:id", h.Baja)
	g.Post("/:id/reactivar", h.Reactivar)
	return g
}
