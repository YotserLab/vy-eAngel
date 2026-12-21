package clipboard

// windowsTestHelpers mirrors the windows candidate list so the contract is
// testable on Linux without compiling the windows-tagged file.
func windowsTestHelpers() []helper {
	args := []string{"-NoProfile", "-NonInteractive", "-Command", "[Console]::In.ReadToEnd() | Set-Clipboard"}
	return []helper{
		{binary: "powershell.exe", args: args},
		{binary: "pwsh.exe", args: args},
	}
}
