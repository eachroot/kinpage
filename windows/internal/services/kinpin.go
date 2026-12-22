package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	cidlib "github.com/ipfs/go-cid"
)

const DefaultKinPinBaseURL = "https://kinpin.eachroot.com"

var errRetiredKinPin = errors.New("旧版 KinPin 地址已停用。请在站点设置中将 KinPin 的 API 地址改为 " + DefaultKinPinBaseURL + "，重新输入本站令牌，保存后点击「触发同步」。")

var kinpinSlugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?$`)
var kinpinPeerIDPattern = regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{16,128}$`)

// ValidKinPinSlug reports whether slug satisfies KinPin's rules:
// 1-40 lowercase ASCII letters, digits, or hyphens; starts and ends with a
// letter or digit; no consecutive hyphens.
func ValidKinPinSlug(slug string) bool {
	return kinpinSlugPattern.MatchString(slug) && !strings.Contains(slug, "--")
}

// ValidKinPinSource performs basic syntactic validation for an ENS name, native
// IPNS key name, /ipns/<name>, or ipns://<name>.
func ValidKinPinSource(source string) bool {
	s := strings.TrimSpace(source)
	if s == "" || len(s) > 255 || strings.ContainsAny(s, " \t\r\n?#\\") {
		return false
	}
	return true
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

// KinPinServerOrigin normalizes and validates the KinPin API base URL.
// Plain HTTP is permitted only for loopback hosts (e.g. http://localhost:8790);
// remote deployments must use HTTPS.
func KinPinServerOrigin(value string) (string, error) {
	origin, err := parseKinPinServerOrigin(value)
	if origin == "https://pin.ethna.me" || origin == "https://pin.ethna.me:443" {
		return "", errRetiredKinPin
	}
	return origin, err
}

func parseKinPinServerOrigin(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.New("请输入 KinPin 服务地址")
	}
	if !strings.Contains(value, "://") {
		hostPart := value
		if idx := strings.IndexByte(hostPart, '/'); idx >= 0 {
			hostPart = hostPart[:idx]
		}
		h := hostPart
		if parsedHost, _, err := net.SplitHostPort(hostPart); err == nil {
			h = parsedHost
		}
		if isLoopbackHost(strings.Trim(h, "[]")) {
			value = "http://" + value
		} else {
			value = "https://" + value
		}
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || (u.Path != "" && u.Path != "/") || strings.ContainsAny(value, "\r\n\\") || strings.HasSuffix(u.Host, ":") {
		return "", errors.New("请输入不含路径和凭据的 KinPin 服务地址。请使用 HTTPS，仅在连接本机服务时可用 HTTP。")
	}
	host := u.Hostname()
	if host == "" || strings.Contains(host, "%") || (net.ParseIP(host) == nil && (len(host) > 253 || !plausibleServerHost.MatchString(host))) {
		return "", errors.New("KinPin 服务地址无效")
	}
	if u.Scheme == "http" && !isLoopbackHost(host) {
		return "", errors.New("远程 KinPin 服务地址必须使用 HTTPS")
	}
	if port := u.Port(); port != "" {
		n, e := strconv.Atoi(port)
		if e != nil || n < 1 || n > 65535 {
			return "", errors.New("KinPin 服务端口无效")
		}
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

// KinPinSnapshot describes a single verified snapshot returned by KinPin.
type KinPinSnapshot struct {
	ID         string `json:"id"`
	CID        string `json:"cid"`
	Path       string `json:"path"`
	VerifiedAt string `json:"verifiedAt"`
	URL        string `json:"url"`
}

// KinPinSite describes a registered site and its sync/snapshot state.
type KinPinSite struct {
	Slug        string           `json:"slug"`
	Source      string           `json:"source"`
	Status      string           `json:"status"`
	SwarmPeerID string           `json:"swarmPeerId,omitempty"`
	URL         string           `json:"url"`
	LastChecked string           `json:"lastChecked,omitempty"`
	Observed    string           `json:"observed,omitempty"`
	LastError   string           `json:"lastError,omitempty"`
	Current     *KinPinSnapshot  `json:"current,omitempty"`
	Snapshots   []KinPinSnapshot `json:"snapshots"`
}

// KinPinConfigInfo is the non-secret summary of a site's saved KinPin config.
type KinPinConfigInfo struct {
	Configured bool   `json:"configured"`
	Server     string `json:"server,omitempty"`
	Slug       string `json:"slug,omitempty"`
	Source     string `json:"source,omitempty"`
	LastURL    string `json:"lastUrl,omitempty"`
	LastCID    string `json:"lastCid,omitempty"`
}

// KinPinAPIError captures a structured HTTP error returned by KinPin.
type KinPinAPIError struct {
	StatusCode int
	Message    string
}

// KinPinEndpointGone means polling cannot confirm hosting at this address.
func KinPinEndpointGone(err error) bool {
	var apiErr *KinPinAPIError
	return errors.Is(err, errRetiredKinPin) || errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusGone
}

func (e *KinPinAPIError) Error() string {
	var hint string
	switch e.StatusCode {
	case http.StatusBadRequest:
		hint = "请求参数或站点标识无效"
	case http.StatusUnauthorized:
		hint = "管理令牌缺失或无效，请核对 API 地址和令牌"
	case http.StatusNotFound:
		hint = "站点尚未在 KinPin 登记"
	case http.StatusConflict:
		hint = "该 slug 已绑定其他来源，请更换 slug 或使用原来源"
	case http.StatusGone:
		return "KinPin 接口已停用（HTTP 410）。请在站点设置中核对 KinPin 的 API 地址，保存后点击「触发同步」。"
	case http.StatusInternalServerError:
		hint = "服务端保存失败，请稍后重试"
	default:
		hint = fmt.Sprintf("KinPin 返回 HTTP %d", e.StatusCode)
	}
	if strings.TrimSpace(e.Message) != "" {
		return hint + "（" + strings.TrimSpace(e.Message) + "）"
	}
	return hint
}

func canonicalCIDString(raw string) (string, bool) {
	c, err := cidlib.Decode(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	return cidlib.NewCidV1(c.Type(), c.Hash()).String(), true
}

// KinPinPathMatchesCID checks whether a KinPin snapshot path (e.g. "/ipfs/<CID>")
// refers to the root of expectedCID, normalizing CIDv0 and CIDv1 encodings.
func KinPinPathMatchesCID(snapshotPath, expectedCID string) bool {
	want, ok := canonicalCIDString(expectedCID)
	if !ok {
		return false
	}
	p := strings.TrimSpace(snapshotPath)
	if !strings.HasPrefix(p, "/ipfs/") {
		return false
	}
	rest := strings.TrimRight(strings.TrimPrefix(p, "/ipfs/"), "/")
	if rest == "" || strings.Contains(rest, "/") {
		return false
	}
	got, ok := canonicalCIDString(rest)
	return ok && got == want
}

// KinPinSiteMatchesCID reports whether site.Current is present and matches expectedCID.
func KinPinSiteMatchesCID(site KinPinSite, expectedCID string) bool {
	if site.Current == nil {
		return false
	}
	return KinPinPathMatchesCID(site.Current.Path, expectedCID)
}

func parseKinPinAPIError(statusCode int, body []byte) error {
	var errBody struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &errBody)
	return &KinPinAPIError{StatusCode: statusCode, Message: errBody.Error}
}

func (c *Client) kinpinDo(method, endpoint, token string, body any, out any, expectedStatuses ...int) (int, error) {
	return c.kinpinDoContext(context.Background(), method, endpoint, token, body, out, expectedStatuses...)
}

func (c *Client) kinpinDoContext(ctx context.Context, method, endpoint, token string, body any, out any, expectedStatuses ...int) (int, error) {
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return 0, errors.New("请求无效")
		}
		if len(payload) > 4096 {
			return 0, errors.New("登记请求超出 4 KiB 限制")
		}
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return 0, errors.New("KinPin 服务地址无效")
	}
	if token != "" {
		if !validToken(token) {
			return 0, errors.New("KinPin 管理令牌无效")
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, errors.New("无法连接 KinPin 服务")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusGone {
		return resp.StatusCode, &KinPinAPIError{StatusCode: resp.StatusCode}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, (512<<10)+1))
	if err != nil || len(b) > 512<<10 {
		return resp.StatusCode, errors.New("KinPin 服务响应无效")
	}
	okStatus := false
	for _, s := range expectedStatuses {
		if resp.StatusCode == s {
			okStatus = true
			break
		}
	}
	if !okStatus {
		return resp.StatusCode, parseKinPinAPIError(resp.StatusCode, b)
	}
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			return resp.StatusCode, errors.New("KinPin 服务响应格式无效")
		}
	}
	return resp.StatusCode, nil
}

