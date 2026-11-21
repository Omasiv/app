import type { ThemeMode } from "@pressroom/theme";
import { useThemeMode } from "@pressroom/theme/web";

/** Light, dark or follow the system; saved on this device. */
export function ThemeSwitch() {
  const { mode, setMode } = useThemeMode();
  return (
    <select
      aria-label="Theme"
      title="Theme"
      value={mode}
      onChange={(e) => setMode(e.target.value as ThemeMode)}
    >
      <option value="system">System</option>
      <option value="light">Light</option>
      <option value="dark">Dark</option>
    </select>
  );
}
