package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
)

// nativeUsageMetrics is the chat pane's live telemetry. Turn* counts every
// executor request of the current turn, Session* and Context* come from the
// controller's telemetry, and Rate is the current/last request's output speed.
type nativeUsageMetrics struct {
	TurnPromptTokens     int
	TurnCompletionTokens int
	TurnCacheHitTokens   int
	TurnCacheMissTokens  int
	TurnEstimated        bool
	LiveOutputTokens     int
	LiveOutputEstimated  bool

	SessionTokens    int
	SessionCacheHit  int
	SessionCacheMiss int
	SessionCost      float64
	SessionCurrency  string
	RequestCount     int
	ContextUsed      int
	ContextWindow    int

	RateAvailable bool
	RateEstimated bool
	Rate          float64
}

type nativeUsageState struct {
	metrics *ui.Signal[nativeUsageMetrics]
	tabID   string
	readGen atomic.Uint64

	turnStartedAt    int64
	requestStartedAt int64
	streamStartedAt  int64
	streamQuarters   int
}

func newNativeUsageState() *nativeUsageState {
	return &nativeUsageState{metrics: ui.NewSignal(nativeUsageMetrics{})}
}

func (s *nativeUsageState) reset(u *nativeUI) {
	if s == nil {
		return
	}
	s.tabID = ""
	s.readGen.Add(1)
	s.turnStartedAt = 0
	s.requestStartedAt = 0
	s.streamStartedAt = 0
	s.streamQuarters = 0
	s.metrics.Set(nativeUsageMetrics{})
}

func (s *nativeUsageState) ensureTab(u *nativeUI, tabID string) {
	if s == nil || tabID == "" {
		return
	}
	if s.tabID == tabID {
		return
	}
	s.tabID = tabID
	s.metrics.Set(nativeUsageMetrics{})
	s.resetSampler()
	s.loadFull(u, tabID)
}

func (s *nativeUsageState) resetSampler() {
	s.turnStartedAt = 0
	s.requestStartedAt = 0
	s.streamStartedAt = 0
	s.streamQuarters = 0
}

func (s *nativeUsageState) startTurn(u *nativeUI) {
	now := time.Now().UnixMilli()
	s.turnStartedAt = now
	s.requestStartedAt = now
	s.streamStartedAt = 0
	s.streamQuarters = 0
	m := s.metrics.Peek()
	m.TurnPromptTokens = 0
	m.TurnCompletionTokens = 0
	m.TurnCacheHitTokens = 0
	m.TurnCacheMissTokens = 0
	m.TurnEstimated = false
	m.LiveOutputTokens = 0
	m.LiveOutputEstimated = false
	m.RateAvailable = false
	m.RateEstimated = false
	m.Rate = 0
	s.metrics.Set(m)
}

// applyEvent consumes one usage event. Executor usage updates the current
// turn's counters and speed; all sources refresh session/context telemetry.
func (s *nativeUsageState) applyEvent(u *nativeUI, tabID string, ev wireEventTab) {
	if s == nil || ev.Usage == nil {
		return
	}
	source := strings.TrimSpace(ev.Usage.Source)
	if source == "" {
		source = "executor"
	}
	now := time.Now().UnixMilli()
	if source == "executor" {
		m := s.metrics.Peek()
		u := ev.Usage
		m.TurnPromptTokens += u.PromptTokens
		m.TurnCompletionTokens += u.CompletionTokens
		m.TurnCacheHitTokens += u.CacheHitTokens
		m.TurnCacheMissTokens += u.CacheMissTokens
		m.TurnEstimated = m.TurnEstimated || u.Estimated
		m.LiveOutputTokens = 0
		m.LiveOutputEstimated = false
		if u.CompletionTokens > 0 {
			start := s.streamStartedAt
			if start == 0 {
				start = s.requestStartedAt
			}
			if start == 0 {
				start = s.turnStartedAt
			}
			if start > 0 && now > start {
				elapsed := float64(now-start) / 1000
				if elapsed >= 0.2 {
					m.Rate = float64(u.CompletionTokens) / elapsed
					m.RateAvailable = true
					m.RateEstimated = u.Estimated
				}
			}
		}
		s.metrics.Set(m)
		s.requestStartedAt = now
		s.streamStartedAt = 0
		s.streamQuarters = 0
	}
	s.refreshContext(u, tabID)
}

