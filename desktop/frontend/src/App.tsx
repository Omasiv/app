import { App as Pressroom } from "@pressroom/app";
import "@pressroom/app/src/styles/tokens.css";
import "@pressroom/app/src/styles/app.css";
import "@pressroom/forms/src/forms.css";
import "@pressroom/editor/src/editor.css";
import "./desktop.css";
import { System } from "@wailsio/runtime";
import { wailsBridge } from "./bridge/wails";

if (System.IsMac()) document.documentElement.dataset.platform = "mac";

export default function App() {
  return <Pressroom bridge={wailsBridge} />;
}
