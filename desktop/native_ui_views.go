package main

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"reasonix/internal/event"
)

var (
	nativeRoot = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Stretch),
		s.Background(s.Palette.Background),
		s.TextColor(s.Palette.Text),
	)
	nativeSidebar = s.Of(
		s.Width(286), s.MinWidth(220), s.MaxWidth(360), s.Height(s.Fill),
		s.Direction(s.Vertical),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(s.Palette.Border),
		s.Padding(10, 10, 10, 10),
		s.Gap(8),
	)
	nativeSidebarHeader = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 4),
	)
	nativeSidebarRow = s.Of(
		s.Padding(7, 9), s.Radius(8), s.Gap(2),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	nativeSidebarActiveRow = s.Of(
		s.Background(s.Palette.SurfacePressed),
	)
	nativeSidebarSection = s.Of(
		s.FontSize(11), s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(8, 6, 2, 6),
	)
	nativeMain = s.Of(
		s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill),
		s.Direction(s.Vertical),
		s.Background(s.Palette.Background),
	)
	nativeChatHeader = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Padding(12, 20),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	nativeBanner = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Padding(8, 16), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	nativeUsageStrip = s.Of(
		s.Padding(7, 20), s.Gap(14), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	nativeComposer = s.Of(
		s.Padding(12, 20, 14, 20), s.Gap(8),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	)
	nativeCard = s.Of(
		s.Padding(12, 14), s.Gap(6), s.Radius(10),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	nativeUserBubble = s.Of(
		s.Padding(10, 14), s.Radius(14),
		s.Background(s.Palette.SurfacePressed),
		s.MaxWidth(680),
	)
	nativeAssistantColumn = s.Of(
		s.Gap(6), s.Width(s.Fill), s.MaxWidth(860),
	)
	nativeNotice = s.Of(
		s.Padding(8, 12), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	nativeToolBox = s.Of(
		s.Padding(8, 10), s.Radius(8), s.Gap(4),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	nativeMuted        = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	nativeSmall        = s.Of(s.FontSize(12))
	nativeSectionTitle = s.Of(s.FontSize(15), s.FontWeight(s.Semibold))
	nativePage         = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Direction(s.Vertical),
		s.Padding(18, 24),
		s.Gap(12),
	)
	nativeSettingsBody = s.Of(
		s.Width(s.Fill), s.MaxWidth(880), s.Gap(14),
	)
)

func commandModifier() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Super
	}
	return ui.Ctrl
}

func (u *nativeUI) view() {
	cmd := commandModifier()
	ui.Shortcut(cmd, ui.KeyN, func() { u.newChat("global", "") })
	ui.Shortcut(cmd, ui.KeyComma, func() { u.openPage(nativePageSettings) })
	ui.Row().Style(nativeRoot).Children(func() {
		u.sidebarView()
		ui.Box().Style(nativeMain).Children(func() {
			u.bannerView()
			ui.Show(func() bool { return u.page.Get() == nativePageChat }, u.chatView, func() {
				ui.Show(func() bool { return u.page.Get() == nativePageSettings }, u.settingsView, u.commandsView)
			})
		})
	})
	u.dialogs()
}

func (u *nativeUI) bannerView() {
	ui.Show(func() bool { return strings.TrimSpace(u.banner.Get()) != "" }, func() {
		ui.Row().Style(nativeBanner).Children(func() {
			ui.Text(u.banner).Style(s.Grow(1), s.FontSize(12))
			ui.Button(func() string { return u.tr("Dismiss") }).OnClick(func() { u.banner.Set("") })
		})
	})
}

