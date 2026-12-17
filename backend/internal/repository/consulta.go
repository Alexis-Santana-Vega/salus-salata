package repository

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"salus/backend/internal/model"
)

// Consulta son los parámetros comunes de todos los listados.
type Consulta struct {
	Q      string // texto a buscar (vacío = sin filtro)
	Orden  string // campo de la API, con "-" adelante si es descendente
	Estado string // ?estado de los catálogos con baja lógica (vacío = activos)
	Offset int
	Limite int
}

// Valores de ?estado en los catálogos con baja lógica (docs/09 §5).
const (
	EstadoActivos   = "activos"
	EstadoInactivos = "inactivos"
	EstadoTodos     = "todos"
)

// filtroActivo abre el WHERE del listado según ?estado sobre la columna
// ACTIVO (con su alias). Cualquier otro valor cuenta como activos: el
// handler ya lo validó.
func filtroActivo(estado, columna string) string {
	switch estado {
	case EstadoInactivos:
		return " WHERE " + columna + " = FALSE"
	case EstadoTodos:
		return " WHERE 1 = 1"
	}
	return " WHERE " + columna + " = TRUE"
}

// ErrYaActivo: se pidió reactivar un registro que no está dado de baja.
var ErrYaActivo = errors.New("ya está activo")

// reactivar vuelve a activar un registro dado de baja (la tabla sale del
// código, nunca de la petición). Toma su candado para distinguir inexistente
// (ErrNoEncontrado) de ya activo (ErrYaActivo); el choque con un único
// parcial (nombre o correo entre activos) sale como ErrDuplicado. Va dentro
// de la transacción del servicio.
func reactivar(ctx context.Context, db DBTX, tabla string, id model.ID, ahora time.Time, unicos map[string]string) error {
	var activo bool
	err := db.QueryRowContext(ctx, `SELECT ACTIVO FROM `+tabla+` WHERE ID = ? WITH LOCK`, id).Scan(&activo)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoEncontrado
	}
	if err != nil {
		return conflictoBloqueo(err)
	}
	if activo {
		return ErrYaActivo
	}
	_, err = db.ExecContext(ctx, `UPDATE `+tabla+` SET ACTIVO = TRUE, ACTUALIZADO_EN = ? WHERE ID = ?`, ahora, id)
	return conflictoBloqueo(duplicado(err, unicos))
}

// ErrOrdenInvalido: el campo pedido en ?sort no se puede ordenar.
var ErrOrdenInvalido = errors.New("orden inválido")

// orderBy traduce el campo de la API a su columna con la lista blanca del
// recurso. Siempre desempata por el id (columna id, p. ej. "D.ID" con JOIN)
// para que la paginación sea estable.
func orderBy(orden string, columnas map[string]string, defecto, id string) (string, error) {
	if orden == "" {
		orden = defecto
	}
	dir := "ASC"
	if campo, ok := strings.CutPrefix(orden, "-"); ok {
		orden, dir = campo, "DESC"
	}
	col, ok := columnas[orden]
	if !ok {
		return "", ErrOrdenInvalido
	}
	return " ORDER BY " + col + " " + dir + ", " + id, nil
}

// parametroBusqueda: el texto de ?q va con CAST. Sin él, Firebird le da al
// parámetro el largo de la columna y un texto más largo que una clave corta
// (p. ej. HOSPITAL.CLAVE, 10) fallaba con "string right truncation".
// 100 es el máximo de ?q que validan los handlers.
const parametroBusqueda = "CAST(? AS VARCHAR(100) CHARACTER SET UTF8)"

// buscar arma el filtro de ?q para agregar al WHERE: CONTAINING en cada
// columna, unidas con OR. CONTAINING no distingue mayúsculas y en columnas
// UNICODE_CI_AI tampoco acentos ("pena" encuentra "Peña"). Vacío = sin filtro.
// Las columnas salen siempre del código, nunca de la petición.
func buscar(q string, columnas ...string) (string, []any) {
	if q == "" || len(columnas) == 0 {
		return "", nil
	}
	conds := make([]string, len(columnas))
	args := make([]any, len(columnas))
	for i, c := range columnas {
		conds[i] = c + " CONTAINING " + parametroBusqueda
		args[i] = q
	}
	return " AND (" + strings.Join(conds, " OR ") + ")", args
}

// ErrDuplicado: un valor único ya existe. Campo es el nombre en la API.
type ErrDuplicado struct{ Campo string }

func (e ErrDuplicado) Error() string { return "duplicado: " + e.Campo }

// Firebird: attempt to store duplicate value … in unique index "UQ_X"
// o violation of PRIMARY or UNIQUE KEY constraint "UQ_X" (el driver a veces
// manda el nombre sin comillas).
var reIndiceUnico = regexp.MustCompile(`(?:unique index|UNIQUE KEY constraint) "?([A-Za-z0-9_$]+)"?`)

// duplicado convierte la violación de un índice único en ErrDuplicado usando
// el mapa índice → campo del recurso. Otros errores pasan igual.
func duplicado(err error, indices map[string]string) error {
	if err == nil {
		return nil
	}
	if m := reIndiceUnico.FindStringSubmatch(err.Error()); m != nil {
		if campo, ok := indices[m[1]]; ok {
			return ErrDuplicado{Campo: campo}
		}
	}
	return err
}

// unaFila confirma que un UPDATE tocó un registro; si no, no existe.
func unaFila(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNoEncontrado
	}
	return nil
}

// nulo guarda un texto opcional vacío como NULL.
func nulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ErrReferencia: el registro apunta a algo que no existe (llave foránea).
type ErrReferencia struct{ Campo string }

func (e ErrReferencia) Error() string { return "referencia inválida: " + e.Campo }

var reLlaveForanea = regexp.MustCompile(`FOREIGN KEY constraint "?([A-Za-z0-9_$]+)"?`)

// integridad traduce violaciones de índices únicos (ErrDuplicado) y de llaves
// foráneas (ErrReferencia) con los mapas restricción → campo del recurso.
func integridad(err error, unicos, foraneas map[string]string) error {
	if err == nil {
		return nil
	}
	if m := reLlaveForanea.FindStringSubmatch(err.Error()); m != nil {
		if campo, ok := foraneas[m[1]]; ok {
			return ErrReferencia{Campo: campo}
		}
	}
	return duplicado(err, unicos)
}
