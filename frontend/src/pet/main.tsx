import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "../shared/styles/global.css";
import "./pet.css";
import { AppErrorBoundary } from "../shared/components/AppErrorBoundary";
import { installFrontendErrorReporting } from "../shared/diagnostics";
import { PetApp } from "./PetApp";

installFrontendErrorReporting("pet");
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppErrorBoundary windowName="pet">
      <PetApp />
    </AppErrorBoundary>
  </StrictMode>,
);