func (u *nativeUI) sidebarView() {
	ui.Column().Style(nativeSidebar).Children(func() {
		ui.Row().Style(nativeSidebarHeader).Children(func() {
			ui.Text("Reasonix").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button(func() string { return u.tr("Settings") }).OnClick(func() { u.openPage(nativePageSettings) })
		})
		ui.PrimaryButton(func() string { return u.tr("New chat") }).Style(s.Width(s.Fill)).OnClick(func() {
			u.newChat("global", "")
		})
		ui.Button(func() string { return u.tr("Open project…") }).Style(s.Width(s.Fill)).OnClick(u.chooseProject)
		ui.TextInput(u.sessionQuery).Search().Placeholder(func() string { return u.tr("Search chats") }).Label(func() string { return u.tr("Search chats") })
		ui.Watch(u.sessionQuery.Get, func(query, _ string) { u.reloadSessions(query) })
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(func() string { return u.tr("PROJECTS") }).Style(nativeSidebarSection)
				ui.For(u.workspaces, func(w WorkspaceMeta) string { return w.Path }, func(w WorkspaceMeta) {
					u.projectRowView(w)
				})
				ui.Show(func() bool { return len(u.workspaces.Get()) == 0 }, func() {
					ui.Text(func() string { return u.tr("No projects yet. Open a folder to start one.") }).Style(nativeMuted, s.Padding(4, 9))
				})
				ui.Text(func() string { return u.tr("CHATS") }).Style(nativeSidebarSection)
				ui.Show(func() bool { return len(u.sessions.Get()) == 0 }, func() {
					ui.Text(func() string { return u.tr("No chats match.") }).Style(nativeMuted, s.Padding(4, 9))
				})
				ui.For(u.sessions, func(r sessionRow) string {
					return r.Meta.Path + "|" + r.Meta.SessionID
				}, func(r sessionRow) {
					u.sessionRowView(r)
				})
			})
		})
		ui.Divider()
		ui.Button(func() string { return u.tr("All commands") }).Style(s.Width(s.Fill)).OnClick(func() { u.openPage(nativePageCommands) })
	})
}

func (u *nativeUI) projectRowView(w WorkspaceMeta) {
	ui.Box().Style(nativeSidebarRow).ContextMenu(func(m *ui.Menu) {
		m.Item(u.trNow("New chat in %s", w.Name)).OnClick(func() { u.newChat("project", w.Path) })
	}).Children(func() {
		row := ui.Column().Style(s.Width(s.Fill), s.Gap(1))
		row.Children(func() {
			ui.Text(w.Name).Style(s.FontSize(13), s.SingleLine(true))
			ui.Text(w.Path).Style(nativeMuted, s.SingleLine(true))
		})
	}).OnClick(func() { u.newChat("project", w.Path) })
}

func (u *nativeUI) sessionRowView(r sessionRow) {
	ui.Box().Style(
		nativeSidebarRow,
		s.When(func() bool { return u.sessionActive(r.Meta) }, nativeSidebarActiveRow),
	).ContextMenu(func(m *ui.Menu) {
		m.Item(u.trNow("Open")).OnClick(func() { u.openSession(r.Meta) })
		if r.Meta.Scope == "project" {
			m.Item(u.trNow("New chat in %s", r.Project)).OnClick(func() { u.newChat("project", r.Meta.WorkspaceRoot) })
		}
		m.Separator()
		m.Item(u.trNow("Rename…")).OnClick(func() { u.beginRename(r.Meta) })
		m.Item(u.trNow("Archive")).OnClick(func() { u.archiveSession(r.Meta) })
	}).OnClick(func() { u.openSession(r.Meta) }).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
			ui.Text(func() string { return u.sessionTitle(r.Meta) }).Style(s.FontSize(13), s.SingleLine(true))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					if r.Global {
						return u.tr("Global")
					}
					return r.Project
				}).Style(nativeMuted, s.SingleLine(true), s.Grow(1))
				ui.Text(func() string { return u.sessionTimeLabel(r.Meta.LastActivityAt) }).Style(nativeMuted)
			})
		})
	})
}

func (u *nativeUI) chatView() {
	ui.Show(func() bool {
		_, ok := u.activeTabFollowing()
		return !ok
	}, u.emptyChatView, u.activeChatView)
}

func (u *nativeUI) emptyChatView() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Text(func() string { return u.tr("Start a conversation") }).Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text(func() string { return u.tr("Pick a project or start in the global workspace.") }).Style(nativeMuted)
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.PrimaryButton(func() string { return u.tr("New chat") }).OnClick(func() { u.newChat("global", "") })
			ui.Button(func() string { return u.tr("Open project…") }).OnClick(u.chooseProject)
		})
	})
}

func (u *nativeUI) activeChatView() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		u.chatHeaderView()
		u.usageView()
		u.transcriptView()
		u.tasksView()
		u.promptsView()
		u.composerView()
	})
}

