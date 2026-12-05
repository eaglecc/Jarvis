import { describe, expect, it } from "vitest";

import type { ChatMessage } from "./chat-reducer";
import { chatReducer, initialChatState } from "./chat-reducer";

function startRequest() {
  const user: ChatMessage = {
    id: "user-1",
    role: "user",
    content: "你好",
    createdAt: "2026-01-01T00:00:00.000Z",
  };
  const assistant: ChatMessage = {
    id: "assistant-1",
    role: "assistant",
    content: "",
    createdAt: "2026-01-01T00:00:00.000Z",
    pending: true,
  };

  return chatReducer(initialChatState, {
    type: "request/start",
    user,
    assistant,
  });
}

describe("chatReducer", () => {
  it("appends the user message and an assistant placeholder", () => {
    const state = startRequest();
    expect(state.messages).toHaveLength(3);
    expect(state.messages.at(-1)?.pending).toBe(true);
  });

  it("accumulates streamed deltas into the matching reply", () => {
    const started = startRequest();
    const first = chatReducer(started, {
      type: "reply/delta",
      id: "assistant-1",
      delta: "你",
    });
    const second = chatReducer(first, {
      type: "reply/delta",
      id: "assistant-1",
      delta: "好",
    });

    expect(second.messages.at(-1)?.content).toBe("你好");
  });

  it("marks a failed reply without leaving it pending", () => {
    const failed = chatReducer(startRequest(), {
      type: "reply/fail",
      id: "assistant-1",
      message: "timeout",
    });

    expect(failed.messages.at(-1)).toMatchObject({
      pending: false,
      failed: true,
    });
  });

  it("marks a cancelled reply without losing partial content", () => {
    const started = startRequest();
    const partial = chatReducer(started, {
      type: "reply/delta",
      id: "assistant-1",
      delta: "部分回复",
    });
    const cancelled = chatReducer(partial, {
      type: "reply/cancel",
      id: "assistant-1",
    });

    expect(cancelled.messages.at(-1)).toMatchObject({
      content: "部分回复",
      pending: false,
      cancelled: true,
    });
  });

  it("replaces the message list when history is loaded", () => {
    const state = chatReducer(initialChatState, {
      type: "history/load",
      messages: [
        {
          id: "user-history",
          role: "user",
          content: "历史消息",
          createdAt: "2026-01-01T00:00:00.000Z",
        },
      ],
    });

    expect(state.messages).toHaveLength(2);
    expect(state.messages[0].id).toBe("welcome");
    expect(state.messages[1].id).toBe("user-history");
  });

  it("shows a fallback when an empty reply is cancelled", () => {
    const cancelled = chatReducer(startRequest(), {
      type: "reply/cancel",
      id: "assistant-1",
    });

    expect(cancelled.messages.at(-1)).toMatchObject({
      content: "已停止生成。",
      cancelled: true,
    });
  });
});
