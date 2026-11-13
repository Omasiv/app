import { VersionBadge } from "@pressroom/editor";
import { wailsBridge } from "./bridge/wails";

export default function App() {
  return (
    <main>
      <h1>pressroom</h1>
      <p>Desktop shell is running. <VersionBadge bridge={wailsBridge} /></p>
    </main>
  );
}
