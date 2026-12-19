package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"reasonix/desktop/internal/hostrpc"
	"reasonix/internal/event"
	"reasonix/internal/eventwire"
)

const (
	nativePageChat     = "chat"
	nativePageSettings = "settings"
	nativePageCommands = "commands"
)

// chatRow is one line of the conversation. Its mutable parts are signals, so a
// streaming token updates only the row that owns it.
type chatRow struct {
	ID        string
	Role      string // user | assistant | tool | notice
	Title     string
	Level     string
	Text      *ui.Signal[string]
	Reasoning *ui.Signal[string]
	Done      *ui.Signal[bool]
	Tools     *ui.Signal[[]*toolRow]
}

// toolRow is one tool call inside an assistant row.
type toolRow struct {
	ID     string
	Name   string
	Args   string
	Output *ui.Signal[string]
	Err    *ui.Signal[string]
	Done   *ui.Signal[bool]
	Open   *ui.Signal[bool]
}

// approvalPrompt is one pending tool approval.
type approvalPrompt struct {
	ID       string
	PromptID string
	Tool     string
	Subject  string
	Reason   string
	Kind     string
}

type askOption struct {
	Label  string
	Chosen *ui.Signal[bool]
}

type askQuestion struct {
	ID      string
	Prompt  string
	Multi   bool
	Single  *ui.Signal[string]
	Options []askOption
}

// askPrompt is one pending ask_request with its answers.
type askPrompt struct {
	ID        string
	PromptID  string
	Questions []*askQuestion
}

// liveTurn tracks the assistant output of the active turn. Only the main
// thread touches it.
type liveTurn struct {
	rows    []*chatRow
	current *chatRow
	open    map[string]bool
}

type nativeUI struct {
	app  *App
	host *mygoNativeHost
	win  *mygo.Window

	page   *ui.Signal[string]
	banner *ui.Signal[string]
	locale *ui.Signal[string]

	tabs           *ui.Signal[[]TabMeta]
	activeTabID    *ui.Signal[string]
	running        *ui.Signal[bool]
	cancellable    *ui.Signal[bool]
	messages       *ui.Signal[[]*chatRow]
	draft          *ui.Signal[string]
	approvals      *ui.Signal[[]*approvalPrompt]
	asks           *ui.Signal[[]*askPrompt]
	todos          *ui.Signal[[]event.Todo]
	backgroundJobs *ui.Signal[int]
	modelDialog    *ui.Signal[bool]
	modelTarget    *ui.Signal[string]
	pickerModels   *ui.Signal[[]ModelInfo]
	sessionQuery   *ui.Signal[string]
	sessions       *ui.Signal[[]sessionRow]
	workspaces     *ui.Signal[[]WorkspaceMeta]
	settings       *ui.Signal[SettingsView]
	allModels      *ui.Signal[[]ModelInfo]
	renameDialog   *ui.Signal[bool]
	renamePath     *ui.Signal[string]
	renameTitle    *ui.Signal[string]
	cmdQuery       *ui.Signal[string]
	cmdSelected    *ui.Signal[string]
	cmdArgs        *ui.Signal[string]
	cmdResult      *ui.Signal[string]
	cmdRunning     *ui.Signal[bool]
	cmdNames       *ui.Signal[[]string]
	cmdTypes       map[string]hostrpc.Command
	registry       *hostrpc.Registry
	registryErr    error
	md             markdown.Options
	activeWasReady bool
	menu           *mygo.Menu
	provider       *nativeProviderForm
	usage          *nativeUsageState
	mygoLocale     string

	mu      sync.Mutex
	pending []pendingRuntimeEvent

	refreshMu      sync.Mutex
	refreshPending refreshMask
	refreshQueued  bool

	nextRow     int
	live        *liveTurn
	historyGen  atomic.Uint64
	sessionGen  atomic.Uint64
	settingsGen atomic.Uint64
}

type sessionRow struct {
	Meta    SessionMeta
	Project string
	Global  bool
}

type pendingRuntimeEvent struct {
	name    string
	payload []any
}

type refreshMask uint8

const (
	refreshTabs refreshMask = 1 << iota
	refreshSessions
	refreshWorkspaces
	refreshHistory
	refreshSettings
)

