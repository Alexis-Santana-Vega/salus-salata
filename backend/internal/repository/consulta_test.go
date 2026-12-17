package repository

import (
	"errors"
	"testing"
)

func TestOrderBy(t *testing.T) {
	cols := map[string]string{"nombre": "NOMBRE"}
	casos := []struct{ orden, want string }{
		{"", " ORDER BY NOMBRE ASC, ID"},
		{"nombre", " ORDER BY NOMBRE ASC, ID"},
		{"-nombre", " ORDER BY NOMBRE DESC, ID"},
	}
	for _, c := range casos {
		got, err := orderBy(c.orden, cols, "nombre", "ID")
		if err != nil || got != c.want {
			t.Errorf("orderBy(%q) = %q, %v", c.orden, got, err)
		}
	}
	// Nada fuera de la lista blanca llega al SQL.
	for _, malo := range []string{"ID; DROP TABLE X", "otro", "--nombre"} {
		if _, err := orderBy(malo, cols, "nombre", "ID"); !errors.Is(err, ErrOrdenInvalido) {
			t.Errorf("orderBy(%q) debió rechazarse", malo)
		}
	}
}

func TestBuscar(t *testing.T) {
	if w, a := buscar("", "NOMBRE"); w != "" || a != nil {
		t.Errorf("q vacío debe quedar sin filtro: %q %v", w, a)
	}
	w, a := buscar("peña", "D.NOMBRE", "D.CORREO")
	if w != " AND (D.NOMBRE CONTAINING "+parametroBusqueda+" OR D.CORREO CONTAINING "+parametroBusqueda+")" {
		t.Errorf("where = %q", w)
	}
	// El texto viaja como parámetro, una vez por columna.
	if len(a) != 2 || a[0] != "peña" || a[1] != "peña" {
		t.Errorf("args = %v", a)
	}
}

func TestDuplicado(t *testing.T) {
	idx := map[string]string{"UQ_PROCEDIMIENTO_NOMBRE": "nombre"}
	err := duplicado(errors.New(`attempt to store duplicate value (visible to active transactions) in unique index "UQ_PROCEDIMIENTO_NOMBRE"`), idx)
	var dup ErrDuplicado
	if !errors.As(err, &dup) || dup.Campo != "nombre" {
		t.Fatalf("no detectó el duplicado: %v", err)
	}
	// Así lo manda el driver de Firebird: sin comillas.
	err = duplicado(errors.New("attempt to store duplicate value (visible to active transactions) in unique index UQ_PROCEDIMIENTO_NOMBRE\nProblematic key"), idx)
	if !errors.As(err, &dup) || dup.Campo != "nombre" {
		t.Fatalf("no detectó el duplicado sin comillas: %v", err)
	}
	otro := errors.New("otra cosa")
	if duplicado(otro, idx) != otro {
		t.Fatal("un error ajeno debe pasar igual")
	}
}

func TestIntegridad(t *testing.T) {
	err := integridad(errors.New(`violation of FOREIGN KEY constraint "FK_DOCTOR_ASENTAMIENTO" on table "DOCTOR"`),
		nil, map[string]string{"FK_DOCTOR_ASENTAMIENTO": "asentamientoId"})
	var ref ErrReferencia
	if !errors.As(err, &ref) || ref.Campo != "asentamientoId" {
		t.Fatalf("no detectó la llave foránea: %v", err)
	}
}

func TestFiltroActivo(t *testing.T) {
	casos := map[string]string{
		"":              " WHERE U.ACTIVO = TRUE",
		EstadoActivos:   " WHERE U.ACTIVO = TRUE",
		EstadoInactivos: " WHERE U.ACTIVO = FALSE",
		EstadoTodos:     " WHERE 1 = 1",
		"otro":          " WHERE U.ACTIVO = TRUE", // el handler ya lo rechazó
	}
	for estado, want := range casos {
		if got := filtroActivo(estado, "U.ACTIVO"); got != want {
			t.Errorf("filtroActivo(%q) = %q, quiero %q", estado, got, want)
		}
	}
	// La búsqueda se suma con AND detrás del filtro de estado.
	w, _ := buscar("x", "NOMBRE")
	if got := filtroActivo(EstadoTodos, "ACTIVO") + w; got != " WHERE 1 = 1 AND (NOMBRE CONTAINING "+parametroBusqueda+")" {
		t.Errorf("where = %q", got)
	}
}
