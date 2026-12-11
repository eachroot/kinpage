package services

import (
	"errors"
	"slices"
)

type DeploymentRunner interface {
	Cloudflare(dir string, cfg Config) (string, error)
	SSH(dir string, cfg Config) error
}
type NetworkDeploymentRunner struct{}

func (NetworkDeploymentRunner) Cloudflare(dir string, cfg Config) (string, error) {
	return NewCloudflareClient().Deploy(dir, cfg.Server, cfg.Name, cfg.Token)
}
func (NetworkDeploymentRunner) SSH(dir string, cfg Config) error {
	return DeployRsync(dir, cfg.Name, cfg.Server, cfg.DeleteRemote)
}

type PublicationTarget struct {
	Kind, Title string
	deploy      func(DeploymentRunner, string, Config) (string, error)
}

var publicationTargets = [...]PublicationTarget{
	{Kind: "ssh", Title: "SSH / rsync", deploy: func(runner DeploymentRunner, dir string, cfg Config) (string, error) {
		return "", runner.SSH(dir, cfg)
	}},
	{Kind: "cloudflare", Title: "Cloudflare Pages", deploy: DeploymentRunner.Cloudflare},
}

func PublicationTargets() []PublicationTarget { return slices.Clone(publicationTargets[:]) }

func FindPublicationTarget(kind string) (PublicationTarget, bool) {
	for _, target := range publicationTargets {
		if target.Kind == kind {
			return target, true
		}
	}
	return PublicationTarget{}, false
}

// DeployConfigured persists an uncertainty marker before a remote side effect.
// Automatic retries stop until an explicit user-triggered retry resolves it.
func (target PublicationTarget) DeployConfigured(root, siteID, dir string, force bool, runner DeploymentRunner) (string, error) {
	if target.deploy == nil {
		return "", errors.New("发布目标无效")
	}
	kind := target.Kind
	cfg, err := LoadConfig(root, siteID, kind)
	if err != nil {
		return "", err
	}
	if cfg.Token == "" {
		return "", errors.New("请先配置发布目标")
	}
	if cfg.PendingCID != "" && !force {
		return "", errors.New("上次发布结果不确定，请检查目标后手动重试")
	}
	cfg.PendingCID = "uncertain"
	if err = SaveConfig(root, siteID, kind, cfg); err != nil {
		return "", err
	}
	result, err := target.deploy(runner, dir, cfg)
	if err != nil {
		return "", err
	}
	cfg.PendingCID = ""
	if result != "" {
		cfg.LastURL = result
	}
	if err = SaveConfig(root, siteID, kind, cfg); err != nil {
		return result, errors.New("远程发布已完成，但本地状态保存失败，请检查目标后重试")
	}
	return result, nil
}
