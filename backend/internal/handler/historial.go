package handler

import (
	"github.com/gofiber/fiber/v3"
)

// Historial: GET /api/v1/cirugias/{id}/historial?pageSize=&cursor=
// (Sysadmin y Admin). Lo más reciente primero, por cursor.
func (h CirugiasHandler) Historial(c fiber.Ctx) error {
	id, err := idCirugia(c)
	if err != nil {
		return err
	}
	fl := filtros{c: c}
	limite, despues := fl.cursor()
	if err := fl.err(); err != nil {
		return err
	}
	items, sig, err := h.Svc.Historial(c.Context(), id, limite, despues)
	if err != nil {
		return errorCirugia(err)
	}
	return listaCursor(c, items, limite, sig)
}
