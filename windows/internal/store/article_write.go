package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

type Article struct {
	ID                     string            `json:"id"`
	SiteID                 string            `json:"siteId"`
	Title                  string            `json:"title"`
	Content                string            `json:"content"`
	Created                time.Time         `json:"created"`
	Modified               time.Time         `json:"modified"`
	Attachments            []string          `json:"attachments,omitempty"`
	ArticleNumber          *int              `json:"articleNumber,omitempty"`
	ArticleReference       string            `json:"articleReference,omitempty"`
	Slug                   string            `json:"slug,omitempty"`
	ArticleType            int               `json:"articleType,omitempty"`
	ExternalLink           string            `json:"externalLink,omitempty"`
	IsIncludedInNavigation bool              `json:"isIncludedInNavigation,omitempty"`
	NavigationWeight       int               `json:"navigationWeight"`
	Tags                   map[string]string `json:"tags"`
	AudioFilename          string            `json:"audioFilename,omitempty"`
	VideoFilename          string            `json:"videoFilename,omitempty"`
	AudioDuration          *int              `json:"audioDuration,omitempty"`
	AudioByteLength        *int64            `json:"audioByteLength,omitempty"`
	HeroImage              string            `json:"heroImage,omitempty"`
	HeroImageManual        bool              `json:"heroImageManual,omitempty"`
	Pinned                 *time.Time        `json:"pinned,omitempty"`
	Starred                bool              `json:"starred,omitempty"`
	StarType               int               `json:"starType,omitempty"`
	ContentRevision        uint64            `json:"contentRevision,omitempty"`
	Removed                bool              `json:"removed,omitempty"`
	RemovedAt              *time.Time        `json:"removedAt,omitempty"`
}

// Draft is private local work and is never included in publication snapshots.
type Draft struct {
	ID                 string            `json:"id"`
	SiteID             string            `json:"siteId"`
	ArticleID          string            `json:"articleId,omitempty"`
	Title              string            `json:"title"`
	Slug               string            `json:"slug,omitempty"`
	SlugEdited         bool              `json:"slugEdited,omitempty"`
	Content            string            `json:"content"`
	Tags               map[string]string `json:"tags"`
	Created            time.Time         `json:"created"`
	Modified           time.Time         `json:"modified"`
	BaseModified       *time.Time        `json:"baseModified,omitempty"`
	Attachments        []string          `json:"attachments,omitempty"`
	RemovedAttachments []string          `json:"removedAttachments,omitempty"`
	HeroImage          string            `json:"heroImage,omitempty"`
	HeroImageManual    bool              `json:"heroImageManual,omitempty"`
	PluginOrigin       string            `json:"pluginOrigin,omitempty"`
}

func copyTags(tags map[string]string) map[string]string {
	copy := make(map[string]string, len(tags))
	for k, v := range tags {
		copy[k] = v
	}
	return copy
}

func cloneArticle(article Article) Article {
	if article.Tags != nil {
		article.Tags = copyTags(article.Tags)
	}
	article.Attachments = append([]string(nil), article.Attachments...)
	if article.Pinned != nil {
		pinned := *article.Pinned
		article.Pinned = &pinned
	}
	if article.RemovedAt != nil {
		removedAt := *article.RemovedAt
		article.RemovedAt = &removedAt
	}
	return article
}

func cloneDraft(draft Draft) Draft {
	if draft.BaseModified != nil {
		modified := *draft.BaseModified
		draft.BaseModified = &modified
	}
	draft.Tags = copyTags(draft.Tags)
	draft.Attachments = append([]string(nil), draft.Attachments...)
	draft.RemovedAttachments = append([]string(nil), draft.RemovedAttachments...)
	return draft
}

