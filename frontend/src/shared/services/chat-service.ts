import { Events } from "@wailsio/runtime";

import {
  JarvisChat,
  JarvisConversationCleared,
} from "../../../bindings/events";
import type { ChatEvent } from "../../../bindings/jarvis/internal/domain/models";
import {
  ChatFacade,
  type ChatSnapshot,
  type StartChatInput,
} from "../../../bindings/jarvis/internal/transport/wails";

export function subscribeChat(onEvent: (event: ChatEvent) => void): () => void {
  return Events.On(JarvisChat, (event) => {
    onEvent(event.data);
  });
}

export function startChat(input: StartChatInput): Promise<string> {
  return ChatFacade.StartChat(input);
}

export function cancelChat(requestId: string): Promise<void> {
  return ChatFacade.CancelChat(requestId);
}

export function getChatSnapshot(): Promise<ChatSnapshot> {
  return ChatFacade.GetSnapshot();
}

export function clearConversation(): Promise<void> {
  return ChatFacade.ClearConversation();
}

export function subscribeConversationCleared(onClear: () => void): () => void {
  return Events.On(JarvisConversationCleared, () => {
    onClear();
  });
}
