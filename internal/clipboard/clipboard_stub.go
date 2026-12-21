//go:build !linux && !windows

package clipboard

func platformHelpers() []helper {
	return nil
}
