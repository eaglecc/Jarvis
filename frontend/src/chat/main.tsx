import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "../shared/styles/global.css";
import "./chat.css";
import { AppErrorBoundary } from "../shared/components/AppErrorBoundary";
import { installFrontendErrorReporting } from "../shared/diagnostics";
import { ChatApp } from "./ChatApp";

installFrontendErrorReporting("chat");
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppErrorBoundary windowName="chat">
      <ChatApp />
    </AppErrorBoundary>
  </StrictMode>,
);