func (u *nativeUI) chatHeaderView() {
	ui.Row().Style(nativeChatHeader).Children(func() {
		ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(func() string {
				meta, _ := u.activeTabFollowing()
				if title := strings.TrimSpace(meta.TopicTitle); title != "" {
					return title
				}
				return u.tr("New chat")
			}).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.Text(func() string {
					meta, _ := u.activeTabFollowing()
					if name := strings.TrimSpace(meta.WorkspaceName); name != "" {
						return name
					}
					if meta.Scope == "global" {
						return u.tr("Global")
					}
					return ""
				}).Style(nativeMuted, s.SingleLine(true))
				ui.Show(func() bool { return u.running.Get() }, func() {
					ui.Text(func() string { return "· " + u.tr("working…") }).Style(nativeMuted)
				})
			})
		})
		ui.Button(func() string {
			meta, _ := u.activeTabFollowing()
			if label := strings.TrimSpace(meta.Label); label != "" {
				return label
			}
			return u.tr("Model")
		}).OnClick(u.openModelPicker)
		ui.Show(func() bool { return u.cancellable.Get() }, func() {
			ui.Button(func() string { return u.tr("Stop") }).OnClick(u.cancel)
		})
	})
}

func (u *nativeUI) usageView() {
	if u.usage == nil {
		return
	}
	ui.Show(u.usage.visible, func() {
		ui.Row().Style(nativeUsageStrip, s.Wrap(true)).Children(func() {
			ui.Text(func() string { return u.usage.turnText(u) }).Style(nativeMuted)
			ui.Text(func() string { return u.usage.rateText(u) }).Style(nativeMuted)
			ui.Text(func() string { return u.usage.cacheText(u) }).Style(nativeMuted)
			ui.Text(func() string { return u.usage.contextText(u) }).Style(nativeMuted)
			ui.Text(func() string { return u.usage.sessionText(u) }).Style(nativeMuted)
		})
	})
}

func (u *nativeUI) transcriptView() {
	ui.Box().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Children(func() {
		ui.List(u.messages, func(row *chatRow) string { return row.ID }, func(row *chatRow, _ ui.ListRow) {
			u.chatRowView(row)
		}).FollowEnd().RowStyle(s.Padding(10, 24)).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(func() string { return u.tr("Ask Reasonix to do something") }).Style(s.FontSize(18), s.FontWeight(s.Semibold))
				ui.Text(func() string {
					return u.tr("Type a message below. /commands and @files work as in the Reasonix CLI.")
				}).Style(nativeMuted)
			})
		})
	})
}

func (u *nativeUI) chatRowView(row *chatRow) {
	switch row.Role {
	case "user":
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			ui.Box().Style(nativeUserBubble).Children(func() {
				markdown.Stream(row.Text, row.Done, &u.md)
			})
		})
	case "notice":
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(nativeNotice, s.MaxWidth(860)).Children(func() {
				ui.Text(row.Text).Selectable().Style(nativeSmall)
			})
		})
	case "tool":
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			u.historyToolResultView(row)
		})
	default:
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(nativeAssistantColumn).Children(func() {
				ui.Text(row.Title).Style(nativeMuted)
				ui.Show(func() bool { return strings.TrimSpace(row.Reasoning.Get()) != "" }, func() {
					open := ui.NewSignal(false)
					ui.Collapsible(u.trNow("Thinking"), open, func() {
						markdown.View(row.Reasoning, &u.md)
					})
				})
				ui.Show(func() bool { return strings.TrimSpace(row.Text.Get()) != "" || !row.Done.Get() }, func() {
					markdown.Stream(row.Text, row.Done, &u.md)
				})
				ui.Show(func() bool { return len(row.Tools.Get()) > 0 }, func() {
					ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
						ui.For(row.Tools, func(tool *toolRow) string { return tool.ID }, func(tool *toolRow) {
							u.toolView(tool)
						})
					})
				})
			})
		})
	}
}

func (u *nativeUI) historyToolResultView(row *chatRow) {
	open := ui.NewSignal(false)
	name := strings.TrimSpace(row.Title)
	if name == "" {
		name = "tool"
	}
	ui.Collapsible(u.trNow("Result · %s", name), open, func() {
		ui.Box().Style(nativeToolBox).Children(func() {
			ui.Text(row.Text).Selectable().Style(nativeSmall)
		})
	})
}

