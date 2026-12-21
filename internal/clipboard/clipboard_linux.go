//go:build linux

package clipboard

func platformHelpers() []helper {
	// INT-R15
	return []helper{
		{binary: "wl-copy"},
		{binary: "xclip", args: []string{"-selection", "clipboard"}},
	}
}
