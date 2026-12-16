package nostrcomments

import (
	"errors"
	"net/url"
	"strings"
)

const DefaultRelay = "wss://kintalk.eachroot.com/"

type Config struct {
	Enabled bool   `json:"enabled"`
	Relay   string `json:"relay,omitempty"`
	Root    string `json:"root,omitempty"`
}

func (cfg Config) RelayURL() string {
	if relay := strings.TrimSpace(cfg.Relay); relay != "" {
		return relay
	}
	return DefaultRelay
}

func Normalize(cfg Config) (Config, error) {
	cfg.Relay, cfg.Root = strings.TrimSpace(cfg.Relay), strings.TrimSpace(cfg.Root)
	if cfg.Enabled {
		cfg.Relay = cfg.RelayURL()
	}
	if cfg.Relay != "" {
		if _, err := publicURL(cfg.Relay, "wss"); err != nil {
			return Config{}, errors.New("请输入有效的 wss:// 评论中继地址")
		}
	}
	if cfg.Root != "" {
		address, err := publicURL(cfg.Root, "https")
		if err != nil {
			return Config{}, errors.New("请输入有效的 HTTPS 评论标识根地址")
		}
		cfg.Root = strings.TrimRight(address.String(), "/") + "/"
	}
	return cfg, nil
}

func publicURL(value, scheme string) (*url.URL, error) {
	address, err := url.Parse(value)
	if err != nil || address.Scheme != scheme || address.Hostname() == "" || address.User != nil ||
		address.RawQuery != "" || address.ForceQuery || strings.Contains(value, "#") {
		return nil, errors.New("invalid public URL")
	}
	return address, nil
}

func (cfg Config) Topic(articleID string) string {
	return cfg.Root + url.PathEscape(strings.ToLower(articleID)) + "/"
}
