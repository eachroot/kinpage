package nativeui

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/services"
	"windows/internal/store"
)

const (
	intTabTemplates = 0
	intTabDeploy    = 1
	intTabServices  = 2
	intTabX         = 3
	intTabTelegram  = 4
	intTabAggregate = 5
	intTabWeb3      = 6
)

var deployKinds = []string{"cloudflare", "ssh"}

type integrationsModalState struct {
	open     bool
	tab      int
	siteID   string
	siteName string
	err      string
	msg      string

	// Templates.
	templateName   string
	templateValues map[string]string
	templateFields map[string]*mounted[*string]

	// Deployment (persisted summaries loaded per target + isolated modal draft).
	deployKindIdx   int
	deployInfos     map[string]DeploymentSummary
	deployName      string
	deployServer    string
	deployToken     string
	deployAuto      bool
	deployDelete    bool
	deployModalOpen bool

	// External services (Plausible / Filebase / KinPin / Pinnable).
	saved              SiteIntegrations
	templateRevision   int
	plausibleDomain    string
	plausibleToken     string
	plausibleScriptID  string
	plausibleServer    string
	plausibleModalOpen bool
	filebaseBucket     string
	filebaseToken      string
	filebaseModalOpen  bool
	kinpinBeforeEdit   services.KinPinConfigInfo
	kinpinServer       string
	kinpinSlug         string
	kinpinSource       string
	kinpinToken        string
	kinpinLastURL      string
	kinpinConfigured   bool
	kinpinModalOpen    bool
	kinpinStatus       *services.KinPinSite
	kinpinTestMsg      string
	kinpinTestErr      string
	pinnableEndpoint   string
	pinnableModalOpen  bool

	// X sync.
	xAPIKey       string
	xAPISecret    string
	xAccessToken  string
	xAccessSecret string
	xAutoSync     bool
	xModalOpen    bool

	// Telegram.
	tgSavedChatID string
	tgChatID      string
	tgToken       string
	tgConfigured  bool
	tgPaused      bool
	tgModalOpen   bool

	// Aggregation.
	aggSources   string
	aggModalOpen bool

	// Web3.
	web3Donate     bool
	web3Message    string
	web3ETH        string
	web3Juicebox   bool
	web3JuiceboxID string
	web3Farcaster  string
	web3ModalOpen  bool
}

type templatePreviewState struct {
	open     bool
	name     string
	htmlPath string
	htmlDoc  string
	wv       WebViewHost
}

func (a *App) loadIntegrationsState(site store.Site) {
	vals := map[string]string{}
	if a.backend != nil {
		if loaded, err := a.backend.TemplateSettings(site.ID); err == nil && loaded != nil {
			vals = loaded
		}
	}
	deployInfos := map[string]DeploymentSummary{}
	if a.backend != nil {
		for _, kind := range deployKinds {
			if info, err := a.backend.DeploymentSummary(site.ID, kind); err == nil {
				deployInfos[kind] = info
			}
		}
	}
	var saved SiteIntegrations
	var kinpinInfo services.KinPinConfigInfo
	var telegram TelegramSummary
	if a.backend != nil {
		saved = a.backend.SiteIntegrations(site.ID)
		telegram, _ = a.backend.TelegramSummary(site.ID)
		if loaded, err := a.backend.KinPinConfig(site.ID); err == nil {
			kinpinInfo = loaded
		}
	}
	kinpinServer := kinpinInfo.Server
	if kinpinServer == "" {
		kinpinServer = services.DefaultKinPinBaseURL
	}
	kinpinSlug := kinpinInfo.Slug
	if kinpinSlug == "" {
		candidate := strings.ToLower(strings.TrimSpace(site.Slug))
		if services.ValidKinPinSlug(candidate) {
			kinpinSlug = candidate
		}
	}
	a.integrations = integrationsModalState{
		siteID:            site.ID,
		siteName:          a.fallbackTitle(site.Name),
		templateName:      site.TemplateName,
		templateValues:    vals,
		deployInfos:       deployInfos,
		saved:             saved,
		plausibleDomain:   saved.PlausibleDomain,
		plausibleScriptID: saved.PlausibleScriptID,
		plausibleServer:   saved.PlausibleServer,
		filebaseBucket:    saved.FilebaseBucket,
		xAutoSync:         saved.XAutoSync,
		kinpinServer:      kinpinServer,
		kinpinSlug:        kinpinSlug,
		kinpinSource:      kinpinInfo.Source,
		kinpinLastURL:     kinpinInfo.LastURL,
		kinpinConfigured:  kinpinInfo.Configured,
		tgConfigured:      telegram.Configured,
		tgPaused:          telegram.Paused,
		tgChatID:          telegram.ChatID,
		tgSavedChatID:     telegram.ChatID,
	}
}

