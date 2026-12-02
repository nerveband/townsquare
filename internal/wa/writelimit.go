package wa

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Shared WhatsApp write limiter. WhatsApp logged the linked devices out after write bursts
// (2026-11-02 and 2026-12-01, both devices at 19:52:43), so every send, revoke and edit waits for
// one global slot: at least 30 s after the last WhatsApp write by ANY tool. The state is the same
// file the orchestrator's `wa` binary uses (orchestrator/wa/limiter.go), guarded by an flock on
// write.lock, so the two cannot burst together. Set TOWNSQUARE_WRITE_LIMIT_DIR to move it; empty
// disables it. Townsquare's own daily cap and gap_min/gap_max pacing still apply on top.
const writeGap = 30 * time.Second

type writeRec struct {
	T    int64  `json:"t"` // unix ms
	Kind string `json:"kind"`
	By   string `json:"by"`
}

func writeLimitDir() string {
	if d, ok := os.LookupEnv("TOWNSQUARE_WRITE_LIMIT_DIR"); ok {
		return d
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, ".orchestrator-wa")
}

// reserveWrite records a message write if the gap has passed, else returns how long to wait.
func reserveWrite(dir string, now time.Time) (time.Duration, error) {
	lock, err := os.OpenFile(filepath.Join(dir, "write.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return 0, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return 0, err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	var all, keep []writeRec
	if b, err := os.ReadFile(filepath.Join(dir, "write-limit.json")); err == nil {
		_ = json.Unmarshal(b, &all)
	}
	var last int64
	for _, r := range all {
		if now.UnixMilli()-r.T < 86400_000 {
			keep = append(keep, r)
			last = max(last, r.T)
		}
	}
	if wait := writeGap - now.Sub(time.UnixMilli(last)); last > 0 && wait > 0 {
		return wait, nil
	}
	keep = append(keep, writeRec{T: now.UnixMilli(), Kind: "message", By: "townsquare"})
	b, _ := json.Marshal(keep)
	return 0, os.WriteFile(filepath.Join(dir, "write-limit.json"), b, 0o600)
}

// WaitWriteSlot blocks until this process may do one WhatsApp write, or ctx ends.
func WaitWriteSlot(ctx context.Context) error {
	dir := writeLimitDir()
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for {
		wait, err := reserveWrite(dir, time.Now())
		if err != nil || wait <= 0 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait + 100*time.Millisecond):
		}
	}
}
