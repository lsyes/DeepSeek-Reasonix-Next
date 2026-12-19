package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// runDesktopGUI starts the desktop application with MyGo: one Go process draws
// the native UI, owns the window and drives the same App controller the former
// Electron shell reached over JSON-RPC.
func runDesktopGUI() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	app := NewApp()
	host := &mygoNativeHost{}
	app.setNativeHost(host)
	app.setNativeTray(&mygoTrayBridge{app: app})
	surface := newNativeUI(app, host)
	surface.initCommands()
	runtimeEventsEmitFallback = func(_ context.Context, name string, payload ...any) {
		surface.handleRuntimeEvent(name, payload...)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	appName := "Reasonix"
	mygo.App.SetName(appName)
	mygo.App.SetLanguages("en", "zh-Hans")
	mygo.App.OnSecondInstance(func([]string, string) {
		app.goSafe("secondInstanceLaunch", app.secondInstanceLaunch)
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			app.goSafe("showMainWindow", app.showMainWindow)
		}
	})
	menu := nativeMenu(surface, app)
	surface.menu = menu
	mygo.App.SetMenu(menu)

	var tracker *nativeWindowTracker
	var quitMu sync.Mutex
	quitting := false
	quitReady := false

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(nativeWindowOptions(surface))
		host.setWindow(win)
		surface.attach(win)
		tracker = trackNativeWindow(app, win)

		win.OnClose(func(e *mygo.CloseEvent) {
			if tracker != nil {
				tracker.flush()
			}
			if e.Quitting {
				return
			}
			if app.beforeClose(ctx) {
				e.PreventDefault()
			}
		})

		app.startup(ctx)
		applyDesktopTheme(app)
		app.domReady(ctx)
		surface.requestRefresh(refreshTabs | refreshSessions | refreshWorkspaces | refreshSettings)
		go func() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(50 * time.Millisecond):
			}
			surface.ensureActiveTab()
		}()

		// The desktop shell health gate expects two heartbeats two seconds
		// apart; the first proves this UI is present, the second that it stays.
		app.ReportDesktopWebViewReady()
		time.AfterFunc(2300*time.Millisecond, func() {
			if ctx.Err() == nil {
				app.ReportDesktopWebViewReady()
			}
		})
	})

	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if tracker != nil {
			tracker.flush()
		}
		quitMu.Lock()
		alreadyReady := quitReady
		if !alreadyReady && quitting {
			quitMu.Unlock()
			e.PreventDefault()
			return
		}
		quitMu.Unlock()
		if alreadyReady {
			return
		}
		e.PreventDefault()
		if e.SessionEnding {
			_, _ = app.requestShutdown(context.Background(), shutdownRequest{
				RequestID: newDesktopLifecycleRunID(), Reason: shutdownReasonSystemSignal,
			})
			quitMu.Lock()
			quitReady = true
			quitMu.Unlock()
			return
		}
		quitMu.Lock()
		if quitting {
			quitMu.Unlock()
			return
		}
		quitting = true
		quitMu.Unlock()
		go func() {
			status, err := app.requestShutdown(ctx, shutdownRequest{
				RequestID: newDesktopLifecycleRunID(), Reason: shutdownReasonUserQuit,
			})
			if err != nil || !status.Completed {
				slog.Warn("desktop: shutdown failed", "err", err, "outcome", status.Outcome)
				quitMu.Lock()
				quitting = false
				quitMu.Unlock()
				_, _ = mygo.Dialog.Message(mygo.MessageOptions{
					Type:    mygo.MessageError,
					Title:   surface.trNow("Reasonix could not close cleanly"),
					Message: surface.trNow("Some session data could not be saved. Reasonix is still open."),
					Detail:  errorString(err),
					Buttons: []string{surface.trNow("OK")},
				})
				return
			}
			quitMu.Lock()
			quitReady = true
			quitting = false
			quitMu.Unlock()
			mygo.App.Quit()
		}()
	})

	if err := mygo.App.Run(); err != nil {
		slog.Error("desktop: run", "err", err)
	}
	cancel()
}

func nativeWindowOptions(surface *nativeUI) mygo.WindowOptions {
	geometry := initialDesktopWindowGeometry()
	options := mygo.WindowOptions{
		Title:     "Reasonix",
		Width:     geometry.Width,
		Height:    geometry.Height,
		MinWidth:  geometry.MinWidth,
		MinHeight: geometry.MinHeight,
		Hidden:    true,
		Content:   ui.View(surface.view),
	}
	if geometry.Position == nil {
		return options
	}
	x, y, width, height := fitNativeWindow(
		geometry.Position.X, geometry.Position.Y, geometry.Width, geometry.Height,
		mygo.Screen.Displays(),
	)
	options.X, options.Y = x, y
	options.Position = &mygo.Point{X: x, Y: y}
	options.Width, options.Height = width, height
	return options
}

