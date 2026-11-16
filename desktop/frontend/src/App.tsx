import { App as Pressroom } from "@pressroom/app";
import "@pressroom/app/src/tokens.css";
import "@pressroom/app/src/app.css";
import "@pressroom/forms/src/forms.css";
import "@pressroom/editor/src/editor.css";
import { wailsBridge } from "./bridge/wails";

export default function App() {
  return <Pressroom bridge={wailsBridge} />;
}