func (u *nativeUI) toolView(tool *toolRow) {
	name := strings.TrimSpace(tool.Name)
	if name == "" {
		name = "tool"
	}
	parts := ui.CollapsibleBase(tool.Open)
	parts.Trigger.Label(u.trNow("Tool · %s", name)).Style(
		s.Padding(6, 10), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Text(func() string {
			if tool.Open.Get() {
				return "▾"
			}
			return "▸"
		}).Style(nativeMuted)
		ui.Text(u.trNow("Tool · %s", name)).Style(nativeSmall, s.Grow(1), s.SingleLine(true))
		ui.Show(func() bool { return !tool.Done.Get() }, func() {
			ui.Text(func() string { return u.tr("running…") }).Style(nativeMuted)
		})
		ui.Show(func() bool { return tool.Done.Get() && strings.TrimSpace(tool.Err.Get()) != "" }, func() {
			ui.Text(func() string { return u.tr("failed") }).Style(s.TextColor(s.Palette.Danger), s.FontSize(12))
		})
	})
	parts.Panel(func(panel ui.Element) {
		panel.Style(nativeToolBox, s.Width(s.Fill)).Children(func() {
			ui.Show(func() bool { return strings.TrimSpace(tool.Args) != "" }, func() {
				ui.Text(tool.Args).Selectable().Style(nativeSmall, s.TextColor(s.Palette.TextMuted))
			})
			ui.Show(func() bool { return strings.TrimSpace(tool.Output.Get()) != "" }, func() {
				ui.Text(tool.Output).Selectable().Style(nativeSmall)
			})
			ui.Show(func() bool { return strings.TrimSpace(tool.Err.Get()) != "" }, func() {
				ui.Text(tool.Err).Selectable().Style(nativeSmall, s.TextColor(s.Palette.Danger))
			})
		})
	})
}

type nativeTodoRow struct {
	Index int
	Item  event.Todo
}

func todoGlyph(status string) string {
	switch status {
	case "completed":
		return "✓"
	case "in_progress":
		return "◐"
	default:
		return "○"
	}
}

func (u *nativeUI) tasksView() {
	rows := ui.NewMemoFunc(func() []nativeTodoRow {
		todos := u.todos.Get()
		out := make([]nativeTodoRow, 0, len(todos))
		for i, item := range todos {
			out = append(out, nativeTodoRow{Index: i, Item: item})
		}
		return out
	}, slices.Equal)
	ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(6, 24), s.Background(s.Palette.Surface),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(func() string { return u.tr("Tasks") }).Style(nativeMuted)
			ui.ScrollView().Style(s.MaxHeight(120), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.For(rows, func(row nativeTodoRow) string {
						return fmt.Sprintf("%d:%s", row.Index, row.Item.Content)
					}, func(row nativeTodoRow) {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Text(todoGlyph(row.Item.Status)).Style(nativeSmall)
							ui.Text(row.Item.Content).Style(nativeSmall, s.SingleLine(true))
						})
					})
				})
			})
		})
	})
}

func (u *nativeUI) promptsView() {
	ui.Show(func() bool { return len(u.approvals.Get()) > 0 || len(u.asks.Get()) > 0 }, func() {
		ui.ScrollView().Style(s.MaxHeight(320), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(8, 20), s.Gap(8)).Children(func() {
				ui.For(u.approvals, func(p *approvalPrompt) string { return "approval:" + p.ID }, func(p *approvalPrompt) {
					u.approvalView(p)
				})
				ui.For(u.asks, func(p *askPrompt) string { return "ask:" + p.ID }, func(p *askPrompt) {
					u.askView(p)
				})
			})
		})
	})
}

