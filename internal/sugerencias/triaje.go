package sugerencias

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
)

// Triaje runs the `sugerencias` subcommand: without args it writes the
// suggestions still to review as JSON, oldest first; `mirando <id>` and
// `descartar <id>` take one out of that queue. It never writes who the author
// is, because the output is used to draft public issues.
func Triaje(ctx context.Context, d *db.DB, now time.Time, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return writePending(ctx, d, stdout)
	}
	if len(args) != 2 {
		return errors.New("usage: sugerencias [mirando|descartar <id>]")
	}
	var estado string
	switch args[0] {
	case "mirando":
		estado = "mirando"
	case "descartar":
		estado = "recibida"
	default:
		return fmt.Errorf("unknown action %q", args[0])
	}
	id, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid id %q", args[1])
	}
	res, err := d.ExecContext(ctx,
		`UPDATE sugerencias SET estado = ?, revisada_at = ? WHERE id = ? AND estado = 'recibida' AND revisada_at IS NULL`,
		estado, now.Unix(), id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return fmt.Errorf("suggestion %d is not pending", id)
	}
	_, err = fmt.Fprintf(stdout, "%d %s\n", id, args[0])
	return err
}

func writePending(ctx context.Context, d *db.DB, stdout io.Writer) error {
	rows, err := d.QueryContext(ctx,
		`SELECT id, message, created_at FROM sugerencias WHERE estado = 'recibida' AND revisada_at IS NULL ORDER BY created_at, id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type pending struct {
		ID     int64  `json:"id"`
		Texto  string `json:"texto"`
		Creada string `json:"creada"`
	}
	out := []pending{}
	for rows.Next() {
		var p pending
		var created int64
		if err := rows.Scan(&p.ID, &p.Texto, &created); err != nil {
			return err
		}
		p.Creada = time.Unix(created, 0).UTC().Format(time.RFC3339)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(out)
}
