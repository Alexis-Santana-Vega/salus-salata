package service

import (
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Límites de periodo (docs/09 §21).
const (
	// LineaTiempoMaxDias: igual que la agenda (vista Mes).
	LineaTiempoMaxDias = AgendaMaxDias
	// ReporteMaxDias: un año (366 con bisiesto).
	ReporteMaxDias = 366
)

// estadosConteo: los 5 estados que cuentan en el total (sin Cancelada).
var estadosConteo = []string{model.EstadoProgramada, model.EstadoEnEntrega, model.EstadoEnHospital, model.EstadoDevuelta, model.EstadoCerrada}

// --- Reglas puras ---

// RangoValido: desde ≤ hasta y a lo más max días (incluidos).
func RangoValido(desde, hasta time.Time, max int) (ordenado, dentro bool) {
	if hasta.Before(desde) {
		return false, true
	}
	return true, int(hasta.Sub(desde).Hours()/24)+1 <= max
}

// MesDe: primer y último día del mes de la fecha dada.
func MesDe(dia time.Time) (desde, hasta time.Time) {
	desde = time.Date(dia.Year(), dia.Month(), 1, 0, 0, 0, 0, time.UTC)
	return desde, desde.AddDate(0, 1, -1)
}

// horas: minutos a horas con un decimal.
func horas(min int64) float64 { return math.Round(float64(min)/6) / 10 }

// UsoPorEquipo une el catálogo (modelos y unidades activos, en cero si no se
// usaron) con los usos del periodo; un modelo o unidad ya dados de baja con
// usos también sale. Los renglones "Sin unidad" cuentan en el modelo.
// Orden por clave de modelo y de unidad.
func UsoPorEquipo(catalogo []repository.UnidadCatalogo, filas []repository.UsoFila, cirugias map[model.ID]int) []model.UsoModelo {
	out := []model.UsoModelo{}
	pos := map[model.ID]int{}
	modelo := func(id model.ID, clave, nombre string) *model.UsoModelo {
		i, ok := pos[id]
		if !ok {
			i = len(out)
			pos[id] = i
			out = append(out, model.UsoModelo{EquipoID: id, Clave: clave, Nombre: nombre, Cirugias: cirugias[id], Unidades: []model.UsoUnidadReporte{}})
		}
		return &out[i]
	}
	unidad := func(m *model.UsoModelo, id model.ID, clave string) *model.UsoUnidadReporte {
		for i := range m.Unidades {
			if m.Unidades[i].UnidadID == id {
				return &m.Unidades[i]
			}
		}
		m.Unidades = append(m.Unidades, model.UsoUnidadReporte{UnidadID: id, Clave: clave})
		return &m.Unidades[len(m.Unidades)-1]
	}
	for _, c := range catalogo {
		m := modelo(c.EquipoID, c.Clave, c.Nombre)
		if c.UnidadID != (model.ID{}) {
			unidad(m, c.UnidadID, c.UnidadClave)
		}
	}
	minutosModelo := map[model.ID]int64{}
	for _, f := range filas {
		m := modelo(f.EquipoID, f.Clave, f.Nombre)
		m.Usos += f.Usos
		minutosModelo[f.EquipoID] += f.Minutos
		if f.UnidadID != (model.ID{}) {
			u := unidad(m, f.UnidadID, f.UnidadClave)
			u.Usos, u.Horas = f.Usos, horas(f.Minutos)
		}
	}
	for i := range out {
		out[i].Horas = horas(minutosModelo[out[i].EquipoID])
		slices.SortFunc(out[i].Unidades, func(a, b model.UsoUnidadReporte) int { return strings.Compare(a.Clave, b.Clave) })
	}
	slices.SortFunc(out, func(a, b model.UsoModelo) int { return strings.Compare(a.Clave, b.Clave) })
	return out
}

func conteoVacio() model.ConteoCirugias {
	m := make(map[string]int, len(estadosConteo))
	for _, e := range estadosConteo {
		m[e] = 0
	}
	return model.ConteoCirugias{PorEstado: m}
}

// sumarConteo suma n cirugías en un estado: Cancelada va aparte y no entra
// en el total.
func sumarConteo(c *model.ConteoCirugias, estado string, n int) {
	if estado == model.EstadoCancelada {
		c.Canceladas += n
		return
	}
	c.PorEstado[estado] += n
	c.Total += n
}

// ConteoPorGrupo pivota las filas (grupo × estado) a un conteo por grupo,
// más cirugías primero (sin canceladas), luego por nombre.
func ConteoPorGrupo(filas []repository.ConteoFila) []model.ConteoGrupo {
	out := []model.ConteoGrupo{}
	pos := map[model.ID]int{}
	for _, f := range filas {
		i, ok := pos[f.ID]
		if !ok {
			i = len(out)
			pos[f.ID] = i
			out = append(out, model.ConteoGrupo{ID: f.ID, Nombre: f.Nombre, ConteoCirugias: conteoVacio()})
		}
		sumarConteo(&out[i].ConteoCirugias, f.Estado, f.Total)
	}
	slices.SortFunc(out, func(a, b model.ConteoGrupo) int {
		if a.Total != b.Total {
			return b.Total - a.Total
		}
		if a.Canceladas != b.Canceladas {
			return b.Canceladas - a.Canceladas
		}
		return strings.Compare(a.Nombre, b.Nombre)
	})
	return out
}

// ConteoTotal: el conteo de todas las cirugías del periodo.
func ConteoTotal(filas []repository.ConteoFila) model.ConteoCirugias {
	c := conteoVacio()
	for _, f := range filas {
		sumarConteo(&c, f.Estado, f.Total)
	}
	return c
}

// EconomicoPeriodo: por cirugía, cotización = conceptos guardados (final si
// ya se devolvió, si no inicial) + cobrables; ganancia = cotización − todos
// los gastos (igual que la ficha, §16). Totales del periodo en centavos.
func EconomicoPeriodo(filas []repository.EconomicoFila) model.ReporteEconomico {
	out := model.ReporteEconomico{PorCirugia: []model.EconomicoCirugia{}}
	var cot, gas, cob int64
	for _, f := range filas {
		c := f.Conceptos + f.Cobrables
		x := model.EconomicoCirugia{CirugiaID: f.CirugiaID, Folio: f.Folio, Fecha: f.Fecha.Format("2006-01-02"), Estado: f.Estado,
			Procedimiento: f.Procedimiento, Hospital: f.Hospital, Cotizacion: pesos(c), Gastos: pesos(f.Gastos),
			Cobrables: pesos(f.Cobrables), Ganancia: pesos(c - f.Gastos), Tipo: model.GananciaEstimada}
		if f.Final {
			x.Tipo = model.GananciaNeta
			out.Netas++
		} else {
			out.Estimadas++
		}
		cot, gas, cob = cot+c, gas+f.Gastos, cob+f.Cobrables
		out.PorCirugia = append(out.PorCirugia, x)
	}
	out.Cotizacion, out.Gastos, out.Cobrables, out.Ganancia = pesos(cot), pesos(gas), pesos(cob), pesos(cot-gas)
	return out
}

// --- Operaciones ---

// LineaTiempo: unidades del modelo con rentas, servicio y mantenimientos de
// [desde, hasta] (fechas de México, validadas en el handler).
func (s *Tableros) LineaTiempo(ctx context.Context, equipo model.ID, desde, hasta time.Time) (*model.LineaTiempo, error) {
	ini := time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, model.ZonaNegocio).UTC()
	fin := time.Date(hasta.Year(), hasta.Month(), hasta.Day()+1, 0, 0, 0, 0, model.ZonaNegocio).UTC()
	return repository.NewTableros(s.db).LineaTiempo(ctx, equipo, desde, hasta, ini, fin)
}

// Reporte arma los reportes de las cirugías con fecha en [desde, hasta].
func (s *Tableros) Reporte(ctx context.Context, desde, hasta time.Time) (*model.Reporte, error) {
	repo := repository.NewTableros(s.db)
	out := &model.Reporte{Desde: desde.Format("2006-01-02"), Hasta: hasta.Format("2006-01-02")}

	catalogo, err := repo.CatalogoUnidades(ctx)
	if err != nil {
		return nil, err
	}
	filas, cirugias, err := repo.UsoEquipo(ctx, desde, hasta)
	if err != nil {
		return nil, err
	}
	out.UsoEquipo = UsoPorEquipo(catalogo, filas, cirugias)

	hosp, docs, err := repo.ConteoCirugias(ctx, desde, hasta)
	if err != nil {
		return nil, err
	}
	out.Cirugias, out.PorHospital, out.PorDoctor = ConteoTotal(hosp), ConteoPorGrupo(hosp), ConteoPorGrupo(docs)

	eco, err := repo.Economico(ctx, desde, hasta)
	if err != nil {
		return nil, err
	}
	out.Economico = EconomicoPeriodo(eco)
	return out, nil
}