func (u *nativeUI) approvalView(prompt *approvalPrompt) {
	ui.Column().Style(nativeCard, s.MaxWidth(900)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return u.tr("Approval needed") }).Style(s.FontWeight(s.Semibold))
			ui.Text(prompt.Tool).Style(nativeMuted)
		})
		if subject := strings.TrimSpace(prompt.Subject); subject != "" {
			ui.Box().Style(s.Padding(8, 10), s.Radius(6), s.Background(s.Palette.Background)).Children(func() {
				ui.Text(subject).Selectable().Style(nativeSmall)
			})
		}
		if reason := strings.TrimSpace(prompt.Reason); reason != "" {
			ui.Text(reason).Style(nativeMuted)
		}
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Button(func() string { return u.tr("Deny") }).OnClick(func() { u.answerApproval(prompt, false, false, false) })
			ui.PrimaryButton(func() string { return u.tr("Allow once") }).OnClick(func() { u.answerApproval(prompt, true, false, false) })
			ui.Button(func() string { return u.tr("Allow for session") }).OnClick(func() { u.answerApproval(prompt, true, true, false) })
			ui.Button(func() string { return u.tr("Always allow") }).OnClick(func() { u.answerApproval(prompt, true, true, true) })
		})
	})
}

func (u *nativeUI) askView(prompt *askPrompt) {
	ui.Column().Style(nativeCard, s.MaxWidth(900)).Children(func() {
		ui.Text(func() string { return u.tr("Reasonix asks") }).Style(s.FontWeight(s.Semibold))
		ui.For(prompt.Questions, func(q *askQuestion) string { return q.ID }, func(q *askQuestion) {
			ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
				ui.Text(q.Prompt).Style(nativeSmall)
				if q.Multi {
					ui.Column().Style(s.Gap(2)).Children(func() {
						for _, option := range q.Options {
							ui.Checkbox(option.Chosen, option.Label)
						}
					})
				} else {
					ui.RadioGroup(func() {
						for _, option := range q.Options {
							ui.Radio(q.Single, option.Label, option.Label)
						}
					}).Label(q.Prompt)
				}
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.PrimaryButton(func() string { return u.tr("Submit answers") }).OnClick(func() { u.answerAsk(prompt) })
		})
	})
}

func (u *nativeUI) composerView() {
	ui.Column().Style(nativeComposer).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.End)).Children(func() {
			input := ui.TextArea(u.draft)
			input.Lines(1, 10)
			input.Placeholder(func() string { return u.tr("Message Reasonix…") })
			input.Label(func() string { return u.tr("Message") })
			input.Style(s.Grow(1))
			input.OnTextKey(func(key ui.TextKey) bool {
				if key.Key != ui.KeyEnter || key.Mods&(ui.Shift|ui.Alt) != 0 {
					return false
				}
				text := strings.TrimSpace(key.Text())
				if text != "" {
					key.SetText("")
					u.submitText(text)
				}
				return true
			})
			ui.Show(func() bool { return u.running.Get() }, func() {
				ui.Button(func() string { return u.tr("Stop") }).OnClick(u.cancel)
			})
			ui.PrimaryButton(func() string { return u.tr("Send") }).Disabled(func() bool {
				return strings.TrimSpace(u.draft.Get()) == ""
			}).OnClick(func() { u.submit() })
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				meta, ok := u.activeTabFollowing()
				if !ok {
					return ""
				}
				return strings.TrimSpace(meta.Label)
			}).Style(nativeMuted)
			ui.Show(func() bool { return u.running.Get() }, func() {
				ui.Text(func() string { return u.tr("Reasonix is working — you can queue another message or stop.") }).Style(nativeMuted)
			})
			ui.Show(func() bool { return u.backgroundJobs.Get() > 0 }, func() {
				ui.Text(func() string { return u.tr("%d background jobs", u.backgroundJobs.Get()) }).Style(nativeMuted)
			})
		})
	})
}

