import { LinkFacade } from "../../../bindings/jarvis/internal/transport/wails";

export function openExternalURL(value: string): Promise<void> {
  return LinkFacade.OpenExternalURL(value);
}