// KinPinHealth calls GET /healthz without authentication to verify reachability.
func (c *Client) KinPinHealth(server string) error {
	origin, err := KinPinServerOrigin(server)
	if err != nil {
		return err
	}
	var out struct {
		Status string `json:"status"`
	}
	if _, err := c.kinpinDo(http.MethodGet, origin+"/healthz", "", nil, &out, http.StatusOK); err != nil {
		return err
	}
	if out.Status != "ok" {
		return errors.New("KinPin 健康检查返回异常状态")
	}
	return nil
}

// KinPinListSites calls GET /api/v1/sites.
func (c *Client) KinPinListSites(server, token string) ([]KinPinSite, error) {
	origin, err := KinPinServerOrigin(server)
	if err != nil {
		return nil, err
	}
	if !validToken(token) {
		return nil, errors.New("KinPin 管理令牌无效")
	}
	var sites []KinPinSite
	if _, err := c.kinpinDo(http.MethodGet, origin+"/api/v1/sites", token, nil, &sites, http.StatusOK); err != nil {
		return nil, err
	}
	return sites, nil
}

// KinPinVerify checks both GET /healthz connectivity and Bearer token authorization.
func (c *Client) KinPinVerify(server, token string) error {
	if err := c.KinPinHealth(server); err != nil {
		return err
	}
	_, err := c.KinPinListSites(server, token)
	return err
}