func (u *nativeUI) dialogs() {
	ui.Dialog(u.modelDialog, func(panel ui.Element) {
		panel.Style(s.Width(540), s.MaxWidth(720), s.Padding(20), s.Gap(10))
		ui.Text(func() string { return u.tr("Choose a model") }).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		ui.Text(func() string { return u.tr("Applies to this chat.") }).Style(nativeMuted)
		ui.Show(func() bool { return len(u.pickerModels.Get()) == 0 }, func() {
			ui.Text(func() string { return u.tr("No models are configured. Add a provider in Settings.") }).Style(nativeMuted)
		}, func() {
			ui.ScrollView().Style(s.MaxHeight(360), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.For(u.pickerModels, func(m ModelInfo) string { return m.Ref }, func(m ModelInfo) {
						label := modelLabel(m)
						if m.Current {
							label = "✓ " + label
						}
						ui.Button(label).Style(s.Width(s.Fill), s.Justify(s.Start)).OnClick(func() {
							u.setModel(m.Ref)
						})
					})
				})
			})
		})
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.Button(func() string { return u.tr("Close") }).OnClick(func() { u.modelDialog.Set(false) })
		})
	})
	ui.Dialog(u.renameDialog, func(panel ui.Element) {
		panel.Style(s.Width(440), s.Padding(20), s.Gap(10))
		ui.Text(func() string { return u.tr("Rename chat") }).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		field := ui.TextInput(u.renameTitle)
		field.Label(func() string { return u.tr("Title") })
		field.OnSubmit(func() { u.renameSession(u.renamePath.Peek(), u.renameTitle.Peek()) })
		field.Focus()
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(func() string { return u.tr("Cancel") }).OnClick(func() { u.renameDialog.Set(false) })
			ui.PrimaryButton(func() string { return u.tr("Rename") }).OnClick(func() {
				u.renameSession(u.renamePath.Peek(), u.renameTitle.Peek())
			})
		})
	})
	u.providerDialogView()
}

func modelLabel(m ModelInfo) string {
	provider := strings.TrimSpace(m.Provider)
	if alias := strings.TrimSpace(m.DisplayName); alias != "" {
		provider = alias
	}
	name := strings.TrimSpace(m.Model)
	if name == "" {
		name = strings.TrimSpace(m.Ref)
	}
	if provider != "" && !strings.Contains(name, provider+"/") {
		return provider + " · " + name
	}
	return name
}

func (u *nativeUI) settingsView() {
	ui.Column().Style(nativePage).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Button(func() string { return u.tr("← Back") }).OnClick(func() { u.openPage(nativePageChat) })
			ui.Text(func() string { return u.tr("Settings") }).Style(s.FontSize(20), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button(func() string { return u.tr("All commands") }).OnClick(func() { u.openPage(nativePageCommands) })
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(nativeSettingsBody).Children(func() {
				u.appearanceSection()
				u.modelSection()
				u.providerSection()
				u.generalSection()
				u.aboutSection()
			})
		})
	})
}

func (u *nativeUI) appearanceSection() {
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("Appearance") }).Style(nativeSectionTitle)
		ui.Text(func() string {
			return u.tr("Theme: %s", u.themeLabel(u.settings.Get().DesktopTheme))
		}).Style(nativeMuted)
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Button(func() string { return u.tr("System") }).OnClick(func() { u.applyTheme("auto") })
			ui.Button(func() string { return u.tr("Light") }).OnClick(func() { u.applyTheme("light") })
			ui.Button(func() string { return u.tr("Dark") }).OnClick(func() { u.applyTheme("dark") })
		})
		ui.Text(func() string {
			style := strings.TrimSpace(u.settings.Get().DesktopThemeStyle)
			if style == "" {
				style = "default"
			}
			return u.tr("Theme style (from config): %s", style)
		}).Style(nativeMuted)
	})
}

func (u *nativeUI) themeLabel(theme string) string {
	switch theme {
	case "", "auto":
		return u.tr("System")
	case "light":
		return u.tr("Light")
	case "dark":
		return u.tr("Dark")
	default:
		return theme
	}
}

func (u *nativeUI) modelSection() {
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("Default model") }).Style(nativeSectionTitle)
		ui.Text(func() string {
			if model := strings.TrimSpace(u.settings.Get().DefaultModel); model != "" {
				return u.tr("New chats use %s", model)
			}
			return u.tr("No default model is configured")
		}).Style(nativeMuted)
		ui.Show(func() bool { return len(u.allModels.Get()) == 0 }, func() {
			ui.Text(func() string { return u.tr("Add a provider to choose a model.") }).Style(nativeMuted)
		}, func() {
			ui.ScrollView().Style(s.MaxHeight(220), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.For(u.allModels, func(m ModelInfo) string { return m.Ref }, func(m ModelInfo) {
						label := modelLabel(m)
						if m.Current {
							label = "✓ " + label
						}
						ui.Button(label).Style(s.Width(s.Fill), s.Justify(s.Start)).OnClick(func() {
							u.setDefaultModel(m.Ref)
						})
					})
				})
			})
		})
	})
}

