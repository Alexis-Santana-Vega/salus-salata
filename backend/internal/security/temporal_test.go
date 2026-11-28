package security

import (
	"regexp"
	"strings"
	"testing"
)

func TestContrasenaTemporal(t *testing.T) {
	forma := regexp.MustCompile(`^[A-HJ-NP-Za-km-z2-9]{5}(-[A-HJ-NP-Za-km-z2-9]{5}){3}$`)
	vistas := map[string]bool{}
	for i := 0; i < 200; i++ {
		c, err := ContrasenaTemporal()
		if err != nil {
			t.Fatal(err)
		}
		if !forma.MatchString(c) {
			t.Fatalf("formato inesperado: %q", c)
		}
		if strings.ContainsAny(c, "0O1lI") {
			t.Fatalf("lleva caracteres que se confunden: %q", c)
		}
		if vistas[c] {
			t.Fatalf("se repitió %q", c)
		}
		vistas[c] = true
	}
}
