package handler

import (
	"net/http"

	"amigo-invisible/internal/santa"
)

// POST /api/admin/reset — borra el sorteo y los registros de quién ya sorteó.
func Reset(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPost) || !santa.Admin(w, r) {
		return
	}
	if err := santa.ResetDraw(); err != nil {
		santa.Fail(w, http.StatusInternalServerError, "No pudimos reiniciar el sorteo.")
		return
	}
	santa.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
