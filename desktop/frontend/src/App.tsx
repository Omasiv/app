import { App as Pressroom } from "@pressroom/app";
import "@pressroom/app/src/styles/base.css";
import "@pressroom/app/src/styles/app.css";
import "@pressroom/components/src/styles/components.css";
import "@pressroom/forms/src/styles/forms.css";
import "@pressroom/editor/src/styles/editor.css";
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

import type { PreferenceStore } from "@pressroom/theme";

// Per-device preferences. Storage can be blocked or full: then a choice lasts until reload.
const preferences: PreferenceStore = {
  get: (k) => {
    try {
      return localStorage.getItem(`pressroom.${k}`);
    } catch {
      return null;
    }
  },
  set: (k, v) => {
    try {
      localStorage.setItem(`pressroom.${k}`, v);
    } catch {
      // not kept
    }
  },
};

export default function App() {
  return <Pressroom bridge={wailsBridge} preferences={preferences} dev={import.meta.env.DEV} />;
}
