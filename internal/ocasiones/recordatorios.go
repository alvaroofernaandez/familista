package ocasiones

import (
	"context"
	"fmt"
	"time"

	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

// ReminderOffsets are the days before an occasion on which members get a
// reminder: a fortnight ahead to plan a gift, and three days ahead as a nudge.
var ReminderOffsets = []int{14, 3}

// CatchUpDays is how many days late a reminder still goes out, so a process
// that was down from SendHour to midnight does not lose it.
const CatchUpDays = 2

const occasionCols = `id, familia_id, nombre, fecha, anual, tipo, coalesce(perfil_id, 0), created_at`

// occasion is a row of ocasiones.
type occasion struct {
	ID        int64
	FamiliaID int64
	Nombre    string
	Fecha     time.Time // UTC midnight
	Anual     bool
	Tipo      string
	PerfilID  int64
	CreatedAt int64 // unix seconds
}

func (s *Service) load(ctx context.Context, familiaID int64) ([]occasion, error) {
	return s.query(ctx, `SELECT `+occasionCols+` FROM ocasiones WHERE familia_id = ?`, familiaID)
}

func (s *Service) query(ctx context.Context, q string, args ...any) ([]occasion, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []occasion
	for rows.Next() {
		var o occasion
		var fecha string
		if err := rows.Scan(&o.ID, &o.FamiliaID, &o.Nombre, &fecha, &o.Anual, &o.Tipo, &o.PerfilID, &o.CreatedAt); err != nil {
			return nil, err
		}
		if fecha != "" { // an amigo invisible has no day until the vote closes
			if o.Fecha, err = time.Parse(dateFmt, fecha); err != nil {
				return nil, fmt.Errorf("occasion %d: %w", o.ID, err)
			}
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// onYear is the day the occasion falls on in a year: a 29 February happens on
// the 28th in common years.
func (o occasion) onYear(year int) time.Time {
	m, d := o.Fecha.Month(), o.Fecha.Day()
	t := time.Date(year, m, d, 0, 0, 0, 0, time.UTC)
	if t.Month() != m { // 29 Feb rolled over to 1 March
		t = time.Date(year, time.February, 28, 0, 0, 0, 0, time.UTC)
	}
	return t
}

// next is the next day the occasion happens, today included. upcoming is false
// for a one-off that already passed, and next is then its date.
func (o occasion) next(today time.Time) (next time.Time, upcoming bool) {
	if !o.Anual {
		return o.Fecha, !o.Fecha.Before(today)
	}
	t := o.onYear(today.Year())
	if t.Before(today) {
		t = o.onYear(today.Year() + 1)
	}
	return t, true
}

// happensOn reports whether the occasion falls on day.
func (o occasion) happensOn(day time.Time) bool {
	if !o.Anual {
		return o.Fecha.Equal(day)
	}
	return !day.Before(o.Fecha) && o.onYear(day.Year()).Equal(day)
}

// Tick sends the reminders due today, and those of the last CatchUpDays days
// that were missed, for occasions that already existed on the day they were due. It is idempotent: every email is
// claimed in recordatorios_enviados before it is sent, so a second tick on the
// same day (or after a restart) sends nothing; a failed send releases its
// claim so the next tick retries. Before SendHour it does nothing.
func (s *Service) Tick(ctx context.Context) error {
	now := s.cfg.Now().In(s.cfg.Location)
	if now.Hour() < s.cfg.SendHour {
		return nil
	}
	today := s.today()
	occs, err := s.query(ctx, `SELECT `+occasionCols+` FROM ocasiones`)
	if err != nil {
		return err
	}
	var firstErr error
	for _, days := range ReminderOffsets {
		for late := 0; late <= CatchUpDays; late++ {
			left := days - late
			if left < 1 {
				continue // never remind about today or a past day
			}
			target := today.AddDate(0, 0, left)
			due := today.AddDate(0, 0, -late)
			endOfDue := time.Date(due.Year(), due.Month(), due.Day()+1, 0, 0, 0, 0, s.cfg.Location).Unix()
			for _, o := range occs {
				if !o.happensOn(target) || (late > 0 && o.CreatedAt >= endOfDue) {
					continue
				}
				if err := s.remind(ctx, o, target, days, left); err != nil && firstErr == nil {
					firstErr = err
				}
			}
		}
	}
	return firstErr
}

type recipient struct {
	cuenta int64
	name   string
	email  string
}

// remind emails the members of the occasion's family once for (occasion, day,
// offset); left is the real days left, which is less than the offset when late. The person a birthday is about is left out: it is not for them.
func (s *Service) remind(ctx context.Context, o occasion, target time.Time, days, left int) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.cuenta_id, p.nombre, c.email
		 FROM miembros m JOIN perfiles p ON p.id = m.perfil_id JOIN cuentas c ON c.id = p.cuenta_id
		 WHERE m.familia_id = ? AND p.propio = 1 AND (? = 0 OR p.id <> ?) ORDER BY m.joined_at, p.id`,
		o.FamiliaID, o.PerfilID, o.PerfilID)
	if err != nil {
		return err
	}
	var to []recipient
	for rows.Next() {
		var r recipient
		if err := rows.Scan(&r.cuenta, &r.name, &r.email); err != nil {
			rows.Close()
			return err
		}
		to = append(to, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var firstErr error
	for _, r := range to {
		if err := s.remindOne(ctx, o, r, target, days, left); err != nil {
			s.log.Error("reminder", "occasion", o.ID, "err", err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (s *Service) remindOne(ctx context.Context, o occasion, r recipient, target time.Time, days, left int) error {
	fecha := target.Format(dateFmt)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO recordatorios_enviados (ocasion_id, fecha, dias, cuenta_id, sent_at) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT DO NOTHING`, o.ID, fecha, days, r.cuenta, s.cfg.Now().Unix())
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil // already sent
	}
	release := func() {
		s.db.ExecContext(context.WithoutCancel(ctx),
			`DELETE FROM recordatorios_enviados WHERE ocasion_id = ? AND fecha = ? AND dias = ? AND cuenta_id = ?`,
			o.ID, fecha, days, r.cuenta)
	}
	msg, err := email.Render(email.KindOccasionReminder, email.OccasionReminder{
		Name: r.name, OccasionName: o.Nombre, OccasionDate: target, DaysLeft: left,
		FamilyURL: fmt.Sprintf("%s/familia?id=%d", s.cfg.PublicURL, o.FamiliaID),
	})
	if err != nil {
		release()
		return err
	}
	if err := s.sender.Send(ctx, mail.Message{To: r.email, Subject: msg.Subject, Text: msg.Text, HTML: msg.HTML}); err != nil {
		release()
		return err
	}
	return nil
}

// Run calls Tick on every value of ticks until ctx is done. The composition
// root feeds it from a time.Ticker; tests feed it by hand.
func (s *Service) Run(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			if err := s.Tick(ctx); err != nil && ctx.Err() == nil {
				s.log.Error("reminders tick", "err", err)
			}
		}
	}
}
