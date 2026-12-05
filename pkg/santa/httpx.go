package santa

import (
	"encoding/json"
	"log"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// LogErr escribe en los logs de Vercel (Runtime Logs) el error real de la base de datos.
func LogErr(where string, errs ...error) {
	for _, err := range errs {
		if err != nil {
			log.Printf("%s: %v", where, err)
		}
	}
}

func Fail(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// Method devuelve false (y responde 405) si el método no es el esperado.
func Method(w http.ResponseWriter, r *http.Request, want string) bool {
	if r.Method != want {
		w.Header().Set("Allow", want)
		Fail(w, http.StatusMethodNotAllowed, "Método no permitido")
		return false
	}
	return true
}

// Admin responde 401 y devuelve false si no hay sesión de organizador.
func Admin(w http.ResponseWriter, r *http.Request) bool {
	if !IsAdmin(r) {
		Fail(w, http.StatusUnauthorized, "No autorizado")
		return false
	}
	return true
}

func ReadJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v) == nil
}

// PersonView es lo único de cada persona que se muestra: nunca quién le tocó a quién.
type PersonView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"done"`
}

func Views(people []Person, claims map[string]string) []PersonView {
	out := make([]PersonView, len(people))
	for i, p := range people {
		_, done := claims[p.ID]
		out[i] = PersonView{ID: p.ID, Name: p.Name, Done: done}
	}
	return out
}
