package service

import (
	"context"
	"database/sql"
	"fmt"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Topes de una plantilla (procedimiento o kit). La cantidad de equipo es la
// misma que admite una cirugía por modelo; la de insumo, las piezas.
const (
	MaxElementosPlantilla = 100
	maxCantidadEquipo     = 20
	maxCantidadInsumo     = 9999
)

// DatosElemento es un renglón capturado: equipo (modelo) o insumo, con cantidad.
type DatosElemento struct {
	EquipoID *model.ID
	InsumoID *model.ID
	Cantidad int
}

// validarElementos revisa lo que no depende de la base: uno de los dos
// (equipo o insumo), cantidad en rango y sin repetir. campo es el nombre de
// la lista en la API ("plantilla" o "elementos"); el error va en su renglón.
func validarElementos(campo string, els []DatosElemento) error {
	vistos := map[model.ID]bool{}
	for i, e := range els {
		en := func(sub string) string { return fmt.Sprintf("%s[%d].%s", campo, i, sub) }
		switch {
		case (e.EquipoID == nil) == (e.InsumoID == nil):
			return ErrCampo{en("equipoId"), "Elija un equipo o un insumo"}
		case e.EquipoID != nil && e.Cantidad > maxCantidadEquipo:
			return ErrCampo{en("cantidad"), fmt.Sprintf("Debe ser menor o igual a %d", maxCantidadEquipo)}
		case e.InsumoID != nil && e.Cantidad > maxCantidadInsumo:
			return ErrCampo{en("cantidad"), fmt.Sprintf("Debe ser menor o igual a %d", maxCantidadInsumo)}
		case e.Cantidad < 1:
			return ErrCampo{en("cantidad"), "Debe ser mayor o igual a 1"}
		}
		id, sub := e.InsumoID, "insumoId"
		if e.EquipoID != nil {
			id, sub = e.EquipoID, "equipoId"
		}
		if vistos[*id] {
			return ErrCampo{en(sub), "Este elemento ya está en la lista"}
		}
		vistos[*id] = true
	}
	return nil
}

// guardarPlantilla valida y reemplaza la plantilla del dueño dentro de la
// transacción de su alta o edición. Cada equipo o insumo debe existir y
// estar activo; uno ya dado de baja que ya estaba en la plantilla se puede
// conservar (como el proveedor dado de baja, docs/09 §16).
func guardarPlantilla(ctx context.Context, tx *sql.Tx, d repository.Dueno, campo string, els []DatosElemento) error {
	if err := validarElementos(campo, els); err != nil {
		return err
	}
	repo := repository.NewPlantillas(tx)
	actual, err := repo.De(ctx, d)
	if err != nil {
		return err
	}
	yaEstaba := map[model.ID]bool{}
	for _, e := range actual {
		if e.EquipoID != nil {
			yaEstaba[*e.EquipoID] = true
		} else {
			yaEstaba[*e.InsumoID] = true
		}
	}
	var eqIDs, insIDs []model.ID
	for _, e := range els {
		if e.EquipoID != nil {
			eqIDs = append(eqIDs, *e.EquipoID)
		} else {
			insIDs = append(insIDs, *e.InsumoID)
		}
	}
	equipos, err := repo.Activos(ctx, "EQUIPO", eqIDs)
	if err != nil {
		return err
	}
	insumos, err := repo.Activos(ctx, "INSUMO", insIDs)
	if err != nil {
		return err
	}
	filas := make([]repository.FilaPlantilla, len(els))
	for i, e := range els {
		id, sub, activos, msg := e.InsumoID, "insumoId", insumos, "Elija un insumo del catálogo"
		if e.EquipoID != nil {
			id, sub, activos, msg = e.EquipoID, "equipoId", equipos, "Elija un equipo del catálogo"
		}
		if activo, existe := activos[*id]; !existe || (!activo && !yaEstaba[*id]) {
			return ErrCampo{fmt.Sprintf("%s[%d].%s", campo, i, sub), msg}
		}
		filas[i] = repository.FilaPlantilla{EquipoID: e.EquipoID, InsumoID: e.InsumoID, Cantidad: e.Cantidad}
	}
	return repo.Reemplazar(ctx, d, filas)
}
