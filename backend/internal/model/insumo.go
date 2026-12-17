package model

import "time"

// Unidades de insumo (lista cerrada, igual al CHECK de la tabla INSUMO).
const (
	UnidadPieza   = "PIEZA"
	UnidadCaja    = "CAJA"
	UnidadPaquete = "PAQUETE"
)

// Estado del stock: SIN (0), BAJO (menor al mínimo) u OK (misma regla del dashboard).
const (
	StockSin  = "SIN"
	StockBajo = "BAJO"
	StockOK   = "OK"
)

// EstadoStock aplica la regla: sin stock primero, luego bajo el mínimo.
func EstadoStock(stock, minimo int) string {
	switch {
	case stock == 0:
		return StockSin
	case stock < minimo:
		return StockBajo
	}
	return StockOK
}

// Insumo es un consumible desechable que se controla por stock.
type Insumo struct {
	ID            ID            `json:"id"`
	Clave         string        `json:"clave"`
	Descripcion   string        `json:"descripcion"`
	Unidad        string        `json:"unidad"`
	Precio        float64       `json:"precio"`
	CodigoBarras  string        `json:"codigoBarras"`
	StockActual   int           `json:"stockActual"`
	StockMinimo   int           `json:"stockMinimo"`
	BajoMinimo    bool          `json:"bajoMinimo"` // stock actual menor al mínimo
	Activo        bool          `json:"activo"`
	CreadoEn      time.Time     `json:"creadoEn"`
	ActualizadoEn time.Time     `json:"actualizadoEn"`
	Apartado      int           `json:"apartado"`   // piezas pedidas en cirugías programadas
	Disponible    int           `json:"disponible"` // stock actual − apartado
	TipoMaterial  *Ref          `json:"tipoMaterial"`
	Notas         *string       `json:"notas"`
	Proveedor     *ProveedorRef `json:"proveedor"`
	Entradas      int           `json:"entradas"` // suma de las entradas
	Usadas        int           `json:"usadas"`   // salidas − retornos
	Estado        string        `json:"estado"`   // SIN, BAJO u OK
}

// Tipos de movimiento de insumo (igual al CHECK de MOVIMIENTO_INSUMO).
const (
	MovEntrada = "ENTRADA"
	MovSalida  = "SALIDA"
	MovRetorno = "RETORNO"
	MovAjuste  = "AJUSTE"
)

// MovimientoInsumo: cantidad con signo y el saldo que dejó. Usuario es
// "Sistema" en la carga inicial.
type MovimientoInsumo struct {
	ID          ID        `json:"id"`
	InsumoID    ID        `json:"insumoId"`
	Clave       string    `json:"clave"`
	Descripcion string    `json:"descripcion"`
	Tipo        string    `json:"tipo"`
	Cantidad    int       `json:"cantidad"`
	Saldo       int       `json:"saldo"`
	CirugiaID   *ID       `json:"cirugiaId"`
	Folio       *string   `json:"folio"`
	Nota        *string   `json:"nota"`
	Fecha       time.Time `json:"fecha"`
	Usuario     string    `json:"usuario"`
	Metodo      *string   `json:"metodo"` // solo entradas desde la Fase 8: MANUAL o ESCANEO
}

// ResumenInventario: mosaicos del inventario.
type ResumenInventario struct {
	Insumos    int            `json:"insumos"` // activos
	Piezas     int            `json:"piezas"`  // suma del stock de los activos
	BajoMinimo ConteoClaves   `json:"bajoMinimo"`
	SinStock   ConteoClaves   `json:"sinStock"`
	Mes        MovimientosMes `json:"mes"`
}

// ConteoClaves: cuántos y hasta 3 claves de ejemplo.
type ConteoClaves struct {
	Total  int      `json:"total"`
	Claves []string `json:"claves"`
}

// MovimientosMes: piezas retornadas y llevadas desde el día 1 del mes (México).
type MovimientosMes struct {
	Desde      string `json:"desde"`
	Retornadas int    `json:"retornadas"`
	Llevadas   int    `json:"llevadas"`
}
