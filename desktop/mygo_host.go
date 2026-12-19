package main

import (
	"context"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

// mygoNativeHost implements the nativeHost interface with MyGo's desktop
// surfaces. The shell owns the window, dialogs and lifecycle; App keeps owning
// every business decision.
type mygoNativeHost struct {
	mu  sync.Mutex
	win *mygo.Window
}

var _ nativeHost = (*mygoNativeHost)(nil)

func (h *mygoNativeHost) setWindow(win *mygo.Window) {
	h.mu.Lock()
	h.win = win
	h.mu.Unlock()
}

func (h *mygoNativeHost) window() *mygo.Window {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.win
}

func (h *mygoNativeHost) ShowWindow(context.Context) {
	if win := h.window(); win != nil {
		win.Show()
		win.Focus()
	}
}

func (h *mygoNativeHost) ShowApplication(context.Context) {
	mygo.App.Show()
	if win := h.window(); win != nil {
		win.Show()
		win.Focus()
	}
}

func (h *mygoNativeHost) HideWindow(context.Context) {
	if win := h.window(); win != nil {
		win.Hide()
	}
}

func (h *mygoNativeHost) HideApplication(context.Context) { mygo.App.Hide() }

func (h *mygoNativeHost) MaximiseWindow(context.Context) {
	if win := h.window(); win != nil {
		win.Maximize()
	}
}

func (h *mygoNativeHost) UnmaximiseWindow(context.Context) {
	if win := h.window(); win != nil {
		win.Unmaximize()
	}
}

func (h *mygoNativeHost) MinimiseWindow(context.Context) {
	if win := h.window(); win != nil {
		win.Minimize()
	}
}

func (h *mygoNativeHost) UnminimiseWindow(context.Context) {
	if win := h.window(); win != nil && win.IsMinimized() {
		win.Restore()
	}
}

func (h *mygoNativeHost) ToggleMaximiseWindow(context.Context) {
	if win := h.window(); win != nil {
		win.ToggleMaximize()
	}
}

func (h *mygoNativeHost) CenterWindow(context.Context) {
	if win := h.window(); win != nil {
		win.Center()
	}
}

func (h *mygoNativeHost) WindowIsMaximised(context.Context) bool {
	if win := h.window(); win != nil {
		return win.IsMaximized()
	}
	return false
}

func (h *mygoNativeHost) WindowIsMinimised(context.Context) bool {
	if win := h.window(); win != nil {
		return win.IsMinimized()
	}
	return false
}

func (h *mygoNativeHost) SetWindowPosition(_ context.Context, x, y int) {
	if win := h.window(); win != nil {
		win.SetPosition(x, y)
	}
}

func (h *mygoNativeHost) SetWindowTitle(_ context.Context, title string) {
	if win := h.window(); win != nil {
		win.SetTitle(title)
	}
}

func (h *mygoNativeHost) Screens(context.Context) ([]nativeScreen, error) {
	displays := mygo.Screen.Displays()
	out := make([]nativeScreen, 0, len(displays))
	for _, d := range displays {
		out = append(out, nativeScreen{
			Width:   d.WorkArea.Width,
			Height:  d.WorkArea.Height,
			Primary: d.Primary,
			Scale:   d.ScaleFactor,
		})
	}
	return out, nil
}

func (h *mygoNativeHost) OpenDirectoryDialog(_ context.Context, opts nativeDialogOptions) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            h.window(),
		Title:             opts.Title,
		DefaultPath:       opts.DefaultDirectory,
		Filters:           mygoFilters(opts.Filters),
		Directory:         true,
		CreateDirectories: opts.CanCreateDirectories,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (h *mygoNativeHost) OpenFileDialog(_ context.Context, opts nativeDialogOptions) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            h.window(),
		Title:             opts.Title,
		DefaultPath:       opts.DefaultDirectory,
		Filters:           mygoFilters(opts.Filters),
		CreateDirectories: opts.CanCreateDirectories,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (h *mygoNativeHost) SaveFileDialog(_ context.Context, opts nativeDialogOptions) (string, error) {
	path := strings.TrimSpace(opts.DefaultFilename)
	if defaultDir := strings.TrimSpace(opts.DefaultDirectory); defaultDir != "" && path != "" {
		path = strings.TrimRight(defaultDir, "/\\") + "/" + path
	}
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:            h.window(),
		Title:             opts.Title,
		DefaultPath:       path,
		Filters:           mygoFilters(opts.Filters),
		CreateDirectories: opts.CanCreateDirectories,
	})
}

func (h *mygoNativeHost) MessageDialog(_ context.Context, opts nativeMessageOptions) (string, error) {
	buttons := opts.Buttons
	if len(buttons) == 0 {
		buttons = []string{"OK"}
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:        h.window(),
		Type:          mygo.MessageType(opts.Type),
		Title:         opts.Title,
		Message:       opts.Message,
		Buttons:       buttons,
		DefaultButton: -1,
		CancelButton:  -1,
	})
	if err != nil {
		return "", err
	}
	// MyGo reports an index; the desktop host protocol reports the label.
	if res.Button >= 0 && res.Button < len(buttons) {
		return buttons[res.Button], nil
	}
	return "", nil
}

func (h *mygoNativeHost) OpenExternal(_ context.Context, url string) {
	_ = mygo.Shell.OpenExternal(url)
}

func (h *mygoNativeHost) Quit(context.Context) { mygo.App.Quit() }

func (h *mygoNativeHost) OpenDevTools(context.Context) {}

func mygoFilters(filters []nativeFileFilter) []mygo.FileFilter {
	if len(filters) == 0 {
		return nil
	}
	out := make([]mygo.FileFilter, 0, len(filters))
	for _, f := range filters {
		var extensions []string
		for _, pattern := range strings.FieldsFunc(f.Pattern, func(r rune) bool { return r == ';' || r == ',' }) {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" {
				continue
			}
			if pattern == "*" || pattern == "*.*" {
				extensions = append(extensions, "*")
				continue
			}
			pattern = strings.TrimPrefix(pattern, "*.")
			pattern = strings.TrimPrefix(pattern, ".")
			if pattern != "" {
				extensions = append(extensions, pattern)
			}
		}
		if len(extensions) == 0 {
			continue
		}
		out = append(out, mygo.FileFilter{Name: f.DisplayName, Extensions: extensions})
	}
	return out
}
