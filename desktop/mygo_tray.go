package main

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo"
)

//go:embed build/trayTemplate@2x.png
var mygoTrayIcon []byte

// mygoTrayBridge gives the desktop a tray in native-UI mode through MyGo's
// pure-Go tray, without the legacy systray toolkit or a GTK main loop.
type mygoTrayBridge struct {
	app  *App
	mu   sync.Mutex
	tray *mygo.Tray
}

func (b *mygoTrayBridge) startTray(a *App) bool {
	if a == nil {
		a = b.app
	}
	if a == nil || a.shuttingDown.Load() || a.forceQuit.Load() {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tray != nil {
		return true
	}
	labels := trayMenuLabels(a.trayLocale())
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "reasonix",
		Icon:           mygoTrayIcon,
		IconIsTemplate: true,
		ToolTip:        "Reasonix",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{Label: labels.openTitle, Click: func(*mygo.MenuItem, *mygo.Window) {
				a.goSafe("showFromTray", a.showFromTray)
			}},
			mygo.Separator(),
			{Label: labels.quitTitle, Click: func(*mygo.MenuItem, *mygo.Window) {
				a.goSafe("quitFromTray", a.quitFromTray)
			}},
		}),
	})
	if err != nil {
		a.setTrayHealth(nil, "unavailable", "native_tray_unavailable")
		return false
	}
	b.tray = tray
	a.setTrayHealth(nil, "ready", "")
	return true
}

func (b *mygoTrayBridge) stopTray(a *App) {
	b.mu.Lock()
	tray := b.tray
	b.tray = nil
	b.mu.Unlock()
	if tray != nil {
		tray.Destroy()
	}
	if a != nil {
		a.setTrayHealth(nil, "unavailable", "tray_exited")
	}
}

func (b *mygoTrayBridge) updateTrayLocale(a *App, locale string) {
	b.mu.Lock()
	tray := b.tray
	b.mu.Unlock()
	if tray == nil || a == nil {
		return
	}
	labels := trayMenuLabels(locale)
	tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: labels.openTitle, Click: func(*mygo.MenuItem, *mygo.Window) {
			a.goSafe("showFromTray", a.showFromTray)
		}},
		mygo.Separator(),
		{Label: labels.quitTitle, Click: func(*mygo.MenuItem, *mygo.Window) {
			a.goSafe("quitFromTray", a.quitFromTray)
		}},
	}))
}

func (a *App) setNativeTray(bridge *mygoTrayBridge) {
	a.mu.Lock()
	a.nativeTray = bridge
	a.mu.Unlock()
}