func (a *App) openIntegrationsModal(site store.Site) {
	a.openSiteSettings(site)
	a.siteSettings.tab = siteSettingsTabTemplates
}

func (a *App) viewIntTemplates() {
	pal := a.pal
	m := &a.integrations
	curName := m.templateName
	if curName == "" {
		curName = a.t("int.tpl.default")
	}
	macInsetCard(pal, func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(2)).Children(func() {
				ui.Text(a.t("int.tpl.current")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.muted))
				ui.Text(curName).Style(style.Font(macPlanetFont), style.FontSize(14), style.FontWeight(600), style.TextColor(pal.ink))
			})
			macSecondaryButton("tpl-import", a.t("int.tpl.importLocal"), pal).OnClick(a.action(func() {
				if site, err := a.backend.SelectTemplate(context.Background(), m.siteID); err != nil {
					m.err = err.Error()
				} else if site.ID != "" {
					m.templateName = site.TemplateName
					m.templateValues, _ = a.backend.TemplateSettings(m.siteID)
					m.templateRevision++
					m.err = ""
					m.msg = a.tf("int.tpl.imported", site.TemplateName)
					a.Reload()
				}
			}))
		})
	})
	macInsetCard(pal, func() {
		ui.Text(a.t("int.tpl.builtinLib")).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(600), style.TextColor(pal.ink))
		for i, b := range a.backend.BuiltinTemplates() {
			tpl := b
			descriptionKey := "int.tpl.description." + tpl.ID
			description := a.t(descriptionKey)
			if description == descriptionKey {
				description = tpl.Description
			}
			if i > 0 {
				hairlineH(pal)
			}
			ui.Row().Key("tpl-row-"+tpl.ID).Style(style.Padding(4, 0, 4, 0), style.Gap(10), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Text(tpl.Name).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.ink))
					ui.Text(description).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.muted))
				})
				ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
					macSecondaryButton("tpl-preview-"+tpl.ID, a.t("common.preview"), pal).OnClick(a.action(func() {
						a.previewBuiltinTemplate(tpl.ID, tpl.Name)
					}))
					macSecondaryButton("tpl-apply-"+tpl.ID, a.t("common.apply"), pal).Label(a.t("common.apply") + " " + tpl.Name).OnClick(a.action(func() {
						if site, err := a.backend.ApplyBuiltinTemplate(m.siteID, tpl.ID); err != nil {
							m.err = err.Error()
						} else {
							m.templateName = site.TemplateName
							m.err = ""
							m.msg = a.tf("int.tpl.applied", tpl.Name)
							m.templateValues, _ = a.backend.TemplateSettings(m.siteID)
							m.templateRevision++
							a.Reload()
						}
					}))
				})
			})
		}
	})
	if len(m.templateValues) > 0 {
		macInsetCard(pal, func() {
			ui.Text(a.t("int.tpl.params")).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(600), style.TextColor(pal.ink))
			keys := make([]string, 0, len(m.templateValues))
			for k := range m.templateValues {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			for _, k := range keys {
				key := k
				// A map value has no stable address for the lifetime of this field.
				val := retain(&m.templateFields, key, func() *string { return new(string) })
				*val = m.templateValues[key]
				label := a.templateSettingDisplayLabel(key)
				macField(label, "", pal, func() {
					a.bindText(val, func() { m.templateValues[key] = *val }).input().Key("tpl-val-" + key).Label(label).Style(style.AlignSelf(style.Stretch))
				})
			}
			ui.Row().Style(style.Justify(style.End), style.AlignSelf(style.Stretch)).Children(func() {
				macPrimaryButtonSmall("tpl-save-vals", a.t("int.tpl.saveParams"), pal).OnClick(a.action(func() {
					raw, _ := json.Marshal(m.templateValues)
					if _, err := a.backend.SaveTemplateSettings(m.siteID, string(raw)); err != nil {
						m.err = err.Error()
					} else {
						m.err = ""
						m.msg = a.t("int.tpl.paramsSaved")
						a.Reload()
					}
				}))
			})
		})
	}
}

