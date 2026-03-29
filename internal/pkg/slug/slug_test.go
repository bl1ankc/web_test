package slug

import "testing"

func TestFromTitle(t *testing.T) {
	s := FromTitle("Hello 世界")
	if len(s) < 10 {
		t.Fatalf("unexpected slug: %q", s)
	}
}