func newNativeUI(app *App, host *mygoNativeHost) *nativeUI {
	u := &nativeUI{
		app:            app,
		host:           host,
		page:           ui.NewSignal(nativePageChat),
		banner:         ui.NewSignal(""),
		locale:         ui.NewSignal("en"),
		tabs:           ui.NewSignalFunc[[]TabMeta](nil, nil),
		activeTabID:    ui.NewSignal(""),
		running:        ui.NewSignal(false),
		cancellable:    ui.NewSignal(false),
		messages:       ui.NewSignalFunc[[]*chatRow](nil, nil),
		draft:          ui.NewSignal(""),
		approvals:      ui.NewSignalFunc[[]*approvalPrompt](nil, nil),
		asks:           ui.NewSignalFunc[[]*askPrompt](nil, nil),
		todos:          ui.NewSignalFunc[[]event.Todo](nil, slices.Equal),
		backgroundJobs: ui.NewSignal(0),
		modelDialog:    ui.NewSignal(false),
		modelTarget:    ui.NewSignal(""),
		pickerModels:   ui.NewSignalFunc[[]ModelInfo](nil, slices.Equal),
		sessionQuery:   ui.NewSignal(""),
		sessions:       ui.NewSignalFunc[[]sessionRow](nil, slices.Equal),
		workspaces:     ui.NewSignalFunc[[]WorkspaceMeta](nil, slices.Equal),
		settings:       ui.NewSignalFunc(SettingsView{}, nil),
		allModels:      ui.NewSignalFunc[[]ModelInfo](nil, slices.Equal),
		renameDialog:   ui.NewSignal(false),
		renamePath:     ui.NewSignal(""),
		renameTitle:    ui.NewSignal(""),
		cmdQuery:       ui.NewSignal(""),
		cmdSelected:    ui.NewSignal(""),
		cmdArgs:        ui.NewSignal("[]"),
		cmdResult:      ui.NewSignal(""),
		cmdRunning:     ui.NewSignal(false),
		cmdNames:       ui.NewSignalFunc[[]string](nil, slices.Equal),
		cmdTypes:       map[string]hostrpc.Command{},
		provider:       newNativeProviderForm(),
		usage:          newNativeUsageState(),
	}
	u.md.PreserveLineBreaks = true
	return u
}

func (u *nativeUI) initCommands() {
	registry, err := newDesktopRegistry(u.app)
	if err != nil {
		u.registryErr = err
		return
	}
	u.registry = registry
	commands := registry.Commands()
	names := make([]string, 0, len(commands))
	for _, cmd := range commands {
		u.cmdTypes[cmd.Name] = cmd
		names = append(names, cmd.Name)
	}
	slices.Sort(names)
	u.cmdNames.Set(names)
}

// attach installs the window the views draw into and flushes events that
// arrived before it existed.
func (u *nativeUI) attach(win *mygo.Window) {
	u.mu.Lock()
	u.win = win
	pending := u.pending
	u.pending = nil
	u.mu.Unlock()
	for _, ev := range pending {
		u.applyRuntimeEvent(ev.name, ev.payload...)
	}
}

// handleRuntimeEvent is installed as the App runtime-event sink. It runs on
// the app's event emitter goroutine and moves the update to the main thread.
func (u *nativeUI) handleRuntimeEvent(name string, payload ...any) {
	if u == nil {
		return
	}
	u.mu.Lock()
	win := u.win
	if win == nil {
		u.pending = append(u.pending, pendingRuntimeEvent{name: name, payload: append([]any(nil), payload...)})
		u.mu.Unlock()
		return
	}
	u.mu.Unlock()
	win.Update(func() { u.applyRuntimeEvent(name, payload...) })
}

func (u *nativeUI) requestRefresh(mask refreshMask) {
	u.refreshMu.Lock()
	u.refreshPending |= mask
	if u.refreshQueued {
		u.refreshMu.Unlock()
		return
	}
	u.refreshQueued = true
	u.refreshMu.Unlock()
	time.AfterFunc(180*time.Millisecond, u.flushRefresh)
}

func (u *nativeUI) flushRefresh() {
	u.refreshMu.Lock()
	mask := u.refreshPending
	u.refreshPending = 0
	u.refreshQueued = false
	u.refreshMu.Unlock()
	if u.win == nil {
		return
	}
	if mask&refreshTabs != 0 {
		u.reloadTabs()
	}
	if mask&refreshHistory != 0 {
		u.reloadHistory()
	}
	if mask&refreshSessions != 0 {
		u.reloadSessions(u.sessionQuery.Peek())
	}
	if mask&refreshWorkspaces != 0 {
		u.reloadWorkspaces()
	}
	if mask&refreshSettings != 0 {
		u.reloadSettings()
	}
}

func (u *nativeUI) applyRuntimeEvent(name string, payload ...any) {
	switch name {
	case "agent:event":
		if len(payload) > 0 {
			u.applyAgentEvent(payload[0])
		}
	case "runtime-state:changed":
		if len(payload) > 0 {
			if projection, ok := payload[0].(RuntimeStateProjection); ok {
				u.applyRuntimeProjection(projection)
			}
		}
		u.requestRefresh(refreshTabs | refreshSessions)
	case "tab:meta":
		u.requestRefresh(refreshTabs)
	case "agent:ready", "runtime:rebuilt", "topic:activation",
		"session:active-version-changed", "session:recovered", "session:recovery-failed":
		u.requestRefresh(refreshTabs | refreshHistory | refreshSessions)
	case "project-tree:changed", "project-tree:changed-v2", "project-tree:runtime-changed",
		"history-index:changed-v1":
		u.requestRefresh(refreshSessions | refreshWorkspaces | refreshTabs)
	case "config:load-warnings":
		if len(payload) > 0 {
			if warnings, ok := payload[0].([]string); ok && len(warnings) > 0 {
				u.banner.Set(strings.Join(warnings, "\n"))
			}
		}
	case "session:changed":
		u.requestRefresh(refreshTabs | refreshHistory | refreshSessions)
	}
}

func (u *nativeUI) applyRuntimeProjection(projection RuntimeStateProjection) {
	active := u.activeTabID.Peek()
	if active == "" {
		return
	}
	for _, session := range projection.Sessions {
		if session.TabID != active {
			continue
		}
		state := session.State
		u.running.Set(state.Running || state.PendingPrompt)
		u.cancellable.Set(state.Cancellable && !state.CancelRequested)
		u.todos.Set(state.Todos)
		u.backgroundJobs.Set(state.BackgroundJobs)
		return
	}
}

