module koudouni

go 1.22

replace golang.org/x/sys => github.com/golang/sys v0.30.0

replace fyne.io/systray => github.com/fyne-io/systray v1.11.0

require (
	fyne.io/systray v1.11.0
	github.com/ebitengine/oto/v3 v3.3.3
	github.com/hajimehoshi/go-mp3 v0.3.4
	github.com/jfreymuth/oggvorbis v1.0.5
	golang.org/x/sys v0.30.0
)

require (
	github.com/ebitengine/purego v0.8.0 // indirect
	github.com/godbus/dbus/v5 v5.1.0 // indirect
	github.com/jfreymuth/vorbis v1.0.2 // indirect
)
