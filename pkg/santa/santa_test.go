package santa

import (
	"strconv"
	"testing"
)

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