func (a *App) templateSettingDisplayLabel(key string) string {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "accentcolor", "accent_color", "primarycolor", "primary_color":
		if a.locale == LocaleEn {
			return "Accent Color"
		}
		if a.locale == LocaleZhTW {
			return "強調色"
		}
		return "强调色"
	case "backgroundcolor", "background_color", "bgcolor":
		if a.locale == LocaleEn {
			return "Background Color"
		}
		if a.locale == LocaleZhTW {
			return "背景色"
		}
		return "背景色"
	case "textcolor", "text_color":
		if a.locale == LocaleEn {
			return "Text Color"
		}
		if a.locale == LocaleZhTW {
			return "文字顏色"
		}
		return "文字颜色"
	case "fontfamily", "font_family":
		if a.locale == LocaleEn {
			return "Font Family"
		}
		if a.locale == LocaleZhTW {
			return "字體"
		}
		return "字体"
	case "footertext", "footer_text", "footer":
		if a.locale == LocaleEn {
			return "Footer Text"
		}
		if a.locale == LocaleZhTW {
			return "頁尾文字"
		}
		return "页脚文字"
	case "perpage", "per_page", "postsperpage", "posts_per_page":
		if a.locale == LocaleEn {
			return "Posts per Page"
		}
		if a.locale == LocaleZhTW {
			return "每頁文章數"
		}
		return "每页文章数"
	}
	return humanizeSettingKey(key)
}

func humanizeSettingKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return key
	}
	var out []rune
	runes := []rune(key)
	for i, r := range runes {
		if r == '_' || r == '-' {
			if len(out) > 0 && out[len(out)-1] != ' ' {
				out = append(out, ' ')
			}
			continue
		}
		if i > 0 && r >= 'A' && r <= 'Z' && runes[i-1] >= 'a' && runes[i-1] <= 'z' {
			out = append(out, ' ')
		}
		if len(out) == 0 || out[len(out)-1] == ' ' {
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
		}
		out = append(out, r)
	}
	return string(out)
}

func (a *App) previewBuiltinTemplate(id, name string) {
	m := &a.integrations
	htmlDoc, err := a.backend.BuiltinTemplatePreview(id)
	if err != nil {
		m.err = a.tf("int.tpl.previewGenErr", err.Error())
		return
	}
	dir := filepath.Join(os.TempDir(), "planet-template-preview")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		m.err = err.Error()
		return
	}
	target := filepath.Join(dir, id+".html")
	if err := os.WriteFile(target, []byte(htmlDoc), 0o600); err != nil {
		m.err = err.Error()
		return
	}

	// Prefer in-app sandboxed WebView preview when host window supports it.
	if a.newWebView != nil {
		wv := a.templatePreview.wv
		if wv == nil {
			created, wvErr := a.newWebView()
			if wvErr == nil && created != nil {
				wv = created
			}
		}
		if wv != nil {
			wv.LoadHTML(htmlDoc, "")
			a.templatePreview = templatePreviewState{
				open:     true,
				name:     name,
				htmlPath: target,
				htmlDoc:  htmlDoc,
				wv:       wv,
			}
			m.err = ""
			m.msg = ""
			return
		}
	}

	// Fallback to external browser in headless/unsupported environments.
	opener := a.openExternal
	if opener == nil {
		opener = openBrowserFile
	}
	if err := opener(target); err != nil {
		m.err = a.tf("int.tpl.previewBrowserErr", err.Error())
		return
	}
	m.err = ""
	m.msg = a.tf("int.tpl.previewBrowserOpened", name)
}

