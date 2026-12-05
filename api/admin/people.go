package handler

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"amigo-invisible/internal/santa"
)

// PUT /api/admin/people — {people:[{id,name}]}. Solo antes de que empiece el sorteo.
func People(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPut) || !santa.Admin(w, r) {
		return
	}
	assign, err := santa.GetAssign()
	if err != nil {
		santa.Fail(w, http.StatusInternalServerError, "No pudimos leer la base de datos.")
		return
	}
	if assign != nil {
		santa.Fail(w, http.StatusConflict, "El sorteo ya empezó. Reiniciá el sorteo para cambiar la lista.")
		return
	}

	var in struct {
		People []santa.Person `json:"people"`
	}
	if !santa.ReadJSON(w, r, &in) || in.People == nil {
		santa.Fail(w, http.StatusBadRequest, "Datos inválidos.")
		return
	}
	if len(in.People) > 200 {
		santa.Fail(w, http.StatusBadRequest, "Demasiados participantes.")
		return
	}

	seen := map[string]bool{}
	ids := map[string]bool{}
	clean := make([]santa.Person, 0, len(in.People))
	for _, p := range in.People {
		name := strings.Join(strings.Fields(p.Name), " ")
		if p.ID == "" || len(p.ID) > 64 || name == "" {
			santa.Fail(w, http.StatusBadRequest, "Hay un nombre vacío. Completalo o borralo.")
			return
		}
		if utf8.RuneCountInString(name) > 80 {
			santa.Fail(w, http.StatusBadRequest, "Un nombre es demasiado largo.")
			return
		}
		key := santa.Norm(name)
		if seen[key] {
			santa.Fail(w, http.StatusBadRequest, fmt.Sprintf("El nombre %q está repetido.", name))
			return
		}
		if ids[p.ID] {
			santa.Fail(w, http.StatusBadRequest, "Datos inválidos.")
			return
		}
		seen[key], ids[p.ID] = true, true
		clean = append(clean, santa.Person{ID: p.ID, Name: name})
	}

	if err := santa.SetPeople(clean); err != nil {
		santa.Fail(w, http.StatusInternalServerError, "No pudimos guardar la lista.")
		return
	}
	santa.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
