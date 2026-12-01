package service

import (
	"errors"
	"testing"

	"salus/backend/internal/model"
)

// PK1/PK2: cada renglón lleva equipo o insumo (no ambos), cantidad en rango y
// sin repetir; el error va en el campo de su renglón.
func TestValidarElementos(t *testing.T) {
	eq, ins := model.NuevoID(), model.NuevoID()
	casos := []struct {
		nombre string
		els    []DatosElemento
		campo  string // "" = válido
	}{
		{"vacía", nil, ""},
		{"equipo e insumo", []DatosElemento{{EquipoID: &eq, Cantidad: 2}, {InsumoID: &ins, Cantidad: 10}}, ""},
		{"sin elemento", []DatosElemento{{Cantidad: 1}}, "plantilla[0].equipoId"},
		{"los dos", []DatosElemento{{EquipoID: &eq, InsumoID: &ins, Cantidad: 1}}, "plantilla[0].equipoId"},
		{"cantidad 0", []DatosElemento{{InsumoID: &ins, Cantidad: 0}}, "plantilla[0].cantidad"},
		{"equipo de más", []DatosElemento{{EquipoID: &eq, Cantidad: 21}}, "plantilla[0].cantidad"},
		{"insumo 9999", []DatosElemento{{InsumoID: &ins, Cantidad: 9999}}, ""},
		{"equipo repetido", []DatosElemento{{EquipoID: &eq, Cantidad: 1}, {InsumoID: &ins, Cantidad: 1}, {EquipoID: &eq, Cantidad: 3}}, "plantilla[2].equipoId"},
		{"insumo repetido", []DatosElemento{{InsumoID: &ins, Cantidad: 1}, {InsumoID: &ins, Cantidad: 1}}, "plantilla[1].insumoId"},
	}
	for _, c := range casos {
		err := validarElementos("plantilla", c.els)
		var ec ErrCampo
		switch {
		case c.campo == "" && err != nil:
			t.Errorf("%s: error inesperado %v", c.nombre, err)
		case c.campo != "" && (!errors.As(err, &ec) || ec.Campo != c.campo):
			t.Errorf("%s: error %v, esperado en %s", c.nombre, err, c.campo)
		}
	}
}

func TestClaveKit(t *testing.T) {
	for n, want := range map[int]string{1: "KIT-001", 42: "KIT-042", 1000: "KIT-1000"} {
		if got := ClaveKit(n); got != want {
			t.Errorf("ClaveKit(%d) = %s, esperado %s", n, got, want)
		}
	}
}
