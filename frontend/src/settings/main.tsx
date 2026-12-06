import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "../shared/styles/global.css";
import "./settings.css";
import { AppErrorBoundary } from "../shared/components/AppErrorBoundary";
import { installFrontendErrorReporting } from "../shared/diagnostics";
import { SettingsApp } from "./SettingsApp";

installFrontendErrorReporting("settings");
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppErrorBoundary windowName="settings">
      <SettingsApp />
    </AppErrorBoundary>
  </StrictMode>,
);
