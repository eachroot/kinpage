package nativeui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
)

type settingsSearchItem struct {
	tab        int
	targetID   string
	groupKey   string
	tabKey     string
	titleKey   string
	summaryKey string
	keywords   []string
}

func (a *App) globalSettingsSearchItems() []settingsSearchItem {
	items := []settingsSearchItem{
		{
			tab: toolsTabGeneral, targetID: "global-language",
			groupKey: "settings.groupGeneral", tabKey: "settings.tabGeneral",
			titleKey: "settings.languageTitle", summaryKey: "settings.languageDesc",
			keywords: []string{"language", "locale", "lang", "语言", "中文", "英文", "english"},
		},
		{
			tab: toolsTabGeneral, targetID: "global-app-icon",
			groupKey: "settings.groupGeneral", tabKey: "settings.tabGeneral",
			titleKey: "settings.appIconTitle", summaryKey: "settings.desktopShortcut",
			keywords: []string{"desktop icon", "shortcut", "图标", "圖示", "快捷方式", "捷徑"},
		},
		{
			tab: toolsTabGeneral, targetID: "global-gateway",
			groupKey: "settings.groupGeneral", tabKey: "settings.tabGeneral",
			titleKey: "settings.gatewayTitle", summaryKey: "settings.gatewayDesc",
			keywords: []string{"gateway", "ipfs", "ipns", "eth.sucks", "eth.limo", "ethna.me", "aleph", "网关", "閘道", "公共网关", "地址"},
		},
		{
			tab: toolsTabGeneral, targetID: "global-sleep",
			groupKey: "settings.groupGeneral", tabKey: "settings.tabGeneral",
			titleKey: "menu.preventSleep", summaryKey: "settings.search.sleepSummary",
			keywords: []string{"sleep", "awake", "idle", "休眠", "防休眠", "唤醒", "系统"},
		},
		{
			tab: toolsTabGeneral, targetID: "global-update",
			groupKey: "settings.groupGeneral", tabKey: "settings.tabGeneral",
			titleKey: "update.title", summaryKey: "update.check",
			keywords: []string{"update", "version", "upgrade", "更新", "升级", "升級", "版本"},
		},
		{
			tab: toolsTabDataRepo, targetID: "global-data-repo",
			groupKey: "settings.groupData", tabKey: "settings.tabDataRepo",
			titleKey: "settings.dataDirTitle", summaryKey: "settings.dataDirDesc",
			keywords: []string{"data", "repo", "directory", "path", "migrate", "refresh", "数据仓库", "目录", "路径", "迁移", "刷新"},
		},
		{
			tab: toolsTabFolders, targetID: "global-folders",
			groupKey: "settings.groupData", tabKey: "menu.publishedFolders",
			titleKey: "menu.publishedFolders", summaryKey: "settings.folders.emptyDesc",
			keywords: []string{"folder", "publish", "ipfs", "文件夹", "发布文件夹", "本地目录"},
		},
		{
			tab: toolsTabOffline, targetID: "global-offline",
			groupKey: "settings.groupData", tabKey: "menu.offlineStorage",
			titleKey: "menu.offlineStorage", summaryKey: "settings.search.offlineSummary",
			keywords: []string{"offline", "cache", "media", "storage", "离线", "缓存", "媒体", "存储"},
		},
		{
			tab: toolsTabTrash, targetID: "global-trash",
			groupKey: "settings.groupData", tabKey: "menu.trash",
			titleKey: "menu.trash", summaryKey: "settings.search.trashSummary",
			keywords: []string{"trash", "removed", "restore", "delete", "回收站", "已删除", "恢复"},
		},
		{
			tab: toolsTabKeys, targetID: "global-keys",
			groupKey: "settings.groupTools", tabKey: "menu.keyManager",
			titleKey: "menu.keyManager", summaryKey: "tools.keys.empty",
			keywords: []string{"key", "ipns", "import", "export", "密钥", "导入", "导出"},
		},
		{
			tab: toolsTabLogs, targetID: "global-logs",
			groupKey: "settings.groupTools", tabKey: "menu.appLogs",
			titleKey: "menu.appLogs", summaryKey: "settings.search.logsSummary",
			keywords: []string{"log", "logs", "debug", "error", "日志", "诊断", "报错"},
		},
		{
			tab: toolsTabPlugins, targetID: "global-plugins",
			groupKey: "settings.groupExtensions", tabKey: "plugins.tab",
			titleKey: "plugins.builtIn", summaryKey: "plugins.ideaDesc",
			keywords: []string{"plugin", "extension", "idea inbox", "插件", "外掛", "擴充", "灵感收集箱", "靈感收集箱", "启用", "停用", "啟用"},
		},
	}
	for _, plugin := range a.plugins {
		item := settingsSearchItem{
			tab: toolsTabPlugins, targetID: "plugin-row-" + plugin.id,
			groupKey: "settings.groupExtensions", tabKey: "plugins.tab",
			titleKey: plugin.title, summaryKey: plugin.description,
		}
		if plugin.settings != nil {
			item.keywords = plugin.settings.keywords
			if a.pluginEnabled(plugin) {
				item.tab, item.targetID, item.tabKey = plugin.settings.tab, plugin.settings.targetID, plugin.title
			}
		}
		items = append(items, item)
	}
	return items
}