func (u *nativeUI) applyAgentEvent(raw any) {
	ev, tabID, ok := decodeWireEvent(raw)
	if !ok || tabID == "" || tabID != u.activeTabID.Peek() {
		return
	}
	switch ev.Kind {
	case "turn_started":
		u.startLiveTurn()
		u.running.Set(true)
		u.cancellable.Set(true)
		u.usage.startTurn(u)
	case "reasoning":
		u.usage.noteOutput(u, tabID, ev.Text)
		u.appendReasoning(ev.Text)
	case "text":
		u.usage.noteOutput(u, tabID, ev.Text)
		u.appendText(ev.Text)
	case "message":
		u.setAssistantMessage(ev.Text, ev.Reasoning)
	case "tool_dispatch", "tool_started":
		if ev.Tool != nil {
			u.upsertTool(ev.Tool.ID, ev.Tool.Name, ev.Tool.Args, false, true)
		}
	case "tool_progress":
		if ev.Tool != nil {
			u.appendToolProgress(ev.Tool.ID, ev.Tool.Output)
		}
	case "tool_result":
		if ev.Tool != nil {
			u.upsertTool(ev.Tool.ID, ev.Tool.Name, ev.Tool.Args, true, false)
			u.updateToolOutput(ev.Tool.ID, ev.Tool.Output, ev.Tool.Err, true)
			u.usage.toolCompleted(u)
		}
	case "tool_result_preview":
		if ev.Tool != nil {
			u.upsertTool(ev.Tool.ID, ev.Tool.Name, ev.Tool.Args, false, false)
			u.updateToolOutput(ev.Tool.ID, ev.Tool.Output, ev.Tool.Err, false)
		}
	case "notice":
		u.addNotice(ev.Text, ev.Level)
	case "phase", "turn_phase":
		if ev.Text != "" {
			u.addNotice(u.trNow("Phase: %s", ev.Text), "info")
		}
	case "usage":
		if ev.Usage != nil {
			u.usage.applyEvent(u, tabID, ev)
		}
	case "approval_request":
		if ev.Approval != nil {
			id := ev.Approval.ID
			if id == "" {
				id = ev.PromptID
			}
			u.addApproval(&approvalPrompt{
				ID:       id,
				PromptID: ev.PromptID,
				Tool:     ev.Approval.Tool,
				Subject:  ev.Approval.Subject,
				Reason:   ev.Approval.Reason,
				Kind:     ev.Approval.Kind,
			})
			u.notify(u.trNow("Reasonix needs approval"), ev.Approval.Tool+" · "+ev.Approval.Subject)
		}
	case "ask_request":
		if ev.Ask != nil {
			u.addAsk(ev.Ask, ev.PromptID)
			u.notify(u.trNow("Reasonix has a question"), u.trNow("Open Reasonix to answer it."))
		}
	case "prompt_answered":
		u.resolvePrompt(ev.PromptID)
	case "turn_done":
		u.finishLiveTurn()
		if ev.Err != "" {
			u.addNotice(ev.Err, "warn")
		}
		u.notify(u.trNow("Reasonix finished"), u.trNow("The turn is complete."))
		u.running.Set(false)
		u.cancellable.Set(false)
		u.usage.refreshContext(u, tabID)
		// The controller commits its history around TurnDone; give it a beat
		// before re-reading, so the live rows are replaced by the durable ones.
		u.requestRefresh(refreshTabs | refreshHistory | refreshSessions)
		time.AfterFunc(900*time.Millisecond, func() {
			u.requestRefresh(refreshHistory | refreshSessions)
		})
	case "session_changed":
		u.messageReset()
		u.requestRefresh(refreshTabs | refreshHistory)
	case "steer":
		if ev.Text != "" {
			u.addUserRow(ev.Text)
		}
	case "context_maintenance", "compaction_started", "compaction_done":
		if ev.Compaction != nil && ev.Compaction.Summary != "" {
			u.addNotice(u.trNow("Context compacted (%s).", ev.Compaction.Trigger), "info")
		}
	}
}

func decodeWireEvent(raw any) (ev wireEventTab, tabID string, ok bool) {
	switch value := raw.(type) {
	case wireEventTab:
		return value, value.TabID, true
	case *wireEventTab:
		if value != nil {
			return *value, value.TabID, true
		}
	case correlatedWireEventTab:
		return value.wireEventTab, value.TabID, true
	case *correlatedWireEventTab:
		if value != nil {
			return value.wireEventTab, value.TabID, true
		}
	}
	return wireEventTab{}, "", false
}

func (u *nativeUI) startLiveTurn() {
	u.live = &liveTurn{open: map[string]bool{}}
}

func (u *nativeUI) currentLiveRow() *chatRow {
	if u.live == nil {
		u.live = &liveTurn{open: map[string]bool{}}
	}
	if u.live.current != nil {
		return u.live.current
	}
	row := newChatRow(fmt.Sprintf("live:%d", u.nextRow), "assistant", "Reasonix")
	u.nextRow++
	u.live.current = row
	u.live.rows = append(u.live.rows, row)
	u.appendRow(row)
	return row
}

