package handler

import (
	"net/http"
	"sort"

	"amigo-invisible/pkg/santa"
)

// GET /api/admin/cruces — solo organizador. Es el ÚNICO endpoint que devuelve quién le
// toca a quién; el panel normal nunca lo llama, solo la página /admin/sorteo cuando
// el organizador elige mostrarlos.
func Cruces(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodGet) || !santa.Admin(w, r) {
		return
	}
	people, err1 := santa.GetPeople()
	claims, err2 := santa.GetClaims()
	assign, err3 := santa.GetAssign()
	if err1 != nil || err2 != nil || err3 != nil {
		santa.LogErr("GET /api/admin/cruces", err1, err2, err3)
		santa.Fail(w, http.StatusInternalServerError, "No pudimos leer la base de datos.")
		return
	}

	type pair struct {
		From string `json:"from"`
		To   string `json:"to"`
		Done bool   `json:"done"`
	}
	names := make(map[string]string, len(people))
	for _, p := range people {
		names[p.ID] = p.Name
	}
	pairs := []pair{}
	for _, p := range people {
		to, ok := assign[p.ID]
		if !ok {
			continue
		}
		_, done := claims[p.ID]
		pairs = append(pairs, pair{From: p.Name, To: names[to], Done: done})
	}
	sort.Slice(pairs, func(i, j int) bool { return santa.Norm(pairs[i].From) < santa.Norm(pairs[j].From) })

	santa.JSON(w, http.StatusOK, map[string]any{"started": assign != nil, "pairs": pairs})
}