func siteSettingsSearchItems() []settingsSearchItem {
	return []settingsSearchItem{
		{
			tab: siteSettingsTabBasic, targetID: "site-avatar",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navBasic",
			titleKey: "siteSettings.avatarTitle", summaryKey: "siteSettings.avatarPublishNote",
			keywords: []string{"avatar", "icon", "photo", "头像", "图标"},
		},
		{
			tab: siteSettingsTabBasic, targetID: "site-basic",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navBasic",
			titleKey: "siteSettings.navBasic", summaryKey: "siteSettings.search.basicSummary",
			keywords: []string{"name", "about", "author", "slug", "seo", "index", "名称", "简介", "作者", "别名", "收录", "基本资料"},
		},
		{
			tab: siteSettingsTabBasic, targetID: "site-danger",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navBasic",
			titleKey: "siteSettings.moveToTrash", summaryKey: "siteSettings.dangerDesc",
			keywords: []string{"trash", "delete", "remove", "danger", "回收站", "删除", "移除"},
		},
		{
			tab: siteSettingsTabProfile, targetID: "site-social",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navSocial",
			titleKey: "siteSettings.titleSocial", summaryKey: "siteSettings.search.socialSummary",
			keywords: []string{"domain", "twitter", "github", "telegram", "mastodon", "discord", "域名", "社交"},
		},
		{
			tab: siteSettingsTabTemplates, targetID: "site-templates",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navTemplates",
			titleKey: "siteSettings.navTemplates", summaryKey: "siteSettings.search.templatesSummary",
			keywords: []string{"template", "theme", "preview", "模板", "主题", "预览"},
		},
		{
			tab: siteSettingsTabCustomCode, targetID: "site-custom-code",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navCustomCode",
			titleKey: "siteSettings.navCustomCode", summaryKey: "siteSettings.search.customCodeSummary",
			keywords: []string{"code", "html", "head", "body", "script", "css", "自定义代码", "脚本"},
		},
		{
			tab: siteSettingsTabPodcast, targetID: "site-podcast",
			groupKey: "siteSettings.groupSite", tabKey: "siteSettings.navPodcast",
			titleKey: "siteSettings.navPodcast", summaryKey: "siteSettings.search.podcastSummary",
			keywords: []string{"podcast", "audio", "rss", "explicit", "播客", "音频"},
		},
		{
			tab: siteSettingsTabPublish, targetID: "site-publish-address",
			groupKey: "siteSettings.groupPublish", tabKey: "siteSettings.navPublishBehavior",
			titleKey: "siteSettings.addressTitle", summaryKey: "siteSettings.addressDesc",
			keywords: []string{"url", "address", "link", "ipns", "cid", "gateway", "eth.sucks", "ens", "eth", ".eth", "地址", "链接", "連結", "网址", "網址", "网关", "訪問", "以太坊", "绑定", "綁定"},
		},
		{
			tab: siteSettingsTabPublish, targetID: "site-publish-ens",
			groupKey: "siteSettings.groupPublish", tabKey: "siteSettings.navPublishBehavior",
			titleKey: "siteSettings.ensTitle", summaryKey: "siteSettings.ensHint",
			keywords: []string{"ens", "eth", ".eth", "ipns", "contenthash", "domain", "以太坊", "绑定", "綁定", "域名"},
		},
		{
			tab: siteSettingsTabPublish, targetID: "site-publish-behavior",
			groupKey: "siteSettings.groupPublish", tabKey: "siteSettings.navPublishBehavior",
			titleKey: "siteSettings.navPublishBehavior", summaryKey: "siteSettings.publishBehaviorDesc",
			keywords: []string{"ipns", "prewarm", "gateway", "publish", "发布", "发布行为", "预热", "网关"},
		},
		{
			tab: siteSettingsTabDeploy, targetID: "site-deploy",
			groupKey: "siteSettings.groupPublish", tabKey: "siteSettings.navDeploy",
			titleKey: "siteSettings.navDeploy", summaryKey: "siteSettings.search.deploySummary",
			keywords: []string{"deploy", "cloudflare", "pages", "ssh", "rsync", "部署", "服务器"},
		},
		{
			tab: siteSettingsTabServices, targetID: "site-services",
			groupKey: "siteSettings.groupPublish", tabKey: "siteSettings.navServices",
			titleKey: "siteSettings.titleServices", summaryKey: "siteSettings.search.servicesSummary",
			keywords: []string{"plausible", "filebase", "kinpin", "邻存", "鄰存", "hosting", "pinnable", "pin", "analytics", "固定", "托管", "统计"},
		},
		{
			tab: siteSettingsTabX, targetID: "site-x",
			groupKey: "siteSettings.groupSync", tabKey: "siteSettings.navX",
			titleKey: "siteSettings.navX", summaryKey: "int.x.emptyDesc",
			keywords: []string{"x", "twitter", "sync", "同步", "推特"},
		},
		{
			tab: siteSettingsTabTelegram, targetID: "site-telegram",
			groupKey: "siteSettings.groupSync", tabKey: "siteSettings.navTelegram",
			titleKey: "siteSettings.titleTelegram", summaryKey: "int.tg.emptyDesc",
			keywords: []string{"telegram", "bot", "channel", "tg", "电报", "同步"},
		},
		{
			tab: siteSettingsTabAggregate, targetID: "site-aggregate",
			groupKey: "siteSettings.groupSync", tabKey: "siteSettings.navAggregate",
			titleKey: "siteSettings.titleAggregate", summaryKey: "int.agg.emptyDesc",
			keywords: []string{"aggregate", "rss", "feed", "聚合", "订阅源"},
		},
		{
			tab: siteSettingsTabWeb3, targetID: "site-web3",
			groupKey: "siteSettings.groupSync", tabKey: "siteSettings.navWeb3",
			titleKey: "siteSettings.titleWeb3", summaryKey: "int.web3.emptyDesc",
			keywords: []string{"web3", "eth", "donate", "juicebox", "farcaster", "捐赠", "钱包"},
		},
	}
}