func (u *nativeUI) ensureTextRow() *chatRow {
	if u.live != nil && u.live.current != nil && u.live.current.Done.Peek() && !u.live.open[u.live.current.ID] {
		u.live.current = nil
	}
	return u.currentLiveRow()
}

func (u *nativeUI) appendReasoning(delta string) {
	if delta == "" {
		return
	}
	row := u.ensureTextRow()
	row.Reasoning.Update(func(v string) string { return v + delta })
}

func (u *nativeUI) appendText(delta string) {
	if delta == "" {
		return
	}
	row := u.ensureTextRow()
	row.Text.Update(func(v string) string { return v + delta })
}

func (u *nativeUI) setAssistantMessage(text, reasoning string) {
	row := u.ensureTextRow()
	if text != "" {
		row.Text.Set(text)
	}
	if reasoning != "" {
		row.Reasoning.Set(reasoning)
	}
	row.Done.Set(true)
}

func (u *nativeUI) upsertTool(id, name, args string, done, open bool) {
	if id == "" {
		id = fmt.Sprintf("tool:%d", u.nextRow)
		u.nextRow++
	}
	row := u.currentLiveRow()
	if done {
		row.Done.Set(true)
	}
	tools := row.Tools.Peek()
	for _, tool := range tools {
		if tool.ID == id {
			if name != "" {
				tool.Name = name
			}
			if args != "" {
				tool.Args = args
			}
			if done {
				tool.Done.Set(true)
			}
			u.live.open[id] = u.live.open[id] || open
			return
		}
	}
	tool := &toolRow{
		ID:     id,
		Name:   name,
		Args:   args,
		Output: ui.NewSignal(""),
		Err:    ui.NewSignal(""),
		Done:   ui.NewSignal(done),
		Open:   ui.NewSignal(false),
	}
	if open {
		tool.Open.Set(true)
	}
	u.live.open[id] = open
	row.Tools.Update(func(v []*toolRow) []*toolRow { return append(v, tool) })
}

func (u *nativeUI) updateToolOutput(id, output, errText string, done bool) {
	if u.live == nil {
		return
	}
	for _, row := range u.live.rows {
		for _, tool := range row.Tools.Peek() {
			if tool.ID != id {
				continue
			}
			if output != "" {
				tool.Output.Set(output)
			}
			if errText != "" {
				tool.Err.Set(errText)
			}
			if done {
				tool.Done.Set(true)
				delete(u.live.open, id)
			}
			return
		}
	}
}

func (u *nativeUI) appendToolProgress(id, chunk string) {
	if u.live == nil || chunk == "" {
		return
	}
	for _, row := range u.live.rows {
		for _, tool := range row.Tools.Peek() {
			if tool.ID != id {
				continue
			}
			tool.Output.Update(func(v string) string { return v + chunk })
			return
		}
	}
}

func (u *nativeUI) finishLiveTurn() {
	if u.live == nil {
		return
	}
	for _, row := range u.live.rows {
		row.Done.Set(true)
		for _, tool := range row.Tools.Peek() {
			tool.Done.Set(true)
		}
	}
	u.live = nil
}

func (u *nativeUI) addNotice(text, level string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	row := newChatRow(fmt.Sprintf("notice:%d", u.nextRow), "notice", "")
	u.nextRow++
	row.Level = level
	row.Text.Set(text)
	row.Done.Set(true)
	u.appendRow(row)
}

func (u *nativeUI) addUserRow(text string) {
	row := newChatRow(fmt.Sprintf("user:%d", u.nextRow), "user", "")
	u.nextRow++
	row.Text.Set(text)
	row.Done.Set(true)
	u.appendRow(row)
}

func (u *nativeUI) appendRow(row *chatRow) {
	u.messages.Update(func(rows []*chatRow) []*chatRow { return append(rows, row) })
}

func newChatRow(id, role, title string) *chatRow {
	return &chatRow{
		ID:        id,
		Role:      role,
		Title:     title,
		Text:      ui.NewSignal(""),
		Reasoning: ui.NewSignal(""),
		Done:      ui.NewSignal(false),
		Tools:     ui.NewSignalFunc[[]*toolRow](nil, nil),
	}
}

func (u *nativeUI) addApproval(prompt *approvalPrompt) {
	if prompt.ID == "" {
		return
	}
	for _, existing := range u.approvals.Peek() {
		if existing.ID == prompt.ID || (prompt.PromptID != "" && existing.PromptID == prompt.PromptID) {
			return
		}
	}
	u.approvals.Update(func(list []*approvalPrompt) []*approvalPrompt { return append(list, prompt) })
}

func (u *nativeUI) addAsk(ask *eventwire.Ask, promptID string) {
	if ask == nil || ask.ID == "" {
		return
	}
	for _, existing := range u.asks.Peek() {
		if existing.ID == ask.ID {
			return
		}
	}
	prompt := &askPrompt{ID: ask.ID, PromptID: promptID}
	for _, question := range ask.Questions {
		state := &askQuestion{
			ID:     question.ID,
			Prompt: question.Prompt,
			Multi:  question.Multi,
			Single: ui.NewSignal(""),
		}
		for _, option := range question.Options {
			state.Options = append(state.Options, askOption{
				Label:  option.Label,
				Chosen: ui.NewSignal(false),
			})
		}
		prompt.Questions = append(prompt.Questions, state)
	}
	u.asks.Update(func(list []*askPrompt) []*askPrompt { return append(list, prompt) })
}

