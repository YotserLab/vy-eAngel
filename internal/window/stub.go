//go:build !linux

package window

func NewPlatformProvider() Provider { return nil }
