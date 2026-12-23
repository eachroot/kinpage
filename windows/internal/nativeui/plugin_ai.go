package nativeui

import (
	"encoding/json"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"windows/internal/lucide"
	"windows/internal/services"
)

const aiAssistantPluginID = "kinpage.ai-assistant"

func (a *App) registerAIAssistantPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: aiAssistantPluginID, title: "nav.aiAssistant", description: "plugins.aiDesc",
		icon: lucide.Sparkles, rail: pluginRailTools,
		open:      func() { a.openToolsModal(toolsTabAI) },
		stop:      a.stopAIAssistant,
		configure: a.openAIConfigSheet,
		dialogs:   a.viewToolsAIConfigSheet,
		modalOpen: func() bool {
			return a.toolsModal.open && a.toolsModal.tab == toolsTabAI
		},
		settings: &nativePluginSettings{
			tab: toolsTabAI, targetID: "global-ai-service",
			keywords: []string{"ai", "llm", "model", "openai", "ollama", "token", "模型", "助手", "智能", "服务地址", "服務位址"},
			view:     a.viewToolsAI, refresh: a.refreshAISettings,
		},
	})
}

func (a *App) stopAIAssistant() {
	a.toolsModal.aiModalOpen = false
	a.toolsModal.aiToken = ""
}

func (a *App) refreshAISettings() {
	if cfg, err := a.backend.AIConfig(); err == nil {
		m := &a.toolsModal
		m.aiSavedBaseURL = cfg.BaseURL
		m.aiSavedModel = cfg.Model
		m.aiBaseURL = cfg.BaseURL
		m.aiModel = cfg.Model
	}
}

func (a *App) openAIConfigSheet() {
	if !a.pluginEnabledByID(aiAssistantPluginID) || a.backend == nil {
		return
	}
	m := &a.toolsModal
	m.aiBaseURL = m.aiSavedBaseURL
	m.aiModel = m.aiSavedModel
	m.aiToken = ""
	m.err = ""
	m.aiModalOpen = true
}

func (a *App) probeAIService(baseURL string) {
	if !a.pluginEnabledByID(aiAssistantPluginID) || a.backend == nil {
		return
	}
	m := &a.toolsModal
	if res, err := a.backend.ProbeAI(strings.TrimSpace(baseURL)); err != nil {
		m.aiProbeErr = err.Error()
		m.aiProbeMsg = ""
		m.err = err.Error()
	} else {
		m.aiProbe = res
		m.aiProbeErr = ""
		m.err = ""
		if len(res.Models) == 0 {
			m.aiProbeMsg = a.t("tools.ai.probeZero")
		} else {
			m.aiProbeMsg = a.tf("tools.ai.probeDone", len(res.Models))
		}
		m.msg = m.aiProbeMsg
		if m.aiModel == "" && len(res.Models) > 0 {
			m.aiModel = res.Models[0]
		}
	}
}

func (a *App) viewToolsAI() {
	pal := a.pal
	m := &a.toolsModal
	configured := strings.TrimSpace(m.aiSavedBaseURL) != "" || strings.TrimSpace(m.aiSavedModel) != ""
	if !configured {
		settingsEmptyState("ai-empty-add", lucide.Sparkles(), a.t("settings.ai.emptyDesc"), a.t("tools.ai.configureBtn"), pal).OnClick(a.action(func() {
			a.openAIConfigSheet()
		}))
		return
	}

	// Configured AI summary card (saved config separated from live connection test).
	macHighlightCard(pal, m.highlightID == "global-ai-service", func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(pal.green), s.NoShrink(true))
					title := m.aiSavedModel
					if title == "" {
						title = a.t("nav.aiAssistant")
					}
					ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(13.5), s.FontWeight(600), s.TextColor(pal.prefsInk))
					ui.Box().Style(s.Padding(1, 6, 1, 6), s.Radius(4), s.Background(pal.hover)).Children(func() {
						ui.Text(a.t("tools.ai.savedTag")).Style(s.Font(macPlanetFont), s.FontSize(10.5), s.TextColor(pal.prefsSecondary), s.NoWrap(true))
					})
				})
				if m.aiSavedBaseURL != "" {
					ui.Text(m.aiSavedBaseURL).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.MaxLines(1), s.Ellipsis("…"))
				}
				if m.aiProbeErr != "" {
					ui.Text(m.aiProbeErr).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.danger))
				} else if m.aiProbeMsg != "" {
					ui.Text(m.aiProbeMsg).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsSecondary))
				}
			})
			ui.Row().Style(s.Gap(6), s.NoShrink(true)).Children(func() {
				macSecondaryButton("ai-test-conn", a.t("tools.ai.testBtn"), pal).OnClick(a.action(func() {
					a.probeAIService(m.aiSavedBaseURL)
				}))
				if len(m.aiHistory) > 0 {
					macSecondaryButton("ai-clear", a.t("tools.ai.clearChat"), pal).OnClick(a.action(func() {
						m.aiHistory = nil
					}))
				}
				macSecondaryButton("ai-edit-btn", a.t("common.edit"), pal).OnClick(a.action(func() {
					a.openAIConfigSheet()
				}))
			})
		})
	})

	// Conversation card clearly separated from configuration above.
	macInsetCard(pal, func() {
		ui.Text(a.t("tools.ai.chatTitle")).Style(s.Font(macPlanetFont), s.FontSize(12.5), s.FontWeight(600), s.TextColor(pal.prefsInk))
		for i, msg := range m.aiHistory {
			roleLabel := a.t("tools.ai.roleUser")
			bg := pal.prefsCanvas
			if msg.Role == "assistant" {
				roleLabel = a.t("nav.aiAssistant")
				bg = pal.prefsCard
			}
			ui.Column().Key(fmt.Sprintf("ai-msg-%d", i)).Style(s.Padding(12), s.Gap(4), s.Background(bg), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Radius(8), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Text(roleLabel).Style(s.Font(macPlanetFont), s.FontWeight(600), s.FontSize(11), s.TextColor(pal.prefsMuted))
				if msg.Role == "assistant" {
					markdown.View(msg.Content, &a.markdownOpts)
				} else {
					ui.Text(msg.Content).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.prefsInk))
				}
			})
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.AlignSelf(s.Stretch)).Children(func() {
			a.bindText(&m.aiPrompt).input().Placeholder(a.t("tools.ai.promptPlaceholder")).OnSubmit(a.action(func() {
				a.sendAIPrompt()
			})).Key("ai-prompt").Style(s.Grow(1))
			macSecondaryButton("ai-send", a.t("tools.ai.sendBtn"), pal).OnClick(a.action(func() {
				a.sendAIPrompt()
			}))
		})
	})
}

