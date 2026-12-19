package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
)

// The native UI is written in Go, so its strings travel with the binary. The
// English sentence is the key; a missing translation simply renders English.
// Keep this table complete for every label, placeholder and status message the
// native views show.
var nativeTranslations = map[string]string{
	"Dismiss":       "关闭",
	"Settings":      "设置",
	"File":          "文件",
	"View":          "视图",
	"Show Reasonix": "显示 Reasonix",
	"New chat":      "新对话",
	"Open project…": "打开项目…",
	"Search chats":  "搜索对话",
	"PROJECTS":      "项目",
	"No projects yet. Open a folder to start one.": "还没有项目。打开一个文件夹开始。",
	"CHATS":                "对话",
	"No chats match.":      "没有匹配的对话。",
	"All commands":         "所有命令",
	"New chat in %s":       "在 %s 中新建对话",
	"Open":                 "打开",
	"Rename…":              "重命名…",
	"Archive":              "归档",
	"Start a conversation": "开始对话",
	"Pick a project or start in the global workspace.": "选择一个项目，或从全局工作区开始。",
	"Global":                       "全局",
	"working…":                     "正在工作…",
	"Model":                        "模型",
	"Stop":                         "停止",
	"Ask Reasonix to do something": "让 Reasonix 做点什么",
	"Type a message below. /commands and @files work as in the Reasonix CLI.": "在下方输入消息。/commands 和 @files 与 Reasonix CLI 中一样可用。",
	"Thinking":          "思考",
	"Result · %s":       "结果 · %s",
	"Tool · %s":         "工具 · %s",
	"running…":          "运行中…",
	"failed":            "失败",
	"Tasks":             "任务",
	"Approval needed":   "需要批准",
	"Deny":              "拒绝",
	"Allow once":        "允许一次",
	"Allow for session": "本次会话允许",
	"Always allow":      "始终允许",
	"Reasonix asks":     "Reasonix 提问",
	"Submit answers":    "提交回答",
	"Message Reasonix…": "给 Reasonix 发消息…",
	"Message":           "消息",
	"Send":              "发送",
	"Reasonix is working — you can queue another message or stop.": "Reasonix 正在工作——你可以继续排队消息或停止。",
	"%d background jobs":    "后台任务 %d 个",
	"Choose a model":        "选择模型",
	"Applies to this chat.": "应用于当前对话。",
	"No models are configured. Add a provider in Settings.": "尚未配置模型。请在设置中添加提供商。",
	"Close":                             "关闭",
	"Rename chat":                       "重命名对话",
	"Title":                             "标题",
	"Cancel":                            "取消",
	"Rename":                            "重命名",
	"← Back":                            "← 返回",
	"Appearance":                        "外观",
	"Theme: %s":                         "主题：%s",
	"System":                            "跟随系统",
	"Light":                             "浅色",
	"Dark":                              "深色",
	"Theme style (from config): %s":     "主题样式（来自配置）：%s",
	"Default model":                     "默认模型",
	"New chats use %s":                  "新对话使用 %s",
	"No default model is configured":    "尚未配置默认模型",
	"Add a provider to choose a model.": "添加提供商后即可选择模型。",
	"Providers":                         "提供商",
	"No providers configured yet.":      "尚未配置提供商。",
	"Reveal config file":                "打开配置文件位置",
	"Reload settings":                   "重新加载设置",
	"API key for %s":                    "%s 的 API 密钥",
	"Save key":                          "保存密钥",
	"configured (%s)":                   "已配置（%s）",
	"configured":                        "已配置",
	"API key needed":                    "需要 API 密钥",
	"not configured":                    "未配置",
	"General":                           "通用",
	"Close behavior: %s":                "关闭行为：%s",
	"Quit on close":                     "关闭时退出",
	"Keep in background":                "关闭时保留在后台",
	"Check for updates at startup: on":  "启动时检查更新：开",
	"Check for updates at startup: off": "启动时检查更新：关",
	"Check updates on":                  "开启检查更新",
	"Check updates off":                 "关闭检查更新",
	"Language: %s":                      "语言：%s",
	"English":                           "English",
	"中文":                                "中文",
	"System default":                    "跟随系统",
	"About":                             "关于",
	"Reasonix %s":                       "Reasonix %s",
	"Configuration file is not available yet.": "配置文件尚不可用。",
	"Configuration: %s":                        "配置文件：%s",
	"Native interface drawn by MyGo. Chat, sessions, settings and every desktop command run in one Go process.": "由 MyGo 绘制的原生界面。对话、会话、设置和所有桌面命令都在同一个 Go 进程中运行。",
	"All desktop commands":            "所有桌面命令",
	"The command registry failed: %s": "命令注册表加载失败：%s",
	"Every method the old Electron shell could invoke is callable here with JSON arguments.": "旧 Electron 外壳可以调用的每个方法都可以在这里用 JSON 参数调用。",
	"Filter commands":                        "筛选命令",
	"%d commands":                            "%d 条命令",
	"Commands":                               "命令",
	"Select a command":                       "选择一条命令",
	"Arguments (JSON array)":                 "参数（JSON 数组）",
	"Arguments":                              "参数",
	"Run":                                    "运行",
	"Running…":                               "运行中…",
	"Result":                                 "结果",
	"Commands are unavailable: %s":           "命令不可用：%s",
	"Choose a command first.":                "请先选择一条命令。",
	"Arguments must be a JSON array: %s":     "参数必须是 JSON 数组：%s",
	"Running %s…":                            "正在运行 %s…",
	"Open a chat before sending a message.":  "发送消息前请先打开一个对话。",
	"Cancelling…":                            "正在取消…",
	"This session belongs to a remote host.": "此会话属于远程主机。",
	"Session archived.":                      "对话已归档。",
	"just now":                               "刚刚",
	"%dm":                                    "%d 分钟",
	"%dh":                                    "%d 小时",
	"%dd":                                    "%d 天",
	"Untitled":                               "未命名",
	"Jan 2":                                  "1月2日",
	"Reasonix needs approval":                "Reasonix 需要批准",
	"Open Reasonix to answer it.":            "打开 Reasonix 进行回答。",
	"Reasonix has a question":                "Reasonix 有问题",
	"Reasonix finished":                      "Reasonix 已完成",
	"The turn is complete.":                  "本轮已完成。",
	"Phase: %s":                              "阶段：%s",
	"Context compacted (%s).":                "上下文已压缩（%s）。",
	"Reasonix could not close cleanly":       "Reasonix 无法正常退出",
	"Some session data could not be saved. Reasonix is still open.": "部分会话数据未能保存。Reasonix 仍保持打开。",
	"OK": "确定",

	// Provider editor
	"Add custom provider":                 "添加自定义提供商",
	"Add provider":                        "添加提供商",
	"Edit provider":                       "编辑提供商",
	"Edit":                                "编辑",
	"default %s":                          "默认 %s",
	"%d models":                           "%d 个模型",
	"Provider ID":                         "提供商 ID",
	"Alias (display name)":                "别名（显示名称）",
	"Protocol":                            "协议",
	"Base URL":                            "API 地址",
	"Request URL":                         "请求地址",
	"Models URL":                          "模型列表地址",
	"API key":                             "API 密钥",
	"API key environment variable":        "API 密钥环境变量",
	"Leave blank to keep the saved key":   "留空则保留已保存的密钥",
	"Models":                              "模型",
	"Models (comma or newline separated)": "模型（用逗号或换行分隔）",
	"Fetch models":                        "获取模型列表",
	"Fetching models…":                    "正在获取模型列表…",
	"Save provider":                       "保存提供商",
	"Saving…":                             "正在保存…",
	"Provider settings":                   "提供商设置",
	"Advanced":                            "高级",
	"Extra request headers (one per line, Name: value)":              "额外请求头（每行一个，名称: 值）",
	"Extra request body (JSON object)":                               "额外请求体（JSON 对象）",
	"Send the API key as Authorization: Bearer":                      "以 Authorization: Bearer 发送 API 密钥",
	"Bypass the proxy for this provider":                             "为此提供商绕过代理",
	"Balance URL":                                                    "余额查询地址",
	"Provider ID is the stable routing identity.":                    "提供商 ID 是稳定的路由标识，创建后不可修改。",
	"Optional display name shown in model pickers.":                  "可选的显示名称，用于模型选择器。",
	"Leave the request URL empty to derive it from the API address.": "请求地址留空时，会根据 API 地址自动推导。",
	"Leave the models URL empty to derive it from the API address.":  "模型列表地址留空时，会根据 API 地址自动推导。",
	"Optional: fetch the model list from this URL.":                  "可选：从这个地址获取模型列表。",
	"Models are comma-separated; line breaks are also accepted.":     "模型用逗号分隔，也支持换行。",
	"The API key is stored separately from the configuration file.":  "API 密钥与配置文件分开保存。",
	"Advanced fields: headers, extra body, proxy and balance URL.":   "高级字段：请求头、额外请求体、代理和余额地址。",
	"Enter a provider ID.":                                           "请输入提供商 ID。",
	"Enter a base URL or request URL.":                               "请填写 API 地址或请求地址。",
	"Enter at least one model.":                                      "请至少填写一个模型。",
	"Could not fetch models: %s":                                     "获取模型列表失败：%s",
	"Fetched %d models.":                                             "已获取 %d 个模型。",
	"Fetched %d models and filled the model list.":                   "已获取 %d 个模型，并填入模型列表。",
	"No models were returned.":                                       "没有返回任何模型。",
	"Use fetched models":                                             "使用已获取的模型",
	"Per-model settings":                                             "模型单独设置",
	"Configure":                                                      "配置",
	"No per-model overrides yet.":                                    "尚未设置模型单独选项。",
	"Context window (tokens)":                                        "上下文窗口（tokens）",
	"Leave blank to inherit the provider value":                      "留空则继承提供商设置",
	"Max output tokens":                                              "最大输出 tokens",
	"Leave blank to inherit; -1 omits optional output limits":        "留空则继承；-1 表示不发送可选的输出上限",
	"Thinking depth":                                                 "思考深度",
	"Default reasoning effort":                                       "默认思考深度",
	"Automatic":                                                      "自动",
	"Image input":                                                    "图片输入",
	"Auto":                                                           "自动",
	"Yes":                                                            "是",
	"No":                                                             "否",
	"Apply":                                                          "应用",
	"Reset":                                                          "重置",
	"Reset to automatic":                                             "恢复自动",
	"Model settings: %s":                                             "模型设置：%s",
	"Context window must be a non-negative integer.":                 "上下文窗口必须是非负整数。",
	"Context: %s":                                                    "上下文：%s",
	"Context: %s · Image: %s · Thinking: %s":                         "上下文：%s · 图片输入：%s · 思考深度：%s",
	"Inherit": "继承",
	"Max output tokens must be -1 or a non-negative integer.": "最大输出必须是 -1 或非负整数。",
	"Invalid header line: %s":                                 "请求头格式无效：%s",
	"Extra body must be a JSON object: %s":                    "额外请求体必须是 JSON 对象：%s",
	"OpenAI-compatible":                                       "OpenAI 兼容",
	"Anthropic-compatible":                                    "Anthropic 兼容",
	"OpenAI Responses":                                        "OpenAI Responses",
	"DashScope Responses":                                     "DashScope Responses",
	"Save failed: %s":                                         "保存失败：%s",
	"Provider saved.":                                         "提供商已保存。",
	"Save provider and close":                                 "保存并关闭",
	"Models discovered: %d":                                   "发现模型 %d 个",
	"OpenAI compatible API endpoint":                          "OpenAI 兼容 API 端点",
	"Anthropic compatible API endpoint":                       "Anthropic 兼容 API 端点",
	"Provider settings are saved to the shared Reasonix configuration.": "提供商设置会保存到共享的 Reasonix 配置中。",

	// Usage metrics
	"Turn usage: %s in · %s out":            "本轮用量：输入 %s · 输出 %s",
	"Usage: %s":                             "用量：%s",
	"Speed: %s":                             "速率：%s",
	"Cache hit: %s this turn · %s session":  "缓存命中：本轮 %s · 会话 %s",
	"Context: %s (%s / %s)":                 "上下文：%s（%s / %s）",
	"Session: %s tokens":                    "会话：%s tokens",
	"Session: %s tokens · %d requests":      "会话：%s tokens · %d 次请求",
	"Session: %s tokens · %d requests · %s": "会话：%s tokens · %d 次请求 · %s",
	"Session: %s tokens · %s":               "会话：%s tokens · %s",
	"Usage":                                 "用量",
}

