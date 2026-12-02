//go:build windows

package wa

import "os"

// The shared limiter file is only used alongside the orchestrator on macOS; Windows installs
// keep the per-process limit without a cross-process lock.
func lockFile(f *os.File) error { return nil }
func unlockFile(f *os.File)     {}