func (u *nativeUI) resolvePrompt(id string) {
	if id == "" {
		return
	}
	u.approvals.Update(func(list []*approvalPrompt) []*approvalPrompt {
		out := list[:0]
		for _, p := range list {
			if p.ID != id && p.PromptID != id {
				out = append(out, p)
			}
		}
		return out
	})
	u.asks.Update(func(list []*askPrompt) []*askPrompt {
		out := list[:0]
		for _, p := range list {
			if p.ID != id && p.PromptID != id {
				out = append(out, p)
			}
		}
		return out
	})
}

func (u *nativeUI) messageReset() {
	u.messages.Set(nil)
	u.live = nil
	u.approvals.Set(nil)
	u.asks.Set(nil)
	u.todos.Set(nil)
	u.backgroundJobs.Set(0)
	if u.usage != nil {
		u.usage.reset(u)
	}
}

func (u *nativeUI) reloadTabs() {
	if u.win == nil {
		return
	}
	go func() {
		tabs := u.app.ListTabs()
		u.win.Update(func() {
			u.tabs.Set(tabs)
			activeID := u.activeTabID.Peek()
			var active TabMeta
			found := false
			for _, tab := range tabs {
				if tab.ID == activeID {
					active, found = tab, true
					break
				}
			}
			if !found {
				activeID = ""
				for _, tab := range tabs {
					if tab.Active {
						active, activeID, found = tab, tab.ID, true
						break
					}
				}
			}
			changed := activeID != u.activeTabID.Peek()
			if changed {
				u.activeTabID.Set(activeID)
				u.messageReset()
				u.activeWasReady = false
				u.banner.Set("")
				if found {
					u.running.Set(active.Running || active.PendingPrompt)
					u.cancellable.Set(active.Cancellable && !active.CancelRequested)
				} else {
					u.running.Set(false)
					u.cancellable.Set(false)
				}
			}
			if found {
				if active.Ready && (!u.activeWasReady || changed) {
					u.loadHistory(activeID)
					u.replayPending(activeID)
				} else if active.Ready && active.Running {
					// A turn may have started while the tab was already open.
				} else if !active.Ready && active.StartupErr != "" {
					u.banner.Set(active.StartupErr)
				}
				u.activeWasReady = active.Ready
				u.running.Set(active.Running || active.PendingPrompt)
				u.cancellable.Set(active.Cancellable && !active.CancelRequested)
				u.setWindowTitle(active)
			} else {
				u.activeWasReady = false
				u.setWindowTitle(TabMeta{})
			}
		})
	}()
}

func (u *nativeUI) setWindowTitle(active TabMeta) {
	title := "Reasonix"
	if active.ID != "" {
		if name := strings.TrimSpace(active.TopicTitle); name != "" && name != u.trNow("New chat") {
			title = "Reasonix — " + name
		}
	}
	u.win.SetTitle(title)
}

func (u *nativeUI) loadHistory(tabID string) {
	if u.win == nil || tabID == "" {
		return
	}
	gen := u.historyGen.Add(1)
	go func() {
		messages := u.app.HistoryForTab(tabID)
		u.win.Update(func() {
			if u.historyGen.Load() != gen || u.activeTabID.Peek() != tabID {
				return
			}
			if u.live != nil {
				return
			}
			u.setHistory(messages)
		})
	}()
	u.usage.ensureTab(u, tabID)
}

func (u *nativeUI) reloadHistory() {
	u.loadHistory(u.activeTabID.Peek())
}

func (u *nativeUI) setHistory(messages []HistoryMessage) {
	rows := make([]*chatRow, 0, len(messages))
	for i, msg := range messages {
		row := historyRow(fmt.Sprintf("history:%d:%s", i, historyMessageKey(msg)), msg)
		rows = append(rows, row)
	}
	u.messages.Set(rows)
	u.live = nil
}

func historyMessageKey(msg HistoryMessage) string {
	for _, key := range []string{msg.MessageID, msg.RecordID, msg.TurnID} {
		if strings.TrimSpace(key) != "" {
			return key
		}
	}
	return fmt.Sprintf("anonymous-%d", msg.HistoryTurn)
}

func historyRow(id string, msg HistoryMessage) *chatRow {
	row := newChatRow(id, "assistant", "Reasonix")
	switch msg.Role {
	case "user":
		row.Role = "user"
		text := msg.SubmitText
		if strings.TrimSpace(text) == "" {
			text = msg.Content
		}
		row.Text.Set(text)
	case "tool":
		row.Role = "tool"
		row.Title = msg.ToolName
		output := msg.Content
		if msg.ToolResultError != "" {
			row.Level = "error"
			if output != "" {
				output += "\n\n"
			}
			output += msg.ToolResultError
		}
		row.Text.Set(output)
	case "notice":
		row.Role = "notice"
		row.Level = msg.Level
		row.Text.Set(msg.Content)
	default:
		if msg.Content == "" && msg.Reasoning == "" && len(msg.ToolCalls) == 0 {
			row.Role = "notice"
			row.Text.Set(msg.Summary)
			row.Level = msg.Level
		} else {
			row.Text.Set(msg.Content)
			row.Reasoning.Set(msg.Reasoning)
			if len(msg.ToolCalls) > 0 {
				tools := make([]*toolRow, 0, len(msg.ToolCalls))
				for _, call := range msg.ToolCalls {
					tools = append(tools, &toolRow{
						ID:     call.ID,
						Name:   call.Name,
						Args:   call.Arguments,
						Output: ui.NewSignal(call.Summary),
						Err:    ui.NewSignal(""),
						Done:   ui.NewSignal(!call.Pending && !call.Partial),
						Open:   ui.NewSignal(false),
					})
				}
				row.Tools.Set(tools)
			}
		}
	}
	row.Done.Set(true)
	return row
}