func (a *App) viewTemplatePreviewSheet() {
	pal := a.pal
	tp := &a.templatePreview
	if !tp.open {
		if tp.wv != nil {
			a.destroyTemplatePreviewWV()
		}
		return
	}
	a.macPreferencesWindow(&tp.open, 1020, 720, pal, nil, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pal.canvas)).Children(func() {
			ui.Row().Style(style.Height(48), style.Padding(0, 14, 0, 20), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Background(pal.prefsSidebar), style.NoShrink(true), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Text(a.fallbackTitle(tp.name)).Style(style.Font(macPlanetFont), style.FontSize(14), style.FontWeight(600), style.TextColor(pal.prefsInk))
					ui.Box().Style(style.Padding(2, 7, 2, 7), style.Radius(5), style.Background(pal.accent.Alpha(0.12))).Children(func() {
						ui.Text(a.t("int.tpl.previewBadge")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(500), style.TextColor(pal.accent))
					})
				})
				ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					if tp.htmlPath != "" {
						toolbarIconBtn("tpl-preview-ext", lucide.ExternalLink(), a.t("menu.openInBrowser")).OnClick(a.action(func() {
							opener := a.openExternal
							if opener == nil {
								opener = openBrowserFile
							}
							if err := opener(tp.htmlPath); err != nil {
								a.setError(a.tf("status.openBrowserErr", err.Error()))
							}
						}))
					}
					toolbarIconBtn("tpl-preview-close", lucide.X(), a.t("int.tpl.previewClose")).OnClick(a.action(func() {
						tp.open = false
					}))
				})
			})
			prefsHairlineH(pal)
			ui.Box().Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch), style.Background(pal.canvas)).Children(func() {
				if tp.wv != nil && tp.wv.Native() != nil {
					ui.WebView(tp.wv.Native()).Style(style.Width(style.Fill), style.Height(style.Fill))
				} else {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(a.t("int.tpl.previewLoading")).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.muted))
					})
				}
			})
		})
	})
	if !tp.open && tp.wv != nil {
		a.destroyTemplatePreviewWV()
	}
}

var deployLabels = []string{"Cloudflare Pages", "SSH (rsync)"}

func (a *App) openDeployModal(kind string) {
	m := &a.integrations
	info := m.deployInfos[kind]
	m.deployName = info.Name
	m.deployServer = info.Server
	m.deployToken = ""
	m.deployAuto = info.AutoDeploy
	m.deployDelete = info.DeleteRemote
	m.err = ""
	m.deployModalOpen = true
}

func (a *App) refreshDeploySummary(kind string) {
	m := &a.integrations
	if a.backend == nil {
		return
	}
	if m.deployInfos == nil {
		m.deployInfos = map[string]DeploymentSummary{}
	}
	if info, err := a.backend.DeploymentSummary(m.siteID, kind); err == nil {
		m.deployInfos[kind] = info
	}
}

func (a *App) viewIntDeploy() {
	pal := a.pal
	m := &a.integrations
	if m.deployKindIdx < 0 || m.deployKindIdx >= len(deployKinds) {
		m.deployKindIdx = 0
	}
	a.macSegmented("dep-kind", &m.deployKindIdx, deployLabels, pal)
	kind := deployKinds[m.deployKindIdx]
	label := deployLabels[m.deployKindIdx]
	info := m.deployInfos[kind]
	if !info.Configured {
		actionLabel := a.tf("int.deploy.configureBtn", label)
		settingsEmptyState("dep-empty-add-"+kind, lucide.Upload(), a.tf("int.deploy.emptyDesc", label), actionLabel, pal).OnClick(a.action(func() {
			a.openDeployModal(kind)
		}))
		return
	}
	macHighlightCard(pal, a.siteSettings.highlightID == "site-deploy", func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(4), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.Wrap(true)).Children(func() {
					dotColor := pal.green
					if info.Pending {
						dotColor = pal.amber
					}
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(dotColor), style.NoShrink(true))
					title := label
					if strings.TrimSpace(info.Name) != "" {
						title += " · " + strings.TrimSpace(info.Name)
					}
					ui.Text(title).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
					if info.AutoDeploy {
						ui.Box().Style(style.Padding(1, 6, 1, 6), style.Radius(4), style.Background(pal.hover)).Children(func() {
							ui.Text(a.t("int.deploy.autoTag")).Style(style.Font(macPlanetFont), style.FontSize(10.5), style.TextColor(pal.prefsSecondary), style.NoWrap(true))
						})
					}
					if info.Pending {
						ui.Box().Style(style.Padding(1, 6, 1, 6), style.Radius(4), style.Background(pal.hover)).Children(func() {
							ui.Text(a.t("int.deploy.pendingTag")).Style(style.Font(macPlanetFont), style.FontSize(10.5), style.TextColor(pal.amber), style.NoWrap(true))
						})
					}
				})
				if strings.TrimSpace(info.Server) != "" {
					ui.Text(info.Server).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted), style.MaxLines(1), style.Ellipsis("…"))
				}
				if strings.TrimSpace(info.LastURL) != "" {
					ui.Text(a.tf("int.deploy.lastURL", info.LastURL)).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsSecondary), style.MaxLines(1), style.Ellipsis("…"))
				}
				ui.Text(a.t("int.deploy.runScopeNote")).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.prefsMuted))
			})
			ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
				macSecondaryButton("dep-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
					a.openDeployModal(kind)
				}))
				macPrimaryButtonSmall("dep-run", a.t("int.deploy.run"), pal).OnClick(a.action(func() {
					if msg, err := a.backend.DeploySite(m.siteID, kind); err != nil {
						m.err = err.Error()
					} else {
						a.refreshDeploySummary(kind)
						m.err = ""
						m.msg = a.tf("int.deploy.runDone", msg)
					}
				}))
				macSecondaryButton("dep-disable", a.t("int.deploy.disable"), pal).OnClick(a.action(func() {
					if err := a.backend.DisableDeployment(m.siteID, kind); err != nil {
						m.err = err.Error()
					} else {
						delete(m.deployInfos, kind)
						m.err = ""
						m.msg = a.tf("int.deploy.disabled", label)
					}
				}))
			})
		})
	})
}