func (s *Store) ListArticles(siteID string) ([]Article, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.hasSite(siteID) {
		return nil, errors.New("站点不存在")
	}
	articles := []Article{}
	for _, a := range s.data.Articles {
		if a.SiteID == siteID && !a.Removed {
			articles = append(articles, cloneArticle(a))
		}
	}
	sort.SliceStable(articles, func(i, j int) bool {
		if (articles[i].Pinned != nil) != (articles[j].Pinned != nil) {
			return articles[i].Pinned != nil
		}
		if articles[i].Pinned != nil && articles[j].Pinned != nil && !articles[i].Pinned.Equal(*articles[j].Pinned) {
			return articles[i].Pinned.After(*articles[j].Pinned)
		}
		if !articles[i].Created.Equal(articles[j].Created) {
			return articles[i].Created.After(articles[j].Created)
		}
		return false
	})
	return articles, nil
}

// ArticleSnapshot reads the active site and the requested article together.
func (s *Store) ArticleSnapshot(siteID, articleID string) (Site, Article, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	site, ok := s.activeSite(siteID)
	if !ok {
		return Site{}, Article{}, errors.New("站点不存在")
	}
	article := s.activeArticle(siteID, articleID)
	if article.ID == "" {
		return Site{}, Article{}, errors.New("文章不存在")
	}
	return cloneSite(site), cloneArticle(article), nil
}

// DraftSnapshot includes the saved article if the draft is editing one.
func (s *Store) DraftSnapshot(siteID, draftID string) (Site, Draft, Article, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	site, ok := s.activeSite(siteID)
	if !ok {
		return Site{}, Draft{}, Article{}, errors.New("站点不存在")
	}
	for _, draft := range s.data.Drafts {
		if draft.SiteID == siteID && draft.ID == draftID {
			return cloneSite(site), cloneDraft(draft), cloneArticle(s.activeArticle(siteID, draft.ArticleID)), nil
		}
	}
	return Site{}, Draft{}, Article{}, errors.New("草稿不存在")
}

func (s *Store) activeArticle(siteID, articleID string) Article {
	if articleID != "" {
		for _, article := range s.data.Articles {
			if article.SiteID == siteID && article.ID == articleID && !article.Removed {
				return article
			}
		}
	}
	return Article{}
}

// TagUsage reports one previously used tag label and how many articles use it.
type TagUsage struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// SiteAvailableTags aggregates tag labels across the site's articles, skipping
// reserved keys, mirroring the macOS writer's Previously Used Tags list.
func (s *Store) SiteAvailableTags(siteID string) ([]TagUsage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, site := range s.data.Sites {
		if site.ID == siteID && !site.Removed {
			counts := map[string]int{}
			for _, article := range s.data.Articles {
				if article.SiteID != siteID || article.Removed {
					continue
				}
				for key, label := range article.Tags {
					if isReservedTagKey(key) {
						continue
					}
					counts[label]++
				}
			}
			out := make([]TagUsage, 0, len(counts))
			for label, count := range counts {
				out = append(out, TagUsage{Label: label, Count: count})
			}
			// Alphabetical order matches the macOS writer's Previously Used Tags.
			sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
			return out, nil
		}
	}
	return nil, errors.New("站点不存在")
}

func isReservedTagKey(key string) bool {
	switch strings.ToLower(key) {
	case "index", "tags", "archive", "archives":
		return true
	}
	return false
}

func (s *Store) SaveArticle(siteID, articleID, title, content string) (Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveArticleLocked(siteID, articleID, title, content, "", nil, nil, nil)
}

// DraftPreparation stages files before the atomic store write and returns a
// rollback function to remove any files created if that write fails.
type DraftPreparation func(Article, []string) (Article, func(), error)