func (u *nativeUI) reloadSessions(query string) {
	if u.win == nil {
		return
	}
	gen := u.sessionGen.Add(1)
	go func() {
		page := u.app.ListHistorySessions(HistorySessionPageRequest{
			Scope: "all", Status: "all", TimeFilter: "all", Query: query, Limit: 200,
		})
		rows := make([]sessionRow, 0, len(page.Items))
		for _, meta := range page.Items {
			if meta.HostID != "" && meta.HostID != "local" {
				continue
			}
			global := meta.Scope != "project" || strings.TrimSpace(meta.WorkspaceRoot) == ""
			project := ""
			if !global {
				project = workspaceName(meta.WorkspaceRoot)
			}
			rows = append(rows, sessionRow{Meta: meta, Project: project, Global: global})
		}
		u.win.Update(func() {
			if u.sessionGen.Load() != gen || u.sessionQuery.Peek() != query {
				return
			}
			u.sessions.Set(rows)
		})
	}()
}

func (u *nativeUI) sessionTitle(meta SessionMeta) string {
	for _, value := range []string{meta.Title, meta.TopicTitle, meta.Preview} {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		value = strings.Join(strings.Fields(value), " ")
		runes := []rune(value)
		if len(runes) > 80 {
			value = string(runes[:79]) + "…"
		}
		return value
	}
	return u.tr("Untitled")
}

func (u *nativeUI) sessionTimeLabel(millis int64) string {
	if millis <= 0 {
		return ""
	}
	when := time.UnixMilli(millis)
	delta := time.Since(when)
	switch {
	case delta < time.Minute:
		return u.tr("just now")
	case delta < time.Hour:
		return u.tr("%dm", int(delta.Minutes()))
	case delta < 24*time.Hour:
		return u.tr("%dh", int(delta.Hours()))
	case delta < 7*24*time.Hour:
		return u.tr("%dd", int(delta.Hours()/24))
	default:
		return when.Format(u.tr("Jan 2"))
	}
}

func (u *nativeUI) reloadWorkspaces() {
	if u.win == nil {
		return
	}
	go func() {
		workspaces := u.app.ListWorkspaces()
		u.win.Update(func() { u.workspaces.Set(workspaces) })
	}()
}

func (u *nativeUI) reloadSettings() {
	if u.win == nil {
		return
	}
	gen := u.settingsGen.Add(1)
	go func() {
		view := u.app.Settings()
		models := u.app.Models()
		u.win.Update(func() {
			if u.settingsGen.Load() != gen {
				return
			}
			u.settings.Set(view)
			u.allModels.Set(models)
			previousLocale := u.locale.Peek()
			u.applyLocalePreference(view.DesktopLanguage)
			if previousLocale != u.locale.Peek() {
				u.requestRefresh(refreshHistory | refreshTabs)
			}
		})
	}()
}

func (u *nativeUI) replayPending(tabID string) {
	go func() { u.app.ReplayPendingPromptsForTab(tabID) }()
}

func (u *nativeUI) activeTabFrom(tabs []TabMeta, id string) (TabMeta, bool) {
	for _, tab := range tabs {
		if tab.ID == id {
			return tab, true
		}
	}
	return TabMeta{}, false
}

func (u *nativeUI) activeTabNow() (TabMeta, bool) {
	return u.activeTabFrom(u.tabs.Peek(), u.activeTabID.Peek())
}

func (u *nativeUI) activeTabFollowing() (TabMeta, bool) {
	return u.activeTabFrom(u.tabs.Get(), u.activeTabID.Get())
}

func (u *nativeUI) sessionActive(meta SessionMeta) bool {
	active, ok := u.activeTabFollowing()
	if !ok {
		return false
	}
	if meta.Path != "" && active.SessionPath == meta.Path {
		return true
	}
	return meta.SessionID != "" && active.SessionID == meta.SessionID
}

func (u *nativeUI) notify(title, body string) {
	if u.win == nil {
		return
	}
	visible := u.win.IsVisible() && u.win.IsFocused()
	if visible {
		return
	}
	go func() {
		if !mygo.NotificationsSupported() {
			return
		}
		notification := mygo.NewNotification(mygo.NotificationOptions{
			Title: title,
			Body:  body,
			Group: "reasonix",
		})
		_ = notification.Show()
	}()
}

func (u *nativeUI) showError(err error) {
	if err == nil {
		return
	}
	u.win.Update(func() {
		u.banner.Set(err.Error())
	})
}

func (u *nativeUI) submit() {
	text := strings.TrimSpace(u.draft.Peek())
	if text == "" {
		return
	}
	u.draft.Set("")
	u.submitText(text)
}

