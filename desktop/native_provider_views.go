package main

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (u *nativeUI) providerDialogView() {
	if u.provider == nil {
		return
	}
	f := u.provider
	ui.Dialog(f.open, func(panel ui.Element) {
		panel.Style(s.Width(720), s.MaxWidth(920), s.Padding(20), s.Gap(12))
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if f.editingExisting {
					return u.tr("Edit provider")
				}
				return u.tr("Add provider")
			}).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.Grow(1))
			ui.Text(func() string { return u.tr("Provider settings") }).Style(nativeMuted)
		})
		ui.Show(func() bool { return strings.TrimSpace(f.status.Get()) != "" }, func() {
			ui.Text(func() string { return f.status.Get() }).Style(nativeSmall, s.TextColor(s.Palette.Danger))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(600)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				u.providerConnectionFields()
				u.providerModelsFields()
				u.providerAdvancedFields()
				u.providerModelSettingsFields()
			})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				return u.tr("Provider settings are saved to the shared Reasonix configuration.")
			}).Style(nativeMuted, s.Grow(1), s.SingleLine(true))
			ui.Button(func() string { return u.tr("Cancel") }).OnClick(func() { f.open.Set(false) })
			ui.PrimaryButton(func() string {
				if f.busy.Get() {
					return u.tr("Saving…")
				}
				return u.tr("Save provider")
			}).Disabled(func() bool {
				return f.busy.Get() || f.loadingModels.Get()
			}).OnClick(u.saveProvider)
		})
	})
}

func (u *nativeUI) providerConnectionFields() {
	f := u.provider
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("Provider settings") }).Style(nativeSectionTitle)
		u.providerLabeledInput("Provider ID", f.name, false, func() bool { return f.editingExisting }, "my-provider")
		ui.Text(func() string { return u.tr("Provider ID is the stable routing identity.") }).Style(nativeMuted)
		u.providerLabeledInput("Alias (display name)", f.alias, false, nil, "Optional display name shown in model pickers.")
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text(func() string { return u.tr("Protocol") }).Style(nativeSmall, s.FontWeight(s.Semibold))
			ui.SelectNamed(f.kind, func() []string { return u.providerKindChoices() }, func(kind string) string {
				return u.providerKindLabel(kind)
			}).Label(func() string { return u.tr("Protocol") })
		})
		u.providerLabeledInput("Base URL", f.baseURL, false, nil, "https://api.example.com/v1")
		ui.Text(func() string {
			return u.tr("Leave the request URL empty to derive it from the API address.")
		}).Style(nativeMuted)
		u.providerLabeledInput("Request URL", f.requestURL, false, nil, "https://api.example.com/v1/chat/completions")
		u.providerLabeledInput("Models URL", f.modelsURL, false, nil, "https://api.example.com/v1/models")
		ui.Text(func() string {
			return u.tr("Optional: fetch the model list from this URL.")
		}).Style(nativeMuted)
		u.providerLabeledInput("API key environment variable", f.apiKeyEnv, false, nil, "MY_PROVIDER_API_KEY")
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text(func() string { return u.tr("API key") }).Style(nativeSmall, s.FontWeight(s.Semibold))
			input := ui.TextInput(f.apiKey)
			input.Password(true)
			input.Placeholder(func() string { return u.tr("Leave blank to keep the saved key") })
			input.Label(func() string { return u.tr("API key") })
			input.Style(s.Width(s.Fill))
			ui.Text(func() string { return u.tr("The API key is stored separately from the configuration file.") }).Style(nativeMuted)
		})
	})
}

func (u *nativeUI) providerLabeledInput(labelKey string, signal *ui.Signal[string], password bool, readOnly func() bool, placeholder string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(func() string { return u.tr(labelKey) }).Style(nativeSmall, s.FontWeight(s.Semibold))
		input := ui.TextInput(signal)
		if password {
			input.Password(true)
		}
		if readOnly != nil {
			input.ReadOnly(readOnly)
		}
		if placeholder != "" {
			input.Placeholder(func() string { return u.tr(placeholder) })
		}
		input.Label(func() string { return u.tr(labelKey) })
		input.Style(s.Width(s.Fill))
	})
}

