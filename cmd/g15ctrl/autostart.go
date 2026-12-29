package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/config"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func runAutostartCmd(args []string, out, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: g15ctrl autostart <on|off|status>")
		return 1
	}
	action := strings.ToLower(args[0])
	switch action {
	case "status":
		enabled, err := safety.AutostartEnabled()
		if err != nil {
			fmt.Fprintf(errOut, "autostart: %v\n", err)
			return 1
		}
		fmt.Fprintf(out, "autostart: %t\n", enabled)
		return 0
	case "on", "off":
		if elevated, err := elevatedCheck(); err != nil || !elevated {
			fmt.Fprintln(errOut, "elevated privileges required to change start-at-logon")
			return 1
		}
		cfgPath := config.DefaultPath()
		cfg, err := config.Load(cfgPath)
		if err != nil {
			cfg = config.Default()
		}
		if action == "on" {
			exe, err := os.Executable()
			if err != nil {
				fmt.Fprintf(errOut, "resolve executable: %v\n", err)
				return 1
			}
			if err := safety.EnableAutostart(exe); err != nil {
				fmt.Fprintf(errOut, "enable autostart: %v\n", err)
				return 1
			}
			cfg.StartAtLogon = true
			_ = config.SaveAtomic(cfgPath, cfg)
			fmt.Fprintln(out, "autostart: enabled")
			return 0
		}
		if err := safety.DisableAutostart(); err != nil {
			fmt.Fprintf(errOut, "disable autostart: %v\n", err)
			return 1
		}
		cfg.StartAtLogon = false
		_ = config.SaveAtomic(cfgPath, cfg)
		fmt.Fprintln(out, "autostart: disabled")
		return 0
	default:
		fmt.Fprintln(errOut, "usage: g15ctrl autostart <on|off|status>")
		return 1
	}
}
