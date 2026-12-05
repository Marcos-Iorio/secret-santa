package handler

import (
	"net/http"
	"time"

	"amigo-invisible/internal/santa"
)

// POST /api/admin/login — {password}
func Login(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPost) {
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	santa.ReadJSON(w, r, &in)
	if !santa.PasswordOK(in.Password) {
		time.Sleep(600 * time.Millisecond) // frena el prueba y error
		santa.Fail(w, http.StatusUnauthorized, "Contraseña incorrecta.")
		return
	}
	santa.StartSession(w, r)
	santa.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
