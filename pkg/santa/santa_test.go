package santa

import (
	"strconv"
	"testing"
	"time"
)

func TestVentanaDeRecordatorio(t *testing.T) {
	s := Settings{EventDate: "2027-12-25"}
	utc := func(v string) time.Time {
		tm, err := time.Parse("2006-01-02 15:04", v)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	casos := []struct {
		ahora string // en UTC
		want  bool
	}{
		{"2027-12-17 12:00", false}, // 8 días antes
		{"2027-12-18 02:59", false}, // todavía es 17/12 a las 23:59 en Argentina
		{"2027-12-18 03:00", true},  // 00:00 del 18/12 en Argentina: justo 7 días antes
		{"2027-12-21 12:00", true},
		{"2027-12-25 12:00", true}, // el día del intercambio
		{"2027-12-26 02:59", true}, // todavía es 25/12 en Argentina
		{"2027-12-26 03:00", false},
	}
	for _, c := range casos {
		if got, from := ReminderWindow(s, utc(c.ahora)); got != c.want || from != "2027-12-18" {
			t.Errorf("%s UTC: dio %v (desde %s), esperaba %v", c.ahora, got, from, c.want)
		}
	}
	if in, _ := ReminderWindow(Settings{EventDate: "no es fecha"}, time.Now()); in {
		t.Error("una fecha inválida no debe abrir la ventana")
	}
}

func TestFormatDate(t *testing.T) {
	if got := FormatDate("2027-12-25"); got != "25 de diciembre" {
		t.Errorf("FormatDate: %q", got)
	}
	if got := FormatDate("2027-01-05"); got != "5 de enero" {
		t.Errorf("FormatDate: %q", got)
	}
	if got := FormatDate("x"); got != "x" {
		t.Errorf("FormatDate inválida: %q", got)
	}
}

func ids(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "p" + strconv.Itoa(i)
	}
	return out
}

func TestBuildAssignReglas(t *testing.T) {
	for n := 2; n <= 12; n++ {
		for it := 0; it < 2000; it++ {
			list := ids(n)
			m := buildAssign(list)
			if len(m) != n {
				t.Fatalf("n=%d: el mapa tiene %d entradas", n, len(m))
			}
			recibidos := map[string]bool{}
			for _, from := range list {
				to, ok := m[from]
				if !ok {
					t.Fatalf("n=%d: %s no regala a nadie", n, from)
				}
				if to == from {
					t.Fatalf("n=%d: %s se tocó a sí mismo", n, from)
				}
				if recibidos[to] {
					t.Fatalf("n=%d: %s le toca a dos personas", n, to)
				}
				recibidos[to] = true
			}
		}
	}
}

func TestBuildAssignDosPersonas(t *testing.T) {
	m := buildAssign([]string{"a", "b"})
	if m["a"] != "b" || m["b"] != "a" {
		t.Fatalf("con 2 personas solo puede haber intercambio: %v", m)
	}
}

// Los cruces mutuos (A→B y B→A) tienen que poder aparecer, y también los resultados sin ninguno.
func TestBuildAssignPermiteMutuos(t *testing.T) {
	conMutuo, sinMutuo := 0, 0
	for it := 0; it < 2000; it++ {
		m := buildAssign(ids(4))
		mutuo := false
		for a, b := range m {
			if m[b] == a {
				mutuo = true
			}
		}
		if mutuo {
			conMutuo++
		} else {
			sinMutuo++
		}
	}
	if conMutuo == 0 || sinMutuo == 0 {
		t.Fatalf("debería haber de ambos tipos: con=%d sin=%d", conMutuo, sinMutuo)
	}
}
