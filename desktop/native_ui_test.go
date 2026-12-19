package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"reasonix/internal/eventwire"
)

func testNativeUI() *nativeUI {
	app := NewApp()
	return newNativeUI(app, &mygoNativeHost{})
}

func TestNativeEmptyChatView(t *testing.T) {
	u := testNativeUI()
	tt := ui.NewTester(u.view, 1100, 720)
	if !tt.HasText("Start a conversation") {
		t.Fatalf("empty chat is missing its call to action; texts: %q", tt.Texts())
	}
	if !tt.HasText("New chat") {
		t.Fatalf("empty chat is missing the new-chat button; texts: %q", tt.Texts())
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("open settings: %v", err)
	}
	if !tt.HasText("Appearance") || !tt.HasText("Providers") {
		t.Fatalf("settings view did not open; texts: %q", tt.Texts())
	}
	if err := tt.Click("All commands"); err != nil {
		t.Fatalf("open commands: %v", err)
	}
	if !tt.HasText("All desktop commands") {
		t.Fatalf("command console did not open; texts: %q", tt.Texts())
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("signals read once outside bindings: %v", untracked)
	}
}

func TestNativeChatViewWithMessages(t *testing.T) {
	u := testNativeUI()
	u.tabs.Set([]TabMeta{{
		ID: "tab-1", Scope: "global", TopicTitle: "Fix the build", WorkspaceName: "Global",
		Label: "deepseek/chat", Ready: true, Active: true,
	}})
	u.activeTabID.Set("tab-1")
	user := newChatRow("u1", "user", "")
	user.Text.Set("Hello")
	user.Done.Set(true)
	assistant := newChatRow("a1", "assistant", "Reasonix")
	assistant.Text.Set("Hello world")
	assistant.Done.Set(true)
	u.messages.Set([]*chatRow{user, assistant})
	tt := ui.NewTester(u.view, 1100, 720)
	for _, want := range []string{"Fix the build", "Hello world", "deepseek/chat"} {
		if !tt.HasText(want) {
			t.Fatalf("chat view is missing %q; texts: %q", want, tt.Texts())
		}
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("signals read once outside bindings: %v", untracked)
	}
}

func TestNativeAgentEventsStreamIntoTheTranscript(t *testing.T) {
	u := testNativeUI()
	u.activeTabID.Set("tab-1")
	u.tabs.Set([]TabMeta{{ID: "tab-1", Ready: true, Active: true, Scope: "global"}})

	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "turn_started"}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "reasoning", Text: "thinking "}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "text", Text: "Hello "}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "text", Text: "world"}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{
		Kind: "tool_dispatch", Tool: &eventwire.Tool{ID: "c1", Name: "read_file", Args: "{}"},
	}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{
		Kind: "tool_result", Tool: &eventwire.Tool{ID: "c1", Name: "read_file", Output: "contents"},
	}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "turn_done"}, TabID: "tab-1"})

	if u.running.Peek() {
		t.Fatal("turn_done must stop the running state")
	}
	rows := u.messages.Peek()
	if len(rows) == 0 {
		t.Fatal("no transcript rows after events")
	}
	var text, reasoning, output strings.Builder
	var sawTool bool
	for _, row := range rows {
		text.WriteString(row.Text.Peek())
		reasoning.WriteString(row.Reasoning.Peek())
		for _, tool := range row.Tools.Peek() {
			sawTool = true
			output.WriteString(tool.Output.Peek())
		}
	}
	if !strings.Contains(text.String(), "Hello world") {
		t.Fatalf("streamed text = %q", text.String())
	}
	if !strings.Contains(reasoning.String(), "thinking") {
		t.Fatalf("streamed reasoning = %q", reasoning.String())
	}
	if !sawTool || output.String() != "contents" {
		t.Fatalf("tool state: saw=%v output=%q", sawTool, output.String())
	}

	// A foreign tab never leaks into the visible transcript.
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "turn_started"}, TabID: "other"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{Kind: "text", Text: "leak"}, TabID: "other"})
	for _, row := range u.messages.Peek() {
		if strings.Contains(row.Text.Peek(), "leak") {
			t.Fatal("event from another tab reached the visible transcript")
		}
	}
}

func TestNativeApprovalAndAskPrompts(t *testing.T) {
	u := testNativeUI()
	u.activeTabID.Set("tab-1")
	u.tabs.Set([]TabMeta{{ID: "tab-1", Ready: true, Active: true, Scope: "global"}})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{
		Kind: "approval_request", PromptID: "prompt-1",
		Approval: &eventwire.Approval{ID: "approval-1", Tool: "bash", Subject: "rm -rf build"},
	}, TabID: "tab-1"})
	u.applyRuntimeEvent("agent:event", wireEventTab{Event: eventwire.Event{
		Kind: "ask_request",
		Ask: &eventwire.Ask{ID: "ask-1", Questions: []eventwire.AskQuestion{{
			ID: "q1", Prompt: "Which?", Options: []eventwire.AskOption{{Label: "A"}, {Label: "B"}},
		}}},
	}, TabID: "tab-1"})
	if got := len(u.approvals.Peek()); got != 1 {
		t.Fatalf("approvals = %d, want 1", got)
	}
	if got := len(u.asks.Peek()); got != 1 {
		t.Fatalf("asks = %d, want 1", got)
	}
	u.resolvePrompt("approval-1")
	u.resolvePrompt("ask-1")
	if len(u.approvals.Peek()) != 0 || len(u.asks.Peek()) != 0 {
		t.Fatal("answered prompts were not removed")
	}
}
