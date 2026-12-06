import { WindowFacade } from "../../../bindings/jarvis/internal/transport/wails";

export type AppWindow = "chat" | "settings";

export function openAppWindow(window: AppWindow): Promise<void> {
  return window === "chat"
    ? WindowFacade.OpenChat()
    : WindowFacade.OpenSettings();
}

export function beginPetDrag(): Promise<void> {
  return WindowFacade.BeginPetDrag();
}