func (s *Store) saveArticleLocked(siteID, articleID, title, content, draftID string, prepare DraftPreparation, tags map[string]string, job *PublishJob) (Article, error) {
	if strings.TrimSpace(title) == "" {
		return Article{}, errors.New("请输入文章标题")
	}
	if !s.hasSite(siteID) {
		return Article{}, errors.New("站点不存在")
	}
	var draftFiles, removedFiles []string
	var draftHero string
	var draftHeroManual bool
	var draftSlug string
	var draftSlugEdited bool
	next := s.data
	next.Articles = append([]Article{}, s.data.Articles...)
	if draftID != "" {
		next.Drafts = make([]Draft, 0, len(s.data.Drafts))
		for _, draft := range s.data.Drafts {
			if draft.ID != draftID || draft.SiteID != siteID {
				next.Drafts = append(next.Drafts, draft)
			} else {
				draftFiles = append([]string(nil), draft.Attachments...)
				removedFiles = append([]string(nil), draft.RemovedAttachments...)
				draftHero, draftHeroManual = draft.HeroImage, draft.HeroImageManual
				draftSlug, draftSlugEdited = draft.Slug, draft.SlugEdited
				queueDraftCleanup(&next, draft, draft.Attachments)
			}
		}
	}
	if draftSlug != "" {
		validatedSlug, err := s.validateDraftSlugLocked(siteID, articleID, draftSlug)
		if err != nil {
			return Article{}, err
		}
		draftSlug = validatedSlug
	}
	if len(draftFiles) > 0 && prepare == nil {
		return Article{}, errors.New("草稿附件需要先复制到文章")
	}
	stage := func(article Article) (Article, func(), error) {
		if prepare == nil || (draftID != "" && len(draftFiles) == 0) {
			return article, func() {}, nil
		}
		return prepare(article, draftFiles)
	}
	now := time.Now().UTC()
	if articleID != "" {
		for i, article := range next.Articles {
			if article.ID == articleID && article.SiteID == siteID && !article.Removed {
				article.Title, article.Content, article.Modified = title, content, now
				if draftID != "" && (draftSlugEdited || draftSlug != "") {
					article.Slug = draftSlug
				}
				if tags != nil {
					article.Tags = copyTags(tags)
				}
				for _, name := range removedFiles {
					found := false
					remaining := make([]string, 0, len(article.Attachments))
					for _, item := range article.Attachments {
						if item == name {
							found = true
						} else {
							remaining = append(remaining, item)
						}
					}
					if !found {
						return Article{}, errors.New("原文章附件已改变，请检查草稿")
					}
					article.Attachments = remaining
					if article.HeroImage == name {
						article.HeroImage = ""
					}
					if article.AudioFilename == name {
						article.AudioFilename, article.AudioDuration, article.AudioByteLength = "", nil, nil
						for _, item := range remaining {
							if mediaType(item) == "audio" {
								article.AudioFilename = item
							}
						}
					}
					if article.VideoFilename == name {
						article.VideoFilename = ""
						for _, item := range remaining {
							if mediaType(item) == "video" {
								article.VideoFilename = item
							}
						}
					}
					next.ArticleCleanup = append(append([]ArticleCleanup(nil), next.ArticleCleanup...), ArticleCleanup{SiteID: siteID, ArticleID: article.ID, Name: name})
				}
				article, rollback, err := stage(article)
				if err != nil {
					return Article{}, err
				}
				if draftID != "" && draftHeroManual {
					article.HeroImage, article.HeroImageManual = draftHero, true
				} else if !article.HeroImageManual {
					article.HeroImage = DeriveHeroImage(article.Content, article.Attachments)
					article.HeroImageManual = false
				}
				article.ContentRevision = markContentChange(&next, siteID, true)
				next.Articles[i] = article
				if err := s.write(next); err != nil {
					rollback()
					return Article{}, err
				}
				return cloneArticle(article), nil
			}
		}
		return Article{}, errors.New("文章不存在")
	}
	var id string
	if job != nil {
		id = job.Task.ArticleID
	} else {
		var err error
		id, err = newID()
		if err != nil {
			return Article{}, err
		}
	}
	var original struct {
		Next     int    `json:"nextArticleNumber"`
		Slug     string `json:"slug"`
		Articles []struct {
			Number *int `json:"articleNumber"`
		} `json:"articles"`
	}
	if raw := s.data.BackupMetadata[siteID]; len(raw) > 0 {
		if err := json.Unmarshal(raw, &original); err != nil {
			return Article{}, fmt.Errorf("站点备份元数据无效：%w", err)
		}
	}
	number := 1
	for _, site := range s.data.Sites {
		if site.ID == siteID && site.NextArticleNumber > number {
			number = site.NextArticleNumber
		}
	}
	if original.Next > number {
		number = original.Next
	}
	for _, old := range original.Articles {
		if old.Number != nil && *old.Number >= number {
			if *old.Number == int(^uint(0)>>1) {
				return Article{}, errors.New("文章编号已达到上限")
			}
			number = *old.Number + 1
		}
	}
	for _, existing := range s.data.Articles {
		if existing.SiteID == siteID && existing.ArticleNumber != nil && *existing.ArticleNumber >= number {
			if *existing.ArticleNumber == int(^uint(0)>>1) {
				return Article{}, errors.New("文章编号已达到上限")
			}
			number = *existing.ArticleNumber + 1
		}
	}
	if number == int(^uint(0)>>1) {
		return Article{}, errors.New("文章编号已达到上限")
	}
	prefix := strings.ToUpper(strings.TrimSpace(original.Slug))
	for _, site := range s.data.Sites {
		if site.ID == siteID && !site.Imported {
			prefix = strings.ToUpper(site.Slug)
			break
		}
	}
	if prefix == "" {
		prefix = strings.ToUpper(siteID)
		if len(prefix) > 8 {
			prefix = prefix[:8]
		}
	}
	article := Article{ID: id, SiteID: siteID, Title: title, Slug: draftSlug, Content: content, Created: now, Modified: now, Tags: copyTags(tags), ArticleNumber: &number, ArticleReference: fmt.Sprintf("%s-%d", prefix, number), NavigationWeight: 1}
	article, rollback, err := stage(article)
	if err != nil {
		return Article{}, err
	}
	if draftHeroManual {
		article.HeroImage, article.HeroImageManual = draftHero, true
	} else {
		article.HeroImage, article.HeroImageManual = DeriveHeroImage(article.Content, article.Attachments), false
	}
	article.ContentRevision = markContentChange(&next, siteID, true)
	next.Articles = append(next.Articles, article)
	if job != nil {
		if job.MobileImage != "" {
			next.Version = max(next.Version, imagePublishLibraryVersion)
		}
		appendPublishJob(&next, *job)
	}
	for i := range next.Sites {
		if next.Sites[i].ID == siteID {
			next.Sites[i].NextArticleNumber = number + 1
			break
		}
	}
	if err := s.write(next); err != nil {
		rollback()
		return Article{}, err
	}
	return cloneArticle(article), nil
}

