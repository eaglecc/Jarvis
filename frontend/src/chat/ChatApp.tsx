import { useEffect, useMemo, useReducer, useRef, useState } from "react";

import { ChatEventType } from "../../bindings/jarvis/internal/domain/models";
import { JarvisMark } from "../shared/components/JarvisMark";
import {
  cancelChat,
  getChatSnapshot,
  startChat,
  subscribeChat,
  subscribeConversationCleared,
} from "../shared/services/chat-service";
import { openAppWindow } from "../shared/services/window-service";
import {
  chatReducer,
  initialChatState,
  type ChatMessage,
} from "./chat-reducer";
import { MarkdownMessage } from "./MarkdownMessage";
import { createDeltaBatcher } from "./stream-batcher";

const MAX_MESSAGE_LENGTH = 12_000;

function createMessage(
  role: ChatMessage["role"],
  content: string,
  pending = false,
): ChatMessage {
  return {
    id: crypto.randomUUID(),
    role,
    content,
    createdAt: new Date().toISOString(),
    ...(pending ? { pending: true } : {}),
  };
}

function restoreMessage(message: {
  id: string;
  role: string;
  content: string;
  status: string;
  createdAt: string;
}): ChatMessage {
  const failed =
    message.status === "failed" || message.status === "interrupted";
  const cancelled = message.status === "cancelled";
  let content = message.content;
  if (!content && failed) {
    content =
      message.status === "interrupted"
        ? "上次回复因应用退出而中断。"
        : "这次回复没有成功生成。";
  } else if (!content && cancelled) {
    content = "已停止生成。";
  }

  return {
    id: message.id,
    role: message.role === "user" ? "user" : "assistant",
    content,
    createdAt: message.createdAt,
    pending: message.status === "streaming",
    failed,
    cancelled,
  };
}

