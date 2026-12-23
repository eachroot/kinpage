package nativeui

import (
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/publicgateway"
	"windows/internal/store"
)

type publicGatewayOption struct {
	ID    string
	Label string
}

var publicGatewayOptions = []publicGatewayOption{
	{ID: publicgateway.Ethna, Label: publicgateway.Ethna},
	{ID: publicgateway.EthLimo, Label: publicgateway.EthLimo},
	{ID: publicgateway.EthSucks, Label: publicgateway.EthSucks},
	{ID: publicgateway.Aleph, Label: "Aleph Cloud"},
}

func publicGatewayLabel(gw string) string {
	g := publicgateway.Normalize(gw)
	for _, opt := range publicGatewayOptions {
		if opt.ID == g {
			return opt.Label
		}
	}
	return publicgateway.Default
}

func siteLocalGatewayURL(localGateway string, site store.Site) string {
	base := strings.TrimRight(strings.TrimSpace(localGateway), "/")
	if base == "" {
		return ""
	}
	if ipns := strings.TrimSpace(site.IPNS); ipns != "" {
		return base + "/ipns/" + url.PathEscape(ipns) + "/"
	}
	if cid := strings.TrimSpace(site.LastPublishedCID); cid != "" {
		return base + "/ipfs/" + url.PathEscape(cid) + "/"
	}
	return ""
}

func articleLocalGatewayURL(localGateway string, site store.Site, art store.Article) string {
	return publicgateway.ArticleURL(siteLocalGatewayURL(localGateway, site), art)
}

func (a *App) resolvedLocalGateway() string {
	if gw := strings.TrimSpace(a.ipfsModal.status.Gateway); gw != "" {
		return gw
	}
	if a.backend != nil && a.refreshIPFSStatus() == nil {
		return strings.TrimSpace(a.ipfsModal.status.Gateway)
	}
	return ""
}

// PublicGateway returns the current selection and can be called from background jobs.
func (a *App) PublicGateway() string {
	id, _ := a.publicGateway.Load().(string)
	return publicgateway.Normalize(id)
}

func (a *App) SetPublicGateway(gw string) {
	a.publicGateway.Store(publicgateway.Normalize(gw))
	_ = a.maybeSaveLayoutPrefs()
}

func (a *App) publicGatewayBaseURL() string {
	return publicgateway.BaseURL(a.PublicGateway())
}

func (a *App) copyToClipboard(text, statusMsg string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	if a.copyClipboard != nil {
		a.copyClipboard(text)
	} else {
		ui.Current().WriteClipboard(text)
	}
	if statusMsg != "" {
		a.setStatus(statusMsg)
	}
}

func (a *App) openSiteURL(rawURL string) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return
	}
	opener := a.openExternal
	if opener != nil {
		if err := opener(rawURL); err != nil {
			a.setError(a.tf("status.openBrowserErr", err.Error()))
			return
		}
	} else {
		ui.Current().OpenURL(rawURL)
	}
	a.setStatus(a.tf("status.siteURLOpened", rawURL))
}

func normalizeENSName(raw string) string {
	d := strings.ToLower(strings.TrimSpace(raw))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimPrefix(d, "ipns://")
	d = strings.TrimRight(d, "/")
	return d
}

func validENSName(raw string) bool {
	d := normalizeENSName(raw)
	if !strings.HasSuffix(d, ".eth") || len(d) <= len(".eth") {
		return false
	}
	return store.ValidSiteDomain(d)
}

func siteENSName(site store.Site) string {
	if validENSName(site.Domain) {
		return normalizeENSName(site.Domain)
	}
	return ""
}

func formatIPNSDisplay(ipns, ens string) string {
	ipns = strings.TrimSpace(ipns)
	ens = normalizeENSName(ens)
	if !validENSName(ens) {
		ens = ""
	}
	switch {
	case ipns != "" && ens != "":
		return ipns + " · " + ens
	case ipns != "":
		return ipns
	case ens != "":
		return "ipns://" + ens
	default:
		return ""
	}
}

func (a *App) viewAddressRow(key, label, value string, openable bool, pal macPalette) {
	a.viewAddressRowWithCopy(key, label, value, value, openable, pal)
}

func (a *App) viewAddressRowWithCopy(key, label, displayValue, copyValue string, openable bool, pal macPalette) {
	displayValue = strings.TrimSpace(displayValue)
	copyValue = strings.TrimSpace(copyValue)
	if displayValue == "" {
		return
	}
	if copyValue == "" {
		copyValue = displayValue
	}
	ui.Row().Key(key).Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(500), s.TextColor(pal.prefsMuted), s.NoWrap(true))
			ui.Text(displayValue).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.prefsInk), s.MaxLines(2), s.Ellipsis("…"))
		})
		ui.Row().Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			toolbarIconBtn(key+"-copy", lucide.Copy(), a.t("common.copy")).OnClick(a.action(func() {
				a.copyToClipboard(copyValue, a.tf("status.copiedValue", label))
			}))
			if openable {
				toolbarIconBtn(key+"-open", lucide.ExternalLink(), a.t("menu.openInBrowser")).OnClick(a.action(func() {
					a.openSiteURL(copyValue)
				}))
			}
		})
	})
}
