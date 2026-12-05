package santa

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
)

const cookieName = "santa_admin"

func secret() string {
	if s := os.Getenv("SESSION_SECRET"); s != "" {
		return s
	}
	return os.Getenv("ADMIN_PASSWORD")
}

func sign(key, msg string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(msg))
	return hex.EncodeToString(h.Sum(nil))
}

func sessionToken() string { return sign(secret(), "santa-admin-v1") }

func safeEq(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// PasswordOK compara contra ADMIN_PASSWORD en tiempo constante.
func PasswordOK(input string) bool {
	real := os.Getenv("ADMIN_PASSWORD")
	if real == "" {
		return false
	}
	return safeEq(sign("cmp", input), sign("cmp", real))
}

// CronOK valida que el pedido venga del cron de Vercel: manda "Authorization: Bearer <CRON_SECRET>".
// Sin CRON_SECRET configurada, nadie puede disparar el recordatorio.
func CronOK(r *http.Request) bool {
	s := os.Getenv("CRON_SECRET")
	return s != "" && safeEq(r.Header.Get("Authorization"), "Bearer "+s)
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func StartSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    sessionToken(),
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 30,
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func EndSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
}

func IsAdmin(r *http.Request) bool {
	if secret() == "" {
		return false
	}
	c, err := r.Cookie(cookieName)
	return err == nil && safeEq(c.Value, sessionToken())
}
