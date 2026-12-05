package handler

import (
	"net/http"
	"time"

	"amigo-invisible/pkg/santa"
)

// GET /api/cron/reminders — lo llama el cron de Vercel todos los días (ver vercel.json).
// Desde 7 días antes del intercambio manda "YA FALTA POCO" a quienes ya sortearon,
// una sola vez por persona. Solo acepta pedidos con CRON_SECRET.
func Reminders(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodGet) {
		return
	}
	if !santa.CronOK(r) {
		santa.Fail(w, http.StatusUnauthorized, "No autorizado")
		return
	}
	res, err := santa.RunReminders(time.Now())
	if err != nil {
		santa.LogErr("GET /api/cron/reminders", err)
		santa.Fail(w, http.StatusInternalServerError, "No pudimos leer la base de datos.")
		return
	}
	santa.JSON(w, http.StatusOK, res)
}
