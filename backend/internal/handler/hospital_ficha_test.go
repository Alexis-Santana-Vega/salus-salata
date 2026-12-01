package handler

import (
	"testing"

	"salus/backend/internal/service"
)

// Latitud y longitud: las dos o ninguna, en rango y con a lo más 6 decimales.
func TestCoordenadasHospital(t *testing.T) {
	f := func(x float64) *float64 { return &x }
	casos := []struct {
		lat, lon *float64
		campos   []string // campos con error
	}{
		{nil, nil, nil},
		{f(20.101112), f(-98.759123), nil},
		{f(0), f(0), nil},
		{f(20.1), nil, []string{"longitud"}},
		{nil, f(-98.7), []string{"latitud"}},
		{f(91), f(0), []string{"latitud"}},
		{f(20), f(-181), []string{"longitud"}},
		{f(20.1234567), f(-98.1), []string{"latitud"}},
	}
	for _, c := range casos {
		r := hospitalReq{Nombre: "Hospital Ángeles", Latitud: c.lat, Longitud: c.lon}
		det, err := validar(&r)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, d := range det {
			if d.Field == "latitud" || d.Field == "longitud" {
				got[d.Field] = true
			}
		}
		if len(got) != len(c.campos) {
			t.Errorf("lat=%v lon=%v: errores %v, se esperaba %v", c.lat, c.lon, got, c.campos)
			continue
		}
		for _, k := range c.campos {
			if !got[k] {
				t.Errorf("lat=%v lon=%v: falta error en %s (hay %v)", c.lat, c.lon, k, got)
			}
		}
	}
}

func TestTipoImagen(t *testing.T) {
	casos := map[string]string{
		"\xFF\xD8\xFF\xE0\x00\x10JFIF":             "image/jpeg",
		"\x89PNG\r\n\x1A\n\x00\x00\x00\x0DIHDR":    "image/png",
		"RIFF\x24\x00\x00\x00WEBPVP8 \x18\x00":     "image/webp",
		"GIF89a\x01\x00\x01\x00":                   "",
		"<svg xmlns='http://www.w3.org/2000/svg'>": "",
		"%PDF-1.7": "",
		"":         "",
	}
	for b, want := range casos {
		if got := service.TipoImagen([]byte(b)); got != want {
			t.Errorf("%q: %q, se esperaba %q", b, got, want)
		}
	}
}
