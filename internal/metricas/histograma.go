package metricas

import (
	"sort"
	"sync"
	"time"
)

// bucketsMS are the upper bounds, in milliseconds, of the latency histogram.
// A sample above the last bound counts in an overflow bucket and reports as
// the last bound.
var bucketsMS = []float64{1, 2, 5, 10, 20, 50, 100, 250, 500, 1000, 2500, 5000}

// Ruta is the in-process performance of one route pattern.
type Ruta struct {
	Ruta     string `json:"ruta"`
	Etiqueta string `json:"etiqueta,omitempty"` // Spanish name of the route; empty when it has none
	N        int64  `json:"n"`
	P50ms    int    `json:"p50ms"`
	P95ms    int    `json:"p95ms"`
	P99ms    int    `json:"p99ms"`
	Errores  int64  `json:"errores"`
}

// Rendimiento is the request metrics since the process started.
type Rendimiento struct {
	Desde      int64  `json:"desde"`
	Peticiones int64  `json:"peticiones"`
	Errores5xx int64  `json:"errores5xx"`
	Rutas      []Ruta `json:"rutas"`
}

type histograma struct {
	n, errores int64
	cubos      []int64 // len(bucketsMS)+1, the last one is the overflow
}

type histogramas struct {
	mu    sync.Mutex
	rutas map[string]*histograma
}

func (h *histogramas) observe(ruta string, d time.Duration, status int) {
	ms := float64(d) / float64(time.Millisecond)
	i := sort.SearchFloat64s(bucketsMS, ms) // first bound >= ms
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rutas == nil {
		h.rutas = map[string]*histograma{}
	}
	r := h.rutas[ruta]
	if r == nil {
		r = &histograma{cubos: make([]int64, len(bucketsMS)+1)}
		h.rutas[ruta] = r
	}
	r.n++
	r.cubos[i]++
	if status >= 500 {
		r.errores++
	}
}

// percentile is the upper bound of the bucket holding the q-th sample (0 < q <= 1).
func percentile(cubos []int64, n int64, q float64) int {
	if n == 0 {
		return 0
	}
	rank := int64(q * float64(n))
	if float64(rank) < q*float64(n) {
		rank++ // ceil
	}
	var seen int64
	for i, c := range cubos {
		seen += c
		if seen >= rank {
			if i >= len(bucketsMS) {
				i = len(bucketsMS) - 1
			}
			return int(bucketsMS[i])
		}
	}
	return int(bucketsMS[len(bucketsMS)-1])
}

func (h *histogramas) snapshot() (rutas []Ruta, peticiones, errores int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	rutas = []Ruta{}
	for name, r := range h.rutas {
		rutas = append(rutas, Ruta{
			Ruta: name, Etiqueta: etiquetasRutas[name], N: r.n, Errores: r.errores,
			P50ms: percentile(r.cubos, r.n, 0.50),
			P95ms: percentile(r.cubos, r.n, 0.95),
			P99ms: percentile(r.cubos, r.n, 0.99),
		})
		peticiones += r.n
		errores += r.errores
	}
	sort.Slice(rutas, func(i, j int) bool {
		if rutas[i].N != rutas[j].N {
			return rutas[i].N > rutas[j].N
		}
		return rutas[i].Ruta < rutas[j].Ruta
	})
	return rutas, peticiones, errores
}
