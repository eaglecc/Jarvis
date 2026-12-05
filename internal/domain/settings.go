package domain

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"
)

const DefaultProviderProfileID = "default"

var ErrProviderProfileNotFound = errors.New("provider profile not found")

type ProviderProfile struct {
	ID      string `json:"id"`
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
}

func (p ProviderProfile) IsConfigured() bool {
	return strings.TrimSpace(p.BaseURL) != "" && strings.TrimSpace(p.Model) != ""
}

func NormalizeProviderProfile(profile ProviderProfile) (ProviderProfile, error) {
	profile.ID = strings.TrimSpace(profile.ID)
	if profile.ID == "" {
		profile.ID = DefaultProviderProfileID
	}
	profile.BaseURL = strings.TrimRight(strings.TrimSpace(profile.BaseURL), "/")
	profile.Model = strings.TrimSpace(profile.Model)

	if profile.BaseURL == "" {
		return ProviderProfile{}, NewError(
			CodeInvalidConfig,
			"请填写模型服务地址",
			false,
			nil,
		)
	}
	if profile.Model == "" {
		return ProviderProfile{}, NewError(
			CodeInvalidConfig,
			"请填写模型名称",
			false,
			nil,
		)
	}
	if utf8.RuneCountInString(profile.Model) > 128 {
		return ProviderProfile{}, NewError(
			CodeInvalidConfig,
			"模型名称过长",
			false,
			nil,
		)
	}

	parsed, err := url.Parse(profile.BaseURL)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return ProviderProfile{}, NewError(
			CodeInvalidConfig,
			"模型服务地址格式无效",
			false,
			err,
		)
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return ProviderProfile{}, NewError(
			CodeInvalidConfig,
			"服务地址不能包含查询参数或锚点",
			false,
			nil,
		)
	}

	switch parsed.Scheme {
	case "https":
	case "http":
		if !isLoopbackHost(parsed.Hostname()) {
			return ProviderProfile{}, NewError(
				CodeInvalidConfig,
				"HTTP 只允许用于本机模型服务",
				false,
				nil,
			)
		}
	default:
		return ProviderProfile{}, NewError(
			CodeInvalidConfig,
			"模型服务地址必须使用 HTTPS，或使用本机回环 HTTP",
			false,
			nil,
		)
	}

	return profile, nil
}

func ProviderRequiresAPIKey(profile ProviderProfile) bool {
	parsed, err := url.Parse(profile.BaseURL)
	if err != nil {
		return true
	}
	return !isLoopbackHost(parsed.Hostname())
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type SettingsSnapshot struct {
	Profile    ProviderProfile
	HasAPIKey  bool
	Configured bool
}

type SaveProviderInput struct {
	BaseURL     string
	Model       string
	APIKey      string
	ClearAPIKey bool
}
