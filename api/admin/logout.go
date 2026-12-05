package handler

import (
	"net/http"

	"amigo-invisible/internal/santa"
)

// POST /api/admin/logout
func Logout(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPost) {
		return
	}
	santa.EndSession(w, r)
	santa.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
