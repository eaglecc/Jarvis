import type { ChatRole } from "../shared/contracts/chat";

export interface ChatMessage {
  id: string;
  role: ChatRole;
  content: string;
  createdAt: string;
  pending?: boolean;
  failed?: boolean;
  cancelled?: boolean;
}

export interface ChatState {
  messages: ChatMessage[];
}

export type ChatAction =
  | { type: "request/start"; user: ChatMessage; assistant: ChatMessage }
  | { type: "reply/delta"; id: string; delta: string }
  | { type: "reply/complete"; id: string }
  | { type: "reply/fail"; id: string; message: string }
  | { type: "reply/cancel"; id: string }
  | { type: "history/load"; messages: ChatMessage[] }
  | { type: "history/reset" };

const welcomeMessage: ChatMessage = {
  id: "welcome",
  role: "assistant",
  content: "我在。今天想一起做什么？",
  createdAt: new Date(0).toISOString(),
};

export const initialChatState: ChatState = {
  messages: [welcomeMessage],
};

export function chatReducer(state: ChatState, action: ChatAction): ChatState {
  switch (action.type) {
    case "request/start":
      return {
        messages: [...state.messages, action.user, action.assistant],
      };
    case "reply/delta":
      return {
        messages: state.messages.map((message) =>
          message.id === action.id
            ? { ...message, content: message.content + action.delta }
            : message,
        ),
      };
    case "reply/complete":
      return {
        messages: state.messages.map((message) =>
          message.id === action.id ? { ...message, pending: false } : message,
        ),
      };
    case "reply/fail":
      return {
        messages: state.messages.map((message) =>
          message.id === action.id
            ? {
                ...message,
                content:
                  message.content || `暂时没有连接上模型：${action.message}`,
                pending: false,
                failed: true,
              }
            : message,
        ),
      };
    case "reply/cancel":
      return {
        messages: state.messages.map((message) =>
          message.id === action.id
            ? {
                ...message,
                content: message.content || "已停止生成。",
                pending: false,
                cancelled: true,
              }
            : message,
        ),
      };
    case "history/load":
      return {
        messages: [welcomeMessage, ...action.messages],
      };
    case "history/reset":
      return initialChatState;
  }
}
