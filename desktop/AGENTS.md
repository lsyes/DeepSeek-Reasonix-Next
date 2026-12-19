# Desktop agent notes

Desktop Go is a separate module; root Go tests do not cover it. The desktop
window is MyGo native UI, written in Go; there is no React/Electron frontend.

## Architecture

- `native_app.go` starts the MyGo application: window, menu, lifecycle,
  single-instance lock, quit/shutdown coordination and window-state tracking.
- `native_ui.go` owns the UI state (signals), the runtime-event bridge
  (`runtimeEventsEmitFallback` → `nativeUI.handleRuntimeEvent`) and the actions
  that call `App` methods in goroutines.
- `native_ui_views.go` builds the view tree with `package ui` and `style`: it
  runs once per window; properties bind to signals.
- `mygo_host.go` implements the existing `nativeHost` interface with MyGo
  windows, dialogs, clipboard/shell calls and screens.
- `App` remains the single business owner. `nativeHost` is the only route from
  business code to window/dialog surfaces. The `--host-rpc` stdio transport
  and `internal/hostrpc` stay for headless automation and their tests.

Rules that matter for UI changes:

- Never write signals while a view is being made. Write them in handlers,
  `ui.Watch` apply functions, or via `win.Update`. Views read mutable state
  through bindings/functions; a direct `signal.Get()` in the view body reads
  once and MyGo reports it as an issue (`ui.Tester.Untracked`).
- App methods can block. Call them from goroutines, then post results with
  `win.Update`. The event bridge already runs off the main thread and moves
  updates to the main thread.
- Events are routed by tab ID (`wireEventTab`); only the active tab's
  `agent:event` frames mutate the transcript. Do not let another tab leak in.
- `turn_done` reloads durable history after a short delay. Do not set the
  running state optimistically on submit; `turn_started`/`turn_done` own it.
- Rows are keyed by stable identities (message/tool IDs), never positions.
  Streaming updates only signals of the owning row.
- Model/settings/commands surfaces use the same `App` methods as before; do not
  add a second business layer to the UI.
- The retired Wails/Electron instructions about React state, browser scroll
  writers and pnpm tests do not apply. `mygo vet` and the Go tests are the
  gates.

## Verification

```sh
cd desktop
go tool mygo vet .
go test -run 'TestNative' .       # view + event reducer against a real turn
go test .                          # full desktop suite (long)
```

When adding an `App` method that should be reachable from the old shell
contract, regenerate the contract snapshot and execute the complete desktop
suite. `mygo vet` catches native-UI issues such as signals written in a view.
