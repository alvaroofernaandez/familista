package metricas

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// schemaVersion is the version of the admin JSON contract (docs/admin-api.md).
const schemaVersion = 1

const (
	appName      = "familista"
	seriesDays   = 30
	defaultLimit = 200
	maxLimit     = 500
)

// AdminInfo is what the summary reports about the running process.
type AdminInfo struct {
	// Revision is the git revision the binary was built from.
	Revision string
	// DatabasePath is the SQLite file whose size is reported.
	DatabasePath string
}

// AdminHandler serves the read-only admin API: GET /api/admin/resumen and
// GET /api/admin/eventos, behind the bearer token (compared in constant
// time; an empty token refuses every request).
func (r *Recorder) AdminHandler(token string, info AdminInfo) http.Handler {
	a := &admin{rec: r, info: info}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/admin/resumen", a.resumen)
	mux.HandleFunc("GET /api/admin/eventos", a.eventos)
	return bearer(token, mux)
}

func bearer(token string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		got, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
		have := sha256.Sum256([]byte(got))
		// Digests have equal length, so the compare leaks nothing about the token.
		if token == "" || !ok || subtle.ConstantTimeCompare(have[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="admin"`)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, req)
	})
}

type admin struct {
	rec  *Recorder
	info AdminInfo
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// --- eventos ---

type eventoOut struct {
	ID      int64  `json:"id"`
	At      int64  `json:"at"`
	Evento  string `json:"evento"`
	Estado  int    `json:"estado"`
	MS      int64  `json:"ms"`
	Cuenta  string `json:"cuenta"`
	Familia string `json:"familia"`
}

type eventosOut struct {
	Schema    int         `json:"schema"`
	Eventos   []eventoOut `json:"eventos"`
	Siguiente int64       `json:"siguiente"`
}

func (a *admin) eventos(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	var desde int64
	if v, ok := q["desde"]; ok {
		n, err := strconv.ParseInt(v[0], 10, 64)
		if err != nil || n < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "desde must be a non-negative integer"})
			return
		}
		desde = n
	}
	limite := defaultLimit
	if v, ok := q["limite"]; ok {
		n, err := strconv.Atoi(v[0])
		if err != nil || n < 1 || n > maxLimit {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limite must be between 1 and 500"})
			return
		}
		limite = n
	}
	rows, err := a.rec.db.QueryContext(req.Context(),
		`SELECT id, at, evento, estado, ms, cuenta, familia FROM eventos WHERE id > ? ORDER BY id LIMIT ?`, desde, limite)
	if err != nil {
		a.fail(w, "eventos", err)
		return
	}
	defer rows.Close()
	out := eventosOut{Schema: schemaVersion, Eventos: []eventoOut{}, Siguiente: desde}
	for rows.Next() {
		var e eventoOut
		if err := rows.Scan(&e.ID, &e.At, &e.Evento, &e.Estado, &e.MS, &e.Cuenta, &e.Familia); err != nil {
			a.fail(w, "eventos scan", err)
			return
		}
		out.Eventos = append(out.Eventos, e)
		out.Siguiente = e.ID
	}
	if err := rows.Err(); err != nil {
		a.fail(w, "eventos rows", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *admin) fail(w http.ResponseWriter, what string, err error) {
	a.rec.log.Error("metricas admin: "+what, "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
}

// --- resumen ---

type kpi struct {
	ID       string `json:"id"`
	Etiqueta string `json:"etiqueta"`
	Valor    int64  `json:"valor"`
	Grupo    string `json:"grupo"`
}

type linea struct {
	ID       string  `json:"id"`
	Etiqueta string  `json:"etiqueta"`
	Valores  []int64 `json:"valores"`
}

type series struct {
	Dias   []string `json:"dias"`
	Lineas []linea  `json:"lineas"`
}

type usoOut struct {
	Evento string `json:"evento"`
	D30    int64  `json:"d30"`
	Total  int64  `json:"total"`
	Ultimo int64  `json:"ultimo"`
}

// valorOut is one runtime figure with its Spanish label.
type valorOut struct {
	Valor    float64 `json:"valor"`
	Etiqueta string  `json:"etiqueta"`
}

// tablaOut is the row count of one table with its Spanish label.
type tablaOut struct {
	Filas    int64  `json:"filas"`
	Etiqueta string `json:"etiqueta"`
}

type dbOut struct {
	Bytes    int64               `json:"bytes"`
	WalBytes int64               `json:"walBytes"`
	Tablas   map[string]tablaOut `json:"tablas"`
}

type resumenOut struct {
	Schema      int                 `json:"schema"`
	Generado    int64               `json:"generado"`
	App         string              `json:"app"`
	Revision    string              `json:"revision"`
	Arranque    int64               `json:"arranque"`
	KPIs        []kpi               `json:"kpis"`
	Series      series              `json:"series"`
	Uso         []usoOut            `json:"uso"`
	Rendimiento Rendimiento         `json:"rendimiento"`
	Runtime     map[string]valorOut `json:"runtime"`
	DB          dbOut               `json:"db"`
}

func (a *admin) resumen(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	now := a.rec.now().UTC()
	kpis, err := a.kpis(ctx, now)
	if err != nil {
		a.fail(w, "kpis", err)
		return
	}
	ser, err := a.series(ctx, now)
	if err != nil {
		a.fail(w, "series", err)
		return
	}
	uso, err := a.uso(ctx, now)
	if err != nil {
		a.fail(w, "uso", err)
		return
	}
	dbo, err := a.dbStats(ctx)
	if err != nil {
		a.fail(w, "db", err)
		return
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	writeJSON(w, http.StatusOK, resumenOut{
		Schema: schemaVersion, Generado: now.Unix(), App: appName, Revision: a.info.Revision,
		Arranque: a.rec.started.Unix(),
		KPIs:     kpis, Series: ser, Uso: uso,
		Rendimiento: a.rec.Rendimiento(),
		Runtime: map[string]valorOut{
			"memoriaMB":       {float64(int64(float64(ms.Alloc)/1048576*10+0.5)) / 10, etiquetasRuntime["memoriaMB"]},
			"goroutines":      {float64(runtime.NumGoroutine()), etiquetasRuntime["goroutines"]},
			"streamsAbiertos": {float64(a.rec.Streams()), etiquetasRuntime["streamsAbiertos"]},
		},
		DB: dbo,
	})
}

func (a *admin) count(ctx context.Context, q string, args ...any) (int64, error) {
	var n int64
	err := a.rec.db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n, err
}

func (a *admin) kpis(ctx context.Context, now time.Time) ([]kpi, error) {
	nowS := now.Unix()
	type def struct {
		id, etiqueta, grupo, query string
		args                       []any
	}
	active := func(days int) def {
		return def{query: `SELECT count(DISTINCT cuenta) FROM eventos WHERE cuenta <> '' AND at >= ?`, args: []any{now.AddDate(0, 0, -days).Unix()}}
	}
	d1, d7, d30 := active(1), active(7), active(30)
	d1.id, d1.etiqueta = "activos_d1", "Hoy"
	d7.id, d7.etiqueta = "activos_d7", "7 días"
	d30.id, d30.etiqueta = "activos_d30", "30 días"
	for _, d := range []*def{&d1, &d7, &d30} {
		d.grupo = "Activos"
	}
	defs := []def{
		{"cuentas", "Cuentas", "Totales", `SELECT count(*) FROM cuentas`, nil},
		{"familias", "Familias", "Totales", `SELECT count(*) FROM familias`, nil},
		{"perfiles", "Personas", "Totales", `SELECT count(*) FROM perfiles`, nil},
		{"deseos", "Deseos", "Totales", `SELECT count(*) FROM deseos`, nil},
		{"reservas", "Reservas", "Totales", `SELECT count(*) FROM reservas`, nil},
		{"fotos", "Fotos", "Totales", `SELECT count(*) FROM fotos`, nil},
		{"invitacionesPendientes", "Invitaciones pendientes", "Totales",
			`SELECT count(*) FROM invitaciones WHERE revoked_at IS NULL AND expires_at > ?`, []any{nowS}},
		{"ocasiones_grupo", "Navidad y grupo", "Ocasiones", `SELECT count(*) FROM ocasiones WHERE tipo = 'grupo'`, nil},
		{"ocasiones_cumple", "Cumpleaños", "Ocasiones", `SELECT count(*) FROM ocasiones WHERE tipo = 'cumple'`, nil},
		{"ocasiones_amigo", "Amigo invisible", "Ocasiones", `SELECT count(*) FROM ocasiones WHERE tipo = 'amigo'`, nil},
		d1, d7, d30,
	}
	out := make([]kpi, 0, len(defs))
	for _, d := range defs {
		n, err := a.count(ctx, d.query, d.args...)
		if err != nil {
			return nil, err
		}
		out = append(out, kpi{ID: d.id, Etiqueta: d.etiqueta, Valor: n, Grupo: d.grupo})
	}
	return out, nil
}

// perDay runs a query that yields (YYYY-MM-DD, n) rows and places them on days.
func (a *admin) perDay(ctx context.Context, idx map[string]int, q string, args ...any) ([]int64, error) {
	vals := make([]int64, len(idx))
	rows, err := a.rec.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var day string
		var n int64
		if err := rows.Scan(&day, &n); err != nil {
			return nil, err
		}
		if i, ok := idx[day]; ok {
			vals[i] = n
		}
	}
	return vals, rows.Err()
}

func (a *admin) series(ctx context.Context, now time.Time) (series, error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	first := today.AddDate(0, 0, -(seriesDays - 1))
	dias := make([]string, seriesDays)
	idx := make(map[string]int, seriesDays)
	for i := range dias {
		d := first.AddDate(0, 0, i).Format("2006-01-02")
		dias[i], idx[d] = d, i
	}
	from := first.Unix()
	specs := []struct{ id, etiqueta, q string }{
		{"altas", "Altas", `SELECT date(created_at, 'unixepoch'), count(*) FROM cuentas WHERE created_at >= ? GROUP BY 1`},
		{"activos", "Cuentas activas", `SELECT date(at, 'unixepoch'), count(DISTINCT cuenta) FROM eventos WHERE cuenta <> '' AND at >= ? GROUP BY 1`},
		{"eventos", "Eventos", `SELECT date(at, 'unixepoch'), count(*) FROM eventos WHERE at >= ? GROUP BY 1`},
		{"familias", "Familias nuevas", `SELECT date(created_at, 'unixepoch'), count(*) FROM familias WHERE created_at >= ? GROUP BY 1`},
	}
	out := series{Dias: dias, Lineas: make([]linea, 0, len(specs))}
	for _, s := range specs {
		vals, err := a.perDay(ctx, idx, s.q, from)
		if err != nil {
			return series{}, err
		}
		out.Lineas = append(out.Lineas, linea{ID: s.id, Etiqueta: s.etiqueta, Valores: vals})
	}
	return out, nil
}

func (a *admin) uso(ctx context.Context, now time.Time) ([]usoOut, error) {
	rows, err := a.rec.db.QueryContext(ctx,
		`SELECT evento, sum(at >= ?), count(*), max(at) FROM eventos
		 GROUP BY evento ORDER BY 2 DESC, 3 DESC, evento`, now.AddDate(0, 0, -30).Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []usoOut{}
	for rows.Next() {
		var u usoOut
		if err := rows.Scan(&u.Evento, &u.D30, &u.Total, &u.Ultimo); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (a *admin) dbStats(ctx context.Context) (dbOut, error) {
	out := dbOut{Tablas: map[string]tablaOut{}}
	if a.info.DatabasePath != "" {
		if st, err := os.Stat(a.info.DatabasePath); err == nil {
			out.Bytes = st.Size()
		}
		if st, err := os.Stat(a.info.DatabasePath + "-wal"); err == nil {
			out.WalBytes = st.Size()
		}
	}
	rows, err := a.rec.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return out, err
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return out, err
		}
		names = append(names, n)
	}
	rows.Close()
	for _, n := range names {
		// n comes from sqlite_master, not from a request.
		c, err := a.count(ctx, `SELECT count(*) FROM "`+strings.ReplaceAll(n, `"`, `""`)+`"`)
		if err != nil {
			return out, err
		}
		out.Tablas[n] = tablaOut{Filas: c, Etiqueta: etiquetaTabla(n)}
	}
	return out, nil
}
