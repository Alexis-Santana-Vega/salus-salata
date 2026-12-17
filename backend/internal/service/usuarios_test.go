package service

import (
	"errors"
	"testing"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/security"
)

func TestReglaRolDoctor(t *testing.T) {
	doc := model.NuevoID()
	casos := []struct {
		rol    string
		doctor *model.ID
		error  bool
	}{
		{model.RolDoctor, &doc, false},
		{model.RolDoctor, nil, true},
		{model.RolDoctor, &model.ID{}, true},
		{model.RolAdmin, nil, false},
		{model.RolAdmin, &doc, true},
		{model.RolSysadmin, &doc, true},
	}
	for _, c := range casos {
		e := ReglaRolDoctor(c.rol, c.doctor)
		if (e != nil) != c.error {
			t.Errorf("%s con doctor %v: error %v", c.rol, c.doctor, e)
		}
		if e != nil && e.Campo != "doctorId" {
			t.Errorf("el error va en doctorId, no en %s", e.Campo)
		}
	}
}

func TestReglaCambio(t *testing.T) {
	yo, otro := model.NuevoID(), model.NuevoID()
	casos := []struct {
		nombre              string
		actor, usuario      model.ID
		rolActual, rolNuevo string
		sysadmins           int
		error               bool
	}{
		{"darse de baja a sí mismo", yo, yo, model.RolSysadmin, "", 3, true},
		{"cambiarse el rol", yo, yo, model.RolSysadmin, model.RolAdmin, 3, true},
		{"editarse sin cambiar rol", yo, yo, model.RolSysadmin, model.RolSysadmin, 0, false},
		{"bajar a otro Sysadmin con más", yo, otro, model.RolSysadmin, "", 2, false},
		{"bajar al último Sysadmin", yo, otro, model.RolSysadmin, "", 1, true},
		{"quitar el rol al último Sysadmin", yo, otro, model.RolSysadmin, model.RolAdmin, 1, true},
		{"bajar a un Admin", yo, otro, model.RolAdmin, "", 0, false},
		{"hacer Sysadmin a un Admin", yo, otro, model.RolAdmin, model.RolSysadmin, 0, false},
	}
	for _, c := range casos {
		e := ReglaCambio(c.actor, c.usuario, c.rolActual, c.rolNuevo, c.sysadmins)
		if (e != nil) != c.error {
			t.Errorf("%s: error %v", c.nombre, e)
		}
	}
}

func TestHashInutilizable(t *testing.T) {
	a, err := hashInutilizable()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := hashInutilizable()
	if a == b {
		t.Error("dos hashes inutilizables iguales")
	}
	for _, intento := range []string{"", " ", "contrasena", "123456789012"} {
		if ok, _ := security.VerifyPassword(intento, a); ok {
			t.Errorf("el hash inutilizable acepta %q", intento)
		}
	}
}

func TestNuevoToken(t *testing.T) {
	ahora := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	a, err := nuevoToken(ahora)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := nuevoToken(ahora)
	if len(a.Token) != 64 || a.Token == b.Token {
		t.Errorf("token de 64 hex y único; obtenido %q", a.Token)
	}
	if !a.ExpiraEn.Equal(ahora.Add(VidaActivacion)) {
		t.Errorf("vence a las 24 h; obtenido %v", a.ExpiraEn)
	}
}

func TestErrBloqueoEsDemasiadosIntentos(t *testing.T) {
	var err error = ErrBloqueo{Minutos: 3}
	if !errors.Is(err, ErrDemasiadosIntentos) {
		t.Error("ErrBloqueo debe cumplir errors.Is(ErrDemasiadosIntentos)")
	}
}
