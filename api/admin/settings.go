package handler

import (
	"math"
	"net/http"
	"time"

	"amigo-invisible/pkg/santa"
)

// PUT /api/admin/settings — {year, minAmount, eventDate}
func Settings(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPut) || !santa.Admin(w, r) {
		return
	}
	var in struct {
		Year      float64 `json:"year"`
		MinAmount float64 `json:"minAmount"`
		EventDate string  `json:"eventDate"`
	}
	if !santa.ReadJSON(w, r, &in) {
		santa.Fail(w, http.StatusBadRequest, "Datos inválidos.")
		return
	}
	if in.Year != math.Trunc(in.Year) || in.Year < 2000 || in.Year > 2100 {
		santa.Fail(w, http.StatusBadRequest, "El año no es válido.")
		return
	}
	if math.IsNaN(in.MinAmount) || in.MinAmount < 0 || in.MinAmount > 1_000_000_000 {
		santa.Fail(w, http.StatusBadRequest, "El monto mínimo no es válido.")
		return
	}
	if _, err := time.Parse("2006-01-02", in.EventDate); err != nil {
		santa.Fail(w, http.StatusBadRequest, "La fecha del intercambio no es válida.")
		return
	}
	s := santa.Settings{Year: int(in.Year), MinAmount: int(math.Round(in.MinAmount)), EventDate: in.EventDate}
	if err := santa.SetSettings(s); err != nil {
		santa.Fail(w, http.StatusInternalServerError, "No pudimos guardar.")
		return
	}
	santa.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
