package model

import "time"

// DoctorUsuario es el usuario activo con el que el doctor entra al portal.
type DoctorUsuario struct {
	ID      ID     `json:"id"`
	Usuario string `json:"usuario"`
}

// Doctor es el médico encargado de las cirugías. Su acceso al portal es su
// usuario con rol Doctor (Fase 6).
type Doctor struct {
	ID             ID             `json:"id"`
	Numero         string         `json:"numero"`
	Nombre         string         `json:"nombre"`
	Correo         string         `json:"correo"`
	TelPersonal    string         `json:"telPersonal"`
	TelConsultorio string         `json:"telConsultorio"`
	Direccion      Direccion      `json:"direccion"`
	Hospitales     []HospitalRef  `json:"hospitales"` // activos, por nombre
	Usuario        *DoctorUsuario `json:"usuario"`    // acceso al portal (usuario activo) o null
	Activo         bool           `json:"activo"`
	CreadoEn       time.Time      `json:"creadoEn"`
	ActualizadoEn  time.Time      `json:"actualizadoEn"`
}
