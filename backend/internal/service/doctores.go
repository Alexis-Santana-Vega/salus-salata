package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

type Doctores struct{ db *sql.DB }

func NewDoctores(db *sql.DB) *Doctores { return &Doctores{db: db} }

// DatosDoctor es lo que se captura en alta y edición.
type DatosDoctor struct {
	Nombre, Correo, TelPersonal, TelConsultorio string
	Direccion                                   model.Direccion
	Hospitales                                  *[]model.ID // lista completa; nil = no se toca
}

// normalizar limpia espacios y deja el correo en minúsculas (dos correos con
// distinta capitalización chocan). El número interno lo genera la base.
func (d DatosDoctor) normalizar() DatosDoctor {
	d.Nombre = limpiar(d.Nombre)
	d.Correo = Normalizar(d.Correo)
	d.TelPersonal, d.TelConsultorio = limpiar(d.TelPersonal), limpiar(d.TelConsultorio)
	d.Direccion = limpiarDireccion(d.Direccion)
	return d
}

// limpiarDireccion deja solo lo que se captura: calle, números y asentamiento.
// C.P., colonia, municipio y estado salen del catálogo al leer.
func limpiarDireccion(a model.Direccion) model.Direccion {
	return model.Direccion{Calle: limpiar(a.Calle), NumExterior: limpiar(a.NumExterior), NumInterior: limpiar(a.NumInterior),
		AsentamientoID: a.AsentamientoID}
}

func (d DatosDoctor) modelo(id model.ID) model.Doctor {
	return model.Doctor{ID: id, Nombre: d.Nombre, Correo: d.Correo,
		TelPersonal: d.TelPersonal, TelConsultorio: d.TelConsultorio, Direccion: d.Direccion}
}

func (s *Doctores) Listar(ctx context.Context, q repository.Consulta) ([]model.Doctor, int, error) {
	return repository.NewDoctores(s.db).Listar(ctx, q)
}

func (s *Doctores) Obtener(ctx context.Context, id model.ID) (*model.Doctor, error) {
	return repository.NewDoctores(s.db).PorID(ctx, id)
}

// Crear inserta y relee en la misma transacción: la respuesta trae la
// dirección completa (C.P., colonia, municipio y estado del catálogo).
func (s *Doctores) Crear(ctx context.Context, d DatosDoctor) (*model.Doctor, error) {
	doc := d.normalizar().modelo(model.NuevoID())
	doc.CreadoEn = time.Now().UTC()
	doc.ActualizadoEn = doc.CreadoEn
	var out *model.Doctor
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewDoctores(tx)
		if err := repo.Crear(ctx, doc); err != nil {
			return err
		}
		if err := guardarHospitales(ctx, repo, doc.ID, d.Hospitales); err != nil {
			return err
		}
		var err error
		out, err = repo.PorID(ctx, doc.ID)
		return err
	})
	return out, err
}

// Actualizar y releer en la misma transacción: se devuelve justo lo guardado.
func (s *Doctores) Actualizar(ctx context.Context, id model.ID, d DatosDoctor) (*model.Doctor, error) {
	doc := d.normalizar().modelo(id)
	doc.ActualizadoEn = time.Now().UTC()
	var out *model.Doctor
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewDoctores(tx)
		if err := repo.Actualizar(ctx, doc); err != nil {
			return err
		}
		if err := guardarHospitales(ctx, repo, id, d.Hospitales); err != nil {
			return err
		}
		var err error
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

// Baja da de baja al doctor y, en la misma transacción, a su usuario del
// portal (con sus sesiones): un doctor dado de baja ya no entra.
func (s *Doctores) Baja(ctx context.Context, id model.ID) error {
	ahora := time.Now().UTC()
	return enTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := repository.NewDoctores(tx).Baja(ctx, id, ahora); err != nil {
			return err
		}
		return repository.NewUsuarios(tx).BajaDeDoctor(ctx, id, ahora)
	})
}

// guardarHospitales valida que la lista sean hospitales activos y la deja
// como la del doctor (dentro de la transacción del alta o la edición).
func guardarHospitales(ctx context.Context, repo *repository.Doctores, doctor model.ID, hospitales *[]model.ID) error {
	if hospitales == nil {
		return nil
	}
	activos, err := repo.HospitalesActivos(ctx, *hospitales)
	if err != nil {
		return err
	}
	for i, h := range *hospitales {
		if !activos[h] {
			return ErrCampo{fmt.Sprintf("hospitales[%d]", i), "Elige un hospital del catálogo"}
		}
	}
	return repo.ReemplazarHospitales(ctx, doctor, *hospitales)
}

// Reactivar solo al doctor: su usuario del portal (dado de baja con él) se
// reactiva aparte desde Usuarios, para no abrir un acceso sin que el
// Sysadmin lo decida.
func (s *Doctores) Reactivar(ctx context.Context, id model.ID) (*model.Doctor, error) {
	return reactivar(ctx, s.db,
		func(tx *sql.Tx, ahora time.Time) error { return repository.NewDoctores(tx).Reactivar(ctx, id, ahora) },
		func(tx *sql.Tx) (*model.Doctor, error) { return repository.NewDoctores(tx).PorID(ctx, id) })
}
