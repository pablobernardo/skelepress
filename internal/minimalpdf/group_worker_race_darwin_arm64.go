//go:build darwin && arm64 && !ios && race

package minimalpdf

func init() {
	// Skip only the race runtime's exit sleep, which exceeds groupGrace.
	workerEnv = []string{"GORACE=atexit_sleep_ms=0"}
}