func (u *nativeUI) providerModelsFields() {
	f := u.provider
	ui.Column().Style(nativeCard).Children(func() {
		ui.Text(func() string { return u.tr("Models") }).Style(nativeSectionTitle)
		ui.Text(func() string { return u.tr("Models (comma or newline separated)") }).Style(nativeSmall, s.FontWeight(s.Semibold))
		models := ui.TextArea(f.models)
		models.Lines(2, 6)
		models.Placeholder(func() string { return u.tr("Models are comma-separated; line breaks are also accepted.") })
		models.Label(func() string { return u.tr("Models (comma or newline separated)") })
		models.Style(s.Width(s.Fill))
		ui.Text(func() string { return u.tr("Models are comma-separated; line breaks are also accepted.") }).Style(nativeMuted)
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Button(func() string {
				if f.loadingModels.Get() {
					return u.tr("Fetching models…")
				}
				return u.tr("Fetch models")
			}).Disabled(func() bool {
				return f.busy.Get() || f.loadingModels.Get()
			}).OnClick(u.fetchProviderModels)
			ui.Show(func() bool { return len(f.fetched.Get()) > 0 }, func() {
				ui.Button(func() string { return u.tr("Use fetched models") }).OnClick(u.addFetchedModels)
			})
		})
		ui.Column().Style(s.Gap(3)).Children(func() {
			ui.Text(func() string { return u.tr("Default model") }).Style(nativeSmall, s.FontWeight(s.Semibold))
			ui.SelectNamed(f.defaultModel, func() []string {
				options := []string{""}
				options = append(options, parseProviderModelList(f.models.Get())...)
				return options
			}, func(value string) string {
				if value == "" {
					return u.tr("Automatic")
				}
				return value
			}).Label(func() string { return u.tr("Default model") })
		})
		configured := ui.NewMemoFunc(func() []string {
			return parseProviderModelList(f.models.Get())
		}, slices.Equal)
		ui.Show(func() bool { return len(configured.Get()) == 0 }, func() {
			ui.Text(func() string {
				return u.tr("Enter at least one model.")
			}).Style(nativeMuted)
		})
		ui.For(configured, func(model string) string { return model }, func(model string) {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(6, 8), s.Radius(8), s.Background(s.Palette.Background)).Children(func() {
				ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(model).Style(nativeSmall, s.SingleLine(true), s.FontWeight(s.Semibold))
					ui.Text(func() string { return u.providerModelSummary(model) }).Style(nativeMuted, s.SingleLine(true))
				})
				ui.Button(func() string { return u.tr("Configure") }).OnClick(func() { u.openProviderModelSettings(model) })
			})
		})
		ui.Text(func() string { return u.tr("Per-model settings") }).Style(nativeSmall, s.FontWeight(s.Semibold))
		ui.Text(func() string {
			return u.tr("Context window (tokens)") + ": " + u.providerContextSummary()
		}).Style(nativeMuted)
	})
}

func (u *nativeUI) providerContextSummary() string {
	f := u.provider
	text := strings.TrimSpace(f.contextWindow.Get())
	if text == "" {
		if f.original != nil && f.original.ContextWindow > 0 {
			return formatNativeCompactCount(f.original.ContextWindow)
		}
		return u.tr("—")
	}
	value, err := strconv.Atoi(text)
	if err != nil || value <= 0 {
		return u.tr("—")
	}
	return formatNativeCompactCount(value)
}

func (u *nativeUI) providerAdvancedFields() {
	f := u.provider
	open := ui.NewSignal(false)
	parts := ui.CollapsibleBase(open)
	parts.Trigger.Label(func() string { return u.tr("Advanced") }).Children(func() {
		ui.Text(func() string { return u.tr("Advanced") })
	})
	parts.Panel(func(panel ui.Element) {
		panel.Children(func() {
			ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
				ui.Text(func() string {
					return u.tr("Advanced fields: headers, extra body, proxy and balance URL.")
				}).Style(nativeMuted)
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text(func() string {
						return u.tr("Extra request headers (one per line, Name: value)")
					}).Style(nativeSmall, s.FontWeight(s.Semibold))
					input := ui.TextArea(f.headers)
					input.Lines(2, 5)
					input.Label(func() string { return u.tr("Extra request headers (one per line, Name: value)") })
					input.Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text(func() string {
						return u.tr("Extra request body (JSON object)")
					}).Style(nativeSmall, s.FontWeight(s.Semibold))
					input := ui.TextArea(f.extraBody)
					input.Lines(2, 6)
					input.Label(func() string { return u.tr("Extra request body (JSON object)") })
					input.Style(s.Width(s.Fill))
				})
				u.providerLabeledInput("Balance URL", f.balanceURL, false, nil, "https://api.example.com/user/balance")
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					toggle := ui.Switch(f.authHeader, "")
					toggle.Label(func() string {
						return u.tr("Send the API key as Authorization: Bearer")
					})
					ui.Text(func() string {
						return u.tr("Send the API key as Authorization: Bearer")
					})
				})
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					toggle := ui.Switch(f.noProxy, "")
					toggle.Label(func() string { return u.tr("Bypass the proxy for this provider") })
					ui.Text(func() string { return u.tr("Bypass the proxy for this provider") })
				})
				u.providerLabeledInput("Context window (tokens)", f.contextWindow, false, nil, "")
				ui.Text(func() string { return u.tr("Leave blank to inherit the provider value") }).Style(nativeMuted)
			})
		})
	})
}

