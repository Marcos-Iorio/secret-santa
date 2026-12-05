package handler

import (
	"net/http"
	"strings"

	"amigo-invisible/pkg/santa"
)

// POST /api/draw — {name, email}. Asigna (una sola vez) y manda el mail.
func Draw(w http.ResponseWriter, r *http.Request) {
	if !santa.Method(w, r, http.MethodPost) {
		return
	}
	var in struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	santa.ReadJSON(w, r, &in)
	email := strings.ToLower(strings.TrimSpace(in.Email))

	if santa.Norm(in.Name) == "" {
		santa.Fail(w, http.StatusBadRequest, "Elegí tu nombre de la lista.")
		return
	}
	if !santa.IsEmail(email) {
		santa.Fail(w, http.StatusBadRequest, "Ingresá un email válido.")
		return
	}

	people, err := santa.GetPeople()
	if err != nil {
		santa.LogErr("POST /api/draw", err)
		santa.Fail(w, http.StatusInternalServerError, "No pudimos leer la base de datos.")
		return
	}
	var me *santa.Person
	for i := range people {
		if santa.Norm(people[i].Name) == santa.Norm(in.Name) {
			me = &people[i]
			break
		}
	}
	if me == nil {
		santa.Fail(w, http.StatusBadRequest, "No encontramos ese nombre. Elegilo de la lista de participantes.")
		return
	}
	if len(people) < 2 {
		santa.Fail(w, http.StatusBadRequest, "Todavía no hay suficientes participantes.")
		return
	}

	assign, err := santa.EnsureAssign(people)
	if err != nil || assign == nil {
		santa.Fail(w, http.StatusInternalServerError, "Hubo un problema con el sorteo. Avisale al organizador.")
		return
	}
	var target *santa.Person
	for i := range people {
		if people[i].ID == assign[me.ID] {
			target = &people[i]
			break
		}
	}
	if target == nil {
		santa.Fail(w, http.StatusInternalServerError, "Hubo un problema con el sorteo. Avisale al organizador.")
		return
	}

	first, stored, err := santa.Claim(me.ID, email)
	if err != nil {
		santa.Fail(w, http.StatusInternalServerError, "No pudimos guardar tu sorteo. Probá de nuevo.")
		return
	}
	if !first && stored != email {
		santa.Fail(w, http.StatusConflict, "Este nombre ya sorteó con otro email.")
		return
	}

	settings, _ := santa.GetSettings()
	emailed := false
	if first {
		emailed = santa.SendResultEmail(email, me.Name, target.Name, settings)
	}

	santa.JSON(w, http.StatusOK, map[string]any{
		"from":     me.Name,
		"to":       target.Name,
		"email":    email,
		"emailed":  emailed,
		"already":  !first,
		"settings": settings,
	})
}
