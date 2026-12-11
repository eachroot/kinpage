package main

import (
	"encoding/json"

	"windows/internal/publisher"
	"windows/internal/services"
	"windows/internal/store"
)

type publicationPostPlugin func(*Library, string, store.Site, []store.Article, json.RawMessage, *publisher.Result)

var publicationPostPlugins = [...]publicationPostPlugin{(*Library).runTelegramAfterPublish}

func (l *Library) runTelegramAfterPublish(root string, site store.Site, articles []store.Article, raw json.RawMessage, result *publisher.Result) {
	result.TelegramWarning = l.syncPublishedTelegram(root, site, articles, raw)
}

func (l *Library) runPostPublishPlugins(root string, site store.Site, articles []store.Article, raw json.RawMessage, result *publisher.Result) {
	if result.IPNS != "" {
		site.IPNS = result.IPNS
	}
	for _, plugin := range publicationPostPlugins {
		plugin(l, root, site, articles, raw, result)
	}
}

func (l *Library) runQueuedPostPublishPlugins(job store.PublishJob, result *publisher.Result) {
	l.publicMu.Lock()
	defer l.publicMu.Unlock()
	site, articles, raw, root, err := l.telegramSite(job.Task.SiteID)
	if err != nil {
		return
	}
	// A queued task may spend time in hosting verification while the author
	// edits the site. Only send the version this task actually published.
	if site.ContentRevision != result.Revision || result.CID != "" && site.LastPublishedCID != result.CID {
		if cfg, err := services.LoadTelegramConfig(root, site.ID); err == nil && cfg.Token != "" && !cfg.Paused {
			result.TelegramWarning = "站点已有其他版本。请发布当前版本后再同步到 Telegram。"
		}
		return
	}
	l.runPostPublishPlugins(root, site, articles, raw, result)
}
