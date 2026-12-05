package santa

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"html"
	"mime"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"
)

// Los mails salen por Gmail (SMTP con contraseña de aplicación). Sin GMAIL_USER o
// GMAIL_APP_PASSWORD no se envía nada y las funciones devuelven false.

// SendResultEmail es el mail que se manda al sortear (y al reenviar a mano).
func SendResultEmail(to, fromName, toName string, s Settings) bool {
	min := FormatMoney(s.MinAmount)
	subject := fmt.Sprintf("Tu papá noel invisible · Navidad %d", s.Year)
	text := fmt.Sprintf("Navidad %d\n\nHola, %s. Tu papá noel invisible es: %s\nRegalo mínimo: %s\n\nGuardá el secreto hasta el día del intercambio.\n",
		s.Year, fromName, toName, min)
	body := card(fmt.Sprintf("Navidad %d", s.Year),
		"Hola, "+html.EscapeString(fromName)+". Tu papá noel invisible es:",
		toName,
		"Regalo mínimo: <strong>"+html.EscapeString(min)+"</strong>",
		"Guardá el secreto hasta el día del intercambio.")
	return sendMail(to, subject, text, body)
}

// SendReminderEmail es el recordatorio de una semana antes del intercambio.
func SendReminderEmail(to, fromName, toName string, s Settings) bool {
	min := FormatMoney(s.MinAmount)
	date := FormatDate(s.EventDate)
	subject := "¡Ya falta poco! Tu papá noel invisible"
	text := fmt.Sprintf("¡YA FALTA POCO!\n\nHola, %s. Recordá que le tenés que regalar a: %s\nRegalo mínimo: %s\nFecha del intercambio: %s\n\nGuardá el secreto hasta ese día.\n",
		fromName, toName, min, date)
	body := card("¡YA FALTA POCO!",
		"Hola, "+html.EscapeString(fromName)+". Recordá que le tenés que regalar a:",
		toName,
		"Regalo mínimo: <strong>"+html.EscapeString(min)+"</strong><br>Fecha del intercambio: <strong>"+html.EscapeString(date)+"</strong>",
		"Guardá el secreto hasta ese día.")
	return sendMail(to, subject, text, body)
}

// card arma el HTML navideño de los mails. intro y extra ya vienen escapados.
func card(eyebrow, intro, name, extra, footer string) string {
	return fmt.Sprintf(`<div style="font-family:Arial,Helvetica,sans-serif;background:#0F3D2E;padding:32px">
<div style="max-width:480px;margin:0 auto;background:#FBF5E9;border:3px solid #C9A24B;border-radius:16px;padding:32px;text-align:center;color:#2A1A14">
<p style="margin:0 0 8px;font-size:14px;letter-spacing:2px;text-transform:uppercase;color:#8f6a14">%s</p>
<p style="margin:0 0 4px;font-size:16px">%s</p>
<p style="margin:8px 0 16px;font-size:34px;font-weight:bold;color:#B3262E">%s</p>
<p style="margin:0;font-size:15px;line-height:1.6">%s</p>
<p style="margin:16px 0 0;font-size:13px;color:#6b5646">%s</p>
</div></div>`, html.EscapeString(eyebrow), intro, html.EscapeString(name), extra, html.EscapeString(footer))
}

func sendMail(to, subject, text, htmlBody string) bool {
	user := os.Getenv("GMAIL_USER")
	pass := strings.ReplaceAll(os.Getenv("GMAIL_APP_PASSWORD"), " ", "")
	if user == "" || pass == "" {
		return false
	}
	addr := os.Getenv("SMTP_ADDR") // solo para tests; por defecto Gmail
	if addr == "" {
		addr = "smtp.gmail.com:587"
	}
	return sendSMTP(addr, user, pass, to, buildMessage(user, to, subject, text, htmlBody)) == nil
}

func sendSMTP(addr, user, pass, to string, msg []byte) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", addr, 8*time.Second)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if err := c.Auth(smtp.PlainAuth("", user, pass, host)); err != nil {
		return err
	}
	if err := c.Mail(user); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func b64Lines(s string) string {
	enc := base64.StdEncoding.EncodeToString([]byte(s))
	var b strings.Builder
	for len(enc) > 76 {
		b.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc + "\r\n")
	return b.String()
}

func buildMessage(from, to, subject, text, htmlBody string) []byte {
	const boundary = "amigo-invisible-boundary"
	var b strings.Builder
	b.WriteString("From: Amigo Invisible <" + from + ">\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
	b.WriteString("--" + boundary + "\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(b64Lines(text))
	b.WriteString("--" + boundary + "\r\nContent-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(b64Lines(htmlBody))
	b.WriteString("--" + boundary + "--\r\n")
	return []byte(b.String())
}
