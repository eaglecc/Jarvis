package domain

import (
	"net/url"
	"strings"
)

const maxExternalURLLength = 4096

func NormalizeExternalURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > maxExternalURLLength {
		return "", NewError(CodeInvalidConfig, "链接地址无效", false, nil)
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return "", NewError(CodeInvalidConfig, "链接地址无效", false, err)
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", NewError(CodeInvalidConfig, "链接协议不受支持", false, nil)
	}
	return parsed.String(), nil
}
