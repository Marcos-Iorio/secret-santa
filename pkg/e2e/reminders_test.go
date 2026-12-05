package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pub "amigo-invisible/api"
	adm "amigo-invisible/api/admin"
	cron "amigo-invisible/api/cron"
)

func callAuth(h http.HandlerFunc, auth string) (int, string) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	res := rec.Result()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

type cronRes struct {
	InWindow              bool
	Sent, Failed, Already int
}

func TestRecordatoriosYReenvio(t *testing.T) {
	srv := fakeUpstash(t)
	defer srv.Close()
	addr, _, all := fakeSMTP(t)
	t.Setenv("KV_REST_API_URL", srv.URL)
	t.Setenv("KV_REST_API_TOKEN", "tok")
	t.Setenv("ADMIN_PASSWORD", "navidad")
	t.Setenv("CRON_SECRET", "s3cret")
	t.Setenv("SMTP_ADDR", addr)
	t.Setenv("GMAIL_USER", "yo@gmail.com")
	t.Setenv("GMAIL_APP_PASSWORD", "clave")

	_, _, ck := call(adm.Login, "POST", `{"password":"navidad"}`)
	sess := ck[0]
	list := `{"people":[{"id":"a","name":"Ana Pereyra"},{"id":"b","name":"Diego Romero"},{"id":"c","name":"Lucía Fernández"},{"id":"d","name":"Sofía Alonso"},{"id":"e","name":"Martín Gómez"}]}`
	if c, b, _ := call(adm.People, "PUT", list, sess); c != 200 {
		t.Fatalf("lista: %d %s", c, b)
	}

	art := time.FixedZone("ART", -3*3600)
	setDate := func(days int) {
		d := time.Now().In(art).AddDate(0, 0, days).Format("2006-01-02")
		body := `{"year":2027,"minAmount":40000,"eventDate":"` + d + `"}`
		if c, b, _ := call(adm.Settings, "PUT", body, sess); c != 200 {
			t.Fatalf("settings: %d %s", c, b)
		}
	}
	setDate(30) // todavía falta mucho: fuera de la ventana de recordatorio

	target := map[string]string{} // email → a quién le toca
	emails := map[string]string{"Ana Pereyra": "ana@x.com", "Diego Romero": "diego@x.com", "Lucía Fernández": "lucia@x.com", "Sofía Alonso": "sofia@x.com"}
	draw := func(name string) {
		c, b, _ := call(pub.Draw, "POST", `{"name":"`+name+`","email":"`+emails[name]+`"}`)
		var r struct{ To string }
		_ = json.Unmarshal([]byte(b), &r)
		if c != 200 || r.To == "" {
			t.Fatalf("sorteo de %s: %d %s", name, c, b)
		}
		target[emails[name]] = r.To
	}
	for _, n := range []string{"Ana Pereyra", "Diego Romero", "Lucía Fernández"} {
		draw(n)
	}
	baseline := len(all()) // los 3 mails de resultado del sorteo

	// El cron solo acepta el secreto correcto
	if c, _ := callAuth(cron.Reminders, ""); c != 401 {
		t.Fatalf("cron sin secreto debe dar 401, dio %d", c)
	}
	if c, _ := callAuth(cron.Reminders, "Bearer otra"); c != 401 {
		t.Fatalf("cron con secreto malo debe dar 401, dio %d", c)
	}

	// Fuera de la ventana no manda nada
	c, b := callAuth(cron.Reminders, "Bearer s3cret")
	var r cronRes
	_ = json.Unmarshal([]byte(b), &r)
	if c != 200 || r.InWindow || r.Sent != 0 || len(all()) != baseline {
		t.Fatalf("fuera de ventana no debe enviar: %d %s (mails=%d)", c, b, len(all())-baseline)
	}

	// Una semana antes: manda a los 3 que ya sortearon, con el nombre correcto
	setDate(3)
	c, b = callAuth(cron.Reminders, "Bearer s3cret")
	r = cronRes{}
	_ = json.Unmarshal([]byte(b), &r)
	if c != 200 || !r.InWindow || r.Sent != 3 || r.Failed != 0 {
		t.Fatalf("recordatorio: %d %s", c, b)
	}
	sent := all()[baseline:]
	if len(sent) != 3 {
		t.Fatalf("esperaba 3 mails, hay %d", len(sent))
	}
	for _, m := range sent {
		subj, to, bodies := decodeMail(t, m.data)
		if !strings.Contains(strings.ToLower(subj), "falta poco") {
			t.Fatalf("asunto: %q", subj)
		}
		want := target[to]
		if want == "" {
			t.Fatalf("mail a un destinatario inesperado: %s", to)
		}
		for _, body := range bodies {
			for _, s := range []string{"YA FALTA POCO", want, "$ 40.000", "Recordá que le tenés que regalar a"} {
				if !strings.Contains(body, s) {
					t.Fatalf("falta %q en el mail a %s: %s", s, to, body)
				}
			}
		}
	}

	// No se repite a quien ya lo recibió, pero sí llega a quien sortea después
	_, b = callAuth(cron.Reminders, "Bearer s3cret")
	r = cronRes{}
	_ = json.Unmarshal([]byte(b), &r)
	if r.Sent != 0 || r.Already != 3 {
		t.Fatalf("segunda corrida no debe repetir: %s", b)
	}
	draw("Sofía Alonso")
	n := len(all())
	_, b = callAuth(cron.Reminders, "Bearer s3cret")
	r = cronRes{}
	_ = json.Unmarshal([]byte(b), &r)
	if r.Sent != 1 || r.Already != 3 || len(all()) != n+1 {
		t.Fatalf("debe llegar solo a quien sorteó después: %s", b)
	}

	// Reenvío manual desde el panel
	if c, _, _ := call(adm.Resend, "POST", `{"id":"a"}`); c != 401 {
		t.Fatalf("reenviar sin sesión debe dar 401, dio %d", c)
	}
	if c, b, _ := call(adm.Resend, "POST", `{"id":"e"}`, sess); c != 409 {
		t.Fatalf("reenviar a quien no sorteó debe dar 409: %d %s", c, b)
	}
	n = len(all())
	c, b, _ = call(adm.Resend, "POST", `{"id":"a"}`, sess)
	if c != 200 || strings.Contains(b, target["ana@x.com"]) {
		t.Fatalf("reenvío: %d %s (no debe revelar el cruce)", c, b)
	}
	msgs := all()
	if len(msgs) != n+1 {
		t.Fatalf("el reenvío debía mandar 1 mail, mandó %d", len(msgs)-n)
	}
	subj, to, bodies := decodeMail(t, msgs[n].data)
	if to != "ana@x.com" || !strings.Contains(subj, "Tu papá noel invisible") || !strings.Contains(bodies[0], target["ana@x.com"]) {
		t.Fatalf("mail reenviado: %q a %s: %v", subj, to, bodies)
	}

	// Con Gmail sin configurar, el reenvío avisa del problema
	t.Setenv("GMAIL_USER", "")
	if c, _, _ := call(adm.Resend, "POST", `{"id":"a"}`, sess); c != 502 {
		t.Fatalf("sin Gmail debe dar 502, dio %d", c)
	}
}