func (s *Store) ListDrafts(siteID string) ([]Draft, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.hasSite(siteID) {
		return nil, errors.New("站点不存在")
	}
	out := []Draft{}
	for _, draft := range s.data.Drafts {
		if draft.SiteID == siteID {
			out = append(out, cloneDraft(draft))
		}
	}
	return out, nil
}

func (s *Store) validateDraftSlugLocked(siteID, articleID, raw string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if slug == "" {
		return "", nil
	}
	if !ValidArticleSlug(slug) {
		return "", errors.New("文章路径仅支持小写字母、数字和连字符，且不能使用保留名称")
	}
	for _, candidate := range s.data.Articles {
		if candidate.SiteID != siteID || candidate.Removed {
			continue
		}
		if strings.EqualFold(slug, candidate.ID) || (candidate.ID != articleID && candidate.Slug != "" && strings.EqualFold(slug, candidate.Slug)) {
			return "", errors.New("文章路径已被同站点其他文章使用")
		}
	}
	return slug, nil
}

func (s *Store) SaveDraft(siteID, draftID, articleID, title, content string) (Draft, error) {
	return s.saveDraft(siteID, draftID, articleID, title, content, draftChanges{})
}

func (s *Store) SaveDraftWithTags(siteID, draftID, articleID, title, content, tagsJSON string) (Draft, error) {
	tags, err := parseEditedTags(tagsJSON)
	if err != nil {
		return Draft{}, err
	}
	return s.saveDraft(siteID, draftID, articleID, title, content, draftChanges{tags: tags})
}

