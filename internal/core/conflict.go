package core

import "strings"

// awccProcessNames lists AWCC executables only — never Dell TechHub alone.
var awccProcessNames = map[string]bool{
	"awcc.exe":                   true,
	"awcc.service.exe":           true,
	"awcc.background.server.exe": true,
	"alienwarecommandcenter.exe": true,
}

// DetectAWCCProcess returns the first matching AWCC executable name from names.
func DetectAWCCProcess(names []string) (string, bool) {
	for _, n := range names {
		if awccProcessNames[strings.ToLower(strings.TrimSpace(n))] {
			return n, true
		}
	}
	return "", false
}