// fitNativeWindow keeps a saved rectangle reachable: a display that no longer
// exists cannot strand the window off-screen.
func fitNativeWindow(x, y, width, height int, displays []mygo.Display) (int, int, int, int) {
	if len(displays) == 0 {
		return x, y, width, height
	}
	primary := displays[0]
	for _, display := range displays {
		if display.Primary {
			primary = display
			break
		}
	}
	target := primary
	found := false
	for _, display := range displays {
		area := display.WorkArea
		if x+width > area.X && x < area.X+area.Width && y+height > area.Y && y < area.Y+area.Height {
			target = display
			found = true
			break
		}
	}
	area := target.WorkArea
	if width > area.Width {
		width = area.Width
	}
	if height > area.Height {
		height = area.Height
	}
	if !found {
		x = area.X + (area.Width-width)/2
		y = area.Y + (area.Height-height)/2
		return x, y, width, height
	}
	if x < area.X {
		x = area.X
	}
	if y < area.Y {
		y = area.Y
	}
	if x+width > area.X+area.Width {
		x = area.X + area.Width - width
	}
	if y+height > area.Y+area.Height {
		y = area.Y + area.Height - height
	}
	return x, y, width, height
}

func applyDesktopTheme(app *App) {
	settings := app.Settings()
	switch settings.DesktopTheme {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func nativeMenu(ui *nativeUI, app *App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{ID: "menu.file", Label: "File", Submenu: []*mygo.MenuItem{
			{ID: "menu.newChat", Label: "New chat", Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) {
				ui.newChat("global", "")
			}},
			{ID: "menu.openProject", Label: "Open project…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) {
				ui.chooseProject()
			}},
			{ID: "menu.settings", Label: "Settings", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
				ui.openPage(nativePageSettings)
			}},
			mygo.Separator(),
			{ID: "menu.show", Label: "Show Reasonix", Click: func(*mygo.MenuItem, *mygo.Window) {
				app.goSafe("showMainWindow", app.showMainWindow)
			}},
			mygo.Separator(),
			{Role: mygo.RoleClose},
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{ID: "menu.view", Label: "View", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
	})
}

type nativeWindowTracker struct {
	win    *mygo.Window
	app    *App
	mu     sync.Mutex
	state  DesktopWindowState
	timer  *time.Timer
	closed bool
}

func trackNativeWindow(app *App, win *mygo.Window) *nativeWindowTracker {
	tracker := &nativeWindowTracker{win: win, app: app}
	if state, ok := loadWindowState(); ok {
		tracker.state = state
	} else if bounds := win.Bounds(); bounds.Width > 0 && bounds.Height > 0 {
		tracker.state = DesktopWindowState{
			Width: bounds.Width, Height: bounds.Height, X: bounds.X, Y: bounds.Y,
		}
	}
	win.OnResize(func() { tracker.capture() })
	win.OnMove(func() { tracker.capture() })
	win.OnMaximize(func() {
		tracker.mu.Lock()
		tracker.state.Maximised = true
		tracker.mu.Unlock()
		tracker.schedule()
	})
	win.OnUnmaximize(func() {
		tracker.mu.Lock()
		tracker.state.Maximised = false
		tracker.mu.Unlock()
		time.AfterFunc(120*time.Millisecond, func() {
			win.Update(func() { tracker.capture() })
		})
	})
	win.OnRestore(func() {
		time.AfterFunc(120*time.Millisecond, func() {
			win.Update(func() { tracker.capture() })
		})
	})
	return tracker
}

func (t *nativeWindowTracker) capture() {
	if t == nil || t.win == nil || t.win.IsDestroyed() || t.win.IsMinimized() {
		return
	}
	bounds := t.win.Bounds()
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return
	}
	t.mu.Lock()
	t.state.X, t.state.Y = bounds.X, bounds.Y
	t.state.Width, t.state.Height = bounds.Width, bounds.Height
	t.state.Maximised = t.win.IsMaximized()
	t.mu.Unlock()
	t.schedule()
}

func (t *nativeWindowTracker) schedule() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(350*time.Millisecond, func() {
		t.mu.Lock()
		state := t.state
		closed := t.closed
		t.mu.Unlock()
		if !closed {
			_ = t.app.SaveWindowState(state)
		}
	})
	t.mu.Unlock()
}

// flush saves the current bounds synchronously. It runs on the main thread.
func (t *nativeWindowTracker) flush() {
	if t == nil || t.win == nil || t.win.IsDestroyed() {
		return
	}
	if bounds := t.win.Bounds(); bounds.Width > 0 && bounds.Height > 0 && !t.win.IsMinimized() {
		t.mu.Lock()
		t.state.X, t.state.Y = bounds.X, bounds.Y
		t.state.Width, t.state.Height = bounds.Width, bounds.Height
		t.state.Maximised = t.win.IsMaximized()
		t.mu.Unlock()
	}
	t.mu.Lock()
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	state := t.state
	t.mu.Unlock()
	_ = t.app.SaveWindowState(state)
}
