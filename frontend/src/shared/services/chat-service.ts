import { Events } from "@wailsio/runtime";

import { JarvisChat } from "../../../bindings/events";
import type { ChatEvent } from "../../../bindings/jarvis/internal/domain/models";
import { ChatFacade } from "../../../bindings/jarvis/internal/transport/wails";

export function subscribeChat(onEvent: (event: ChatEvent) => void): () => void {
  return Events.On(JarvisChat, (event) => {
    onEvent(event.data);
  });
}

export function startChat(prompt: string): Promise<string> {
  return ChatFacade.StartChat(prompt);
}

export function cancelChat(requestId: string): Promise<void> {
  return ChatFacade.CancelChat(requestId);
}
