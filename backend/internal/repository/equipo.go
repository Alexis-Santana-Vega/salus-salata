package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"salus/backend/internal/model"
)

type Equipos struct{ db DBTX }

func NewEquipos(db DBTX) *Equipos { return &Equipos{db: db} }

var (
	ordenEquipos   = map[string]string{"clave": "E.CLAVE", "nombre": "E.NOMBRE", "marcaModelo": "E.MARCA_MODELO", "cicloMax": "E.CICLO_MAX", "creadoEn": "E.CREADO_EN"}
	indicesEquipos = map[string]string{"PK_CLAVE_CATALOGO": "clave", "UQ_EQUIPO_CLAVE": "clave"}
)

// La tarifa vigente sale con una subconsulta en la misma consulta (sin N+1).
const selectEquipo = `
SELECT E.ID, E.CLAVE, E.NOMBRE, E.MARCA_MODELO, E.CICLO_MAX, E.REQUIERE_PURGA, E.PURGA_CADA, E.NOTAS,
       (SELECT FIRST 1 T.COSTO_HORA FROM TARIFA_EQUIPO T
         WHERE T.EQUIPO_ID = E.ID AND T.VIGENTE_DESDE <= ? ORDER BY T.VIGENTE_DESDE DESC),
       (SELECT COUNT(*) FROM EQUIPO_UNIDAD U WHERE U.EQUIPO_ID = E.ID AND U.ACTIVO = TRUE),
       E.ACTIVO, E.CREADO_EN, E.ACTUALIZADO_EN, E.PROVEEDOR_ID,
       (SELECT P.NOMBRE FROM PROVEEDOR P WHERE P.ID = E.PROVEEDOR_ID)
FROM EQUIPO E`

func scanEquipo(s interface{ Scan(...any) error }) (*model.Equipo, error) {
	var e model.Equipo
	var purga sql.NullInt64
	var costo, notas sql.NullString
	var proveedorID model.ID
	var proveedor sql.NullString
	err := s.Scan(&e.ID, &e.Clave, &e.Nombre, &e.MarcaModelo, &e.CicloMax, &e.RequierePurga, &purga, &notas, &costo, &e.NumUnidades, &e.Activo, &e.CreadoEn, &e.ActualizadoEn, &proveedorID, &proveedor)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	if purga.Valid {
		p := int(purga.Int64)
		e.PurgaCada = &p
	}
	e.CostoHora, _ = strconv.ParseFloat(costo.String, 64)
	if notas.Valid {
		n := notas.String
		e.Notas = &n
	}
	if !proveedorID.IsZero() {
		e.Proveedor = &model.ProveedorRef{ID: proveedorID, Nombre: proveedor.String}
	}
	e.Tarifas = []model.Tarifa{}
	e.Unidades = []model.Unidad{}
	return &e, nil
}

// Listar devuelve una página de equipos según ?estado con su costo vigente hoy.
func (r *Equipos) Listar(ctx context.Context, q Consulta, hoy time.Time) ([]model.Equipo, int, error) {
	orden, err := orderBy(q.Orden, ordenEquipos, "clave", "E.ID")
	if err != nil {
		return nil, 0, err
	}
	where, args := filtroActivo(q.Estado, "E.ACTIVO"), []any{}
	filtro, valores := buscar(q.Q, "E.CLAVE", "E.NOMBRE", "E.MARCA_MODELO")
	where += filtro
	args = append(args, valores...)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM EQUIPO E`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	params := append(append([]any{hoy}, args...), q.Offset, q.Limite)
	rows, err := r.db.QueryContext(ctx, selectEquipo+where+orden+` OFFSET ? ROWS FETCH NEXT ? ROWS ONLY`, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]model.Equipo, 0, q.Limite)
	for rows.Next() {
		e, err := scanEquipo(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *e)
	}
	return out, total, rows.Err()
}

// PorID devuelve el equipo (aunque esté dado de baja) con su historial de
// tarifas y sus unidades activas.
func (r *Equipos) PorID(ctx context.Context, id model.ID, hoy time.Time) (*model.Equipo, error) {
	e, err := scanEquipo(r.db.QueryRowContext(ctx, selectEquipo+` WHERE E.ID = ?`, hoy, id))
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT COSTO_HORA, VIGENTE_DESDE FROM TARIFA_EQUIPO WHERE EQUIPO_ID = ? ORDER BY VIGENTE_DESDE DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var costo string
		var desde time.Time
		if err := rows.Scan(&costo, &desde); err != nil {
			return nil, err
		}
		c, _ := strconv.ParseFloat(costo, 64)
		e.Tarifas = append(e.Tarifas, model.Tarifa{CostoHora: c, VigenteDesde: desde.Format("2006-01-02")})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	e.Unidades, err = r.Unidades(ctx, id)
	return e, err
}

// Unidades devuelve las unidades activas del equipo, ordenadas por clave.
// Usos = usos previos + cirugías CERRADAS donde estuvo (subconsulta por fila).
func (r *Equipos) Unidades(ctx context.Context, equipo model.ID) ([]model.Unidad, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT U.ID, U.CLAVE, U.NUM_SERIE, U.FECHA_ALTA, U.USOS_PREVIOS,
		       U.USOS_PREVIOS + (SELECT COUNT(DISTINCT CE.CIRUGIA_ID) FROM CIRUGIA_EQUIPO CE JOIN CIRUGIA C ON C.ID = CE.CIRUGIA_ID
		                         WHERE CE.UNIDAD_ID = U.ID AND C.ESTADO = 'CERRADA')
		FROM EQUIPO_UNIDAD U
		WHERE U.EQUIPO_ID = ? AND U.ACTIVO = TRUE ORDER BY U.CLAVE`, equipo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Unidad{}
	for rows.Next() {
		var u model.Unidad
		var serie sql.NullString
		var alta time.Time
		if err := rows.Scan(&u.ID, &u.Clave, &serie, &alta, &u.UsosPrevios, &u.Usos); err != nil {
			return nil, err
		}
		u.NumSerie, u.FechaAlta = serie.String, alta.Format("2006-01-02")
		out = append(out, u)
	}
	return out, rows.Err()
}

