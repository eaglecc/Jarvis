import {
  reportFrontendFailure,
  type FrontendFailureKind,
  type FrontendWindow,
} from "./services/diagnostics-service";

const reportedFailures = new Set<FrontendFailureKind>();

export function reportFrontendFailureOnce(
  windowName: FrontendWindow,
  kind: FrontendFailureKind,
) {
  if (reportedFailures.has(kind)) {
    return;
  }
  reportedFailures.add(kind);
  void reportFrontendFailure(windowName, kind).catch(() => {
    // Diagnostics must never cause a second user-facing failure.
  });
}

export function installFrontendErrorReporting(windowName: FrontendWindow) {
  const handleError = (event: ErrorEvent) => {
    if (event.error) {
      reportFrontendFailureOnce(windowName, "unhandled_error");
    }
  };
  const handleRejection = () => {
    reportFrontendFailureOnce(windowName, "unhandled_rejection");
  };

  globalThis.addEventListener("error", handleError);
  globalThis.addEventListener("unhandledrejection", handleRejection);
}
