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

// PK1: la plantilla es opcional; omitida queda nil (no se toca al editar) y
// la cantidad debe ser entera ≥ 1, con el error en su renglón.
func TestPlantillaProcedimiento(t *testing.T) {
	casos := map[string]string{ // cuerpo → campo con error ("" = válido)
		`{"nombre":"Holep"}`:                "",
		`{"nombre":"Holep","plantilla":[]}`: "",
		`{"nombre":"Holep","plantilla":[{"insumoId":"0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b","cantidad":2}]}`:   "",
		`{"nombre":"Holep","plantilla":[{"insumoId":"0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b","cantidad":0}]}`:   "plantilla[0].cantidad",
		`{"nombre":"Holep","plantilla":[{"insumoId":"0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b","cantidad":1.5}]}`: "plantilla[0].cantidad",
		`{"nombre":"Holep","plantilla":[{"insumoId":"0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"}]}`:                "plantilla[0].cantidad",
	}
	for cuerpo, campo := range casos {
		var r procedimientoReq
		if err := json.Unmarshal([]byte(cuerpo), &r); err != nil {
			t.Fatalf("%s: %v", cuerpo, err)
		}
		detalles, err := validar(&r)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case campo == "" && len(detalles) > 0:
			t.Errorf("%s: detalles %v", cuerpo, detalles)
		case campo != "" && (len(detalles) == 0 || detalles[0].Field != campo):
			t.Errorf("%s: detalles %v, esperado en %s", cuerpo, detalles, campo)
		}
	}
	var r procedimientoReq
	_ = json.Unmarshal([]byte(`{"nombre":"X"}`), &r)
	if r.datos().Plantilla != nil {
		t.Error("plantilla omitida debe quedar nil")
	}
	_ = json.Unmarshal([]byte(`{"nombre":"X","plantilla":[]}`), &r)
	if p := r.datos().Plantilla; p == nil || len(p) != 0 {
		t.Errorf("plantilla vacía debe quedar [] (no nil): %v", p)
	}
}
