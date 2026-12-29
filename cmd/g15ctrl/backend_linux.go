//go:build linux

package main

import "github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"

func openPlatformBackend() (hal.Backend, error) {
	return hal.NewLinuxBackend(""), nil
}