func (a *App) viewIntServices() {
	pal := a.pal
	m := &a.integrations

	// 1. Plausible Analytics
	if m.saved.ReadErrors["plausible"] {
		a.integrationReadError("Plausible")
		a.disableServiceButton("plausible", "Plausible")
	} else if !m.saved.Plausible {
		settingsEmptyState("srv-pl-empty-add", lucide.Activity(), a.t("int.srv.plausibleEmpty"), a.t("common.add"), pal).Label(a.t("int.srv.plausibleModal")).OnClick(a.action(func() {
			m.err = ""
			m.plausibleModalOpen = true
		}))
	} else {
		macInsetCard(pal, func() {
			ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(pal.green), style.NoShrink(true))
						ui.Text(a.t("int.srv.plausibleTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
					})
					if m.saved.PlausibleDomain != "" {
						ui.Text(m.saved.PlausibleDomain).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
					}
				})
				macSecondaryButton("srv-pl-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
					m.err = ""
					m.plausibleModalOpen = true
				}))
				a.disableServiceButton("plausible", "Plausible")
			})
		})
	}

	// 2. Filebase Pinning
	if m.saved.ReadErrors["filebase"] {
		a.integrationReadError("Filebase")
		a.disableServiceButton("filebase", "Filebase")
	} else if !m.saved.Filebase {
		settingsEmptyState("srv-fb-empty-add", lucide.HardDrive(), a.t("int.srv.filebaseEmpty"), a.t("common.add"), pal).Label(a.t("int.srv.filebaseModal")).OnClick(a.action(func() {
			m.err = ""
			m.filebaseModalOpen = true
		}))
	} else {
		macInsetCard(pal, func() {
			ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(pal.green), style.NoShrink(true))
						ui.Text("Filebase").Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
					})
					if m.saved.FilebaseBucket != "" {
						ui.Text(m.saved.FilebaseBucket).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
					}
				})
				ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
					macSecondaryButton("srv-fb-pin", a.t("int.srv.reqFilebasePin"), pal).OnClick(a.action(func() {
						if err := a.backend.RequestFilebasePin(m.siteID); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							m.msg = a.t("int.srv.reqFilebaseDone")
						}
					}))
					a.disableServiceButton("filebase", "Filebase")
					macSecondaryButton("srv-fb-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
						m.err = ""
						m.filebaseModalOpen = true
					}))
				})
			})
		})
	}

	// 3. KinPin Hosting (same level as Filebase)
	a.viewKinPinServiceCard(pal, m)

	// 4. Pinnable Pinning
	if m.saved.ReadErrors["pinnable"] {
		a.integrationReadError("Pinnable")
		a.disableServiceButton("pinnable", "Pinnable")
	} else if !m.saved.Pinnable {
		settingsEmptyState("srv-pin-empty-add", lucide.Pin(), a.t("int.srv.pinnableEmpty"), a.t("common.add"), pal).Label(a.t("int.srv.pinnableModal")).OnClick(a.action(func() {
			m.err = ""
			m.pinnableModalOpen = true
		}))
	} else {
		macInsetCard(pal, func() {
			ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(pal.green), style.NoShrink(true))
						ui.Text("Pinnable").Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
					})
				})
				ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
					macSecondaryButton("srv-pin-req", a.t("int.srv.reqPinnablePin"), pal).OnClick(a.action(func() {
						if err := a.backend.RequestPinnablePin(m.siteID); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							m.msg = a.t("int.srv.reqPinnableDone")
						}
					}))
					a.disableServiceButton("pinnable", "Pinnable")
					macSecondaryButton("srv-pin-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
						m.err = ""
						m.pinnableModalOpen = true
					}))
				})
			})
		})
	}
}

