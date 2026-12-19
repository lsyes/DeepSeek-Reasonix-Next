package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"reasonix/internal/provider"
)

// nativeProviderForm holds the provider editor's draft. It is deliberately a
// bag of signals: MyGo binds each field to a signal, and the App remains the
// only owner of persisted settings.
type nativeProviderForm struct {
	open *ui.Signal[bool]

	name, alias, kind, baseURL, requestURL, modelsURL *ui.Signal[string]
	apiKeyEnv, apiKey, models, defaultModel           *ui.Signal[string]
	contextWindow, headers, extraBody, balanceURL     *ui.Signal[string]
	authHeader, noProxy                               *ui.Signal[bool]
	status, modelError                                *ui.Signal[string]
	busy, loadingModels                               *ui.Signal[bool]
	overrides                                         *ui.Signal[[]ProviderModelOverrideView]
	capabilities                                      *ui.Signal[[]ProviderModelCapabilityView]
	fetched                                           *ui.Signal[[]string]

	modelTarget        *ui.Signal[string]
	modelContext       *ui.Signal[string]
	modelMaxOutput     *ui.Signal[string]
	modelVision        *ui.Signal[string]
	modelDefaultEffort *ui.Signal[string]
	modelEfforts       *ui.Signal[[]string]

	editingExisting bool
	original        *ProviderView
	generation      atomic.Uint64
}

var nativeStandardEfforts = []string{"disabled", "low", "medium", "high", "max"}

func newNativeProviderForm() *nativeProviderForm {
	return &nativeProviderForm{
		open:               ui.NewSignal(false),
		name:               ui.NewSignal(""),
		alias:              ui.NewSignal(""),
		kind:               ui.NewSignal("openai"),
		baseURL:            ui.NewSignal(""),
		requestURL:         ui.NewSignal(""),
		modelsURL:          ui.NewSignal(""),
		apiKeyEnv:          ui.NewSignal(""),
		apiKey:             ui.NewSignal(""),
		models:             ui.NewSignal(""),
		defaultModel:       ui.NewSignal(""),
		contextWindow:      ui.NewSignal(""),
		headers:            ui.NewSignal(""),
		extraBody:          ui.NewSignal(""),
		balanceURL:         ui.NewSignal(""),
		authHeader:         ui.NewSignal(false),
		noProxy:            ui.NewSignal(false),
		status:             ui.NewSignal(""),
		modelError:         ui.NewSignal(""),
		busy:               ui.NewSignal(false),
		loadingModels:      ui.NewSignal(false),
		overrides:          ui.NewSignalFunc[[]ProviderModelOverrideView](nil, nil),
		capabilities:       ui.NewSignalFunc[[]ProviderModelCapabilityView](nil, nil),
		fetched:            ui.NewSignalFunc[[]string](nil, nil),
		modelTarget:        ui.NewSignal(""),
		modelContext:       ui.NewSignal(""),
		modelMaxOutput:     ui.NewSignal(""),
		modelVision:        ui.NewSignal("auto"),
		modelDefaultEffort: ui.NewSignal(""),
		modelEfforts:       ui.NewSignalFunc[[]string](nil, nil),
	}
}