var indicesUnidades = map[string]string{"UX_EQUIPO_UNIDAD_SERIE": "numSerie", "UQ_EQUIPO_UNIDAD_CLAVE": "clave"}

func serieSQL(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// CrearUnidad da de alta una unidad (la clave ya viene generada).
func (r *Equipos) CrearUnidad(ctx context.Context, equipo model.ID, u model.Unidad, alta, ahora time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO EQUIPO_UNIDAD (ID, EQUIPO_ID, CLAVE, NUM_SERIE, FECHA_ALTA, USOS_PREVIOS, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, equipo, u.Clave, serieSQL(u.NumSerie), alta, u.UsosPrevios, ahora, ahora)
	return integridad(err, indicesUnidades, nil)
}

// ActualizarUnidad cambia serie, fecha de alta y usos previos (la clave no cambia).
func (r *Equipos) ActualizarUnidad(ctx context.Context, equipo model.ID, u model.Unidad, alta, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE EQUIPO_UNIDAD SET NUM_SERIE = ?, FECHA_ALTA = ?, USOS_PREVIOS = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND EQUIPO_ID = ? AND ACTIVO = TRUE`,
		serieSQL(u.NumSerie), alta, u.UsosPrevios, ahora, u.ID, equipo)
	if err != nil {
		return integridad(err, indicesUnidades, nil)
	}
	return unaFila(res)
}

// BajaUnidades da de baja lógica las unidades indicadas del equipo (todas si ids es nil).
func (r *Equipos) BajaUnidades(ctx context.Context, equipo model.ID, ids []model.ID, ahora time.Time) error {
	if ids == nil {
		_, err := r.db.ExecContext(ctx, `
			UPDATE EQUIPO_UNIDAD SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE EQUIPO_ID = ? AND ACTIVO = TRUE`, ahora, equipo)
		return err
	}
	for _, id := range ids {
		if _, err := r.db.ExecContext(ctx, `
			UPDATE EQUIPO_UNIDAD SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND EQUIPO_ID = ?`, ahora, id, equipo); err != nil {
			return err
		}
	}
	return nil
}

// ReservarClave registra la clave del equipo en CLAVE_CATALOGO.
func (r *Equipos) ReservarClave(ctx context.Context, clave string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO CLAVE_CATALOGO (CLAVE, TIPO) VALUES (?, 'EQUIPO')`, clave)
	return integridad(err, indicesEquipos, nil)
}

func purgaSQL(e model.Equipo) any {
	if !e.RequierePurga || e.PurgaCada == nil {
		return nil
	}
	return *e.PurgaCada
}

func (r *Equipos) Crear(ctx context.Context, e model.Equipo) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO EQUIPO (ID, CLAVE, NOMBRE, MARCA_MODELO, CICLO_MAX, REQUIERE_PURGA, PURGA_CADA, NOTAS, PROVEEDOR_ID, CREADO_EN, ACTUALIZADO_EN)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.Clave, e.Nombre, e.MarcaModelo, e.CicloMax, e.RequierePurga, purgaSQL(e), nulable(e.Notas), refSQL(e.Proveedor), e.CreadoEn, e.ActualizadoEn)
	return integridad(err, indicesEquipos, nil)
}

// Actualizar cambia los datos del modelo (la clave no cambia).
func (r *Equipos) Actualizar(ctx context.Context, e model.Equipo) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE EQUIPO SET NOMBRE = ?, MARCA_MODELO = ?, CICLO_MAX = ?, REQUIERE_PURGA = ?, PURGA_CADA = ?, NOTAS = ?, PROVEEDOR_ID = ?, ACTUALIZADO_EN = ?
		WHERE ID = ? AND ACTIVO = TRUE`,
		e.Nombre, e.MarcaModelo, e.CicloMax, e.RequierePurga, purgaSQL(e), nulable(e.Notas), refSQL(e.Proveedor), e.ActualizadoEn, e.ID)
	if err != nil {
		return err
	}
	return unaFila(res)
}

// FijarTarifa deja el costo vigente desde el día dado: si ya hay tarifa de
// ese día la corrige; si no, agrega una nueva (las anteriores no se tocan).
func (r *Equipos) FijarTarifa(ctx context.Context, equipo model.ID, costo float64, desde time.Time, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE TARIFA_EQUIPO SET COSTO_HORA = ? WHERE EQUIPO_ID = ? AND VIGENTE_DESDE = ?`, precioSQL(costo), equipo, desde)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO TARIFA_EQUIPO (ID, EQUIPO_ID, COSTO_HORA, VIGENTE_DESDE, CREADO_EN) VALUES (?, ?, ?, ?, ?)`,
		model.NuevoID(), equipo, precioSQL(costo), desde, ahora)
	return err
}

func (r *Equipos) Baja(ctx context.Context, id model.ID, ahora time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE EQUIPO SET ACTIVO = FALSE, ACTUALIZADO_EN = ? WHERE ID = ? AND ACTIVO = TRUE`, ahora, id)
	if err != nil {
		return err
	}
	return unaFila(res)
}

// Reactivar activa solo el modelo: sus unidades siguen dadas de baja (se
// agregan de nuevo en la edición). La clave es única para siempre.
func (r *Equipos) Reactivar(ctx context.Context, id model.ID, ahora time.Time) error {
	return reactivar(ctx, r.db, "EQUIPO", id, ahora, nil)
}