func (s *Store) SaveDraftWithSlug(siteID, draftID, articleID, title, content, tagsJSON, slug string) (Draft, error) {
	tags, err := parseEditedTags(tagsJSON)
	if err != nil {
		return Draft{}, err
	}
	return s.saveDraft(siteID, draftID, articleID, title, content, draftChanges{tags: tags, slug: &slug})
}

// EditorDraft records the version the user actually opened. A background
// refresh must never advance it to an unseen revision before the first save.
type EditorDraft struct {
	SiteID, DraftID, ArticleID     string
	Title, Content, TagsJSON, Slug string
	BaseModified                   time.Time
}

type draftChanges struct {
	tags         map[string]string
	slug         *string
	pluginOrigin string
	editorBase   *time.Time // Only live editors may follow a draft through deletion.
	preserve     func(Site, Article, Draft) error
}

// SaveEditorDraftPrepared resolves the draft's current owner under the same
// lock as deletion. preserve stages files from a trashed article before commit
// and must not call back into the store.
func (s *Store) SaveEditorDraftPrepared(edit EditorDraft, preserve func(Site, Article, Draft) error) (Draft, error) {
	tags, err := parseEditedTags(edit.TagsJSON)
	if err != nil {
		return Draft{}, err
	}
	return s.saveDraft(edit.SiteID, edit.DraftID, edit.ArticleID, edit.Title, edit.Content, draftChanges{
		tags: tags, slug: &edit.Slug, editorBase: &edit.BaseModified, preserve: preserve,
	})
}

// SavePluginDraft creates a draft once per site and plugin origin. Subsequent
// calls return the current draft, including any user edits made since creation.
func (s *Store) SavePluginDraft(siteID, origin, title, content string) (Draft, error) {
	if origin == "" || len(origin) > 256 {
		return Draft{}, errors.New("无效的插件来源")
	}
	return s.saveDraft(siteID, "", "", title, content, draftChanges{pluginOrigin: origin})
}

func (s *Store) saveDraft(siteID, draftID, articleID, title, content string, changes draftChanges) (Draft, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.activeSite(siteID)
	if !ok {
		return Draft{}, errors.New("站点不存在")
	}
	if changes.pluginOrigin != "" {
		if site.Archived {
			return Draft{}, errors.New("站点已归档")
		}
		for _, draft := range s.data.Drafts {
			if draft.SiteID == siteID && draft.PluginOrigin == changes.pluginOrigin {
				return cloneDraft(draft), nil
			}
		}
	}
	var draft Draft
	var original Article
	index := -1
	if draftID != "" {
		index = slices.IndexFunc(s.data.Drafts, func(d Draft) bool { return d.ID == draftID && d.SiteID == siteID })
		if index < 0 {
			return Draft{}, errors.New("草稿不存在")
		}
		draft = s.data.Drafts[index]
		// Local API may have detached this exact draft. Never reattach it
		// or accept a change from one linked article to another.
		if draft.ArticleID != articleID && (changes.editorBase == nil || draft.ArticleID != "") {
			return Draft{}, errors.New("草稿关联的文章已改变")
		}
	} else {
		var err error
		draft, original, err = s.newDraftLocked(siteID, articleID, changes)
		if err != nil {
			return Draft{}, err
		}
	}
	if changes.tags != nil {
		if err := s.validateTagsLocked(siteID, draft.ArticleID, changes.tags); err != nil {
			return Draft{}, err
		}
		draft.Tags = copyTags(changes.tags)
	}
	if changes.slug != nil {
		validated, err := s.validateDraftSlugLocked(siteID, draft.ArticleID, *changes.slug)
		if err != nil {
			return Draft{}, err
		}
		draft.Slug, draft.SlugEdited = validated, true
	}
	draft.Title, draft.Content, draft.Modified = title, content, time.Now().UTC()
	next := s.data
	next.Drafts = slices.Clone(s.data.Drafts)
	if index >= 0 {
		next.Drafts[index] = draft
	} else {
		draft.Created = draft.Modified
		if original.Removed && len(draft.Attachments) != 0 {
			if changes.preserve == nil {
				return Draft{}, errors.New("请先为关联草稿保留附件")
			}
			if err := changes.preserve(site, original, draft); err != nil {
				return Draft{}, err
			}
		}
		next.Drafts = append(next.Drafts, draft)
	}
	if err := s.write(next); err != nil {
		return Draft{}, err
	}
	return cloneDraft(draft), nil
}