func (a *App) viewIntX() {
	pal := a.pal
	m := &a.integrations
	if m.saved.ReadErrors["x"] {
		a.integrationReadError("X")
		a.disableXButton()
		return
	}
	if !m.saved.X {
		settingsEmptyState("x-empty-add", lucide.Share2(), a.t("int.x.emptyDesc"), a.t("common.add"), pal).OnClick(a.action(func() {
			m.err = ""
			m.xModalOpen = true
		}))
		return
	}
	macInsetCard(pal, func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(3), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(pal.green), style.NoShrink(true))
					ui.Text(a.t("int.x.configuredSummary")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
				})
				mode := a.t("int.x.autoSyncOff")
				if m.saved.XAutoSync {
					mode = a.t("int.x.autoSyncOn")
				}
				ui.Text(mode).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
			})
			ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
				macSecondaryButton("x-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
					m.err = ""
					m.xModalOpen = true
				}))
				a.disableXButton()
			})
		})
	})
}

func (a *App) disableXButton() {
	m := &a.integrations
	macSecondaryButton("x-disable", a.t("int.x.disable"), a.pal).OnClick(a.action(func() {
		if err := a.backend.DisableXSync(m.siteID); err != nil {
			m.err = err.Error()
			return
		}
		delete(m.saved.ReadErrors, "x")
		m.saved.X = false
		m.xAutoSync, m.saved.XAutoSync = false, false
		m.err = ""
		m.msg = a.t("int.x.disabled")
	}))
}

func (a *App) viewIntTelegram() {
	pal := a.pal
	m := &a.integrations
	if !m.tgConfigured {
		settingsEmptyState("tg-empty-add", lucide.Send(), a.t("int.tg.emptyDesc"), a.t("common.add"), pal).OnClick(a.action(func() {
			m.err = ""
			m.tgModalOpen = true
		}))
		return
	}
	macInsetCard(pal, func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(3), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					dot := pal.green
					if m.tgPaused {
						dot = pal.muted
					}
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(dot), style.NoShrink(true))
					ui.Text("Telegram").Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
				})
				if strings.TrimSpace(m.tgSavedChatID) != "" {
					ui.Text(m.tgSavedChatID).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
				}
			})
			ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
				macSecondaryButton("tg-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
					m.err = ""
					m.tgModalOpen = true
				}))
				if !m.tgPaused {
					macSecondaryButton("tg-retry", a.t("int.tg.retry"), pal).OnClick(a.action(func() {
						if n, err := a.backend.RetryTelegram(m.siteID); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							m.msg = a.tf("int.tg.retryDone", n)
						}
					}))
				}
				label := a.t("int.tg.pause")
				if m.tgPaused {
					label = a.t("int.tg.resume")
				}
				macSecondaryButton("tg-toggle", label, pal).OnClick(a.action(func() {
					if err := a.backend.SetTelegramPaused(m.siteID, !m.tgPaused); err != nil {
						m.err = err.Error()
					} else {
						m.tgPaused, m.err, m.msg = !m.tgPaused, "", ""
					}
				}))
				macSecondaryButton("tg-disable", a.t("int.tg.disable"), pal).OnClick(a.action(func() {
					if err := a.backend.DisableTelegram(m.siteID); err != nil {
						m.err = err.Error()
					} else {
						m.tgConfigured = false
						m.tgPaused, m.tgChatID, m.tgToken, m.tgSavedChatID = false, "", "", ""
						m.err = ""
						m.msg = a.t("int.tg.disabled")
					}
				}))
			})
		})
	})
}

