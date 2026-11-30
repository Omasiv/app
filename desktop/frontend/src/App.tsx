import { App as Omasiv, CaptureWindow } from "@omasiv/app";
import "@omasiv/app/src/styles/base.css";
import "@omasiv/app/src/styles/app.css";
import "@omasiv/components/src/styles/components.css";
import "@omasiv/forms/src/styles/forms.css";
import "@omasiv/editor/src/styles/editor.css";
import "./desktop.css";
import { System } from "@wailsio/runtime";
import { wailsBridge } from "./bridge/wails";

if (System.IsMac()) {
  const root = document.documentElement;
  root.dataset.platform = "mac";
  // In full screen the traffic lights hide until hover, so the room kept for them goes too.
  const sync = () => {
    const full = window.innerWidth >= screen.width && window.innerHeight >= screen.height - 1;
    if (full) root.dataset.fullscreen = "";
    else delete root.dataset.fullscreen;
  };
  window.addEventListener("resize", sync);
  sync();
}

import type { PreferenceStore } from "@omasiv/theme";

// Per-device preferences. Storage can be blocked or full: then a choice lasts until reload.
const preferences: PreferenceStore = {
  get: (k) => {
    try {
      return localStorage.getItem(`omasiv.${k}`);
    } catch {
      return null;
    }
  },
  set: (k, v) => {
    try {
      localStorage.setItem(`omasiv.${k}`, v);
    } catch {
      // not kept
    }
  },
};

export default function App() {
  // The capture hotkey's window loads this same bundle at /capture (ADR 0076): only the small
  // capture editor, with no shell around it.
  if (window.location.pathname === "/capture") {
    return <CaptureWindow bridge={wailsBridge} preferences={preferences} />;
  }
  return <Omasiv bridge={wailsBridge} preferences={preferences} dev={import.meta.env.DEV} />;
}
