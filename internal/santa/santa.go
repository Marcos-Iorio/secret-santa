package santa

import (
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Settings struct {
	Year      int `json:"year"`
	MinAmount int `json:"minAmount"`
}

const (
	keyPeople   = "santa:people"
	keySettings = "santa:settings"
	keyAssign   = "santa:assign"
	keyClaims   = "santa:claims"
)

func DefaultSettings() Settings {
	return Settings{Year: time.Now().Year(), MinAmount: 30000}
}

var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ñ", "n", "ç", "c",
)

// Norm compara nombres sin importar mayúsculas, tildes ni espacios de más.
func Norm(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	return accents.Replace(s)
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func IsEmail(s string) bool { return len(s) <= 200 && emailRe.MatchString(s) }

// FormatMoney da "$ 40.000".
func FormatMoney(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return "$ " + b.String()
}

func GetPeople() ([]Person, error) {
	people := []Person{}
	_, err := getJSON(keyPeople, &people)
	if people == nil {
		people = []Person{}
	}
	return people, err
}

func SetPeople(p []Person) error { return setJSON(keyPeople, p) }

func GetSettings() (Settings, error) {
	s := DefaultSettings()
	_, err := getJSON(keySettings, &s)
	return s, err
}

func SetSettings(s Settings) error { return setJSON(keySettings, s) }

func GetAssign() (map[string]string, error) {
	m := map[string]string{}
	ok, err := getJSON(keyAssign, &m)
	if err != nil || !ok {
		return nil, err
	}
	return m, nil
}

func GetClaims() (map[string]string, error) { return hgetall(keyClaims) }

func ResetDraw() error { return del(keyAssign, keyClaims) }

// Un único ciclo aleatorio: nadie se toca a sí mismo y nunca queda un último sin pareja.
func buildCycle(ids []string) map[string]string {
	a := append([]string(nil), ids...)
	rand.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
	m := make(map[string]string, len(a))
	for i, id := range a {
		m[id] = a[(i+1)%len(a)]
	}
	return m
}

// EnsureAssign genera el sorteo una sola vez (SET NX), aunque dos personas
// sorteen al mismo tiempo.
func EnsureAssign(people []Person) (map[string]string, error) {
	if m, err := GetAssign(); err != nil || m != nil {
		return m, err
	}
	ids := make([]string, len(people))
	for i, p := range people {
		ids[i] = p.ID
	}
	if _, err := setnxJSON(keyAssign, buildCycle(ids)); err != nil {
		return nil, err
	}
	return GetAssign()
}

// Claim marca que esta persona ya sorteó. Si ya lo había hecho, devuelve el email guardado.
func Claim(id, email string) (first bool, stored string, err error) {
	first, err = hsetnx(keyClaims, id, email)
	if err != nil || first {
		return first, email, err
	}
	claims, err := GetClaims()
	return false, claims[id], err
}