func (a *App) viewIntAggregate() {
	pal := a.pal
	m := &a.integrations
	site := a.findSiteByID(m.siteID)
	if site == nil {
		return
	}
	// The summary and sync action use the saved site. Only the sheet edits a copy.
	lines := site.Aggregation
	edit := a.action(func() {
		m.aggSources = strings.Join(lines, "\n")
		m.err, m.msg = "", ""
		m.aggModalOpen = true
	})
	if len(lines) == 0 {
		settingsEmptyState("agg-empty-add", lucide.Rss(), a.t("int.agg.emptyDesc"), a.t("common.add"), pal).OnClick(edit)
		return
	}
	macInsetCard(pal, func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Text(a.tf("int.agg.sourceCount", len(lines))).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
			ui.Row().Style(style.Gap(6), style.NoShrink(true)).Children(func() {
				macSecondaryButton("agg-edit", a.t("common.edit"), pal).OnClick(edit)
				macPrimaryButtonSmall("agg-sync", a.t("int.agg.sync"), pal).OnClick(a.action(func() {
					if n, err := a.backend.SyncSiteAggregation(m.siteID); err != nil {
						m.err = err.Error()
					} else {
						m.err = ""
						m.msg = a.tf("int.agg.syncDone", n)
						a.Reload()
					}
				}))
			})
		})
		prefsHairlineH(pal)
		for _, src := range lines {
			ui.Text(src).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsSecondary), style.MaxLines(1), style.Ellipsis("…"))
		}
	})
}

func (a *App) viewIntWeb3() {
	pal := a.pal
	m := &a.integrations
	site := a.findSiteByID(m.siteID)
	if site == nil {
		return
	}
	edit := a.action(func() {
		m.web3Donate = site.AcceptsDonation
		m.web3Message = site.AcceptsDonationMessage
		m.web3ETH = site.AcceptsDonationETHAddress
		m.web3Juicebox = site.JuiceboxEnabled
		m.web3JuiceboxID = strconv.Itoa(site.JuiceboxProjectID)
		m.web3Farcaster = site.FarcasterManifestJSON
		m.err, m.msg = "", ""
		m.web3ModalOpen = true
	})
	configured := site.AcceptsDonation || site.JuiceboxEnabled || strings.TrimSpace(site.FarcasterManifestJSON) != ""
	if !configured {
		settingsEmptyState("w3-empty-add", lucide.Wallet(), a.t("int.web3.emptyDesc"), a.t("common.configure"), pal).OnClick(edit)
		return
	}
	macInsetCard(pal, func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(4), style.Grow(1), style.MinWidth(0)).Children(func() {
				if site.AcceptsDonation {
					line := a.t("int.web3.donateEnabled")
					if addr := strings.TrimSpace(site.AcceptsDonationETHAddress); addr != "" {
						line += " · " + addr
					}
					ui.Text(line).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.prefsInk))
				}
				if site.JuiceboxEnabled {
					ui.Text(a.tf("int.web3.jbEnabled", strconv.Itoa(site.JuiceboxProjectID))).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsSecondary))
				}
				if strings.TrimSpace(site.FarcasterManifestJSON) != "" {
					ui.Text(a.t("int.web3.farcasterEnabled")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsSecondary))
				}
			})
			macSecondaryButton("w3-edit", a.t("common.edit"), pal).OnClick(edit)
		})
	})
}

func (a *App) viewIntegrationsSecondarySheets() {
	pal := a.pal
	m := &a.integrations
	a.viewDeployConfigSheet(pal, m)
	a.viewPlausibleConfigSheet(pal, m)
	a.viewFilebaseConfigSheet(pal, m)
	a.viewKinPinConfigSheet(pal, m)
	a.viewPinnableConfigSheet(pal, m)
	a.viewXSyncConfigSheet(pal, m)
	a.viewTelegramConfigSheet(pal, m)
	a.viewAggregationConfigSheet(pal, m)
	a.viewWeb3ConfigSheet(pal, m)
}
