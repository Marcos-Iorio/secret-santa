package santa

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrNotDrawn = errors.New("esa persona todavía no sorteó")
	ErrSend     = errors.New("no pudimos enviar el mail (revisá la configuración de Gmail)")
)

// Argentina no tiene horario de verano: UTC-3 todo el año.
var art = time.FixedZone("ART", -3*3600)

// ReminderWindow dice si hoy toca mandar el recordatorio: desde 7 días antes del
// intercambio hasta el día del intercambio. Devuelve también la fecha de inicio.
func ReminderWindow(s Settings, now time.Time) (in bool, from string) {
	ev, err := time.Parse("2006-01-02", s.EventDate)
	if err != nil {
		return false, ""
	}
	from = ev.AddDate(0, 0, -7).Format("2006-01-02")
	today := now.In(art).Format("2006-01-02")
	return today >= from && today <= s.EventDate, from
}

type ReminderResult struct {
	InWindow bool `json:"inWindow"`
	Sent     int  `json:"sent"`
	Failed   int  `json:"failed"`
	Already  int  `json:"already"`
}

// RunReminders manda el recordatorio a quienes ya sortearon y todavía no lo recibieron.
// Es seguro correrlo varias veces: lo que falló se reintenta y lo enviado no se repite.
func RunReminders(now time.Time) (ReminderResult, error) {
	var res ReminderResult
	s, err := GetSettings()
	if err != nil {
		return res, err
	}
	res.InWindow, _ = ReminderWindow(s, now)
	if !res.InWindow {
		return res, nil
	}
	people, err := GetPeople()
	if err != nil {
		return res, err
	}
	assign, err := GetAssign()
	if err != nil || assign == nil {
		return res, err
	}
	claims, err := GetClaims()
	if err != nil {
		return res, err
	}
	reminded, err := hgetall(keyReminded)
	if err != nil {
		return res, err
	}

	names := map[string]string{}
	for _, p := range people {
		names[p.ID] = p.Name
	}
	type job struct{ id, email, from, to string }
	var jobs []job
	for _, p := range people {
		email, drew := claims[p.ID]
		if !drew {
			continue
		}
		if _, done := reminded[p.ID]; done {
			res.Already++
			continue
		}
		jobs = append(jobs, job{p.ID, email, p.Name, names[assign[p.ID]]})
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	ch := make(chan job)
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				ok := SendReminderEmail(j.email, j.from, j.to, s)
				if ok {
					_, _ = hsetnx(keyReminded, j.id, j.email)
				}
				mu.Lock()
				if ok {
					res.Sent++
				} else {
					res.Failed++
				}
				mu.Unlock()
			}
		}()
	}
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	wg.Wait()
	return res, nil
}

// ResendResult reenvía el mail del resultado a una persona que ya sorteó, sin mostrarle
// al organizador a quién le tocó.
func ResendResult(id string) error {
	people, err := GetPeople()
	if err != nil {
		return err
	}
	claims, err := GetClaims()
	if err != nil {
		return err
	}
	assign, err := GetAssign()
	if err != nil {
		return err
	}
	email := claims[id]
	if email == "" || assign == nil {
		return ErrNotDrawn
	}
	s, err := GetSettings()
	if err != nil {
		return err
	}
	var from, to string
	for _, p := range people {
		if p.ID == id {
			from = p.Name
		}
		if p.ID == assign[id] {
			to = p.Name
		}
	}
	if from == "" || to == "" {
		return ErrNotDrawn
	}
	if !SendResultEmail(email, from, to, s) {
		return ErrSend
	}
	return nil
}
