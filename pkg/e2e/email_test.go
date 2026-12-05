package e2e

import (
	"bufio"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strings"
	"sync"
	"testing"

	"amigo-invisible/pkg/santa"
)

type sentMail struct{ rcpt, data string }

// fakeSMTP es un servidor SMTP mínimo (sin TLS, solo en localhost) que guarda lo que recibe.
// got devuelve lo último recibido; all, todos los mails en orden.
func fakeSMTP(t *testing.T) (addr string, got func() (auth, rcpt, data string), all func() []sentMail) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	var gAuth, gRcpt, gData string
	var msgs []sentMail
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				rd := bufio.NewReader(conn)
				send := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
				send("220 fake ready")
				for {
					line, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					line = strings.TrimRight(line, "\r\n")
					up := strings.ToUpper(line)
					switch {
					case strings.HasPrefix(up, "EHLO"), strings.HasPrefix(up, "HELO"):
						send("250-fake")
						send("250 AUTH PLAIN")
					case strings.HasPrefix(up, "AUTH PLAIN"):
						mu.Lock()
						gAuth = line
						mu.Unlock()
						send("235 ok")
					case strings.HasPrefix(up, "MAIL FROM"):
						send("250 ok")
					case strings.HasPrefix(up, "RCPT TO"):
						mu.Lock()
						gRcpt = line
						mu.Unlock()
						send("250 ok")
					case up == "DATA":
						send("354 go")
						var b strings.Builder
						for {
							l, err := rd.ReadString('\n')
							if err != nil || l == ".\r\n" {
								break
							}
							b.WriteString(l)
						}
						mu.Lock()
						gData = b.String()
						msgs = append(msgs, sentMail{rcpt: gRcpt, data: gData})
						mu.Unlock()
						send("250 queued")
					case up == "QUIT":
						send("221 bye")
						return
					default:
						send("250 ok")
					}
				}
			}()
		}
	}()
	return ln.Addr().String(), func() (string, string, string) {
			mu.Lock()
			defer mu.Unlock()
			return gAuth, gRcpt, gData
		}, func() []sentMail {
			mu.Lock()
			defer mu.Unlock()
			return append([]sentMail(nil), msgs...)
		}
}

// decodeMail devuelve el asunto, el destinatario y los cuerpos (texto y html) ya decodificados.
func decodeMail(t *testing.T, data string) (subject, to string, bodies []string) {
	t.Helper()
	msg, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	subject, _ = new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	_, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	mr := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(p)
		txt, err := base64.StdEncoding.DecodeString(strings.NewReplacer("\r", "", "\n", "").Replace(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, string(txt))
	}
	return subject, msg.Header.Get("To"), bodies
}

func TestEmailGmailSMTP(t *testing.T) {
	addr, got, _ := fakeSMTP(t)
	t.Setenv("SMTP_ADDR", addr)
	t.Setenv("GMAIL_USER", "yo@gmail.com")
	t.Setenv("GMAIL_APP_PASSWORD", "abcd efgh ijkl mnop") // con espacios, como la muestra Google

	ok := santa.SendResultEmail("ana@x.com", "Ana Pereyra", "Sofía Alonso", santa.Settings{Year: 2027, MinAmount: 40000})
	if !ok {
		t.Fatal("el envío debería haber salido")
	}
	auth, rcpt, data := got()

	// la clave se envía sin espacios
	dec, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(auth, "AUTH PLAIN "))
	if string(dec) != "\x00yo@gmail.com\x00abcdefghijklmnop" {
		t.Fatalf("credenciales mal enviadas: %q", dec)
	}
	if !strings.Contains(rcpt, "ana@x.com") {
		t.Fatalf("destinatario: %s", rcpt)
	}

	msg, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	subj, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if subj != "Tu papá noel invisible · Navidad 2027" {
		t.Fatalf("asunto: %q", subj)
	}
	if msg.Header.Get("To") != "ana@x.com" || !strings.Contains(msg.Header.Get("From"), "yo@gmail.com") {
		t.Fatalf("cabeceras: %v", msg.Header)
	}
	_, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	mr := multipart.NewReader(msg.Body, params["boundary"])
	var bodies []string
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(p)
		txt, err := base64.StdEncoding.DecodeString(strings.NewReplacer("\r", "", "\n", "").Replace(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, string(txt))
	}
	if len(bodies) != 2 {
		t.Fatalf("esperaba texto y html, hay %d partes", len(bodies))
	}
	for _, b := range bodies {
		for _, want := range []string{"Sofía Alonso", "$ 40.000", "2027", "Ana Pereyra"} {
			if !strings.Contains(b, want) {
				t.Fatalf("falta %q en el cuerpo: %s", want, b)
			}
		}
	}
}

func TestEmailSinConfigurarOFallido(t *testing.T) {
	s := santa.Settings{Year: 2027, MinAmount: 40000}

	t.Setenv("GMAIL_USER", "")
	t.Setenv("GMAIL_APP_PASSWORD", "")
	if santa.SendResultEmail("a@x.com", "A", "B", s) {
		t.Fatal("sin configurar no debe enviar")
	}

	// servidor caído: debe devolver false, no colgarse ni romper el sorteo
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	dead := ln.Addr().String()
	ln.Close()
	t.Setenv("SMTP_ADDR", dead)
	t.Setenv("GMAIL_USER", "yo@gmail.com")
	t.Setenv("GMAIL_APP_PASSWORD", "x")
	if santa.SendResultEmail("a@x.com", "A", "B", s) {
		t.Fatal("con el servidor caído debe devolver false")
	}
}