export function ChatApp() {
  const [state, dispatch] = useReducer(chatReducer, initialChatState);
  const [draft, setDraft] = useState("");
  const [isStreaming, setIsStreaming] = useState(false);
  const messagesEnd = useRef<HTMLDivElement>(null);
  const activeRequestId = useRef<string | null>(null);
  const activeAssistantId = useRef<string | null>(null);
  const deltaBatcher = useMemo(
    () =>
      createDeltaBatcher({
        onFlush: (id, delta) => {
          dispatch({ type: "reply/delta", id, delta });
        },
      }),
    [],
  );

  useEffect(() => {
    messagesEnd.current?.scrollIntoView({ behavior: "smooth" });
  }, [state.messages]);

  useEffect(() => {
    let cancelled = false;
    void getChatSnapshot()
      .then((snapshot) => {
        if (cancelled || !snapshot.messages?.length) {
          return;
        }
        dispatch({
          type: "history/load",
          messages: snapshot.messages.map(restoreMessage),
        });
      })
      .catch((error: unknown) => {
        console.error("load conversation", error);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    const unsubscribe = subscribeConversationCleared(() => {
      deltaBatcher.discard();
      dispatch({ type: "history/reset" });
      setIsStreaming(false);
      activeAssistantId.current = null;
      activeRequestId.current = null;
    });
    return unsubscribe;
  }, [deltaBatcher]);

  useEffect(() => {
    const unsubscribe = subscribeChat((event) => {
      const assistantId = activeAssistantId.current;
      if (!assistantId) {
        return;
      }
      if (event.requestId !== activeRequestId.current) {
        return;
      }

      switch (event.type) {
        case ChatEventType.ChatStarted:
          break;
        case ChatEventType.ChatDelta:
          deltaBatcher.push(assistantId, event.delta ?? "");
          break;
        case ChatEventType.ChatCompleted:
          deltaBatcher.flush();
          dispatch({ type: "reply/complete", id: assistantId });
          setIsStreaming(false);
          activeAssistantId.current = null;
          activeRequestId.current = null;
          break;
        case ChatEventType.ChatCancelled:
          deltaBatcher.flush();
          dispatch({ type: "reply/cancel", id: assistantId });
          setIsStreaming(false);
          activeAssistantId.current = null;
          activeRequestId.current = null;
          break;
        case ChatEventType.ChatFailed:
          deltaBatcher.flush();
          dispatch({
            type: "reply/fail",
            id: assistantId,
            message: event.error?.message ?? "模型没有返回结果",
          });
          setIsStreaming(false);
          activeAssistantId.current = null;
          activeRequestId.current = null;
          break;
      }
    });
    return () => {
      unsubscribe();
      deltaBatcher.discard();
    };
  }, [deltaBatcher]);

  async function sendMessage() {
    const content = draft.trim();
    if (!content || isStreaming) {
      return;
    }

    const requestId = crypto.randomUUID();
    const user = createMessage("user", content);
    const assistant = createMessage("assistant", "", true);

    dispatch({ type: "request/start", user, assistant });
    setDraft("");
    setIsStreaming(true);
    activeAssistantId.current = assistant.id;
    activeRequestId.current = requestId;
    deltaBatcher.discard();

    try {
      await startChat({
        requestId,
        userMessageId: user.id,
        assistantMessageId: assistant.id,
        prompt: content,
      });
    } catch (error) {
      deltaBatcher.flush();
      dispatch({
        type: "reply/fail",
        id: assistant.id,
        message: error instanceof Error ? error.message : String(error),
      });
      setIsStreaming(false);
      activeAssistantId.current = null;
      activeRequestId.current = null;
    }
  }

  async function stopGeneration() {
    const requestId = activeRequestId.current;
    if (!requestId) {
      return;
    }
    await cancelChat(requestId);
  }

  function handleKeyDown(event: React.KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      void sendMessage();
    }
  }

  return (
    <main className="chat-shell">
      <header className="chat-header">
        <div className="chat-identity">
          <JarvisMark size="medium" />
          <div>
            <h1>Jarvis</h1>
            <p>
              <span className="chat-online" />
              桌面伙伴 · AI 对话
            </p>
          </div>
        </div>
        <button
          aria-label="打开设置"
          className="chat-icon-button"
          onClick={() => void openAppWindow("settings")}
          type="button"
        >
          <svg aria-hidden="true" viewBox="0 0 24 24">
            <path d="M12 8.25A3.75 3.75 0 1 0 12 15.75 3.75 3.75 0 0 0 12 8.25Zm8.25 3.75c0 .43-.03.85-.1 1.25l2.02 1.58-2 3.46-2.4-.97a8.3 8.3 0 0 1-2.17 1.25l-.36 2.56h-4l-.36-2.56a8.3 8.3 0 0 1-2.17-1.25l-2.4.97-2-3.46L6.33 13.25a8.36 8.36 0 0 1 0-2.5L4.31 9.17l2-3.46 2.4.97a8.3 8.3 0 0 1 2.17-1.25l.36-2.56h4l.36 2.56a8.3 8.3 0 0 1 2.17 1.25l2.4-.97 2 3.46-2.02 1.58c.07.4.1.82.1 1.25Z" />
          </svg>
        </button>
      </header>

      <section aria-label="对话记录" className="chat-messages">
        {state.messages.map((message) => (
          <article
            className={`message message--${message.role} ${
              message.failed ? "message--failed" : ""
            } ${message.cancelled ? "message--cancelled" : ""}`}
            key={message.id}
          >
            {message.role === "assistant" && <JarvisMark />}
            <div className="message__bubble">
              {message.pending && !message.content ? (
                <span className="typing-indicator" aria-label="Jarvis 正在思考">
                  <i />
                  <i />
                  <i />
                </span>
              ) : message.role === "assistant" ? (
                <MarkdownMessage content={message.content} />
              ) : (
                <p>{message.content}</p>
              )}
              {message.failed && (
                <button
                  className="message__settings-button"
                  onClick={() => void openAppWindow("settings")}
                  type="button"
                >
                  打开设置
                </button>
              )}
            </div>
          </article>
        ))}
        <div ref={messagesEnd} />
      </section>

      <footer className="composer-wrap">
        <div className="composer">
          <textarea
            aria-label="给 Jarvis 发消息"
            disabled={isStreaming}
            maxLength={MAX_MESSAGE_LENGTH}
            onChange={(event) => setDraft(event.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={
              isStreaming ? "Jarvis 正在回复…" : "和 Jarvis 说点什么"
            }
            rows={2}
            value={draft}
          />
          {isStreaming ? (
            <button
              aria-label="停止生成"
              className="composer__send composer__send--stop"
              onClick={() => void stopGeneration()}
              type="button"
            >
              <span />
            </button>
          ) : (
            <button
              aria-label="发送消息"
              className="composer__send"
              disabled={!draft.trim()}
              onClick={() => void sendMessage()}
              type="button"
            >
              <svg aria-hidden="true" viewBox="0 0 24 24">
                <path d="m4 12 15-7-4.8 14-2.9-5.2L4 12Zm7.3 1.8L17 7l-7.1 9.8" />
              </svg>
            </button>
          )}
        </div>
        <p className="composer-note">Enter 发送，Shift + Enter 换行</p>
      </footer>
    </main>
  );
}
