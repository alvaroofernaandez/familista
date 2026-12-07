package cuentas

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"math/big"
	"net/http"
	"time"
)

// PruebaDomain is the reserved TLD of every test cuenta email: never deliverable.
const PruebaDomain = "prueba.invalid"

var (
	pruebaNombres   = []string{"Lucía", "Marta", "Carmen", "Paula", "Elena", "Sofía", "Irene", "Pilar", "Rosa", "Inés", "Javier", "Pablo", "Sergio", "Álvaro", "Hugo", "Andrés", "Mateo", "Diego", "Raúl", "Iván"}
	pruebaApellidos = []string{"García", "Martínez", "López", "Sánchez", "Pérez", "Gómez", "Ruiz", "Díaz", "Moreno", "Romero", "Navarro", "Torres", "Ramos", "Vega", "Cano"}
)

// CreatePrueba inserts a test cuenta (prueba = 1) with an invented Spanish name
// and a prueba-<random>@prueba.invalid email, inside tx. Its own perfil is made
// the usual way, on first use, from this name. The plain return values let the
// composition root hand this function to feature packages that cannot import
// cuentas.
func CreatePrueba(ctx context.Context, tx *sql.Tx, now time.Time) (id int64, email, name string, err error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, "", "", err
	}
	email = "prueba-" + hex.EncodeToString(b[:]) + "@" + PruebaDomain
	name = pick(pruebaNombres) + " " + pick(pruebaApellidos)
	err = tx.QueryRowContext(ctx,
		`INSERT INTO cuentas (email, name, prueba, created_at) VALUES (?, ?, 1, ?) RETURNING id`,
		email, name, now.Unix()).Scan(&id)
	return id, email, name, err
}

func pick(from []string) string {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(from))))
	if err != nil {
		return from[0]
	}
	return from[n.Int64()]
}

// handlePruebaCuenta signs in as a fresh test cuenta: no email, Google or Turnstile.
func (s *Service) handlePruebaCuenta(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	if !s.limit(w, s.perIP, rateKey(clientIP(r)), now) {
		return
	}
	tx, err := s.store.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.fail(w, "begin test cuenta", err)
		return
	}
	defer tx.Rollback()
	id, _, _, err := CreatePrueba(r.Context(), tx, now)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.fail(w, "create test cuenta", err)
		return
	}
	if err := s.startSession(w, r.Context(), id); err != nil {
		s.fail(w, "create session", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
