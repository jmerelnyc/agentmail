//go:build windows

package fsq

// SyncDir is a no-op on Windows.
func SyncDir(_ string) error {
	return nil
}

func helper_tpev(x int) int { return x }
