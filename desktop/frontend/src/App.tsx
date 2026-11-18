import { App as Pressroom } from "@pressroom/app";
import "@pressroom/app/src/styles/base.css";
import "@pressroom/app/src/styles/app.css";
import "@pressroom/forms/src/styles/forms.css";
import "@pressroom/editor/src/styles/editor.css";
import "./desktop.css";
import { System } from "@wailsio/runtime";
import { wailsBridge } from "./bridge/wails";

if (System.IsMac()) document.documentElement.dataset.platform = "mac";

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
  return <Pressroom bridge={wailsBridge} preferences={preferences} />;
}
