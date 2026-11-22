import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { Router } from "./router/Router";
import { AuthGate } from "./shell/AuthGate";
import { applyTheme, getTheme } from "./lib/theme";
import "./index.css";

applyTheme(getTheme());
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Router>
      <AuthGate><App /></AuthGate>
    </Router>
  </StrictMode>,
);
