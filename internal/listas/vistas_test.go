package listas

import (
	"fmt"
	"testing"
	"time"
)

func TestVistasForgetTheOldAndTheOldest(t *testing.T) {
	start := time.Unix(0, 0)
	key := func(i int) vistaKey { return vistaKey{1, fmt.Sprint(i)} }
	var v vistas
	for i := range maxVistas + 1 {
		v.put(key(i), leida{at: start.Add(time.Duration(i) * time.Second)})
	}
	now := start.Add(time.Minute)
	if _, ok := v.get(key(0), now); ok || len(v.read) != maxVistas {
		t.Errorf("full: oldest kept = %v, %d links, want %d", ok, len(v.read), maxVistas)
	}
	if _, ok := v.get(key(1), now); !ok {
		t.Error("full: a recent link was dropped")
	}
	if _, ok := v.get(key(1), start.Add(time.Second+vistaTTL)); ok {
		t.Error("an expired link was served")
	}
	v.put(key(99), leida{at: start.Add(time.Hour)})
	if len(v.read) != 1 {
		t.Errorf("expired links still in memory: %d", len(v.read)-1)
	}
}
