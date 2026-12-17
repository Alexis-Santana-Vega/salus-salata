package repository

import (
	"context"
	"time"

	"salus/backend/internal/model"
)

type Auditoria struct{ db DBTX }

func NewAuditoria(db DBTX) *Auditoria { return &Auditoria{db: db} }

// Registrar guarda un evento de acceso. usuarioID va en cero si no se conoce (queda NULL).
func (r *Auditoria) Registrar(ctx context.Context, evento string, usuarioID model.ID, ident string, o model.Origen, ahora time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO AUDITORIA_ACCESO (ID, FECHA, EVENTO, USUARIO_ID, IDENTIFICADOR, IP, USER_AGENT)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		model.NuevoID(), ahora, evento, usuarioID, recortar(ident, 254), recortar(o.IP, 45), recortar(o.UserAgent, 255))
	return err
}

// FallidoN devuelve la fecha del intento fallido número n (desde 0, del más
// viejo al más nuevo) desde un instante, por identificador o por IP. Sirve
// para saber cuándo vence el bloqueo de la ventana deslizante.
func (r *Auditoria) FallidoN(ctx context.Context, porIP bool, valor string, desde time.Time, n int) (time.Time, error) {
	col, largo := "IDENTIFICADOR", 254
	if porIP {
		col, largo = "IP", 45
	}
	var f time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT FECHA FROM AUDITORIA_ACCESO
		WHERE `+col+` = ? AND FECHA >= ? AND EVENTO = ?
		ORDER BY FECHA OFFSET ? ROWS FETCH NEXT 1 ROW ONLY`,
		recortar(valor, largo), desde, model.EventoLoginFallido, n).Scan(&f)
	return f, err
}

// FallidosDesde cuenta intentos fallidos para un identificador y para una IP
// desde un instante dado. Usa los índices (IDENTIFICADOR, FECHA) e (IP, FECHA).
func (r *Auditoria) FallidosDesde(ctx context.Context, ident, ip string, desde time.Time) (porIdent, porIP int, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM AUDITORIA_ACCESO
		    WHERE IDENTIFICADOR = ? AND FECHA >= ? AND EVENTO = ?),
		  (SELECT COUNT(*) FROM AUDITORIA_ACCESO
		    WHERE IP = ? AND FECHA >= ? AND EVENTO = ?)
		FROM RDB$DATABASE`,
		recortar(ident, 254), desde, model.EventoLoginFallido,
		recortar(ip, 45), desde, model.EventoLoginFallido).Scan(&porIdent, &porIP)
	return porIdent, porIP, err
}
