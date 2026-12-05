package handler

import (
	"errors"
	"net/http"

	"amigo-invisible/pkg/santa"
)

// POST /api/admin/resend — {id}. Reenvía a esa persona su mail del resultado, sin
// mostrarle al organizador a quién le tocó.
func Resend(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPost) || !santa.Admin(w, r) {
		return
	}
	var in struct {
		ID string `json:"id"`
	}
	if !santa.ReadJSON(w, r, &in) || in.ID == "" {
		santa.Fail(w, http.StatusBadRequest, "Datos inválidos.")
		return
	}
	switch err := santa.ResendResult(in.ID); {
	case err == nil:
		santa.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	case errors.Is(err, santa.ErrNotDrawn):
		santa.Fail(w, http.StatusConflict, err.Error())
	case errors.Is(err, santa.ErrSend):
		santa.Fail(w, http.StatusBadGateway, err.Error())
	default:
		santa.LogErr("POST /api/admin/resend", err)
		santa.Fail(w, http.StatusInternalServerError, "No pudimos leer la base de datos.")
	}
}
