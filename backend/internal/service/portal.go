package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Portal es lo que ve el usuario con rol Doctor de SUS cirugías (docs/09 §14).
type Portal struct{ db *sql.DB }

func NewPortal(db *sql.DB) *Portal { return &Portal{db: db} }

// ErrSinDoctor: la sesión no es de un usuario Doctor activo vinculado (403).
var ErrSinDoctor = errors.New("usuario sin doctor vinculado")

// sesionDoctor lee el usuario de la sesión: debe estar activo, con rol Doctor
// y vinculado a un doctor. El token no lleva el doctor; se busca aquí, así una
// baja o un cambio de vínculo aplican de inmediato.
func (s *Portal) sesionDoctor(ctx context.Context, usuario model.ID) (*model.Usuario, error) {
	u, err := repository.NewUsuarios(s.db).PorID(ctx, usuario)
	if errors.Is(err, repository.ErrNoEncontrado) {
		return nil, ErrSinDoctor
	}
	if err != nil {
		return nil, err
	}
	if !u.Activo || u.Rol != model.RolDoctor || u.Doctor == nil {
		return nil, ErrSinDoctor
	}
	return u, nil
}

func (s *Portal) Perfil(ctx context.Context, usuario model.ID) (*model.MiPerfil, error) {
	u, err := s.sesionDoctor(ctx, usuario)
	if err != nil {
		return nil, err
	}
	d, err := repository.NewCirugias(s.db).DoctorPerfil(ctx, u.Doctor.ID)
	if err != nil {
		return nil, err
	}
	return &model.MiPerfil{Usuario: u.Usuario, Nombre: u.Nombre, Correo: u.Correo, Doctor: *d}, nil
}

// Agenda: las mismas cirugías no canceladas de /agenda, solo las del doctor
// (desde y hasta ya validados; los demás filtros no aplican).
func (s *Portal) Agenda(ctx context.Context, usuario model.ID, desde, hasta time.Time) ([]model.MiAgenda, error) {
	u, err := s.sesionDoctor(ctx, usuario)
	if err != nil {
		return nil, err
	}
	doc := u.Doctor.ID
	cs, err := repository.NewTableros(s.db).Agenda(ctx, repository.FiltroAgenda{Desde: desde, Hasta: hasta, DoctorID: &doc})
	if err != nil {
		return nil, err
	}
	out := make([]model.MiAgenda, len(cs))
	for i, c := range cs {
		out[i] = model.MiAgenda{ID: c.ID, Folio: c.Folio, Estado: c.Estado, Procedimiento: c.Procedimiento,
			Hospital: c.Hospital, Fecha: c.Fecha, Entrega: c.Entrega, Inicio: c.Inicio, Fin: c.Fin, Devolucion: c.Devolucion}
	}
	return out, nil
}

// suya devuelve la ficha si la cirugía es del doctor; si no, ErrNoEncontrado
// (una cirugía ajena responde igual que una que no existe).
func (s *Portal) suya(ctx context.Context, usuario, id model.ID) (*model.Cirugia, error) {
	u, err := s.sesionDoctor(ctx, usuario)
	if err != nil {
		return nil, err
	}
	c, err := repository.NewCirugias(s.db).PorID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.Doctor.ID != u.Doctor.ID {
		return nil, repository.ErrNoEncontrado
	}
	return c, nil
}

// EstadoMaterial traduce el estado de la cirugía al del material.
func EstadoMaterial(estado string) string {
	switch estado {
	case model.EstadoEnEntrega:
		return model.MaterialEnCamino
	case model.EstadoEnHospital:
		return model.MaterialEntregado
	case model.EstadoDevuelta, model.EstadoCerrada:
		return model.MaterialDevuelto
	}
	return model.MaterialConfirmado // programada (o cancelada antes de salir)
}

// CotizacionDoctor quita el precio unitario (costo interno) de la cotización.
func CotizacionDoctor(k model.Cotizacion) model.MiCotizacion {
	out := model.MiCotizacion{Conceptos: make([]model.MiConcepto, len(k.Conceptos)), Total: k.Total}
	for i, c := range k.Conceptos {
		out.Conceptos[i] = model.MiConcepto{Descripcion: c.Descripcion, Cantidad: c.Cantidad, Unidad: c.Unidad, Importe: c.Importe}
	}
	return out
}