func (a *App) matchSettingsSearch(query string, items []settingsSearchItem) []settingsSearchItem {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	var out []settingsSearchItem
	for _, it := range items {
		haystacks := []string{
			a.t(it.titleKey),
			a.t(it.summaryKey),
			a.t(it.groupKey),
			a.t(it.tabKey),
		}
		matched := false
		for _, h := range haystacks {
			if strings.Contains(strings.ToLower(h), q) {
				matched = true
				break
			}
		}
		if !matched {
			for _, kw := range it.keywords {
				if strings.Contains(strings.ToLower(kw), q) {
					matched = true
					break
				}
			}
		}
		if matched {
			out = append(out, it)
		}
	}
	return out
}

func (a *App) viewSettingsSearchResults(
	scopeKey string,
	query string,
	matches []settingsSearchItem,
	suggestions []string,
	onSelect func(settingsSearchItem),
	onPickSuggestion func(string),
) {
	pal := a.pal
	ui.Column().Key(scopeKey+"-search-results").Style(style.Gap(10), style.AlignSelf(style.Stretch)).Children(func() {
		ui.Text(a.tf("settings.search.resultCount", len(matches), strings.TrimSpace(query))).
			Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsMuted))
		if len(matches) == 0 {
			macInsetCard(pal, func() {
				ui.Column().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Padding(18, 0, 18, 0), style.Gap(10)).Children(func() {
					ui.Icon(lucide.Search()).Style(style.Width(20), style.Height(20), style.TextColor(pal.prefsMuted))
					ui.Text(a.t("settings.search.emptyTitle")).
						Style(style.Font(macPlanetFont), style.FontSize(13.5), style.FontWeight(600), style.TextColor(pal.prefsInk))
					ui.Text(a.t("settings.search.emptyHint")).
						Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsMuted))
					if len(suggestions) > 0 {
						ui.Row().Style(style.Gap(6), style.Wrap(true), style.Align(style.Center)).Children(func() {
							for i, sug := range suggestions {
								s := sug
								macSecondaryButton(scopeKey+"-sug-"+s+string(rune('0'+i)), s, pal).OnClick(a.action(func() {
									onPickSuggestion(s)
								}))
							}
						})
					}
				})
			})
			return
		}
		macInsetCard(pal, func() {
			for i, item := range matches {
				it := item
				if i > 0 {
					prefsHairlineH(pal)
				}
				title := a.t(it.titleKey)
				crumb := a.t(it.groupKey) + " · " + a.t(it.tabKey)
				row := ui.ButtonBase().Key(scopeKey+"-sr-"+it.targetID).Label(title+" ("+crumb+")").
					Style(style.AlignSelf(style.Stretch), style.Padding(8, 10, 8, 10), style.Radius(8), style.Cursor(style.CursorPointer)).Style(rowHoverTransition)
				row.Style(style.Hover(style.Background(pal.hover)))
				row.Children(func() {
					ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
						ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
							ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
								ui.Text(title).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
								ui.Box().Style(style.Padding(1, 6, 1, 6), style.Radius(4), style.Background(pal.hover)).Children(func() {
									ui.Text(crumb).Style(style.Font(macPlanetFont), style.FontSize(10.5), style.TextColor(pal.prefsMuted), style.NoWrap(true))
								})
							})
							if summary := a.t(it.summaryKey); summary != "" {
								ui.Text(summary).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsSecondary), style.MaxLines(2), style.Ellipsis("…"))
							}
						})
						ui.Icon(lucide.ChevronRight()).Style(style.Width(14), style.Height(14), style.TextColor(pal.prefsMuted), style.NoShrink(true))
					})
				})
				row.OnClick(a.action(func() {
					onSelect(it)
				}))
			}
		})
	})
}