func (s *Store) newDraftLocked(siteID, articleID string, changes draftChanges) (Draft, Article, error) {
	var original Article
	if articleID != "" {
		for _, article := range s.data.Articles {
			if article.SiteID == siteID && article.ID == articleID {
				original = article
				break
			}
		}
		if original.ID == "" || (original.Removed && changes.editorBase == nil) {
			return Draft{}, Article{}, errors.New("原文章不存在")
		}
	}
	id, err := newID()
	if err != nil {
		return Draft{}, Article{}, err
	}
	draft := Draft{
		ID: id, SiteID: siteID, PluginOrigin: changes.pluginOrigin,
		Tags: copyTags(original.Tags), Slug: original.Slug,
		HeroImage: original.HeroImage, HeroImageManual: original.HeroImageManual,
	}
	if original.Removed {
		// The user was still editing the article when it went to trash, so
		// there was no saved draft for the delete operation to detach.
		draft.Attachments = slices.Clone(original.Attachments)
	} else if original.ID != "" {
		base := original.Modified
		if changes.editorBase != nil {
			base = *changes.editorBase
		}
		draft.ArticleID, draft.BaseModified = original.ID, &base
	}
	return draft, original, nil
}

func (s *Store) DeleteDraft(siteID, draftID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasSite(siteID) {
		return errors.New("站点不存在")
	}
	next := s.data
	next.Drafts = make([]Draft, 0, len(s.data.Drafts))
	found := false
	for _, draft := range s.data.Drafts {
		if draft.ID == draftID && draft.SiteID == siteID {
			found = true
			queueDraftCleanup(&next, draft, draft.Attachments)
			continue
		}
		next.Drafts = append(next.Drafts, draft)
	}
	if !found {
		return errors.New("草稿不存在")
	}
	return s.write(next)
}

func (s *Store) PublishDraft(siteID, draftID, title, content string) (Article, error) {
	return s.PublishDraftPrepared(siteID, draftID, title, content, nil)
}

func (s *Store) PublishDraftPrepared(siteID, draftID, title, content string, prepare DraftPreparation) (Article, error) {
	return s.publishDraftPrepared(siteID, draftID, title, content, prepare, nil)
}

func (s *Store) PublishDraftPreparedWithTags(siteID, draftID, title, content, tagsJSON string, prepare DraftPreparation) (Article, error) {
	tags, err := parseEditedTags(tagsJSON)
	if err != nil {
		return Article{}, err
	}
	return s.publishDraftPrepared(siteID, draftID, title, content, prepare, tags)
}

func (s *Store) publishDraftPrepared(siteID, draftID, title, content string, prepare DraftPreparation, tags map[string]string) (Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, draft := range s.data.Drafts {
		if draft.ID != draftID || draft.SiteID != siteID {
			continue
		}
		if draft.ArticleID != "" {
			found := false
			for _, article := range s.data.Articles {
				if article.SiteID == siteID && article.ID == draft.ArticleID && !article.Removed {
					found = true
					if draft.BaseModified == nil || !article.Modified.Equal(*draft.BaseModified) {
						return Article{}, errors.New("原文章已更改，请先检查草稿以免覆盖新内容")
					}
					break
				}
			}
			if !found {
				return Article{}, errors.New("原文章已删除，无法发布此草稿")
			}
		}
		for _, site := range s.data.Sites {
			if site.ID == siteID && site.TagsUnsupported && tags == nil {
				// Preserve the published article's existing tags; unsupported raw
				// metadata and any private draft tags must not be promoted.
				return s.saveArticleLocked(siteID, draft.ArticleID, title, content, draft.ID, prepare, nil, nil)
			}
		}
		if tags == nil {
			tags = draft.Tags
		}
		if err := s.validateTagsLocked(siteID, draft.ArticleID, tags); err != nil {
			return Article{}, err
		}
		return s.saveArticleLocked(siteID, draft.ArticleID, title, content, draft.ID, prepare, tags, nil)
	}
	return Article{}, errors.New("草稿不存在")
}

