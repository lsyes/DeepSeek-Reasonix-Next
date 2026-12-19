package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"reasonix/internal/config"
)

func TestNativeUIFollowsARealTurn(t *testing.T) {
	isolateDesktopUserDirs(t)
	setDesktopTestCredential(t, "TEST_MODEL_KEY", "sk-test")
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok from model\"}}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(stub.Close)

	cfg := config.Default()
	cfg.DefaultModel = "test/test-model"
	cfg.Desktop.ProviderAccess = []string{"test"}
	cfg.Providers = []config.ProviderEntry{{
		Name: "test", Kind: "openai", BaseURL: stub.URL, Model: "test-model", APIKeyEnv: "TEST_MODEL_KEY",
	}}
	if err := cfg.SaveTo(config.UserConfigPath()); err != nil {
		t.Fatalf("save config: %v", err)
	}

	app := NewApp()
	app.ctx = t.Context()
	installNoopRuntimeEvents(app)
	t.Cleanup(app.closeSessionServices)
	meta, err := app.EnsureBlankTab("global", "")
	if err != nil {
		t.Fatalf("EnsureBlankTab: %v", err)
	}

	type captured struct {
		name    string
		payload []any
	}
	events := make(chan captured, 128)
	tab := app.tabs[meta.ID]
	if tab == nil || tab.sink == nil {
		t.Fatal("blank tab has no event sink")
	}
	tab.sink.runtimeEvents.emit = func(_ context.Context, name string, payload ...any) {
		events <- captured{name: name, payload: append([]any(nil), payload...)}
	}

	u := newNativeUI(app, &mygoNativeHost{})
	u.tabs.Set([]TabMeta{meta})
	u.activeTabID.Set(meta.ID)
	u.activeWasReady = true

	if err := app.SubmitToTab(meta.ID, "hello"); err != nil {
		t.Fatalf("SubmitToTab: %v", err)
	}

	deadline := time.After(30 * time.Second)
	sawDone := false
	for !sawDone {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for turn_done")
		case ev := <-events:
			if ev.name != "agent:event" {
				continue
			}
			wire, _, ok := decodeWireEvent(ev.payload[0])
			if !ok {
				continue
			}
			if wire.Kind == "turn_done" {
				sawDone = true
			}
			u.applyRuntimeEvent(ev.name, ev.payload...)
		}
	}

	var text strings.Builder
	for _, row := range u.messages.Peek() {
		text.WriteString(row.Text.Peek())
	}
	if !strings.Contains(text.String(), "ok from model") {
		t.Fatalf("transcript text = %q", text.String())
	}
	if u.running.Peek() {
		t.Fatal("UI stayed running after turn_done")
	}
	history := app.HistoryForTab(meta.ID)
	found := false
	for _, msg := range history {
		if strings.Contains(msg.Content, "ok from model") {
			found = true
		}
	}
	if !found {
		t.Fatalf("controller history is missing the reply: %+v", history)
	}
}
