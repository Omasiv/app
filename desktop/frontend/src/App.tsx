import { lazy, Suspense } from "react";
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

// The main shell is its own chunk, loaded only for the main window: the capture window (ADR 0076)
// runs this same entry at /?window=capture and needs only the small capture editor.
const Omasiv = lazy(() => import("@omasiv/app").then((m) => ({ default: m.App })));
// The other two windows load only their own code: the main window never needs them.
const CaptureWindow = lazy(() =>
  import("@omasiv/app/src/capture").then((m) => ({ default: m.CaptureWindow })),
);
const EditorWindow = lazy(() =>
  import("@omasiv/app/src/media/EditorWindow").then((m) => ({ default: m.EditorWindow })),
);

export default function App() {
  // A path other than / is a 404 in the release build, so the capture view is picked by a query.
  const view = new URLSearchParams(window.location.search).get("window");
  if (view === "capture") {
    return (
      <Suspense fallback={null}>
        <CaptureWindow bridge={wailsBridge} preferences={preferences} />
      </Suspense>
    );
  }
  // The image editor window (desktop/imageeditor) edits the image the main window handed over.
  if (view === "image-editor") {
    return (
      <Suspense fallback={null}>
        <EditorWindow bridge={wailsBridge} preferences={preferences} />
      </Suspense>
    );
  }
  return (
    <Suspense fallback={null}>
      <Omasiv bridge={wailsBridge} preferences={preferences} dev={import.meta.env.DEV} />
    </Suspense>
  );
}
