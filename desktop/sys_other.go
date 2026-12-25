//go:build !windows

package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func hideWindow(*exec.Cmd) {}

// tunCounters returns the bytes sent into and received from the TUN.
func tunCounters() (tx, rx uint64, ok bool) {
	b, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		name, rest, found := strings.Cut(l, ":")
		f := strings.Fields(rest)
		if !found || strings.TrimSpace(name) != tunName || len(f) < 9 {
			continue
		}
		rx, _ = strconv.ParseUint(f[0], 10, 64)
		tx, _ = strconv.ParseUint(f[8], 10, 64)
		// The kernel counts from the interface's side: what apps send is its "transmit".
		return tx, rx, true
	}
	return
}

// setSystemProxy configures GNOME / Zorin OS desktop proxy settings when running in System Proxy mode.
func setSystemProxy(on bool, httpPort, socksPort int) {
	if _, err := exec.LookPath("gsettings"); err != nil {
		return
	}
	run := func(args ...string) {
		_ = exec.Command("gsettings", args...).Run()
	}
	if !on {
		run("set", "org.gnome.system.proxy", "mode", "none")
		return
	}
	run("set", "org.gnome.system.proxy.http", "host", "127.0.0.1")
	run("set", "org.gnome.system.proxy.http", "port", strconv.Itoa(httpPort))
	run("set", "org.gnome.system.proxy.https", "host", "127.0.0.1")
	run("set", "org.gnome.system.proxy.https", "port", strconv.Itoa(httpPort))
	run("set", "org.gnome.system.proxy.socks", "host", "127.0.0.1")
	run("set", "org.gnome.system.proxy.socks", "port", strconv.Itoa(socksPort))
	run("set", "org.gnome.system.proxy", "ignore-hosts", "['localhost', '127.0.0.0/8', '::1', '192.168.0.0/16', '10.0.0.0/8']")
	run("set", "org.gnome.system.proxy", "mode", "manual")
}