// ValidKinPinPeerID reports whether peerID is a plausible base58 IPFS peer ID.
func ValidKinPinPeerID(peerID string) bool {
	return kinpinPeerIDPattern.MatchString(peerID)
}

// KinPinSwarmAddress builds the secure WebSocket swarm multiaddr for a
// configured HTTPS KinPin server and a validated peer ID.
func KinPinSwarmAddress(server, peerID string) (string, bool) {
	if !ValidKinPinPeerID(peerID) {
		return "", false
	}
	origin, err := KinPinServerOrigin(server)
	if err != nil {
		return "", false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" {
		return "", false
	}
	host, port := u.Hostname(), u.Port()
	if port == "" {
		port = "443"
	}
	// The Kubo RPC resolves DNS before dialing. Carry the hostname through TLS and HTTP.
	protocol, tls := "dns", "/tls/sni/"+host
	if ip := net.ParseIP(host); ip != nil {
		tls = "/tls"
		if ipv4 := ip.To4(); ipv4 != nil {
			protocol, host = "ip4", ipv4.String()
		} else {
			protocol, host = "ip6", ip.String()
		}
	}
	return "/" + protocol + "/" + host + "/tcp/" + port + tls + "/ws/p2p/" + peerID, true
}

func (c *Client) kinpinRegisterSite(server, token, slug, source string) (KinPinSite, int, error) {
	origin, err := KinPinServerOrigin(server)
	if err != nil {
		return KinPinSite{}, 0, err
	}
	if !validToken(token) {
		return KinPinSite{}, 0, errors.New("KinPin 管理令牌无效")
	}
	if !ValidKinPinSlug(slug) {
		return KinPinSite{}, 0, errors.New("KinPin 站点标识（slug）无效")
	}
	source = strings.TrimSpace(source)
	if !ValidKinPinSource(source) {
		return KinPinSite{}, 0, errors.New("KinPin 来源名称无效")
	}
	var site KinPinSite
	status, err := c.kinpinDo(http.MethodPost, origin+"/api/v1/sites", token, map[string]string{
		"slug":   slug,
		"source": source,
	}, &site, http.StatusCreated, http.StatusOK)
	return site, status, err
}

// KinPinRegisterSite calls POST /api/v1/sites to register a site.
func (c *Client) KinPinRegisterSite(server, token, slug, source string) (KinPinSite, error) {
	site, _, err := c.kinpinRegisterSite(server, token, slug, source)
	return site, err
}

// KinPinSiteStatus calls GET /api/v1/sites/{slug}.
func (c *Client) KinPinSiteStatus(server, token, slug string) (KinPinSite, error) {
	return c.KinPinSiteStatusContext(context.Background(), server, token, slug)
}

