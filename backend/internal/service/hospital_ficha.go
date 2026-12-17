package service

import (
	"bytes"
	"context"
	"database/sql"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// FotoMaxBytes: tope de la foto del hospital (docs/09 §20).
const FotoMaxBytes = 2 << 20

// TipoImagen identifica JPEG, PNG o WebP por sus bytes mágicos; "" si no es
// ninguno. Nunca se confía en el Content-Type ni en la extensión del cliente.
func TipoImagen(b []byte) string {
	switch {
	case len(b) >= 3 && bytes.Equal(b[:3], []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "image/png"
	case len(b) >= 16 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" && string(b[12:15]) == "VP8":
		return "image/webp"
	}
	return ""
}

// ErrFoto: la foto no cumple tipo o tamaño (422 en el campo foto).
var (
	ErrFotoTipo   = ErrCampo{Campo: "foto", Mensaje: "La foto debe ser JPEG, PNG o WebP"}
	ErrFotoTamano = ErrCampo{Campo: "foto", Mensaje: "La foto pesa más de 2 MB"}
	ErrFotoVacia  = ErrCampo{Campo: "foto", Mensaje: "Elija una foto"}
)

// GuardarFoto valida y pone o reemplaza la foto de un hospital activo.
func (s *Hospitales) GuardarFoto(ctx context.Context, id model.ID, datos []byte, usuario model.ID) (*model.Hospital, error) {
	switch {
	case len(datos) == 0:
		return nil, ErrFotoVacia
	case len(datos) > FotoMaxBytes:
		return nil, ErrFotoTamano
	}
	tipo := TipoImagen(datos)
	if tipo == "" {
		return nil, ErrFotoTipo
	}
	var out *model.Hospital
	err := enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewHospitales(tx)
		if err := repo.Activo(ctx, id, true); err != nil {
			return err
		}
		if err := repo.GuardarFoto(ctx, id, tipo, datos, time.Now().UTC(), usuario); err != nil {
			return err
		}
		var err error
		out, err = repo.PorID(ctx, id)
		return err
	})
	return out, err
}

// QuitarFoto borra la foto de un hospital activo.
func (s *Hospitales) QuitarFoto(ctx context.Context, id model.ID) error {
	return enTx(ctx, s.db, func(tx *sql.Tx) error {
		repo := repository.NewHospitales(tx)
		if err := repo.Activo(ctx, id, true); err != nil {
			return err
		}
		return repo.QuitarFoto(ctx, id)
	})
}

// Foto devuelve tipo, bytes y fecha de la foto.
func (s *Hospitales) Foto(ctx context.Context, id model.ID) (string, []byte, time.Time, error) {
	return repository.NewHospitales(s.db).Foto(ctx, id)
}

// Ficha arma la ficha del hospital: datos con contactos, mosaicos y la
// primera página de sus cirugías. Lecturas independientes, sin N+1.
func (s *Hospitales) Ficha(ctx context.Context, id model.ID, limite int) (*model.FichaHospital, *repository.Cursor, error) {
	repo := repository.NewHospitales(s.db)
	h, err := repo.PorID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	f := &model.FichaHospital{Hospital: *h, EquipoAhora: []model.UnidadAqui{}}

	desde, hasta := MesDe(model.Hoy())
	folios, err := repo.CirugiasDelMes(ctx, id, desde, hasta)
	if err != nil {
		return nil, nil, err
	}
	f.CirugiasMes = model.MosaicoCirugias{Mes: desde.Format("2006-01"), Total: len(folios), Folios: folios}

	// Equipo aquí ahora: la misma regla del tablero de unidades (En hospital).
	unidades, err := NewDisponibilidad(s.db).Unidades(ctx, model.UnidadEnHospital, "")
	if err != nil {
		return nil, nil, err
	}
	for _, u := range unidades {
		if u.Hospital == nil || u.Hospital.ID != id || u.CirugiaActual == nil {
			continue
		}
		f.EquipoAhora = append(f.EquipoAhora, model.UnidadAqui{UnidadID: u.UnidadID, Clave: u.Clave,
			EquipoID: u.EquipoID, EquipoNombre: u.EquipoNombre, CirugiaID: u.CirugiaActual.CirugiaID, Folio: u.CirugiaActual.Folio})
	}

	if f.Doctores, err = repo.DoctoresQueOperan(ctx, id); err != nil {
		return nil, nil, err
	}
	cs, sig, err := repo.CirugiasDeHospital(ctx, id, limite, nil)
	if err != nil {
		return nil, nil, err
	}
	f.Cirugias.Data = cs
	return f, sig, nil
}

// Cirugias: páginas siguientes de "Cirugías en este hospital".
func (s *Hospitales) Cirugias(ctx context.Context, id model.ID, limite int, despues *repository.Cursor) ([]model.CirugiaDeHospital, *repository.Cursor, error) {
	repo := repository.NewHospitales(s.db)
	if _, err := repo.PorID(ctx, id); err != nil { // también dado de baja: su ficha se puede ver
		return nil, nil, err
	}
	return repo.CirugiasDeHospital(ctx, id, limite, despues)
}
