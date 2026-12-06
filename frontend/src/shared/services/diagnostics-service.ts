import type {
  FrontendEventInput,
  FrontendFailureInput,
} from "../../../bindings/jarvis/internal/transport/wails";
import { DiagnosticsFacade } from "../../../bindings/jarvis/internal/transport/wails";

export type FrontendWindow = "pet" | "chat" | "settings";
export type FrontendFailureKind =
  "render_error" | "unhandled_error" | "unhandled_rejection";

export function reportFrontendFailure(
  windowName: FrontendWindow,
  kind: FrontendFailureKind,
): Promise<void> {
  const input: FrontendFailureInput = { window: windowName, kind };
  return DiagnosticsFacade.ReportFrontendFailure(input);
}

export function reportFrontendEvent(kind: "pet_long_press"): Promise<void> {
  const input: FrontendEventInput = { kind };
  return DiagnosticsFacade.ReportFrontendEvent(input);
}
