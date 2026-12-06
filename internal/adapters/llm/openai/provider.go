package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"jarvis/internal/domain"
)

const (
	responseHeaderTimeout = 30 * time.Second
	streamIdleTimeout     = 60 * time.Second
	maxErrorBodyBytes     = 64 * 1024
	maxSSELineBytes       = 2 * 1024 * 1024
)

var errStreamIdle = errors.New("provider stream idle timeout")

type Provider struct {
	profile domain.ProviderProfile
	apiKey  string
	client  *http.Client
}

func NewProvider(profile domain.ProviderProfile, apiKey string) *Provider {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: responseHeaderTimeout,
		ExpectContinueTimeout: time.Second,
	}
	return &Provider{
		profile: profile,
		apiKey:  apiKey,
		client: &http.Client{
			Transport:     transport,
			CheckRedirect: checkProviderRedirect,
		},
	}
}

func NewProviderWithClient(
	profile domain.ProviderProfile,
	apiKey string,
	client *http.Client,
) *Provider {
	securedClient := *client
	securedClient.CheckRedirect = checkProviderRedirect
	return &Provider{profile: profile, apiKey: apiKey, client: &securedClient}
}

func (p *Provider) StreamReply(
	ctx context.Context,
	messages []domain.Message,
	emit func(delta string) error,
) error {
	type requestMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	requestMessages := make([]requestMessage, 0, len(messages))
	for _, message := range messages {
		if message.Content == "" {
			continue
		}
		requestMessages = append(requestMessages, requestMessage{
			Role:    string(message.Role),
			Content: message.Content,
		})
	}

	payload := struct {
		Model    string           `json:"model"`
		Messages []requestMessage `json:"messages"`
		Stream   bool             `json:"stream"`
	}{
		Model:    p.profile.Model,
		Messages: requestMessages,
		Stream:   true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return domain.NewError(domain.CodeInternal, "构建模型请求失败", false, err)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		chatCompletionsURL(p.profile.BaseURL),
		bytes.NewReader(body),
	)
	if err != nil {
		return domain.NewError(domain.CodeInvalidConfig, "模型服务地址无效", false, err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "text/event-stream")
	if p.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	response, err := p.client.Do(request)
	if err != nil {
		return mapRequestError(ctx, err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return mapStatusError(response)
	}

	return streamResponse(ctx, response.Body, emit)
}

func chatCompletionsURL(baseURL string) string {
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.HasSuffix(baseURL, "/chat/completions") {
		return baseURL
	}
	return baseURL + "/chat/completions"
}

func mapRequestError(ctx context.Context, err error) error {
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return context.Canceled
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return domain.NewError(domain.CodeTimeout, "模型请求超时", true, err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return domain.NewError(domain.CodeTimeout, "连接模型服务超时", true, err)
	}
	return domain.NewError(domain.CodeNetworkUnavailable, "无法连接模型服务", true, err)
}

func checkProviderRedirect(request *http.Request, via []*http.Request) error {
	if len(via) == 0 {
		return errors.New("provider redirect has no original request")
	}
	if len(via) >= 10 {
		return errors.New("provider redirect limit exceeded")
	}
	if request.URL.User != nil {
		return errors.New("provider redirect contains user information")
	}

	original := via[0].URL
	if !sameURLOrigin(original, request.URL) {
		request.Header.Del("Authorization")
		return fmt.Errorf(
			"provider redirect changed origin from %s to %s",
			original.Host,
			request.URL.Host,
		)
	}
	return nil
}

func sameURLOrigin(left, right *url.URL) bool {
	return strings.EqualFold(effectiveURLOrigin(left), effectiveURLOrigin(right))
}

func effectiveURLOrigin(value *url.URL) string {
	port := value.Port()
	if port == "" {
		switch strings.ToLower(value.Scheme) {
		case "http":
			port = "80"
		case "https":
			port = "443"
		}
	}
	return strings.ToLower(value.Scheme) + "://" +
		strings.ToLower(value.Hostname()) + ":" + port
}

func mapStatusError(response *http.Response) error {
	_, _ = io.Copy(
		io.Discard,
		io.LimitReader(response.Body, maxErrorBodyBytes),
	)

	switch response.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return domain.NewError(domain.CodeAuthentication, "模型服务认证失败，请检查 API Key", false, nil)
	case http.StatusTooManyRequests:
		return domain.NewError(domain.CodeRateLimited, "模型服务请求过于频繁，请稍后重试", true, nil)
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return domain.NewError(domain.CodeTimeout, "模型服务响应超时", true, nil)
	case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity:
		return domain.NewError(domain.CodeProviderRejected, "模型服务拒绝了请求，请检查地址和模型名称", false, nil)
	default:
		if response.StatusCode >= 500 {
			return domain.NewError(domain.CodeProviderUnavailable, "模型服务暂时不可用", true, nil)
		}
		return domain.NewError(
			domain.CodeProviderRejected,
			fmt.Sprintf("模型服务返回了 HTTP %d", response.StatusCode),
			false,
			nil,
		)
	}
}

func streamResponse(
	parent context.Context,
	body io.Reader,
	emit func(delta string) error,
) error {
	streamContext, cancel := context.WithCancelCause(parent)
	defer cancel(nil)

	timer := time.AfterFunc(streamIdleTimeout, func() {
		cancel(errStreamIdle)
	})
	defer timer.Stop()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxSSELineBytes)
	hasContent := false

	for scanner.Scan() {
		timer.Reset(streamIdleTimeout)
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}

		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return domain.NewError(domain.CodeProviderRejected, "模型返回了无法解析的数据", false, err)
		}
		if chunk.Error != nil {
			return domain.NewError(domain.CodeProviderRejected, "模型服务返回错误", false, nil)
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content == "" {
				continue
			}
			hasContent = true
			if err := emit(choice.Delta.Content); err != nil {
				return err
			}
		}
	}

	if errors.Is(context.Cause(streamContext), errStreamIdle) {
		return domain.NewError(domain.CodeTimeout, "模型长时间没有返回内容", true, errStreamIdle)
	}
	if parent.Err() != nil {
		return parent.Err()
	}
	if err := scanner.Err(); err != nil {
		return domain.NewError(domain.CodeNetworkUnavailable, "模型流式响应中断", true, err)
	}
	if !hasContent {
		return domain.NewError(domain.CodeProviderRejected, "模型服务没有返回内容", false, nil)
	}
	return nil
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}
