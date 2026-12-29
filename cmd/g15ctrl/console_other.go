//go:build !windows

package main

func detachIfStandaloneConsole() bool {
	return false
}
