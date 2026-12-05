package handler

import (
	"net/http"

	"amigo-invisible/pkg/santa"
)

// GET /api/state — estado público. Nunca incluye quién le tocó a quién.
func State(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodGet) {
		return
	}
	people, err1 := santa.GetPeople()
	settings, err2 := santa.GetSettings()
	claims, err3 := santa.GetClaims()
	assign, err4 := santa.GetAssign()
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		santa.LogErr("GET /api/state", err1, err2, err3, err4)
		santa.Fail(w, http.StatusInternalServerError, "No pudimos leer la base de datos.")
		return
	}
	santa.JSON(w, http.StatusOK, map[string]any{
		"settings": settings,
		"started":  assign != nil,
		"people":   santa.Views(people, claims),
	})
}
