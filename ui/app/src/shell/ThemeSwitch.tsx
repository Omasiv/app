import type { ThemeMode } from "@pressroom/theme";
import { useThemeMode } from "@pressroom/theme/web";
import { Seg } from "../settings/ss";

const MODES: { id: ThemeMode; label: string }[] = [
  { id: "system", label: "System" },
  { id: "light", label: "Light" },
  { id: "dark", label: "Dark" },
];

/** Light, dark or follow the system, one click each; saved on this device. */
export function ThemeSwitch() {
  const { mode, setMode } = useThemeMode();
  return <Seg label="Theme" value={mode} options={MODES} onChange={setMode} />;
}
