//go:build !windows

package main

import (
	"log"
	"os"
	"time"
)

// Μόνο για τις δοκιμές: «κάρτα ήχου» που απλώς καταναλώνει τον ήχο σε πραγματικό χρόνο.
func startOutput(p *player) error {
	go func() {
		b := make([]byte, outRate/50*8)
		for range time.Tick(20 * time.Millisecond) {
			p.Read(b)
		}
	}()
	return nil
}
func outputErr() error           { return nil }
func openWindow(url, dir string) { log.Println("Παράθυρο:", url) }
func openPath(string)            {}
func setAutostart(bool) error    { return nil }
func syncInstalled() error       { return nil }
func autostartOn() bool          { return false }
func keepAwake(bool)             {}
func tray(*app, string)          {}
func trayQuit()                  {}
func relaunch(int, string)       {}
func fatal(s string)             { log.Println(s); os.Exit(1) }