func macSettingsReturnButton(key, label string, pal macPalette) ui.Element {
	btn := ui.ButtonBase().Key(key).Label(label).
		Style(style.AlignSelf(style.Stretch), style.Padding(5, 8, 5, 8), style.Radius(6), style.Background(pal.hover), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.Cursor(style.CursorPointer)).Style(rowHoverTransition)
	btn.Style(style.Hover(style.Background(pal.active)))
	btn.Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Icon(lucide.ArrowLeft()).Style(style.Width(12.5), style.Height(12.5), style.TextColor(pal.prefsInk))
			ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(12), style.FontWeight(500), style.TextColor(pal.prefsInk), style.NoWrap(true))
		})
	})
	return btn
}

func macHighlightCard(pal macPalette, highlighted bool, fn func()) {
	border := pal.prefsCardBorder
	shadows := []style.BoxShadow{{Y: 1, Blur: 3, Color: pal.prefsCardShadow}}
	if highlighted {
		border = pal.accent
		shadows = append(shadows, style.BoxShadow{Spread: 2, Color: pal.accent.Alpha(0.18)})
	}
	ui.Column().Style(
		style.Gap(12), style.Padding(16, 18, 16, 18), style.Radius(10), style.Background(pal.prefsCard),
		style.Shadow(shadows), style.AlignSelf(style.Stretch), style.BorderWidth(0.5), style.BorderColor(border),
	).Children(fn)
}

func settingsPrerequisiteNote(pal macPalette, message string) {
	ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Gap(8), style.Padding(8, 12, 8, 12), style.Radius(8), style.Background(pal.hover), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder)).Children(func() {
		ui.Icon(lucide.Info()).Style(style.Width(13.5), style.Height(13.5), style.TextColor(pal.prefsMuted), style.NoShrink(true))
		ui.Text(message).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsSecondary), style.Grow(1), style.MinWidth(0))
	})
}