// noteOutput samples streaming output. The estimate uses the same byte-weighted
// quarter-token rule as the CLI, so CJK text is not counted as one token per
// character. The billed usage event replaces this estimate when it arrives.
func (s *nativeUsageState) noteOutput(u *nativeUI, tabID, delta string) {
	if s == nil || delta == "" {
		return
	}
	now := time.Now().UnixMilli()
	if s.turnStartedAt == 0 {
		s.turnStartedAt = now
	}
	if s.requestStartedAt == 0 {
		s.requestStartedAt = now
	}
	if s.streamStartedAt == 0 {
		s.streamStartedAt = now
	}
	s.streamQuarters += nativeOutputQuarters(delta)
	tokens := int(math.Round(float64(s.streamQuarters) / 4))
	elapsed := now - s.streamStartedAt
	m := s.metrics.Peek()
	m.LiveOutputTokens = tokens
	m.LiveOutputEstimated = true
	if elapsed >= 200 && tokens > 0 {
		m.Rate = float64(tokens) / (float64(elapsed) / 1000)
		m.RateAvailable = true
		m.RateEstimated = true
	}
	s.metrics.Set(m)
}

// toolCompleted starts the clock for the model request that follows a tool
// result. The first streaming delta still sets the generation-only timer.
func (s *nativeUsageState) toolCompleted(u *nativeUI) {
	if s == nil || s.turnStartedAt == 0 {
		return
	}
	s.requestStartedAt = time.Now().UnixMilli()
	s.streamStartedAt = 0
	s.streamQuarters = 0
}

func (s *nativeUsageState) refreshContext(u *nativeUI, tabID string) {
	if u == nil || u.win == nil || tabID == "" {
		return
	}
	gen := s.readGen.Add(1)
	go func() {
		info := u.app.ContextUsageForTab(tabID)
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if s.readGen.Load() != gen || u.activeTabID.Peek() != tabID || s.tabID != tabID {
				return
			}
			m := s.metrics.Peek()
			applyNativeContextInfo(&m, info)
			s.metrics.Set(m)
		})
	}()
}

func (s *nativeUsageState) loadFull(u *nativeUI, tabID string) {
	if u == nil || u.win == nil || tabID == "" {
		return
	}
	gen := s.readGen.Add(1)
	go func() {
		info := u.app.ContextUsageForTab(tabID)
		panel := u.app.ContextPanel(tabID)
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if s.readGen.Load() != gen || u.activeTabID.Peek() != tabID || s.tabID != tabID {
				return
			}
			m := s.metrics.Peek()
			applyNativeContextInfo(&m, info)
			if m.TurnPromptTokens == 0 && m.TurnCompletionTokens == 0 && m.LiveOutputTokens == 0 {
				m.TurnPromptTokens = panel.PromptTokens
				m.TurnCompletionTokens = panel.CompletionTokens
				m.TurnCacheHitTokens = panel.CacheHitTokens
				m.TurnCacheMissTokens = panel.CacheMissTokens
				m.TurnEstimated = panel.Estimated
				m.RequestCount = panel.RequestCount
				if m.SessionCurrency == "" && panel.SessionCurrency != "" {
					m.SessionCurrency = panel.SessionCurrency
				}
				if m.SessionCost == 0 && panel.SessionCost != 0 {
					m.SessionCost = panel.SessionCost
				}
				if panel.SessionCostComplete {
					m.SessionCost = panel.SessionCost
				}
			}
			s.metrics.Set(m)
		})
	}()
}

func applyNativeContextInfo(m *nativeUsageMetrics, info ContextInfo) {
	m.ContextUsed = info.Used
	m.ContextWindow = info.Window
	m.SessionTokens = info.SessionTokens
	m.SessionCacheHit = info.CacheHitTokens
	m.SessionCacheMiss = info.CacheMissTokens
	if info.SessionCurrency != "" {
		m.SessionCurrency = info.SessionCurrency
	}
	if info.SessionCostComplete || info.SessionCost != 0 {
		m.SessionCost = info.SessionCost
	}
}

func nativeOutputQuarters(delta string) int {
	quarters := 0
	for _, r := range delta {
		switch {
		case r < 0x80:
			quarters++
		case r < 0x800:
			quarters += 2
		case r <= 0xFFFF:
			quarters += 3
		default:
			quarters += 4
		}
	}
	return quarters
}

func formatNativeTokenCount(tokens int) string {
	if tokens <= 0 {
		return "—"
	}
	if tokens >= 1_000_000 {
		return trimNativeDecimal(float64(tokens)/1_000_000) + "M"
	}
	if tokens >= 1_000 {
		return trimNativeDecimal(float64(tokens)/1_000) + "K"
	}
	return strconv.Itoa(tokens)
}