func (u *nativeUI) openProviderEditor(existing *ProviderView) {
	f := u.provider
	f.generation.Add(1)
	f.busy.Set(false)
	f.loadingModels.Set(false)
	f.status.Set("")
	f.modelError.Set("")
	f.apiKey.Set("")
	f.fetched.Set(nil)
	f.modelTarget.Set("")
	if existing == nil {
		f.editingExisting = false
		f.original = nil
		f.name.Set("")
		f.alias.Set("")
		f.kind.Set("openai")
		f.baseURL.Set("")
		f.requestURL.Set("")
		f.modelsURL.Set("")
		f.apiKeyEnv.Set("")
		f.models.Set("")
		f.defaultModel.Set("")
		f.contextWindow.Set("")
		f.headers.Set("")
		f.extraBody.Set("")
		f.balanceURL.Set("")
		f.authHeader.Set(false)
		f.noProxy.Set(false)
		f.overrides.Set(nil)
		f.capabilities.Set(nil)
		f.open.Set(true)
		return
	}
	copied := *existing
	f.editingExisting = true
	f.original = &copied
	f.name.Set(strings.TrimSpace(existing.Name))
	f.alias.Set(providerDisplayName(*existing))
	kind := strings.TrimSpace(existing.Kind)
	if kind == "" {
		kind = "openai"
	}
	f.kind.Set(kind)
	f.baseURL.Set(strings.TrimSpace(existing.BaseURL))
	f.requestURL.Set(strings.TrimSpace(existing.RequestURL))
	f.modelsURL.Set(strings.TrimSpace(existing.ModelsURL))
	f.apiKeyEnv.Set(strings.TrimSpace(existing.APIKeyEnv))
	f.models.Set(strings.Join(providerModelList(existing.Models), ", "))
	f.defaultModel.Set(strings.TrimSpace(existing.Default))
	if existing.ContextWindow > 0 {
		f.contextWindow.Set(strconv.Itoa(existing.ContextWindow))
	} else {
		f.contextWindow.Set("")
	}
	f.headers.Set(formatProviderHeaders(existing.Headers))
	f.extraBody.Set(formatProviderExtraBody(existing.ExtraBody))
	f.balanceURL.Set(strings.TrimSpace(existing.BalanceURL))
	f.authHeader.Set(existing.AuthHeader)
	f.noProxy.Set(existing.NoProxy)
	f.overrides.Set(cloneProviderOverrides(existing.ModelOverrides))
	f.capabilities.Set(cloneProviderCapabilities(existing.ModelCapabilities))
	f.open.Set(true)
}

func providerModelList(models []string) []string {
	out := make([]string, 0, len(models))
	seen := map[string]bool{}
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" || seen[model] {
			continue
		}
		seen[model] = true
		out = append(out, model)
	}
	return out
}

func parseProviderModelList(text string) []string {
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '，' || r == '\n' || r == '\r'
	})
	return providerModelList(parts)
}

func cloneProviderOverrides(overrides []ProviderModelOverrideView) []ProviderModelOverrideView {
	if len(overrides) == 0 {
		return nil
	}
	out := make([]ProviderModelOverrideView, 0, len(overrides))
	for _, item := range overrides {
		item.SupportedEfforts = append([]string(nil), item.SupportedEfforts...)
		if item.Vision != nil {
			value := *item.Vision
			item.Vision = &value
		}
		out = append(out, item)
	}
	return out
}

func cloneProviderCapabilities(items []ProviderModelCapabilityView) []ProviderModelCapabilityView {
	if len(items) == 0 {
		return nil
	}
	out := make([]ProviderModelCapabilityView, len(items))
	for i, item := range items {
		item.InputModalities = append([]string(nil), item.InputModalities...)
		if item.Reasoning != nil {
			reasoning := *item.Reasoning
			reasoning.Options = append([]provider.ReasoningOption(nil), item.Reasoning.Options...)
			item.Reasoning = &reasoning
		}
		out[i] = item
	}
	return out
}

func formatProviderHeaders(headers map[string]string) string {
	if len(headers) == 0 {
		return ""
	}
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+": "+headers[key])
	}
	return strings.Join(lines, "\n")
}

func formatProviderExtraBody(body map[string]any) string {
	if len(body) == 0 {
		return ""
	}
	data, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}

func parseProviderHeaders(text string, encode func(string, ...any) string) (map[string]string, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, fmt.Errorf("%s", encode("Invalid header line: %s", line))
		}
		out[key] = strings.TrimSpace(value)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func parseProviderExtraBody(text string, encode func(string, ...any) string) (map[string]any, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return nil, fmt.Errorf("%s", encode("Extra body must be a JSON object: %s", err.Error()))
	}
	return out, nil
}

