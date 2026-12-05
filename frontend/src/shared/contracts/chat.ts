export type ChatRole = "assistant" | "user";

export interface ChatStreamEvent {
  type: "started" | "delta" | "completed" | "error";
  requestId: string;
  delta?: string;
  message?: string;
}

export interface SendChatRequest {
  requestId: string;
  message: string;
}
