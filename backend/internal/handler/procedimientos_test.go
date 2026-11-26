package handler

import (
	"encoding/json"
	"testing"
)

// P5: duración 0, 25 o con decimales es error en el campo; vacía se permite.
func TestDuracionProcedimiento(t *testing.T) {
	casos := map[string]bool{
		`{"nombre":"Holep"}`:                      true,
		`{"nombre":"Holep","duracionHoras":null}`: true,
		`{"nombre":"Holep","duracionHoras":1}`:    true,
		`{"nombre":"Holep","duracionHoras":24}`:   true,
		`{"nombre":"Holep","duracionHoras":0}`:    false,
		`{"nombre":"Holep","duracionHoras":25}`:   false,
		`{"nombre":"Holep","duracionHoras":2.5}`:  false,
		`{"nombre":"Holep","duracionHoras":-1}`:   false,
	}
	for cuerpo, ok := range casos {
		var r procedimientoReq
		if err := json.Unmarshal([]byte(cuerpo), &r); err != nil {
			t.Fatalf("%s: %v", cuerpo, err)
		}
		detalles, err := validar(&r)
		if err != nil {
			t.Fatal(err)
		}
		if (len(detalles) == 0) != ok {
			t.Errorf("%s: detalles %v, esperado válido=%v", cuerpo, detalles, ok)
			continue
		}
		if !ok && detalles[0].Field != "duracionHoras" {
			t.Errorf("%s: campo %q", cuerpo, detalles[0].Field)
		}
	}
	var r procedimientoReq
	_ = json.Unmarshal([]byte(`{"nombre":"X","duracionHoras":3}`), &r)
	if d := r.datos(); d.DuracionHoras == nil || *d.DuracionHoras != 3 {
		t.Errorf("datos() = %+v", d)
	}
}