func (a *App) viewToolsAIConfigSheet() {
	if !a.toolsModal.open {
		return
	}
	pal := a.pal
	m := &a.toolsModal
	a.macSheet(&m.aiModalOpen, macSheetProps{
		Form:         []string{},
		Title:        a.t("settings.ai.modalTitle"),
		Width:        500,
		PrimaryText:  a.t("tools.ai.saveBtn"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		model := a.bindText(&m.aiModel)
		macInsetCard(pal, func() {
			ui.Row().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField("Base URL", "", pal, func() {
						a.bindText(&m.aiBaseURL).input().Placeholder("http://127.0.0.1:11434/v1").Key("ai-url").Style(s.AlignSelf(s.Stretch))
					})
				})
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("tools.ai.modelField"), "", pal, func() {
						model.input().Placeholder("llama3 / qwen2.5").Key("ai-model").Style(s.AlignSelf(s.Stretch))
					})
				})
			})
			macField("API Key", "", pal, func() {
				a.bindText(&m.aiToken).input().Password(true).Placeholder(a.t("tools.ai.apiKeyPlaceholder")).Key("ai-tok").Style(s.AlignSelf(s.Stretch))
			})
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				macSecondaryButton("ai-probe", a.t("tools.ai.probeBtn"), pal).OnClick(a.action(func() {
					a.probeAIService(m.aiBaseURL)
					model.Set(m.aiModel)
				}))
			})
			a.dialogs.live(func() {
				if len(m.aiProbe.Models) == 0 {
					return
				}
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for i, mdl := range m.aiProbe.Models {
						if i >= 6 {
							break
						}
						name := mdl
						macSecondaryButton("ai-mdl-"+name, name, pal).OnClick(a.action(func() {
							model.Set(name)
						}))
					}
				})
			})
		})
		a.dialogs.live(func() {
			if m.err != "" {
				ui.Text(m.err).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.danger))
			} else if m.aiProbeMsg != "" {
				ui.Text(m.aiProbeMsg).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.prefsSecondary))
			}
		})
	}, func() {
		cfg, err := a.backend.ConfigureAI(strings.TrimSpace(m.aiBaseURL), strings.TrimSpace(m.aiModel), strings.TrimSpace(m.aiToken))
		if err != nil {
			m.err = err.Error()
			return
		}
		m.aiSavedBaseURL = cfg.BaseURL
		m.aiSavedModel = cfg.Model
		m.aiBaseURL = cfg.BaseURL
		m.aiModel = cfg.Model
		m.aiToken = ""
		m.aiProbeErr = ""
		m.err = ""
		m.msg = a.t("tools.ai.savedMsg")
		m.aiModalOpen = false
	})
}

func (a *App) sendAIPrompt() {
	if !a.pluginEnabledByID(aiAssistantPluginID) || a.backend == nil {
		return
	}
	m := &a.toolsModal
	prompt := strings.TrimSpace(m.aiPrompt)
	if prompt == "" {
		return
	}
	ctxTitle, ctxBody := "", ""
	if a.editing {
		ctxTitle, ctxBody = a.editorTitle, a.editorBuffer.String()
	} else if art := a.currentArticle(); art != nil {
		ctxTitle, ctxBody = art.Title, art.Content
	}
	histJSON, _ := json.Marshal(m.aiHistory)
	reply, err := a.backend.AskAI(prompt, ctxTitle, ctxBody, string(histJSON))
	if err != nil {
		m.err = err.Error()
		return
	}
	m.err = ""
	m.aiPrompt = ""
	m.aiHistory = append(m.aiHistory,
		services.AIChatMessage{Role: "user", Content: prompt},
		services.AIChatMessage{Role: "assistant", Content: reply},
	)
}
