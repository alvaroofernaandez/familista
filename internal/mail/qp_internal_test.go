package mail

import (
	"bytes"
	"testing"
)

func TestWriteQPEncodesEveryLineBreakAsOneCRLF(t *testing.T) {
	for _, in := range []string{"a\r\nb", "a\nb"} {
		var b bytes.Buffer
		if err := writeQP(&b, in); err != nil {
			t.Fatal(err)
		}
		if got := b.String(); got != "a\r\nb" {
			t.Errorf("writeQP(%q) = %q, want %q", in, got, "a\r\nb")
		}
	}
}
