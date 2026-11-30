import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { EventStreamProvider } from "./components/EventStreamProvider";
import { LiveStatusChip } from "./components/LiveStatusChip";
import { App } from "./App";
import { Router } from "./router/Router";
import { AuthGate } from "./shell/AuthGate";
import { applyTheme, getTheme } from "./lib/theme";
import "./index.css";

applyTheme(getTheme());
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Router>
      <AuthGate><EventStreamProvider><App /><LiveStatusChip /></EventStreamProvider></AuthGate>
    </Router>
  </StrictMode>,
);