func (u *nativeUI) submitText(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	meta, ok := u.activeTabNow()
	if !ok {
		u.banner.Set(u.trNow("Open a chat before sending a message."))
		return
	}
	u.addUserRow(text)
	go func() {
		err := u.app.SubmitToTab(meta.ID, text)
		if err == nil {
			return
		}
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			u.running.Set(false)
			u.cancellable.Set(false)
			u.banner.Set(err.Error())
		})
	}()
	u.requestRefresh(refreshTabs)
}

func (u *nativeUI) cancel() {
	meta, ok := u.activeTabNow()
	if !ok {
		return
	}
	go u.app.CancelTab(meta.ID)
	u.banner.Set(u.trNow("Cancelling…"))
}

func (u *nativeUI) newChat(scope, root string) {
	u.page.Set(nativePageChat)
	u.banner.Set("")
	go func() {
		meta, err := u.app.EnsureBlankSurface(scope, root)
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if err != nil {
				u.banner.Set(err.Error())
				return
			}
			u.activeTabID.Set(meta.ID)
			u.activeWasReady = meta.Ready
			u.messageReset()
			u.loadHistory(meta.ID)
			u.requestRefresh(refreshTabs | refreshSessions)
		})
	}()
}

func (u *nativeUI) chooseProject() {
	u.page.Set(nativePageChat)
	go func() {
		path, err := u.app.PickWorkspace()
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if err != nil {
				u.banner.Set(err.Error())
				return
			}
			if path == "" {
				return
			}
			u.requestRefresh(refreshTabs | refreshSessions | refreshWorkspaces)
		})
	}()
}

func (u *nativeUI) openSession(meta SessionMeta) {
	if meta.HostID != "" && meta.HostID != "local" {
		u.banner.Set(u.trNow("This session belongs to a remote host."))
		return
	}
	u.page.Set(nativePageChat)
	u.banner.Set("")
	go func() {
		activated, err := u.app.ActivateTopic(meta.Scope, meta.WorkspaceRoot, meta.TopicID, meta.Path)
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if err != nil {
				u.banner.Set(err.Error())
				return
			}
			u.activeTabID.Set(activated.ID)
			u.activeWasReady = activated.Ready
			u.messageReset()
			u.running.Set(activated.Running || activated.PendingPrompt)
			u.cancellable.Set(activated.Cancellable && !activated.CancelRequested)
			u.loadHistory(activated.ID)
			u.requestRefresh(refreshTabs)
		})
	}()
}

func (u *nativeUI) archiveSession(meta SessionMeta) {
	go func() {
		_, err := u.app.ArchiveSessionTarget(SessionSelector{SessionPath: meta.Path})
		if u.win != nil {
			u.win.Update(func() {
				if err != nil {
					u.banner.Set(err.Error())
					return
				}
				u.banner.Set(u.trNow("Session archived."))
				u.requestRefresh(refreshSessions | refreshTabs | refreshWorkspaces)
			})
		}
	}()
}

func (u *nativeUI) beginRename(meta SessionMeta) {
	u.renamePath.Set(meta.Path)
	u.renameTitle.Set(u.sessionTitle(meta))
	u.renameDialog.Set(true)
}

func (u *nativeUI) renameSession(path, title string) {
	title = strings.TrimSpace(title)
	if path == "" || title == "" {
		u.renameDialog.Set(false)
		return
	}
	u.renameDialog.Set(false)
	go func() {
		_, err := u.app.RenameSessionTarget(SessionSelector{SessionPath: path}, title)
		if u.win != nil {
			u.win.Update(func() {
				if err != nil {
					u.banner.Set(err.Error())
					return
				}
				u.requestRefresh(refreshSessions | refreshTabs)
			})
		}
	}()
}

func (u *nativeUI) answerApproval(prompt *approvalPrompt, allow, session, persist bool) {
	meta, ok := u.activeTabNow()
	if !ok {
		return
	}
	u.resolvePrompt(prompt.ID)
	go u.app.ApproveTab(meta.ID, prompt.ID, allow, session, persist)
}

func (u *nativeUI) answerAsk(prompt *askPrompt) {
	meta, ok := u.activeTabNow()
	if !ok {
		return
	}
	answers := make([]QuestionAnswer, 0, len(prompt.Questions))
	for _, question := range prompt.Questions {
		var selected []string
		if question.Multi {
			for _, option := range question.Options {
				if option.Chosen.Peek() {
					selected = append(selected, option.Label)
				}
			}
		} else if value := question.Single.Peek(); value != "" {
			selected = []string{value}
		}
		answers = append(answers, QuestionAnswer{QuestionID: question.ID, Selected: selected})
	}
	u.resolvePrompt(prompt.ID)
	go u.app.AnswerQuestionForTab(meta.ID, prompt.ID, answers)
}

func (u *nativeUI) openModelPicker() {
	meta, ok := u.activeTabNow()
	if !ok {
		return
	}
	u.modelTarget.Set(meta.ID)
	u.modelDialog.Set(true)
	go func() {
		models := u.app.ModelsForTab(meta.ID)
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if u.modelTarget.Peek() == meta.ID {
				u.pickerModels.Set(models)
			}
		})
	}()
}

func (u *nativeUI) setModel(ref string) {
	tabID := u.modelTarget.Peek()
	if tabID == "" {
		return
	}
	u.modelDialog.Set(false)
	go func() {
		err := u.app.SetModelForTab(tabID, ref)
		if u.win != nil {
			u.win.Update(func() {
				if err != nil {
					u.banner.Set(err.Error())
				}
				u.requestRefresh(refreshTabs)
			})
		}
	}()
}