func providerAPIKeyEnvForName(name string) string {
	stem := strings.ToUpper(strings.TrimSpace(name))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range stem {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	clean := strings.Trim(b.String(), "_")
	if clean == "" {
		var hash uint32 = 2166136261
		for _, c := range []byte(name) {
			hash ^= uint32(c)
			hash *= 16777619
		}
		return fmt.Sprintf("CUSTOM_%08X_API_KEY", hash)
	}
	if clean[0] >= '0' && clean[0] <= '9' {
		clean = "CUSTOM_" + clean
	}
	return clean + "_API_KEY"
}

// providerDraftFromForm builds the persisted shape from the current editor
// values. requireName and requireModels decide whether this call is a save or a
// discovery probe.
func (u *nativeUI) providerDraftFromForm(requireName, requireModels bool) (ProviderView, string, error) {
	f := u.provider
	encode := func(key string, args ...any) string { return u.trNow(key, args...) }
	name := strings.TrimSpace(f.name.Peek())
	if requireName && name == "" {
		return ProviderView{}, "", fmt.Errorf("%s", encode("Enter a provider ID."))
	}
	draftName := name
	if draftName == "" {
		draftName = "reasonix-model-discovery-draft"
	}
	var p ProviderView
	if f.original != nil {
		p = *f.original
	} else {
		p = ProviderView{BuiltIn: false, Added: true, Models: []string{}, VisionModels: []string{}, Headers: map[string]string{}, ExtraBody: map[string]any{}}
	}
	p.Name = draftName
	alias := strings.TrimSpace(f.alias.Peek())
	p.DisplayName = &alias
	kind := strings.TrimSpace(f.kind.Peek())
	if kind == "" {
		kind = "openai"
	}
	p.Kind = kind
	p.BaseURL = strings.TrimSpace(f.baseURL.Peek())
	p.RequestURL = strings.TrimSpace(f.requestURL.Peek())
	p.ModelsURL = strings.TrimSpace(f.modelsURL.Peek())
	if p.BaseURL == "" && p.RequestURL == "" && strings.TrimSpace(p.ChatURL) == "" {
		return ProviderView{}, "", fmt.Errorf("%s", encode("Enter a base URL or request URL."))
	}
	apiKey := strings.TrimSpace(f.apiKey.Peek())
	apiKeyEnv := strings.TrimSpace(f.apiKeyEnv.Peek())
	if apiKeyEnv == "" && apiKey != "" {
		apiKeyEnv = providerAPIKeyEnvForName(draftName)
	}
	p.APIKeyEnv = apiKeyEnv
	models := parseProviderModelList(f.models.Peek())
	if requireModels && len(models) == 0 {
		return ProviderView{}, "", fmt.Errorf("%s", encode("Enter at least one model."))
	}
	p.Models = models
	if len(models) > 0 {
		p.Default = strings.TrimSpace(f.defaultModel.Peek())
	} else {
		p.Default = ""
	}
	contextText := strings.TrimSpace(f.contextWindow.Peek())
	contextWindow := 0
	if contextText != "" {
		value, err := strconv.Atoi(contextText)
		if err != nil || value < 0 {
			return ProviderView{}, "", fmt.Errorf("%s", encode("Context window must be a non-negative integer."))
		}
		contextWindow = value
	}
	p.ContextWindow = contextWindow
	headers, err := parseProviderHeaders(f.headers.Peek(), encode)
	if err != nil {
		return ProviderView{}, "", err
	}
	p.Headers = headers
	extraBody, err := parseProviderExtraBody(f.extraBody.Peek(), encode)
	if err != nil {
		return ProviderView{}, "", err
	}
	p.ExtraBody = extraBody
	p.BalanceURL = strings.TrimSpace(f.balanceURL.Peek())
	p.AuthHeader = f.authHeader.Peek()
	p.NoProxy = f.noProxy.Peek()
	p.ModelOverrides = cloneProviderOverrides(f.overrides.Peek())
	return p, apiKey, nil
}

func (u *nativeUI) saveProvider() {
	f := u.provider
	if f.busy.Peek() || f.loadingModels.Peek() {
		return
	}
	p, key, err := u.providerDraftFromForm(true, true)
	if err != nil {
		f.status.Set(err.Error())
		return
	}
	gen := f.generation.Load()
	f.busy.Set(true)
	f.status.Set("")
	go func() {
		var saveErr error
		if key != "" {
			_, saveErr = u.app.SaveProviderWithKey(p, key)
		} else {
			saveErr = u.app.SaveProvider(p)
		}
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if f.generation.Load() != gen {
				return
			}
			f.busy.Set(false)
			if saveErr != nil {
				f.status.Set(u.trNow("Save failed: %s", saveErr.Error()))
				return
			}
			f.apiKey.Set("")
			f.status.Set("")
			f.open.Set(false)
			u.requestRefresh(refreshSettings | refreshTabs)
		})
	}()
}

