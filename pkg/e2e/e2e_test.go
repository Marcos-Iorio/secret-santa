package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	pub "amigo-invisible/api"
	adm "amigo-invisible/api/admin"
	"amigo-invisible/pkg/santa"
)

// fakeUpstash imita la API REST de Upstash para los comandos que usa la app.
func fakeUpstash(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	kv := map[string]string{}
	hs := map[string]map[string]string{}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, `{"error":"unauthorized"}`, 401)
			return
		}
		var a []string
		var raw []any
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &raw)
		for _, x := range raw {
			a = append(a, x.(string))
		}
		mu.Lock()
		defer mu.Unlock()
		var res any
		switch strings.ToUpper(a[0]) {
		case "GET":
			if v, ok := kv[a[1]]; ok {
				res = v
			}
		case "SET":
			if len(a) > 3 && a[3] == "NX" {
				if _, ok := kv[a[1]]; ok {
					break
				}
			}
			kv[a[1]] = a[2]
			res = "OK"
		case "DEL":
			n := 0
			for _, k := range a[1:] {
				if _, ok := kv[k]; ok {
					n++
				}
				delete(kv, k)
				if _, ok := hs[k]; ok {
					n++
				}
				delete(hs, k)
			}
			res = n
		case "HGETALL":
			flat := []string{}
			for f, v := range hs[a[1]] {
				flat = append(flat, f, v)
			}
			res = flat
		case "HSETNX":
			if hs[a[1]] == nil {
				hs[a[1]] = map[string]string{}
			}
			if _, ok := hs[a[1]][a[2]]; ok {
				res = 0
			} else {
				hs[a[1]][a[2]] = a[3]
				res = 1
			}
		default:
			t.Errorf("comando no soportado: %v", a)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": res})
	}))
}

func call(h http.HandlerFunc, method, body string, cookies ...*http.Cookie) (int, string, []*http.Cookie) {
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	res := rec.Result()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b), res.Cookies()
}

