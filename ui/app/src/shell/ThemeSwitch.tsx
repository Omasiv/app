import { Segmented } from "@pressroom/components";
import type { ThemeMode } from "@pressroom/theme";
import { useThemeMode } from "@pressroom/theme/web";

const MODES: { value: ThemeMode; label: string }[] = [
  { value: "system", label: "System" },
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
];

/** Light, dark or follow the system, one click each; saved on this device. */
export function ThemeSwitch() {
  const { mode, setMode } = useThemeMode();
  return <Segmented compact label="Theme" value={mode} options={MODES} onChange={setMode} />;
}
