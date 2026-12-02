package hand

import "testing"

func TestFmt(t *testing.T) {
	cases := map[string]string{
		F(1.25, 1): "1.2", F(0.35, 1): "0.3", F(2.5, 0): "2", F(-0.04, 1): "-0.0",
		Repr(756): "756.0", Repr(46.5): "46.5", Repr(0.1): "0.1",
		Num(3.10, 2): "3.1", Num(4, 2): "4",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}
