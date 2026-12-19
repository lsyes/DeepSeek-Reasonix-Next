# Reasonix Desktop (MyGo native UI)

A native desktop application around the Reasonix Go kernel. The same
transport-agnostic `control.Controller` that backs the chat TUI and the HTTP/SSE
server runs in one Go process with a window drawn by
[MyGo](https://mygo.egoist.dev)'s `ui` package: no Electron, no system webview,
no TypeScript build and no Node/Bun toolchain.

```
┌──────────────────────────────────────────────────────────────┐
│  MyGo window (desktop/native_app.go, native_ui*.go)           │
│    native UI drawn in Go: sidebar, transcript, composer,      │
│    approvals, settings, command console                       │
└───────────────▲────────────────────────────┬─────────────────┘
       method calls of App                      typed runtime events
┌───────────────┴────────────────────────────▼─────────────────┐
│  desktop/app.go   App + eventSink (event.Sink)                │
│  desktop/mygo_host.go   native window/dialogs/menus adapter   │
└───────────────▲────────────────────────────┬─────────────────┘
       commands │                            │ typed event stream
┌───────────────┴────────────────────────────▼─────────────────┐
│  internal/boot.Build → internal/control.Controller (kernel)  │
│  (same assembly the CLI uses: providers, tools, gate, …)     │
└──────────────────────────────────────────────────────────────┘
```

Model/provider setup: [English guide](../docs/MODEL_SETTINGS.md) · [中文指南](../docs/MODEL_SETTINGS.zh-CN.md).

## What the native UI includes

- Chat transcript with streaming Markdown and reasoning, tool cards,
  notices, optimistic user messages and session switching.
- Sessions sidebar with search, projects, new chat, rename, archive and
  workspace-scoped sessions. Clicking a chat activates its persisted session.
- Composer with multiline input (Enter sends, Shift+Enter adds a line), model
  picker, cancel/stop, queued-turn feedback, task list and background-job
  counter.
- Pending approval cards (allow once/session/always, deny), structured
  `ask` questions (single and multi select), and desktop notifications when
  the window is not focused.
- Settings for appearance, default model, providers and API keys, close
  behavior, update checks and language, plus a reveal-config-file action.
- **All commands** console: every exported method of `App` — the complete
  desktop command surface the Electron host protocol could invoke — is
  searchable and callable with JSON arguments, with JSON result output. This
  keeps remote hosts, browser tools, MCP, terminals, tasks, diagnostics and
  other backend features reachable from the native app.
- Menu bar items (new chat, open project, settings, quit) and the existing
  in-process system tray and window-state persistence.

The old `--host-rpc` stdio JSON-RPC transport remains available for headless
automation and its regression tests; it no longer has an Electron client in
this repository.

## Why a nested module

`desktop/` is its own Go module (`module reasonix/desktop`, `replace reasonix =>
../`). The parent module's `go build / vet / test ./...` skips this directory,
while the import path stays under `reasonix/` so it can still import the
`reasonix/internal/*` kernel. MyGo is pure Go with no cgo, so the desktop build
also keeps the single-binary story.

## Prerequisites

- Go 1.27.3 or later (MyGo's native UI needs it). The module pins `mygo` as a
  dependency and its CLI as a Go tool.
- No Node, Bun, pnpm, Electron or system webview packages are needed.
- On Linux native UI uses GTK 4 and the GPU stack MyGo picks (Vulkan or
  OpenGL); on macOS and Windows MyGo uses the system toolkits.

## Develop

```sh
cd desktop
go run .                 # build and launch the native app
go tool mygo dev         # live rebuild/restart while editing .go files
go tool mygo vet .       # MyGo's native UI checks plus go vet
go run . -emit-contract testdata  # regenerate the headless contract snapshot
```

The app name, identifier and package metadata live in
[`mygo.json`](mygo.json); no JavaScript configuration is involved.

## Test

The desktop package is a nested Go module, so parent `go test ./...` does not run
it:

```sh
make desktop-test        # cd desktop && go test .
make desktop-test-short  # skips slow desktop integration/e2e checks
```

Native UI tests mount the view with `ui.NewTester` without a window:

```sh
cd desktop && go test -run 'TestNative' .
```

`TestNativeUIFollowsARealTurn` drives a real controller against a loopback
provider and proves that `agent:event` frames stream into the transcript.

## Build

```sh
cd desktop
go tool mygo build       # app bundles / installers under build/native
```

`go tool mygo build` reads [`mygo.json`](mygo.json), embeds the icon from
`resources/icon.png`, and produces the platform packages. The Electron shell,
the Vite/React frontend and its pnpm workspace were removed in the MyGo
migration. The legacy Electron packaging scripts under `packaging/` remain for
the historical signing/packaging contract tests; they are not the supported
build path. The old host protocol and App command surface remain the backend
contract.

See [`docs/DESKTOP_SHELL_MIGRATION.md`](../docs/DESKTOP_SHELL_MIGRATION.md) for
the historical Wails→Electron record and
[`native_ui.go`](native_ui.go) / [`native_app.go`](native_app.go) for the
current shell host.
