package demo

import (
	"context"
	"fmt"
	"time"
)

type ChatProvider struct{}

func (p *ChatProvider) StreamReply(
	ctx context.Context,
	prompt string,
	emit func(delta string) error,
) error {
	reply := fmt.Sprintf(
		"我收到啦：「%s」。这是 Go 后端的本地演示回复。宠物窗口、Wails 事件和 React 流式消息链路已经接通，下一步会替换为真实的 OpenAI 兼容适配器。",
		prompt,
	)

	runes := []rune(reply)
	for start := 0; start < len(runes); start += 3 {
		end := min(start+3, len(runes))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(90 * time.Millisecond):
			if err := emit(string(runes[start:end])); err != nil {
				return err
			}
		}
	}

	return nil
}