func (u *nativeUI) applyTheme(theme string) {
	settings := u.settings.Peek()
	style := settings.DesktopThemeStyle
	switch theme {
	case "auto":
		mygo.Theme.SetSource(mygo.ThemeSystem)
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	}
	go func() {
		if err := u.app.SetDesktopAppearance(theme, style); err != nil {
			u.showError(err)
		}
	}()
}

func (u *nativeUI) setDefaultModel(ref string) {
	go func() {
		err := u.app.SetDefaultModel(ref)
		if u.win != nil {
			u.win.Update(func() {
				if err != nil {
					u.banner.Set(err.Error())
					return
				}
				u.requestRefresh(refreshSettings | refreshTabs)
			})
		}
	}()
}

func (u *nativeUI) setCloseBehavior(mode string) {
	go func() {
		if err := u.app.SetCloseBehavior(mode); err != nil {
			u.showError(err)
		}
		u.requestRefresh(refreshSettings)
	}()
}

func (u *nativeUI) setCheckUpdates(enabled bool) {
	go func() {
		if err := u.app.SetDesktopCheckUpdates(enabled); err != nil {
			u.showError(err)
		}
		u.requestRefresh(refreshSettings)
	}()
}

func (u *nativeUI) setLanguage(language string) {
	go func() {
		if err := u.app.SetDesktopLanguage(language); err != nil {
			u.showError(err)
			return
		}
		if u.win != nil {
			u.win.Update(func() {
				u.applyLocalePreference(language)
				u.requestRefresh(refreshSettings | refreshTabs | refreshHistory)
			})
		}
	}()
}

func (u *nativeUI) openConfig() {
	go func() {
		if err := u.app.OpenUserConfigPath(); err != nil {
			u.showError(err)
		}
	}()
}

func (u *nativeUI) openPage(page string) {
	u.page.Set(page)
	if page == nativePageSettings {
		u.requestRefresh(refreshSettings)
	}
}

func (u *nativeUI) runCommand() {
	if u.registry == nil {
		u.cmdResult.Set(u.trNow("Commands are unavailable: %s", errorString(u.registryErr)))
		return
	}
	name := u.cmdSelected.Peek()
	if name == "" {
		u.cmdResult.Set(u.trNow("Choose a command first."))
		return
	}
	argsText := strings.TrimSpace(u.cmdArgs.Peek())
	var args []json.RawMessage
	if argsText != "" {
		if err := json.Unmarshal([]byte(argsText), &args); err != nil {
			u.cmdResult.Set(u.trNow("Arguments must be a JSON array: %s", err.Error()))
			return
		}
	}
	u.cmdRunning.Set(true)
	u.cmdResult.Set(u.trNow("Running %s…", name))
	go func() {
		result, err := u.registry.Invoke(context.Background(), name, args)
		text := ""
		if err != nil {
			text = "Error: " + err.Error()
		} else {
			data, marshalErr := json.MarshalIndent(result, "", "  ")
			if marshalErr != nil {
				text = fmt.Sprintf("%v", result)
			} else {
				text = string(data)
			}
		}
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			u.cmdRunning.Set(false)
			u.cmdResult.Set(text)
			u.requestRefresh(refreshTabs | refreshSessions)
		})
	}()
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (u *nativeUI) selectedCommand() (hostrpc.Command, bool) {
	name := u.cmdSelected.Get()
	cmd, ok := u.cmdTypes[name]
	return cmd, ok
}

func (u *nativeUI) commandSignature(cmd hostrpc.Command) string {
	parts := make([]string, 0, len(cmd.Params))
	for i, param := range cmd.Params {
		parts = append(parts, fmt.Sprintf("arg%d: %s", i, describeType(param)))
	}
	sig := cmd.Name + "(" + strings.Join(parts, ", ") + ")"
	if cmd.Result != nil {
		sig += " -> " + describeType(*cmd.Result)
	}
	return sig
}

func describeType(ref hostrpc.TypeRef) string {
	if ref.Ref != "" {
		return ref.Ref
	}
	switch ref.Kind {
	case hostrpc.KindArray:
		if ref.Elem != nil {
			return "[]" + describeType(*ref.Elem)
		}
	case hostrpc.KindMap:
		if ref.Elem != nil {
			return "map[" + describeType(*ref.Key) + "]" + describeType(*ref.Elem)
		}
	case hostrpc.KindNullable:
		if ref.Elem != nil {
			return describeType(*ref.Elem) + "?"
		}
	}
	return string(ref.Kind)
}

// ensureActiveTab creates a blank global session when startup restored none.
func (u *nativeUI) ensureActiveTab() {
	if u.win == nil {
		return
	}
	go func() {
		if len(u.app.ListTabs()) > 0 {
			u.win.Update(func() { u.requestRefresh(refreshTabs | refreshSessions | refreshWorkspaces) })
			return
		}
		meta, err := u.app.EnsureBlankSurface("global", "")
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if err != nil {
				u.banner.Set(err.Error())
				return
			}
			u.activeTabID.Set(meta.ID)
			u.activeWasReady = meta.Ready
			u.requestRefresh(refreshTabs | refreshSessions | refreshWorkspaces)
		})
	}()
}
