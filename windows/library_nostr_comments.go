package main

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"

	"windows/internal/nostrcomments"
	"windows/internal/publicgateway"
	"windows/internal/store"
	"windows/internal/templatecatalog"
)

func (l *Library) SetNostrCommentsPluginEnabled(enabled bool) { l.nostrCommentsOn.Store(enabled) }

func (l *Library) NostrComments(siteID string) (nostrcomments.Config, []nostrcomments.Record, error) {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	site, _, root, err := l.deploymentSite(siteID)
	if err != nil {
		return nostrcomments.Config{}, nil, err
	}
	var cfg nostrcomments.Config
	if site.NostrComments != nil {
		cfg = *site.NostrComments
	}
	cfg.Relay = cfg.RelayURL()
	records, err := nostrcomments.LoadRecords(root, site.ID)
	return cfg, records, err
}

func (l *Library) ConfigureNostrComments(siteID string, config nostrcomments.Config) (store.Site, error) {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	if !l.nostrCommentsOn.Load() {
		return store.Site{}, errors.New("请先启用 Nostr 评论插件")
	}
	site, _, _, err := l.deploymentSite(siteID)
	if err != nil {
		return store.Site{}, err
	}
	if previous := site.NostrComments; previous != nil {
		if !config.Enabled {
			config = *previous
			config.Enabled = false
		} else if strings.TrimSpace(config.Relay) == "" {
			// Re-enabling a site must not silently move its discussion to another relay.
			config.Relay = previous.Relay
		}
		if previous.Root != "" {
			candidate := strings.TrimRight(strings.TrimSpace(config.Root), "/") + "/"
			if strings.TrimSpace(config.Root) != "" && candidate != previous.Root {
				return store.Site{}, errors.New("该站点已使用固定的 Nostr 评论标识")
			}
			config.Root = previous.Root
		}
	}
	if config.Enabled {
		if !templatecatalog.IsKinPage(site.TemplateName) {
			return store.Site{}, errors.New("请先为站点应用 KinPage 内置模板，如 Notebook")
		}
		if strings.TrimSpace(config.Root) == "" && site.IPNS != "" {
			config.Root = "https://ethna.me/ipns/" + url.PathEscape(site.IPNS) + "/"
		}
		if strings.TrimSpace(config.Root) == "" {
			return store.Site{}, errors.New("请填写固定的 HTTPS 站点地址，或先发布一次以生成 IPNS 地址")
		}
	}
	cfg, err := nostrcomments.Normalize(config)
	if err != nil {
		return store.Site{}, err
	}
	return l.store.SetNostrComments(siteID, cfg)
}

func (l *Library) SyncNostrComments(ctx context.Context, siteID string) ([]nostrcomments.Record, error) {
	if !l.nostrCommentsOn.Load() {
		return nil, errors.New("Nostr 评论插件已停用")
	}
	site, articles, root, err := l.deploymentSite(siteID)
	if err != nil {
		return nil, err
	}
	if site.NostrComments == nil || !site.NostrComments.Enabled {
		return nil, errors.New("请先为该站点启用评论")
	}
	cfg := *site.NostrComments
	topics := make([]string, 0, len(articles))
	for _, article := range articles {
		if article.ArticleType != 1 {
			topics = append(topics, cfg.Topic(article.ID))
		}
	}
	events, err := nostrcomments.Fetch(ctx, cfg.RelayURL(), topics)
	if err != nil {
		return nil, err
	}
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	now, _, _, err := l.deploymentSite(siteID)
	if err != nil {
		return nil, err
	}
	if !l.nostrCommentsOn.Load() || now.NostrComments == nil || *now.NostrComments != cfg {
		return nil, errors.New("Nostr 评论配置已更改，请重新同步")
	}
	records, err := nostrcomments.LoadRecords(root, site.ID)
	if err != nil {
		return nil, err
	}
	known := make(map[string]bool, len(records))
	for _, record := range records {
		known[record.Event.ID] = true
	}
	for _, event := range events {
		if !known[event.ID] && len(records) < nostrcomments.MaxRecords {
			known[event.ID] = true
			records = append(records, nostrcomments.Record{Event: event})
		}
	}
	if err := nostrcomments.SaveRecords(root, site.ID, records); err != nil {
		return nil, err
	}
	return records, nil
}

func (l *Library) ReviewNostrComment(siteID, eventID string, decision nostrcomments.Decision) ([]nostrcomments.Record, error) {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	if !l.nostrCommentsOn.Load() {
		return nil, errors.New("Nostr 评论插件已停用")
	}
	if decision != nostrcomments.Approved && decision != nostrcomments.Hidden && decision != nostrcomments.Pending {
		return nil, errors.New("Nostr 评论审核状态无效")
	}
	site, _, root, err := l.deploymentSite(siteID)
	if err != nil {
		return nil, err
	}
	records, err := nostrcomments.LoadRecords(root, site.ID)
	if err != nil {
		return nil, err
	}
	index := slices.IndexFunc(records, func(record nostrcomments.Record) bool { return record.Event.ID == eventID })
	if index < 0 {
		return nil, errors.New("评论不存在")
	}
	records[index].Decision = decision
	if err := nostrcomments.SaveRecords(root, site.ID, records); err != nil {
		return nil, err
	}
	return records, nil
}

func (l *Library) stageNostrComments(root, dir string, site store.Site, articles []store.Article) error {
	if site.NostrComments == nil || !site.NostrComments.Enabled {
		return nil
	}
	if !templatecatalog.IsKinPage(site.TemplateName) {
		return errors.New("Nostr 评论需要 KinPage 内置模板，如 Notebook")
	}
	records, err := nostrcomments.LoadRecords(root, site.ID)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(articles))
	for _, article := range articles {
		if article.ArticleType != 1 {
			ids = append(ids, article.ID)
		}
	}
	base := ""
	switch {
	case site.Domain != "":
		base = publicgateway.SiteURL(publicgateway.Default, site)
	case strings.HasPrefix(site.IPNS, "k") && len(site.IPNS) <= 63:
		base = "https://" + site.IPNS + ".ethna.me/"
	}
	return nostrcomments.Stage(dir, *site.NostrComments, base, ids, records)
}