// Cirugia: el detalle de una cirugía del doctor, sin costos internos ni
// claves de unidad.
func (s *Portal) Cirugia(ctx context.Context, usuario, id model.ID) (*model.MiCirugia, error) {
	c, err := s.suya(ctx, usuario, id)
	if err != nil {
		return nil, err
	}
	repo := repository.NewCirugias(s.db)
	tel, err := repo.TelefonoHospital(ctx, c.Hospital.ID)
	if err != nil {
		return nil, err
	}
	personal, err := repo.PersonalContacto(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	equipos, err := repo.MaterialPorModelo(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	estado := EstadoMaterial(c.Estado)
	for i := range equipos {
		equipos[i].Estado = estado
	}
	insumos := make([]model.MiInsumo, len(c.Insumos))
	for i, x := range c.Insumos {
		insumos[i] = model.MiInsumo{Descripcion: x.Descripcion, Unidad: x.Unidad, Piezas: x.Piezas, Retornados: x.Retornados, Cobrados: x.Consumidos}
	}
	out := &model.MiCirugia{ID: c.ID, Folio: c.Folio, Estado: c.Estado, Procedimiento: c.Procedimiento.Nombre, Doctor: c.Doctor.Nombre,
		Fecha: c.Fecha, Entrega: c.Entrega, Inicio: c.Inicio, Fin: c.Fin, Devolucion: c.Devolucion,
		Hospital: model.MiHospital{Nombre: c.Hospital.Nombre, Direccion: c.Hospital.Direccion, Contacto: c.Hospital.Contacto, Telefono: tel},
		Personal: personal, Equipos: equipos, Insumos: insumos,
		CotizacionInicial: CotizacionDoctor(c.CotizacionInicial)}
	if c.CotizacionFinal != nil {
		k := CotizacionDoctor(*c.CotizacionFinal)
		out.CotizacionFinal = &k
	}
	return out, nil
}

// PasosSeguimiento arma el avance por los 5 estados con la hora y el usuario
// de SALUS de cada uno; hecho = ya ocurrió. Una cancelada llega hasta donde
// iba (solo se cancela desde Programada).
func PasosSeguimiento(c *model.Cirugia) []model.PasoAvance {
	paso := func(estado string, en *time.Time, por, detalle *string) model.PasoAvance {
		if en == nil {
			return model.PasoAvance{Estado: estado}
		}
		return model.PasoAvance{Estado: estado, Hecho: true, En: en, Por: por, Detalle: detalle}
	}
	texto := func(prefijo string, nombre *string) *string {
		if nombre == nil || *nombre == "" {
			return nil
		}
		s := prefijo + " " + *nombre
		return &s
	}
	creado, creadoPor := c.CreadoEn.UTC(), c.CreadoPor
	pasos := []model.PasoAvance{paso(model.EstadoProgramada, &creado, &creadoPor, nil)}

	var eIni, eConf *time.Time
	var eIniPor, eConfPor, recibe *string
	if e := c.RegistroEntrega; e != nil {
		eIni, eIniPor, eConf, eConfPor, recibe = e.IniciadaEn, e.IniciadaPor, e.ConfirmadaEn, e.ConfirmadaPor, e.Recibe
	}
	var dConf *time.Time
	var dConfPor, entrega *string
	if d := c.RegistroDevolucion; d != nil {
		dConf, dConfPor, entrega = d.ConfirmadaEn, d.ConfirmadaPor, d.Entrega
	}
	return append(pasos,
		paso(model.EstadoEnEntrega, eIni, eIniPor, nil),
		paso(model.EstadoEnHospital, eConf, eConfPor, texto("Recibió", recibe)),
		paso(model.EstadoDevuelta, dConf, dConfPor, texto("Entregó", entrega)),
		paso(model.EstadoCerrada, c.CerradaEn, c.CerradaPor, nil))
}

func (s *Portal) Seguimiento(ctx context.Context, usuario, id model.ID) (*model.MiSeguimiento, error) {
	c, err := s.suya(ctx, usuario, id)
	if err != nil {
		return nil, err
	}
	return &model.MiSeguimiento{Folio: c.Folio, Estado: c.Estado, Pasos: PasosSeguimiento(c),
		Cancelada: c.Estado == model.EstadoCancelada}, nil
}