func (u *nativeUI) fetchProviderModels() {
	f := u.provider
	if f.busy.Peek() || f.loadingModels.Peek() {
		return
	}
	draft, key, err := u.providerDraftFromForm(false, false)
	if err != nil {
		f.status.Set(err.Error())
		return
	}
	gen := f.generation.Load()
	f.loadingModels.Set(true)
	f.status.Set(u.trNow("Fetching models…"))
	go func() {
		capabilities, fetchErr := u.app.FetchProviderModelCatalogDraft(draft, key)
		if u.win == nil {
			return
		}
		u.win.Update(func() {
			if f.generation.Load() != gen {
				return
			}
			f.loadingModels.Set(false)
			if fetchErr != nil {
				f.status.Set(u.trNow("Could not fetch models: %s", fetchErr.Error()))
				return
			}
			if len(capabilities) == 0 {
				f.fetched.Set(nil)
				f.status.Set(u.trNow("No models were returned."))
				return
			}
			names := make([]string, 0, len(capabilities))
			for _, capability := range capabilities {
				if strings.TrimSpace(capability.Model) != "" {
					names = append(names, capability.Model)
				}
			}
			f.capabilities.Set(mergeProviderCapabilities(f.capabilities.Peek(), capabilities))
			f.fetched.Set(names)
			currentModels := parseProviderModelList(f.models.Peek())
			if len(currentModels) == 0 {
				f.models.Set(strings.Join(names, ", "))
				if strings.TrimSpace(f.defaultModel.Peek()) == "" && len(names) > 0 {
					f.defaultModel.Set(names[0])
				}
				f.status.Set(u.trNow("Fetched %d models and filled the model list.", len(names)))
				return
			}
			f.status.Set(u.trNow("Fetched %d models.", len(names)))
		})
	}()
}

func mergeProviderCapabilities(current, fetched []ProviderModelCapabilityView) []ProviderModelCapabilityView {
	merged := make([]ProviderModelCapabilityView, 0, len(current)+len(fetched))
	seen := map[string]bool{}
	for _, item := range fetched {
		if item.Model == "" || seen[item.Model] {
			continue
		}
		seen[item.Model] = true
		merged = append(merged, item)
	}
	for _, item := range current {
		if item.Model == "" || seen[item.Model] {
			continue
		}
		seen[item.Model] = true
		merged = append(merged, item)
	}
	return merged
}

func (u *nativeUI) addFetchedModels() {
	f := u.provider
	names := f.fetched.Peek()
	if len(names) == 0 {
		return
	}
	current := parseProviderModelList(f.models.Peek())
	seen := make(map[string]bool, len(current))
	for _, model := range current {
		seen[model] = true
	}
	for _, model := range names {
		if model != "" && !seen[model] {
			seen[model] = true
			current = append(current, model)
		}
	}
	f.models.Set(strings.Join(current, ", "))
	if strings.TrimSpace(f.defaultModel.Peek()) == "" && len(current) > 0 {
		f.defaultModel.Set(current[0])
	}
}

func (u *nativeUI) providerCapability(model string) *ProviderModelCapabilityView {
	for _, item := range u.provider.capabilities.Peek() {
		if item.Model == model {
			copied := item
			return &copied
		}
	}
	return nil
}

func (u *nativeUI) providerOverride(model string) (ProviderModelOverrideView, bool) {
	for _, item := range u.provider.overrides.Peek() {
		if item.Model == model {
			return item, true
		}
	}
	return ProviderModelOverrideView{}, false
}

func (u *nativeUI) openProviderModelSettings(model string) {
	f := u.provider
	model = strings.TrimSpace(model)
	if model == "" {
		return
	}
	f.modelTarget.Set(model)
	f.modelError.Set("")
	override, hasOverride := u.providerOverride(model)
	if hasOverride && override.ContextWindow > 0 {
		f.modelContext.Set(strconv.Itoa(override.ContextWindow))
	} else {
		f.modelContext.Set("")
	}
	if hasOverride && override.MaxOutputTokens != 0 {
		f.modelMaxOutput.Set(strconv.Itoa(override.MaxOutputTokens))
	} else {
		f.modelMaxOutput.Set("")
	}
	if hasOverride && override.Vision != nil {
		if *override.Vision {
			f.modelVision.Set("true")
		} else {
			f.modelVision.Set("false")
		}
	} else {
		f.modelVision.Set("auto")
	}
	efforts := []string(nil)
	if hasOverride && len(override.SupportedEfforts) > 0 {
		efforts = append(efforts, override.SupportedEfforts...)
	} else if capability := u.providerCapability(model); capability != nil && capability.Reasoning != nil && len(capability.Reasoning.Options) > 0 {
		for _, option := range capability.Reasoning.Options {
			if strings.TrimSpace(option.ID) != "" {
				efforts = append(efforts, option.ID)
			}
		}
	} else if f.original != nil && len(f.original.SupportedEfforts) > 0 {
		efforts = append(efforts, f.original.SupportedEfforts...)
	}
	if len(efforts) == 0 {
		efforts = append(efforts, nativeStandardEfforts...)
	}
	efforts = providerModelList(efforts)
	defaultEffort := ""
	if hasOverride {
		defaultEffort = strings.TrimSpace(override.DefaultEffort)
	} else if capability := u.providerCapability(model); capability != nil && capability.Reasoning != nil {
		defaultEffort = strings.TrimSpace(capability.Reasoning.Default)
	}
	if defaultEffort != "" && !containsProviderValue(efforts, defaultEffort) {
		efforts = append(efforts, defaultEffort)
	}
	f.modelEfforts.Set(efforts)
	f.modelDefaultEffort.Set(defaultEffort)
}

