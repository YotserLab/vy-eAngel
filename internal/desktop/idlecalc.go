package desktop

// windowsIdleMilliseconds computes elapsed idle time from two 32-bit
// millisecond tick counters. Unsigned subtraction is wraparound-safe for
// intervals shorter than the 49.7-day wrap period of the Windows tick count.
func windowsIdleMilliseconds(lastInputTick, currentTick uint32) uint64 {
	// DSK-R15
	return uint64(currentTick - lastInputTick)
}
