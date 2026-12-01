package repository

import (
	"context"

	"salus/backend/internal/model"
)

// Dueno es de quién es una plantilla: un procedimiento o un kit. La columna
// sale de las constructoras de este archivo, nunca de la petición.
type Dueno struct {
	columna string
	ID      model.ID
}

func DuenoProcedimiento(id model.ID) Dueno { return Dueno{"PROCEDIMIENTO_ID", id} }
func DuenoKit(id model.ID) Dueno           { return Dueno{"KIT_ID", id} }

// FilaPlantilla es un renglón a guardar: EquipoID o InsumoID (uno de los dos).
type FilaPlantilla struct {
	EquipoID *model.ID
	InsumoID *model.ID
	Cantidad int
}

type Plantillas struct{ db DBTX }

func NewPlantillas(db DBTX) *Plantillas { return &Plantillas{db: db} }

// numElementos es la subconsulta que cuenta los renglones de la plantilla
// del registro (sin N+1 en los listados).
func numElementos(columna, tabla string) string {
	return `(SELECT COUNT(*) FROM PLANTILLA_DETALLE PD WHERE PD.` + columna + ` = ` + tabla + `.ID)`
}

// De devuelve la plantilla con clave, nombre y si cada elemento sigue activo
// (una consulta con JOIN, en el orden en que se capturó).
func (r *Plantillas) De(ctx context.Context, d Dueno) ([]model.ElementoPlantilla, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT PD.EQUIPO_ID, PD.INSUMO_ID, PD.CANTIDAD,
		       COALESCE(E.CLAVE, I.CLAVE), COALESCE(E.NOMBRE, I.DESCRIPCION), COALESCE(E.ACTIVO, I.ACTIVO)
		FROM PLANTILLA_DETALLE PD
		LEFT JOIN EQUIPO E ON E.ID = PD.EQUIPO_ID
		LEFT JOIN INSUMO I ON I.ID = PD.INSUMO_ID
		WHERE PD.`+d.columna+` = ?
		ORDER BY PD.ORDEN`, d.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.ElementoPlantilla{}
	for rows.Next() {
		var e model.ElementoPlantilla
		var eq, ins model.ID // NULL queda en cero
		if err := rows.Scan(&eq, &ins, &e.Cantidad, &e.Clave, &e.Nombre, &e.Activo); err != nil {
			return nil, err
		}
		if eq.IsZero() {
			e.Tipo, e.InsumoID = model.ElementoInsumo, &ins
		} else {
			e.Tipo, e.EquipoID = model.ElementoEquipo, &eq
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Reemplazar borra la plantilla del dueño y guarda la nueva lista, en la
// transacción de quien llama.
func (r *Plantillas) Reemplazar(ctx context.Context, d Dueno, filas []FilaPlantilla) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM PLANTILLA_DETALLE WHERE `+d.columna+` = ?`, d.ID); err != nil {
		return conflictoBloqueo(err)
	}
	for i, f := range filas {
		var eq, ins model.ID // cero = NULL
		if f.EquipoID != nil {
			eq = *f.EquipoID
		}
		if f.InsumoID != nil {
			ins = *f.InsumoID
		}
		if _, err := r.db.ExecContext(ctx, `
			INSERT INTO PLANTILLA_DETALLE (ID, `+d.columna+`, EQUIPO_ID, INSUMO_ID, CANTIDAD, ORDEN) VALUES (?, ?, ?, ?, ?, ?)`,
			model.NuevoID(), d.ID, eq, ins, f.Cantidad, i); err != nil {
			return conflictoBloqueo(err)
		}
	}
	return nil
}

// Activos dice, de los ids dados, cuáles existen en la tabla (EQUIPO o
// INSUMO, fija en el código) y si están activos. Uno que no aparece no existe.
func (r *Plantillas) Activos(ctx context.Context, tabla string, ids []model.ID) (map[model.ID]bool, error) {
	out := map[model.ID]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	in, args := marcas(ids)
	rows, err := r.db.QueryContext(ctx, `SELECT ID, ACTIVO FROM `+tabla+` WHERE ID IN (`+in+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		var activo bool
		if err := rows.Scan(&id, &activo); err != nil {
			return nil, err
		}
		out[id] = activo
	}
	return out, rows.Err()
}