func containsProviderValue(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func (u *nativeUI) applyProviderModelSettings() {
	f := u.provider
	target := strings.TrimSpace(f.modelTarget.Peek())
	if target == "" {
		return
	}
	contextWindow := 0
	if text := strings.TrimSpace(f.modelContext.Peek()); text != "" {
		value, err := strconv.Atoi(text)
		if err != nil || value < 0 {
			f.modelError.Set(u.trNow("Context window must be a non-negative integer."))
			return
		}
		contextWindow = value
	}
	maxOutput := 0
	if text := strings.TrimSpace(f.modelMaxOutput.Peek()); text != "" {
		value, err := strconv.Atoi(text)
		if err != nil || value < -1 {
			f.modelError.Set(u.trNow("Max output tokens must be -1 or a non-negative integer."))
			return
		}
		maxOutput = value
	}
	var vision *bool
	switch f.modelVision.Peek() {
	case "true":
		value := true
		vision = &value
	case "false":
		value := false
		vision = &value
	}
	override, _ := u.providerOverride(target)
	override.Model = target
	override.Vision = vision
	override.ContextWindow = contextWindow
	override.MaxOutputTokens = maxOutput
	if defaultEffort := strings.TrimSpace(f.modelDefaultEffort.Peek()); defaultEffort != "" {
		efforts := append([]string(nil), f.modelEfforts.Peek()...)
		if !containsProviderValue(efforts, defaultEffort) {
			efforts = append(efforts, defaultEffort)
		}
		override.SupportedEfforts = efforts
		override.DefaultEffort = defaultEffort
	} else {
		override.SupportedEfforts = nil
		override.DefaultEffort = ""
	}
	overrides := cloneProviderOverrides(f.overrides.Peek())
	replaced := false
	for i := range overrides {
		if overrides[i].Model == target {
			if providerOverrideEmpty(override) {
				overrides = append(overrides[:i], overrides[i+1:]...)
			} else {
				overrides[i] = override
			}
			replaced = true
			break
		}
	}
	if !replaced && !providerOverrideEmpty(override) {
		overrides = append(overrides, override)
	}
	f.overrides.Set(overrides)
	f.modelTarget.Set("")
	f.modelError.Set("")
}

func (u *nativeUI) resetProviderModelSettings() {
	f := u.provider
	target := strings.TrimSpace(f.modelTarget.Peek())
	if target == "" {
		return
	}
	overrides := cloneProviderOverrides(f.overrides.Peek())
	out := overrides[:0]
	for _, item := range overrides {
		if item.Model != target {
			out = append(out, item)
		}
	}
	f.overrides.Set(out)
	f.modelTarget.Set("")
	f.modelError.Set("")
}

func providerOverrideEmpty(override ProviderModelOverrideView) bool {
	return strings.TrimSpace(override.ReasoningProtocol) == "" &&
		len(override.SupportedEfforts) == 0 &&
		strings.TrimSpace(override.DefaultEffort) == "" &&
		override.Vision == nil &&
		override.ContextWindow == 0 &&
		override.MaxOutputTokens == 0
}

func (u *nativeUI) providerKindLabel(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "openai":
		return u.tr("OpenAI-compatible")
	case "anthropic":
		return u.tr("Anthropic-compatible")
	case "responses":
		return u.tr("OpenAI Responses")
	case "dashscope-responses":
		return u.tr("DashScope Responses")
	default:
		return kind
	}
}