// DeleteArticle moves a site article into the local trash so it can be
// restored with its body and attachments, or permanently deleted later.
func (s *Store) DeleteArticle(siteID, articleID string) error {
	return s.DeleteArticlePrepared(siteID, articleID, nil)
}

// DeleteArticlePrepared preserves each edit as a standalone draft. The caller
// stages inherited files before the metadata commit and rolls them back on error.
func (s *Store) DeleteArticlePrepared(siteID, articleID string, stage DraftFilePreparation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.activeSite(siteID)
	if !ok {
		return errors.New("站点不存在")
	}
	next := s.data
	next.Articles = append([]Article(nil), s.data.Articles...)
	found := false
	now := time.Now().UTC()
	for i, article := range next.Articles {
		if article.SiteID == siteID && article.ID == articleID && !article.Removed {
			found = true
			if err := prepareArticleDrafts(&next, site, article, Article{}, stage); err != nil {
				return err
			}
			article.Removed = true
			article.RemovedAt = &now
			next.Articles[i] = article
			break
		}
	}
	if !found {
		return errors.New("文章不存在")
	}
	markContentChange(&next, siteID, false)
	return s.write(next)
}

// RemovedArticles returns all trashed articles sorted by most recently deleted.
func (s *Store) RemovedArticles() ([]Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Article{}
	for _, article := range s.data.Articles {
		if article.Removed {
			out = append(out, cloneArticle(article))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ti := out[i].Modified
		if out[i].RemovedAt != nil {
			ti = *out[i].RemovedAt
		}
		tj := out[j].Modified
		if out[j].RemovedAt != nil {
			tj = *out[j].RemovedAt
		}
		return ti.After(tj)
	})
	return out, nil
}

// RestoreArticle restores a trashed article back to its original site.
func (s *Store) RestoreArticle(siteID, articleID string) (Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasSite(siteID) {
		for _, site := range s.data.Sites {
			if site.ID == siteID && site.Removed {
				return Article{}, errors.New("所属站点在回收站中，请先恢复站点")
			}
		}
		return Article{}, errors.New("站点不存在")
	}
	next := s.data
	next.Articles = append([]Article(nil), s.data.Articles...)
	for i, article := range next.Articles {
		if article.SiteID != siteID || article.ID != articleID || !article.Removed {
			continue
		}
		if article.Slug != "" {
			article.Slug = uniqueSlugForSite(next.Articles, siteID, article.ID, article.Slug)
		}
		article.Removed = false
		article.RemovedAt = nil
		article.ContentRevision = markContentChange(&next, siteID, true)
		next.Articles[i] = article
		if err := s.write(next); err != nil {
			return Article{}, err
		}
		return cloneArticle(article), nil
	}
	return Article{}, errors.New("回收站中未找到该文章")
}

// PermanentlyDeleteArticle permanently removes a trashed article record and
// queues cleanup for its stored attachment files.
func (s *Store) PermanentlyDeleteArticle(siteID, articleID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.data
	next.Articles = make([]Article, 0, len(s.data.Articles))
	found := false
	for _, article := range s.data.Articles {
		if article.SiteID == siteID && article.ID == articleID && article.Removed {
			found = true
			for _, name := range article.Attachments {
				next.ArticleCleanup = append(append([]ArticleCleanup(nil), next.ArticleCleanup...), ArticleCleanup{
					SiteID:    siteID,
					ArticleID: article.ID,
					Name:      name,
				})
			}
			continue
		}
		next.Articles = append(next.Articles, article)
	}
	if !found {
		return errors.New("回收站中未找到该文章")
	}
	return s.write(next)
}
