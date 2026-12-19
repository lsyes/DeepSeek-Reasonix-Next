package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"reasonix/internal/eventwire"
)

func TestNativeLanguageSwitchUpdatesVisibleLabels(t *testing.T) {
	u := testNativeUI()
	tt := ui.NewTester(u.view, 1100, 720)
	if !tt.HasText("Start a conversation") {
		t.Fatalf("English empty-chat copy missing; texts: %q", tt.Texts())
	}
	u.locale.Set("zh")
	tt.Frame()
	if !tt.HasText("开始对话") || tt.HasText("Start a conversation") {
		t.Fatalf("Chinese empty-chat copy not applied in place; texts: %q", tt.Texts())
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("open settings in Chinese: %v", err)
	}
	for _, want := range []string{"外观", "默认模型", "提供商", "通用", "关于"} {
		if !tt.HasText(want) {
			t.Fatalf("Chinese settings missing %q; texts: %q", want, tt.Texts())
		}
	}
	if err := tt.Click("添加自定义提供商"); err != nil {
		t.Fatalf("open provider dialog: %v", err)
	}
	for _, want := range []string{"添加提供商", "提供商 ID", "别名（显示名称）", "协议", "API 地址", "请求地址", "模型列表地址", "API 密钥", "获取模型列表", "保存提供商"} {
		if !tt.HasText(want) {
			t.Fatalf("provider dialog missing %q; texts: %q", want, tt.Texts())
		}
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("signals read once outside bindings: %v", untracked)
	}
}

func TestNativeProviderDraftAndModelOverrides(t *testing.T) {
	u := testNativeUI()
	u.settings.Set(SettingsView{ProviderKinds: []string{"openai", "anthropic", "responses"}})
	u.openProviderEditor(nil)
	u.provider.name.Set("relay")
	u.provider.alias.Set("My Relay")
	u.provider.baseURL.Set("https://relay.example/v1")
	u.provider.apiKey.Set("sk-test")
	u.provider.models.Set("model-a\nmodel-b")
	u.provider.contextWindow.Set("200000")
	u.provider.modelVision.Set("auto")

	u.openProviderModelSettings("model-a")
	u.provider.modelContext.Set("128000")
	u.provider.modelVision.Set("true")
	u.provider.modelDefaultEffort.Set("high")
	u.applyProviderModelSettings()

	overrides := u.provider.overrides.Peek()
	if len(overrides) != 1 || overrides[0].Model != "model-a" {
		t.Fatalf("model overrides = %+v", overrides)
	}
	override := overrides[0]
	if override.ContextWindow != 128000 || override.Vision == nil || !*override.Vision || override.DefaultEffort != "high" {
		t.Fatalf("model override = %+v", override)
	}
	if !strings.Contains(strings.Join(override.SupportedEfforts, ","), "high") {
		t.Fatalf("thinking effort levels = %v", override.SupportedEfforts)
	}
	if got := u.provider.modelTarget.Peek(); got != "" {
		t.Fatalf("model editor stayed open after apply: %q", got)
	}

	draft, key, err := u.providerDraftFromForm(true, true)
	if err != nil {
		t.Fatalf("providerDraftFromForm: %v", err)
	}
	if draft.Name != "relay" || draft.APIKeyEnv != "RELAY_API_KEY" || draft.BaseURL != "https://relay.example/v1" {
		t.Fatalf("draft provider = %+v", draft)
	}
	if draft.DisplayName == nil || *draft.DisplayName != "My Relay" {
		t.Fatalf("draft alias = %v", draft.DisplayName)
	}
	if key != "sk-test" || draft.ContextWindow != 200000 || len(draft.Models) != 2 {
		t.Fatalf("draft fields: key=%q context=%d models=%v", key, draft.ContextWindow, draft.Models)
	}
	if len(draft.ModelOverrides) != 1 || draft.ModelOverrides[0].SupportedEfforts == nil {
		t.Fatalf("draft model overrides = %+v", draft.ModelOverrides)
	}
}

func TestNativeUsageEventAccumulatesTurnAndRefreshesRate(t *testing.T) {
	u := testNativeUI()
	u.usage.startTurn(u)
	u.usage.streamStartedAt = time.Now().Add(-2 * time.Second).UnixMilli()
	u.usage.applyEvent(u, "tab-1", wireEventTab{
		TabID: "tab-1",
		Event: eventwire.Event{Kind: "usage", Usage: &eventwire.Usage{
			PromptTokens: 1200, CompletionTokens: 100, TotalTokens: 1300,
			CacheHitTokens: 900, CacheMissTokens: 300, Source: "executor",
		}},
	})
	m := u.usage.metrics.Peek()
	if m.TurnPromptTokens != 1200 || m.TurnCompletionTokens != 100 {
		t.Fatalf("usage event did not accumulate turn counters: %+v", m)
	}
	if !m.RateAvailable || m.Rate <= 0 {
		t.Fatalf("usage event did not derive a speed: %+v", m)
	}
	// Auxiliary calls refresh session telemetry but never belong to the chat's
	// foreground turn counters.
	u.usage.applyEvent(u, "tab-1", wireEventTab{
		TabID: "tab-1",
		Event: eventwire.Event{Kind: "usage", Usage: &eventwire.Usage{
			PromptTokens: 5000, CompletionTokens: 500, Source: "planner",
		}},
	})
	m = u.usage.metrics.Peek()
	if m.TurnPromptTokens != 1200 || m.TurnCompletionTokens != 100 {
		t.Fatalf("auxiliary usage leaked into the turn counters: %+v", m)
	}
}

func TestNativeUsageStripShowsTokensSpeedCacheAndContext(t *testing.T) {
	u := testNativeUI()
	u.locale.Set("zh")
	u.tabs.Set([]TabMeta{{ID: "tab-1", Ready: true, Active: true, Scope: "global"}})
	u.activeTabID.Set("tab-1")
	u.usage.metrics.Set(nativeUsageMetrics{
		TurnPromptTokens:     12345,
		TurnCompletionTokens: 678,
		TurnCacheHitTokens:   9000,
		TurnCacheMissTokens:  1000,
		SessionTokens:        1_500_000,
		SessionCacheHit:      100_000,
		SessionCacheMiss:     50_000,
		ContextUsed:          64_000,
		ContextWindow:        128_000,
		RateAvailable:        true,
		Rate:                 47.6,
	})
	tt := ui.NewTester(u.view, 1100, 720)
	for _, want := range []string{
		"本轮用量：输入 12.3K · 输出 678",
		"速率：48 tok/s",
		"缓存命中：本轮 90.0% · 会话 66.7%",
		"上下文：50%（64K / 128K）",
		"会话：1.5M tokens",
	} {
		if !tt.HasText(want) {
			t.Fatalf("usage strip missing %q; texts: %q", want, tt.Texts())
		}
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("signals read once outside bindings: %v", untracked)
	}
}
