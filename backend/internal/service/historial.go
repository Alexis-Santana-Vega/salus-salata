package service

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"salus/backend/internal/model"
	"salus/backend/internal/repository"
)

// Historial de la cirugía (docs/09 §19): cada operación deja un evento en su
// misma transacción, con el texto legible y los datos que cambiaron.

// Historial: GET /cirugias/{id}/historial por cursor (lo más reciente primero).
func (s *Cirugias) Historial(ctx context.Context, id model.ID, limite int, despues *repository.Cursor) ([]model.EventoHistorial, *repository.Cursor, error) {
	repo := repository.NewHistorial(s.db)
	if err := repo.ExisteCirugia(ctx, id); err != nil {
		return nil, nil, err
	}
	return repo.DeCirugia(ctx, id, limite, despues)
}

// registrar guarda un evento dentro de la transacción de la operación.
func registrar(ctx context.Context, tx *sql.Tx, cirugia model.ID, tipo, detalle string, cambios []model.CambioHistorial, usuario model.ID, ahora time.Time) error {
	return repository.NewHistorial(tx).Registrar(ctx, repository.FilaHistorial{
		CirugiaID: cirugia, Tipo: tipo, Detalle: detalle, Cambios: cambios, UsuarioID: usuario, Ahora: ahora})
}

// Dinero da formato "$16,400.00" a un importe en centavos.
func Dinero(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	ent := fmt.Sprint(c / 100)
	for i := len(ent) - 3; i > 0; i -= 3 {
		ent = ent[:i] + "," + ent[i:]
	}
	return fmt.Sprintf("%s$%s.%02d", signo, ent, c%100)
}

// dineroPesos: lo mismo desde un importe en pesos.
func dineroPesos(x float64) string { return Dinero(int64(math.Round(x * 100))) }

// FechaTexto: AAAA-MM-DD → "3 dic 2026", como la muestra el front (si no se
// puede leer, tal cual).
func FechaTexto(f string) string {
	t, err := time.Parse("2006-01-02", f)
	if err != nil {
		return f
	}
	return fmt.Sprintf("%d %s %d", t.Day(), mesesCortos[t.Month()-1], t.Year())
}

func texto(s string) *string { return &s }

// cambio arma el renglón antes → después; vacío cuenta como sin valor.
func cambio(campo, etiqueta, antes, despues string) model.CambioHistorial {
	c := model.CambioHistorial{Campo: campo, Etiqueta: etiqueta}
	if antes != "" {
		c.Antes = texto(antes)
	}
	if despues != "" {
		c.Despues = texto(despues)
	}
	return c
}

// CambioEstado: el renglón del estado (Programada → En entrega).
func CambioEstado(antes, despues string) []model.CambioHistorial {
	return []model.CambioHistorial{cambio("estado", "Estado", NombreEstado(antes), NombreEstado(despues))}
}

// conCantidad junta nombres repetidos: "Láser ×2, Torre". Orden alfabético
// para que el mismo material dé el mismo texto.
func conCantidad(nombres []string, n map[string]int) string {
	sort.Strings(nombres)
	partes := make([]string, 0, len(nombres))
	for _, x := range nombres {
		if n[x] > 1 {
			partes = append(partes, fmt.Sprintf("%s ×%d", x, n[x]))
		} else {
			partes = append(partes, x)
		}
	}
	return strings.Join(partes, ", ")
}

func textoEquipo(c *model.Cirugia) string {
	n, nombres := map[string]int{}, []string{}
	for _, e := range c.Equipos {
		if n[e.Nombre] == 0 {
			nombres = append(nombres, e.Nombre)
		}
		n[e.Nombre]++
	}
	return conCantidad(nombres, n)
}

// textoUnidades: las claves de las unidades asignadas (cambian aunque el modelo no).
func textoUnidades(c *model.Cirugia) string {
	claves := []string{}
	for _, e := range c.Equipos {
		if e.UnidadClave != nil {
			claves = append(claves, *e.UnidadClave)
		}
	}
	sort.Strings(claves)
	return strings.Join(claves, ", ")
}