func (u *nativeUI) providerModelSettingsFields() {
	f := u.provider
	ui.Show(func() bool { return strings.TrimSpace(f.modelTarget.Get()) != "" }, func() {
		ui.Column().Style(nativeCard).Children(func() {
			ui.Text(func() string {
				return u.tr("Model settings: %s", f.modelTarget.Get())
			}).Style(nativeSectionTitle)
			ui.Row().Style(s.Gap(10), s.Align(s.End), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text(func() string { return u.tr("Context window (tokens)") }).Style(nativeSmall, s.FontWeight(s.Semibold))
					input := ui.TextInput(f.modelContext)
					input.Label(func() string { return u.tr("Context window (tokens)") })
					input.Placeholder(func() string { return u.tr("Leave blank to inherit the provider value") })
					input.Style(s.Width(220))
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text(func() string { return u.tr("Max output tokens") }).Style(nativeSmall, s.FontWeight(s.Semibold))
					input := ui.TextInput(f.modelMaxOutput)
					input.Label(func() string { return u.tr("Max output tokens") })
					input.Placeholder(func() string { return u.tr("Leave blank to inherit; -1 omits optional output limits") })
					input.Style(s.Width(220))
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text(func() string { return u.tr("Image input") }).Style(nativeSmall, s.FontWeight(s.Semibold))
					ui.SelectNamed(f.modelVision, []string{"auto", "true", "false"}, func(value string) string {
						switch value {
						case "true":
							return u.tr("Yes")
						case "false":
							return u.tr("No")
						default:
							return u.tr("Auto")
						}
					}).Label(func() string { return u.tr("Image input") })
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text(func() string { return u.tr("Thinking depth") }).Style(nativeSmall, s.FontWeight(s.Semibold))
					ui.SelectNamed(f.modelDefaultEffort, func() []string {
						return append([]string{""}, f.modelEfforts.Get()...)
					}, func(value string) string {
						if value == "" {
							return u.tr("Automatic")
						}
						return value
					}).Label(func() string { return u.tr("Thinking depth") })
				})
			})
			ui.Text(func() string { return u.tr("Leave blank to inherit the provider value") }).Style(nativeMuted)
			ui.Show(func() bool { return strings.TrimSpace(f.modelError.Get()) != "" }, func() {
				ui.Text(func() string { return f.modelError.Get() }).Style(nativeSmall, s.TextColor(s.Palette.Danger))
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.PrimaryButton(func() string { return u.tr("Apply") }).OnClick(u.applyProviderModelSettings)
				ui.Button(func() string { return u.tr("Reset") }).OnClick(u.resetProviderModelSettings)
				ui.Button(func() string { return u.tr("Close") }).OnClick(func() { f.modelTarget.Set("") })
			})
		})
	})
}

func (u *nativeUI) providerModelSummary(model string) string {
	overrides := u.provider.overrides.Get()
	var override *ProviderModelOverrideView
	for i := range overrides {
		if overrides[i].Model == model {
			item := overrides[i]
			override = &item
			break
		}
	}
	contextText := u.tr("Inherit")
	if override != nil && override.ContextWindow > 0 {
		contextText = formatNativeCompactCount(override.ContextWindow)
	} else if u.provider.original != nil && u.provider.original.ContextWindow > 0 {
		contextText = formatNativeCompactCount(u.provider.original.ContextWindow)
	}
	visionText := u.tr("Auto")
	if override != nil && override.Vision != nil {
		if *override.Vision {
			visionText = u.tr("Yes")
		} else {
			visionText = u.tr("No")
		}
	}
	thinking := u.tr("Automatic")
	if override != nil && strings.TrimSpace(override.DefaultEffort) != "" {
		thinking = override.DefaultEffort
	}
	return u.tr("Context: %s · Image: %s · Thinking: %s", contextText, visionText, thinking)
}

func (u *nativeUI) providerKindChoices() []string {
	kinds := append([]string(nil), u.settings.Peek().ProviderKinds...)
	if len(kinds) == 0 {
		kinds = []string{"openai", "anthropic", "responses"}
	}
	current := strings.TrimSpace(u.provider.kind.Peek())
	if current != "" && !slices.Contains(kinds, current) {
		kinds = append(kinds, current)
	}
	return kinds
}