func nativeLocaleForPreference(preference string) string {
	switch strings.ToLower(strings.TrimSpace(preference)) {
	case "zh":
		return "zh"
	case "en":
		return "en"
	}
	if tag := mygo.App.Locale(); strings.HasPrefix(strings.ToLower(tag), "zh") {
		return "zh"
	}
	return "en"
}

func nativeMyGoLocale(locale string) string {
	switch locale {
	case "zh":
		return "zh-Hans"
	case "en":
		return "en"
	default:
		return ""
	}
}

func nativeTranslate(locale, key string, args ...any) string {
	text := key
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		if translated, ok := nativeTranslations[key]; ok {
			text = translated
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}

// tr reads the locale through a reactive Get so labels built as closures follow
// a language switch without rebuilding the window. trNow is for event handlers
// and for code running off the view goroutine.
func (u *nativeUI) tr(key string, args ...any) string {
	locale := "en"
	if u != nil && u.locale != nil {
		locale = u.locale.Get()
	}
	return nativeTranslate(locale, key, args...)
}

func (u *nativeUI) trNow(key string, args ...any) string {
	locale := "en"
	if u != nil && u.locale != nil {
		locale = u.locale.Peek()
	}
	return nativeTranslate(locale, key, args...)
}

// applyLocalePreference keeps the native UI, MyGo's own menus, and the
// configured language in sync. Explicit language choices are persisted by the
// App; an empty choice follows the system locale.
func (u *nativeUI) applyLocalePreference(preference string) {
	if mygo.App.IsReady() {
		tag := nativeMyGoLocale(preference)
		if tag != u.mygoLocale {
			u.mygoLocale = tag
			mygo.App.SetLocale(tag)
		}
	}
	locale := nativeLocaleForPreference(preference)
	if u.locale.Peek() != locale {
		u.locale.Set(locale)
	}
	u.updateNativeMenuLabels()
}

func (u *nativeUI) updateNativeMenuLabels() {
	if u == nil || u.menu == nil {
		return
	}
	labels := map[string]string{
		"menu.file":        "File",
		"menu.view":        "View",
		"menu.newChat":     "New chat",
		"menu.openProject": "Open project…",
		"menu.settings":    "Settings",
		"menu.show":        "Show Reasonix",
	}
	for id, key := range labels {
		if item := u.menu.ItemByID(id); item != nil {
			item.SetLabel(u.trNow(key))
		}
	}
}