func (u *nativeUI) providerSection() {
	providers := ui.NewMemoFunc(func() []ProviderView {
		return u.settings.Get().Providers
	}, nil)
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("Providers") }).Style(nativeSectionTitle)
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.PrimaryButton(func() string { return u.tr("Add custom provider") }).OnClick(func() {
				u.openProviderEditor(nil)
			})
		})
		ui.Show(func() bool { return len(providers.Get()) == 0 }, func() {
			ui.Text(func() string { return u.tr("No providers configured yet.") }).Style(nativeMuted)
		}, func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.For(providers, func(p ProviderView) string { return p.Name }, func(p ProviderView) {
					u.providerRow(p)
				})
			})
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Button(func() string { return u.tr("Reveal config file") }).OnClick(u.openConfig)
			ui.Button(func() string { return u.tr("Reload settings") }).OnClick(func() { u.requestRefresh(refreshSettings | refreshTabs) })
		})
	})
}

func (u *nativeUI) providerRow(p ProviderView) {
	ui.Column().Style(s.Padding(8, 10), s.Radius(8), s.Background(s.Palette.Background), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(providerDisplayName(p)).Style(s.FontWeight(s.Semibold))
			ui.Text(func() string { return u.providerStatus(p) }).Style(nativeMuted)
			ui.Box().Style(s.Grow(1))
			ui.Button(func() string { return u.tr("Edit") }).OnClick(func() {
				u.openProviderEditor(&p)
			})
		})
		ui.Text(func() string {
			parts := []string{}
			if p.Kind != "" {
				parts = append(parts, p.Kind)
			}
			if p.Default != "" {
				parts = append(parts, u.tr("default %s", p.Default))
			}
			if p.BaseURL != "" {
				parts = append(parts, p.BaseURL)
			}
			if len(p.Models) > 0 {
				parts = append(parts, u.tr("%d models", len(p.Models)))
			}
			return strings.Join(parts, " · ")
		}).Style(nativeMuted, s.SingleLine(true))
		if p.RequiresKey && !p.KeySet {
			key := ui.NewSignal("")
			row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
			row.Children(func() {
				input := ui.TextInput(key)
				input.Password(true)
				input.Placeholder(func() string { return u.tr("API key for %s", p.APIKeyEnv) })
				input.Label(p.APIKeyEnv)
				input.Style(s.Grow(1))
				ui.Button(func() string { return u.tr("Save key") }).OnClick(func() {
					value := strings.TrimSpace(key.Peek())
					if value != "" {
						u.saveProviderKey(p.APIKeyEnv, value)
					}
				})
			})
		}
	})
}

func providerDisplayName(p ProviderView) string {
	if p.DisplayName != nil && strings.TrimSpace(*p.DisplayName) != "" {
		return strings.TrimSpace(*p.DisplayName)
	}
	return p.Name
}

func (u *nativeUI) providerStatus(p ProviderView) string {
	switch {
	case p.Configured:
		if p.KeySource != "" {
			return u.tr("configured (%s)", p.KeySource)
		}
		return u.tr("configured")
	case p.RequiresKey:
		return u.tr("API key needed")
	default:
		return u.tr("not configured")
	}
}

func (u *nativeUI) generalSection() {
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("General") }).Style(nativeSectionTitle)
		ui.Text(func() string {
			return u.tr("Close behavior: %s", u.settings.Get().CloseBehavior)
		}).Style(nativeMuted)
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button(func() string { return u.tr("Quit on close") }).OnClick(func() { u.setCloseBehavior("quit") })
			ui.Button(func() string { return u.tr("Keep in background") }).OnClick(func() { u.setCloseBehavior("background") })
		})
		ui.Text(func() string {
			if u.settings.Get().CheckUpdates {
				return u.tr("Check for updates at startup: on")
			}
			return u.tr("Check for updates at startup: off")
		}).Style(nativeMuted)
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button(func() string { return u.tr("Check updates on") }).OnClick(func() { u.setCheckUpdates(true) })
			ui.Button(func() string { return u.tr("Check updates off") }).OnClick(func() { u.setCheckUpdates(false) })
		})
		ui.Text(func() string {
			return u.tr("Language: %s", u.languageLabel(u.settings.Get().DesktopLanguage))
		}).Style(nativeMuted)
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button(func() string { return u.tr("English") }).OnClick(func() { u.setLanguage("en") })
			ui.Button(func() string { return u.tr("中文") }).OnClick(func() { u.setLanguage("zh") })
		})
	})
}

