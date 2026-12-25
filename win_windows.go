package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"fyne.io/systray"
	"github.com/ebitengine/oto/v3"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed app.ico
var icon []byte

var otoCtx *oto.Context
var otoPlayer *oto.Player

func startOutput(p *player) error {
	c, ready, err := oto.NewContext(&oto.NewContextOptions{SampleRate: outRate, ChannelCount: 2, Format: oto.FormatFloat32LE})
	if err != nil {
		return err
	}
	<-ready
	if err := c.Err(); err != nil {
		return err
	}
	otoCtx = c
	otoPlayer = c.NewPlayer(p)
	otoPlayer.SetBufferSize(outRate / 5 * 8) // 0,2 δευτερόλεπτα
	otoPlayer.Play()
	return nil
}

func outputErr() error {
	if otoCtx == nil {
		return nil
	}
	if err := otoCtx.Err(); err != nil {
		return err
	}
	return otoPlayer.Err()
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func openPath(p string) {
	windows.ShellExecute(0, u16("open"), u16(p), nil, nil, windows.SW_SHOWNORMAL)
}

// openWindow: παράθυρο εφαρμογής με Edge ή Chrome, αλλιώς ο προεπιλεγμένος browser.
func openWindow(url, dir string) {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			p := filepath.Join(base, rel)
			if base == "" {
				continue
			}
			if _, err := os.Stat(p); err == nil {
				if exec.Command(p, "--app="+url, "--window-size=1280,900").Start() == nil {
					return
				}
			}
		}
	}
	openPath(url)
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const runName = "MousikoKoudouni"

// Το πρόγραμμα αντιγράφεται σε μόνιμη θέση, ώστε να ξεκινά ακόμη κι αν σβηστεί το αρχείο από τις Λήψεις.
func installed() string {
	return filepath.Join(os.Getenv("LocalAppData"), "Programs", "MousikoKoudouni", "MousikoKoudouni.exe")
}

func syncInstalled() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dst := installed()
	if strings.EqualFold(exe, dst) {
		return nil
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	if old, e := os.ReadFile(dst); e == nil && bytes.Equal(old, b) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dst+".new", b, 0o755); err != nil {
		return err
	}
	return os.Rename(dst+".new", dst)
}

func setAutostart(on bool) error {
	if on {
		if err := syncInstalled(); err != nil {
			return err
		}
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runName); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	return k.SetStringValue(runName, fmt.Sprintf(`"%s" --hidden`, installed()))
}

func autostartOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(runName)
	return err == nil && v == fmt.Sprintf(`"%s" --hidden`, installed())
}

var setThreadExecutionState = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")

func keepAwake(on bool) { // ο υπολογιστής δεν μπαίνει σε αναστολή· η οθόνη μπορεί να σβήσει
	if on {
		runtime.LockOSThread()
		setThreadExecutionState.Call(0x80000001)
	}
}

func relaunch(port int, dir string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	c := exec.Command(exe, "--hidden", "--wait", "--port", fmt.Sprint(port), "--data", dir)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.Start()
}

func fatal(s string) {
	windows.MessageBox(0, u16(s), u16("Μουσικό Κουδούνι"), windows.MB_ICONERROR)
	os.Exit(1)
}

func trayQuit() { systray.Quit() }

func tray(a *app, url string) {
	systray.Run(func() {
		systray.SetIcon(icon)
		systray.SetTooltip("Μουσικό Κουδούνι")
		open := systray.AddMenuItem("Άνοιγμα", "")
		ring := systray.AddMenuItem("Χτύπα κουδούνι τώρα", "")
		stop := systray.AddMenuItem("Σταμάτα τη μουσική", "")
		systray.AddSeparator()
		quit := systray.AddMenuItem("Έξοδος (δεν θα χτυπά)", "")
		go func() {
			for {
				select {
				case <-open.ClickedCh:
					openWindow(url, "")
				case <-ring.ClickedCh:
					a.e.command("ring", "", 0)
				case <-stop.ClickedCh:
					a.e.command("stop", "", 0)
				case <-quit.ClickedCh:
					a.quit()
				}
			}
		}()
	}, func() {})
}
