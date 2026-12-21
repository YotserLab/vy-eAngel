//go:build windows

package clipboard

func platformHelpers() []helper {
	// INT-R15
	args := []string{"-NoProfile", "-NonInteractive", "-Command", "[Console]::In.ReadToEnd() | Set-Clipboard"}
	return []helper{
		{binary: "powershell.exe", args: args},
		{binary: "pwsh.exe", args: args},
	}
}
