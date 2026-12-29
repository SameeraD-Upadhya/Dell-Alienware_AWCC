//go:build windows

package core

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// IsAWCCRunning scans running processes for AWCC itself (not Dell TechHub alone).
func IsAWCCRunning() (string, bool, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", false, err
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return "", false, err
	}

	var names []string
	for {
		names = append(names, windows.UTF16ToString(entry.ExeFile[:]))
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	name, found := DetectAWCCProcess(names)
	return name, found, nil
}