func TestFlow(t *testing.T) {
	srv := fakeUpstash(t)
	defer srv.Close()
	t.Setenv("KV_REST_API_URL", srv.URL)
	t.Setenv("KV_REST_API_TOKEN", "tok")
	t.Setenv("ADMIN_PASSWORD", "navidad")
	t.Setenv("GMAIL_USER", "")

	// Seguridad del panel
	if c, _, _ := call(adm.AdminState, "GET", ""); c != 401 {
		t.Fatalf("admin sin sesión debe dar 401, dio %d", c)
	}
	if c, _, _ := call(pub.State, "POST", ""); c != 405 {
		t.Fatalf("método incorrecto debe dar 405, dio %d", c)
	}
	if c, _, _ := call(adm.Login, "POST", `{"password":"mal"}`); c != 401 {
		t.Fatalf("login mal debe dar 401, dio %d", c)
	}
	c, _, ck := call(adm.Login, "POST", `{"password":"navidad"}`)
	if c != 200 || len(ck) == 0 || !ck[0].HttpOnly {
		t.Fatalf("login ok: %d %v", c, ck)
	}
	sess := ck[0]

	// Lista y ajustes
	list := `{"people":[{"id":"a","name":"Marcos Siorio"},{"id":"b","name":"Ana Pereyra"},{"id":"c","name":"Diego Romero"},{"id":"d","name":"Lucía Fernández"},{"id":"e","name":"Sofía Alonso"}]}`
	if c, b, _ := call(adm.People, "PUT", `{"people":[{"id":"a","name":"X"},{"id":"b","name":"x "}]}`, sess); c != 400 {
		t.Fatalf("nombres repetidos deben dar 400: %d %s", c, b)
	}
	if c, b, _ := call(adm.People, "PUT", list, sess); c != 200 {
		t.Fatalf("guardar lista: %d %s", c, b)
	}
	if c, b, _ := call(adm.Settings, "PUT", `{"year":2027,"minAmount":40000,"eventDate":"2027-12-25"}`, sess); c != 200 {
		t.Fatalf("guardar ajustes: %d %s", c, b)
	}
	if c, b, _ := call(adm.Settings, "PUT", `{"year":1,"minAmount":40000,"eventDate":"2027-12-25"}`, sess); c != 400 {
		t.Fatalf("año inválido: %d %s", c, b)
	}
	_, st, _ := call(pub.State, "GET", "")
	if !strings.Contains(st, `"year":2027`) || !strings.Contains(st, `"minAmount":40000`) || !strings.Contains(st, `"started":false`) {
		t.Fatalf("estado público: %s", st)
	}

	// Cruces: solo organizador, y vacío antes de que empiece el sorteo
	if c, _, _ := call(adm.Cruces, "GET", ""); c != 401 {
		t.Fatalf("cruces sin sesión debe dar 401, dio %d", c)
	}
	if c, b, _ := call(adm.Cruces, "GET", "", sess); c != 200 || !strings.Contains(b, `"started":false`) || !strings.Contains(b, `"pairs":[]`) {
		t.Fatalf("cruces antes del sorteo: %d %s", c, b)
	}

	// Validaciones del sorteo
	if c, _, _ := call(pub.Draw, "POST", `{"name":"Pepe Gomez","email":"p@x.com"}`); c != 400 {
		t.Fatalf("nombre inexistente debe dar 400, dio %d", c)
	}
	if c, _, _ := call(pub.Draw, "POST", `{"name":"Ana Pereyra","email":"nope"}`); c != 400 {
		t.Fatalf("email inválido debe dar 400, dio %d", c)
	}

	// Sorteo concurrente de los 5 (sin tildes ni mayúsculas)
	people := []struct{ name, email string }{
		{"marcos siorio", "m@x.com"}, {"ANA PEREYRA", "a@x.com"}, {"Diego Romero", "d@x.com"},
		{"Lucia Fernandez", "l@x.com"}, {"Sofia Alonso", "s@x.com"},
	}
	canon := map[string]string{"marcos siorio": "Marcos Siorio", "ANA PEREYRA": "Ana Pereyra", "Diego Romero": "Diego Romero", "Lucia Fernandez": "Lucía Fernández", "Sofia Alonso": "Sofía Alonso"}
	results := make([]struct{ From, To string }, len(people))
	var wg sync.WaitGroup
	for i, p := range people {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, b, _ := call(pub.Draw, "POST", `{"name":"`+p.name+`","email":"`+p.email+`"}`)
			if c != 200 {
				t.Errorf("sorteo %s: %d %s", p.name, c, b)
				return
			}
			_ = json.Unmarshal([]byte(b), &results[i])
		}()
	}
	wg.Wait()

	next := map[string]string{}
	got := map[string]bool{}
	for i, r := range results {
		if r.From != canon[people[i].name] {
			t.Fatalf("from inesperado: %+v", r)
		}
		if r.From == r.To {
			t.Fatalf("%s se tocó a sí mismo", r.From)
		}
		if got[r.To] {
			t.Fatalf("%s le tocó a dos personas", r.To)
		}
		got[r.To] = true
		next[r.From] = r.To
	}
	// los 5 reciben a alguien distinto: es una permutación completa
	if len(got) != 5 || len(next) != 5 {
		t.Fatalf("deberían ser 5 cruces distintos: dan=%d reciben=%d", len(next), len(got))
	}

	// La vista de cruces del admin coincide exactamente con lo que vio cada persona
	_, cb, _ := call(adm.Cruces, "GET", "", sess)
	var cr struct {
		Started bool
		Pairs   []struct {
			From, To string
			Done     bool
		}
	}
	_ = json.Unmarshal([]byte(cb), &cr)
	if !cr.Started || len(cr.Pairs) != 5 {
		t.Fatalf("cruces después del sorteo: %s", cb)
	}
	for _, p := range cr.Pairs {
		if next[p.From] != p.To || !p.Done {
			t.Fatalf("el cruce %s→%s no coincide con lo sorteado (%s)", p.From, p.To, next[p.From])
		}
	}

	// Repetir y bloqueos
	c, b, _ := call(pub.Draw, "POST", `{"name":"Ana Pereyra","email":"a@x.com"}`)
	var again struct {
		To      string
		Already bool
	}
	_ = json.Unmarshal([]byte(b), &again)
	if c != 200 || !again.Already || again.To != next["Ana Pereyra"] {
		t.Fatalf("repetir debe mostrar lo mismo: %d %s", c, b)
	}
	if c, _, _ := call(pub.Draw, "POST", `{"name":"Ana Pereyra","email":"otro@x.com"}`); c != 409 {
		t.Fatalf("otro email debe dar 409, dio %d", c)
	}
	if c, _, _ := call(adm.People, "PUT", list, sess); c != 409 {
		t.Fatalf("lista bloqueada debe dar 409, dio %d", c)
	}

	// Ni el estado público ni el del admin filtran los cruces
	_, pubState, _ := call(pub.State, "GET", "")
	_, admState, _ := call(adm.AdminState, "GET", "", sess)
	for _, s := range []string{pubState, admState} {
		if strings.Contains(s, "assign") || strings.Contains(s, `"to"`) {
			t.Fatalf("filtra cruces: %s", s)
		}
		if strings.Count(s, `"done":true`) != 5 {
			t.Fatalf("deberían figurar 5 hechos: %s", s)
		}
	}

	// Reiniciar
	if c, _, _ := call(adm.Reset, "POST", "", sess); c != 200 {
		t.Fatalf("reset: %d", c)
	}
	_, st, _ = call(pub.State, "GET", "")
	if !strings.Contains(st, `"started":false`) || strings.Contains(st, `"done":true`) {
		t.Fatalf("después de reiniciar: %s", st)
	}

	// Logout invalida la cookie del navegador
	_, _, ck = call(adm.Logout, "POST", "", sess)
	if len(ck) == 0 || ck[0].MaxAge >= 0 {
		t.Fatalf("logout debe borrar la cookie: %v", ck)
	}
}

func TestHelpers(t *testing.T) {
	if got := santa.FormatMoney(40000); got != "$ 40.000" {
		t.Fatalf("FormatMoney: %q", got)
	}
	if got := santa.FormatMoney(1250000); got != "$ 1.250.000" {
		t.Fatalf("FormatMoney: %q", got)
	}
	if got := santa.FormatMoney(0); got != "$ 0" {
		t.Fatalf("FormatMoney: %q", got)
	}
	if santa.Norm("  Lucía   FERNÁNDEZ ") != "lucia fernandez" {
		t.Fatal("Norm")
	}
}
