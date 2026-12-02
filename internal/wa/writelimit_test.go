package wa

import (
	"testing"
	"time"
)

func TestReserveWriteGap(t *testing.T) {
	dir := t.TempDir()
	now := time.Unix(1_800_000_000, 0)
	if w, err := reserveWrite(dir, now); err != nil || w != 0 {
		t.Fatalf("first write: %v %v", w, err)
	}
	if w, _ := reserveWrite(dir, now.Add(10*time.Second)); w < 19*time.Second || w > 20*time.Second {
		t.Fatalf("second write must wait about 20 s, got %v", w)
	}
	if w, _ := reserveWrite(dir, now.Add(31*time.Second)); w != 0 {
		t.Fatalf("after the gap: %v", w)
	}
}