func (c *Client) KinPinSiteStatusContext(ctx context.Context, server, token, slug string) (KinPinSite, error) {
	origin, err := KinPinServerOrigin(server)
	if err != nil {
		return KinPinSite{}, err
	}
	if !validToken(token) {
		return KinPinSite{}, errors.New("KinPin 管理令牌无效")
	}
	if !ValidKinPinSlug(slug) {
		return KinPinSite{}, errors.New("KinPin 站点标识（slug）无效")
	}
	var site KinPinSite
	_, err = c.kinpinDoContext(ctx, http.MethodGet, origin+"/api/v1/sites/"+url.PathEscape(slug), token, nil, &site, http.StatusOK)
	return site, err
}

// KinPinSyncSite calls POST /api/v1/sites/{slug}/sync with an empty request body.
func (c *Client) KinPinSyncSite(server, token, slug string) (KinPinSite, error) {
	origin, err := KinPinServerOrigin(server)
	if err != nil {
		return KinPinSite{}, err
	}
	if !validToken(token) {
		return KinPinSite{}, errors.New("KinPin 管理令牌无效")
	}
	if !ValidKinPinSlug(slug) {
		return KinPinSite{}, errors.New("KinPin 站点标识（slug）无效")
	}
	var site KinPinSite
	_, err = c.kinpinDo(http.MethodPost, origin+"/api/v1/sites/"+url.PathEscape(slug)+"/sync", token, nil, &site, http.StatusAccepted)
	return site, err
}

// KinPinSyncer abstracts the KinPin client calls needed during publish/sync.
type KinPinSyncer interface {
	KinPinRegisterSite(server, token, slug, source string) (KinPinSite, error)
	KinPinSyncSite(server, token, slug string) (KinPinSite, error)
}

// SyncKinPinPublished registers (if not yet registered) and queues a sync on
// KinPin for the published site. Returns zero value and nil error when
// KinPin is not configured for siteID.
func SyncKinPinPublished(root, siteID, ipns, ens, cid string, syncer KinPinSyncer) (KinPinSite, error) {
	cfg, err := LoadConfig(root, siteID, "kinpin")
	if err != nil {
		return KinPinSite{}, err
	}
	if cfg.Token == "" {
		return KinPinSite{}, nil
	}
	source := strings.TrimSpace(cfg.KinPinSource)
	if source == "" {
		source = strings.TrimSpace(ipns)
	}
	if source == "" && strings.HasSuffix(strings.ToLower(strings.TrimSpace(ens)), ".eth") {
		source = strings.TrimSpace(ens)
	}
	if source == "" {
		return KinPinSite{}, errors.New("缺少站点 IPNS 或 ENS 来源，请先发布站点")
	}

	site, err := syncer.KinPinSyncSite(cfg.Server, cfg.Token, cfg.Name)
	if err != nil {
		var apiErr *KinPinAPIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			if c, ok := syncer.(*Client); ok {
				var status int
				site, status, err = c.kinpinRegisterSite(cfg.Server, cfg.Token, cfg.Name, source)
				if err != nil {
					return KinPinSite{}, err
				}
				if status == http.StatusOK {
					if synced, syncErr := c.KinPinSyncSite(cfg.Server, cfg.Token, cfg.Name); syncErr == nil {
						site = synced
					} else if KinPinEndpointGone(syncErr) {
						return KinPinSite{}, syncErr
					}
				}
			} else {
				site, err = syncer.KinPinRegisterSite(cfg.Server, cfg.Token, cfg.Name, source)
				if err != nil {
					return KinPinSite{}, err
				}
			}
		} else {
			return KinPinSite{}, err
		}
	}

	updated := cfg
	if site.URL != "" {
		updated.LastURL = site.URL
	}
	if cid != "" {
		updated.LastCID = cid
	}
	if updated.KinPinSource == "" && site.Source != "" {
		updated.KinPinSource = site.Source
	}
	if ValidKinPinPeerID(site.SwarmPeerID) {
		updated.KinPinSwarmPeerID = site.SwarmPeerID
	}
	if updated != cfg {
		_ = SaveConfig(root, siteID, "kinpin", updated)
	}
	return site, nil
}