func textoInsumos(c *model.Cirugia) string {
	xs := make([]string, 0, len(c.Insumos))
	for _, i := range c.Insumos {
		xs = append(xs, fmt.Sprintf("%s ×%d", i.Descripcion, i.Piezas))
	}
	sort.Strings(xs)
	return strings.Join(xs, ", ")
}

func textoPersonal(c *model.Cirugia) string {
	xs := make([]string, 0, len(c.Personal))
	for _, p := range c.Personal {
		xs = append(xs, p.Nombre)
	}
	sort.Strings(xs)
	return strings.Join(xs, ", ")
}

// CambiosReprogramacion compara la ficha antes y después de reprogramar y
// devuelve solo lo que cambió, en el orden en que se lee la ficha.
func CambiosReprogramacion(antes, despues *model.Cirugia) []model.CambioHistorial {
	datos := []struct{ campo, etiqueta, a, d string }{
		{"fecha", "Fecha", FechaTexto(antes.Fecha), FechaTexto(despues.Fecha)},
		{"horario", "Horario de la cirugía", rango(antes.Inicio, " – ", antes.Fin), rango(despues.Inicio, " – ", despues.Fin)},
		{"ventana", "Entrega → devolución", rango(antes.Entrega, " → ", antes.Devolucion), rango(despues.Entrega, " → ", despues.Devolucion)},
		{"procedimiento", "Procedimiento", antes.Procedimiento.Nombre, despues.Procedimiento.Nombre},
		{"hospital", "Hospital", antes.Hospital.Nombre, despues.Hospital.Nombre},
		{"doctor", "Doctor", antes.Doctor.Nombre, despues.Doctor.Nombre},
		{"personal", "Personal", textoPersonal(antes), textoPersonal(despues)},
		{"equipo", "Equipo", textoEquipo(antes), textoEquipo(despues)},
		{"unidades", "Unidades", textoUnidades(antes), textoUnidades(despues)},
		{"insumos", "Insumos", textoInsumos(antes), textoInsumos(despues)},
		{"cotizacion", "Cotización inicial", dineroPesos(antes.CotizacionInicial.Total), dineroPesos(despues.CotizacionInicial.Total)},
	}
	out := []model.CambioHistorial{}
	for _, x := range datos {
		if x.a != x.d {
			out = append(out, cambio(x.campo, x.etiqueta, x.a, x.d))
		}
	}
	return out
}

// textoGasto: "Traslado · $800.00 (cobrable)".
func textoGasto(g *model.Gasto) string {
	s := g.Concepto + " · " + dineroPesos(g.Monto)
	if g.Cobrable {
		s += " (cobrable)"
	}
	return s
}

func siNo(b bool) string {
	if b {
		return "Sí"
	}
	return "No"
}

// CambiosGasto: lo que cambió al editar un gasto.
func CambiosGasto(antes, despues *model.Gasto) []model.CambioHistorial {
	datos := []struct{ campo, etiqueta, a, d string }{
		{"concepto", "Concepto", antes.Concepto, despues.Concepto},
		{"categoria", "Categoría", antes.Categoria.Nombre, despues.Categoria.Nombre},
		{"monto", "Monto", dineroPesos(antes.Monto), dineroPesos(despues.Monto)},
		{"fecha", "Fecha", FechaTexto(antes.Fecha), FechaTexto(despues.Fecha)},
		{"cobrable", "Cobrable", siNo(antes.Cobrable), siNo(despues.Cobrable)},
	}
	out := []model.CambioHistorial{}
	for _, x := range datos {
		if x.a != x.d {
			out = append(out, cambio(x.campo, x.etiqueta, x.a, x.d))
		}
	}
	return out
}

// rango une dos horas HH:MM sin el cero inicial: "9:00 – 12:00".
func rango(a, sep, b string) string {
	sinCero := func(h string) string {
		if len(h) == 5 && h[0] == '0' {
			return h[1:]
		}
		return h
	}
	return sinCero(a) + sep + sinCero(b)
}
