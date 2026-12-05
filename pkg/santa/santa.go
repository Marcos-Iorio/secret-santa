package santa

import (
	"errors"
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
	Year      int    `json:"year"`
	MinAmount int    `json:"minAmount"`
	EventDate string `json:"eventDate"` // día del intercambio, YYYY-MM-DD (por defecto, el 25 de diciembre)
}

const (
	keyPeople   = "santa:people"
	keySettings = "santa:settings"
	keyAssign   = "santa:assign"
	keyClaims   = "santa:claims"
	keyReminded = "santa:reminded" // quién ya recibió el recordatorio automático
)

func DefaultSettings() Settings {
	y := time.Now().Year()
	return Settings{Year: y, MinAmount: 30000, EventDate: strconv.Itoa(y) + "-12-25"}
}

var months = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

// FormatDate pasa "2027-12-25" a "25 de diciembre". Si no se puede, devuelve el texto tal cual.
func FormatDate(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return strconv.Itoa(t.Day()) + " de " + months[t.Month()-1]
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
	if s.EventDate == "" { // ajustes guardados antes de existir la fecha
		s.EventDate = strconv.Itoa(s.Year) + "-12-25"
	}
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

func ResetDraw() error { return del(keyAssign, keyClaims, keyReminded) }

// buildAssign sortea al azar quién le regala a quién. Reglas: a nadie le toca
// él mismo y cada persona recibe exactamente a una (nadie se repite). Los cruces
// mutuos (A→B y B→A) están permitidos. Se mezcla y se reintenta si alguien queda
// consigo mismo (en promedio ~2.7 intentos), así todos los resultados válidos
// tienen la misma probabilidad. Requiere al menos 2 personas.
func buildAssign(ids []string) map[string]string {
	n := len(ids)
	perm := rand.Perm(n)
	for {
		ok := true
		for i, p := range perm {
			if i == p {
				ok = false
				break
			}
		}
		if ok {
			break
		}
		perm = rand.Perm(n)
	}
	m := make(map[string]string, n)
	for i, p := range perm {
		m[ids[i]] = ids[p]
	}
	return m
}

// EnsureAssign genera el sorteo una sola vez (SET NX), aunque dos personas
// sorteen al mismo tiempo.
func EnsureAssign(people []Person) (map[string]string, error) {
	if m, err := GetAssign(); err != nil || m != nil {
		return m, err
	}
	if len(people) < 2 {
		return nil, errors.New("hacen falta al menos 2 participantes")
	}
	ids := make([]string, len(people))
	for i, p := range people {
		ids[i] = p.ID
	}
	if _, err := setnxJSON(keyAssign, buildAssign(ids)); err != nil {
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