func (u *nativeUI) languageLabel(language string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "en":
		return u.tr("English")
	case "zh":
		return u.tr("中文")
	default:
		return u.tr("System default")
	}
}

func (u *nativeUI) aboutSection() {
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("About") }).Style(nativeSectionTitle)
		ui.Text("Reasonix " + u.app.Version()).Style(nativeSmall)
		ui.Text(func() string {
			path := strings.TrimSpace(u.settings.Get().ConfigPath)
			if path == "" {
				return u.tr("Configuration file is not available yet.")
			}
			return u.tr("Configuration: %s", path)
		}).Style(nativeMuted, s.SingleLine(true))
		ui.Text(func() string {
			return u.tr("Native interface drawn by MyGo. Chat, sessions, settings and every desktop command run in one Go process.")
		}).Style(nativeMuted)
	})
}

func (u *nativeUI) commandsView() {
	ui.Column().Style(nativePage).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Button(func() string { return u.tr("← Back") }).OnClick(func() { u.openPage(nativePageSettings) })
			ui.Text(func() string { return u.tr("All desktop commands") }).Style(s.FontSize(20), s.FontWeight(s.Bold), s.Grow(1))
			ui.Text(func() string {
				return u.tr("%d commands", len(u.cmdNames.Get()))
			}).Style(nativeMuted)
		})
		ui.Show(func() bool { return u.registryErr != nil }, func() {
			ui.Text(func() string { return u.tr("The command registry failed: %s", u.registryErr.Error()) }).Style(s.TextColor(s.Palette.Danger))
		})
		ui.Text(func() string {
			return u.tr("Every method the old Electron shell could invoke is callable here with JSON arguments.")
		}).Style(nativeMuted)
		ui.TextInput(u.cmdQuery).Search().Placeholder(func() string { return u.tr("Filter commands") }).Label(func() string { return u.tr("Filter commands") })
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Gap(14)).Children(func() {
			ui.Column().Style(s.Width(360), s.MinWidth(260), s.MaxWidth(460), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
				u.commandList()
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					cmd, ok := u.selectedCommand()
					if !ok {
						return u.tr("Select a command")
					}
					return u.commandSignature(cmd)
				}).Style(nativeSmall, s.FontWeight(s.Semibold))
				ui.Text(func() string { return u.tr("Arguments (JSON array)") }).Style(nativeMuted)
				ui.TextArea(u.cmdArgs).Lines(3, 10).Label(func() string { return u.tr("Arguments") })
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.PrimaryButton(func() string { return u.tr("Run") }).Disabled(func() bool {
						return u.cmdRunning.Get() || u.cmdSelected.Get() == ""
					}).OnClick(u.runCommand)
					ui.Show(func() bool { return u.cmdRunning.Get() }, func() {
						ui.Text(func() string { return u.tr("Running…") }).Style(nativeMuted)
					})
				})
				ui.Text(func() string { return u.tr("Result") }).Style(nativeMuted)
				ui.TextArea(u.cmdResult).ReadOnly(true).Style(s.Grow(1), s.MinHeight(120)).Label(func() string { return u.tr("Result") })
			})
		})
	})
}

func (u *nativeUI) commandList() {
	filtered := ui.NewMemoFunc(func() []string {
		names := u.cmdNames.Get()
		query := strings.ToLower(strings.TrimSpace(u.cmdQuery.Get()))
		if query == "" {
			return names
		}
		out := make([]string, 0, len(names))
		for _, name := range names {
			if strings.Contains(strings.ToLower(name), query) {
				out = append(out, name)
			}
		}
		return out
	}, slices.Equal)
	ui.List(filtered, func(name string) string { return name }, func(name string, _ ui.ListRow) {
		ui.Text(name).Style(nativeSmall, s.SingleLine(true), s.Padding(4, 6))
	}).Select(u.cmdSelected).Label(func() string { return u.tr("Commands") }).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
}

func (u *nativeUI) saveProviderKey(env, value string) {
	go func() {
		if _, err := u.app.SaveProviderKey(env, value); err != nil {
			u.showError(err)
			return
		}
		u.requestRefresh(refreshSettings | refreshTabs)
	}()
}