func trimNativeDecimal(value float64) string {
	formatted := strconv.FormatFloat(value, 'f', 1, 64)
	return strings.TrimSuffix(strings.TrimSuffix(formatted, "0"), ".")
}

func formatNativePercent(hit, miss int) string {
	denom := hit + miss
	if denom <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", float64(hit)/float64(denom)*100)
}

func formatNativeRate(rate float64, available, estimated bool) string {
	if !available || rate <= 0 {
		return "—"
	}
	prefix := ""
	if estimated {
		prefix = "≈"
	}
	if rate < 10 {
		return prefix + strconv.FormatFloat(rate, 'f', 1, 64) + " tok/s"
	}
	return prefix + strconv.FormatFloat(math.Round(rate), 'f', 0, 64) + " tok/s"
}

func formatNativeMoney(amount float64, currency string) string {
	if amount <= 0 {
		return ""
	}
	value := strconv.FormatFloat(amount, 'f', 4, 64)
	value = strings.TrimRight(strings.TrimRight(value, "0"), ".")
	if currency == "" {
		return value
	}
	return value + " " + currency
}

// visible reports whether the strip has anything useful to say yet.
func (s *nativeUsageState) visible() bool {
	if s == nil {
		return false
	}
	m := s.metrics.Get()
	return m.ContextWindow > 0 || m.TurnPromptTokens > 0 || m.TurnCompletionTokens > 0 ||
		m.LiveOutputTokens > 0 || m.SessionTokens > 0 || m.RateAvailable
}

func (s *nativeUsageState) turnText(u *nativeUI) string {
	m := s.metrics.Get()
	input := m.TurnPromptTokens
	output := m.TurnCompletionTokens + m.LiveOutputTokens
	inText := formatNativeTokenCount(input)
	outText := formatNativeTokenCount(output)
	if inText == "—" && outText == "—" {
		return u.tr("Usage: %s", "—")
	}
	return u.tr("Turn usage: %s in · %s out", inText, outText)
}

func (s *nativeUsageState) rateText(u *nativeUI) string {
	m := s.metrics.Get()
	return u.tr("Speed: %s", formatNativeRate(m.Rate, m.RateAvailable, m.RateEstimated))
}

func (s *nativeUsageState) cacheText(u *nativeUI) string {
	m := s.metrics.Get()
	current := formatNativePercent(m.TurnCacheHitTokens, m.TurnCacheMissTokens)
	session := formatNativePercent(m.SessionCacheHit, m.SessionCacheMiss)
	return u.tr("Cache hit: %s this turn · %s session", current, session)
}

func (s *nativeUsageState) contextText(u *nativeUI) string {
	m := s.metrics.Get()
	if m.ContextWindow <= 0 {
		return u.tr("Context: %s", "—")
	}
	pct := 0
	if m.ContextUsed > 0 {
		pct = int(math.Round(float64(m.ContextUsed) / float64(m.ContextWindow) * 100))
		if pct > 100 {
			pct = 100
		}
	}
	used := "0"
	if m.ContextUsed > 0 {
		used = formatNativeCompactCount(m.ContextUsed)
	}
	return u.tr("Context: %s (%s / %s)", strconv.Itoa(pct)+"%", used, formatNativeCompactCount(m.ContextWindow))
}

func (s *nativeUsageState) sessionText(u *nativeUI) string {
	m := s.metrics.Get()
	tokens := formatNativeTokenCount(m.SessionTokens)
	if tokens == "—" {
		return u.tr("Session: %s tokens", tokens)
	}
	cost := formatNativeMoney(m.SessionCost, m.SessionCurrency)
	if cost != "" && m.RequestCount > 0 {
		return u.tr("Session: %s tokens · %d requests · %s", tokens, m.RequestCount, cost)
	}
	if cost != "" {
		return u.tr("Session: %s tokens · %s", tokens, cost)
	}
	if m.RequestCount > 0 {
		return u.tr("Session: %s tokens · %d requests", tokens, m.RequestCount)
	}
	return u.tr("Session: %s tokens", tokens)
}

func formatNativeCompactCount(tokens int) string {
	if tokens <= 0 {
		return "0"
	}
	if tokens >= 1_000_000 {
		return trimNativeDecimal(float64(tokens)/1_000_000) + "M"
	}
	if tokens >= 1_000 {
		return trimNativeDecimal(float64(tokens)/1_000) + "K"
	}
	return strconv.Itoa(tokens)
}
