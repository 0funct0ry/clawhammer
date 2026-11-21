import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { Router } from "./router/Router";
import { applyTheme, getTheme } from "./lib/theme";
import "./index.css";

applyTheme(getTheme());
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Router>
      <App />
    </Router>
  </StrictMode>,
);
