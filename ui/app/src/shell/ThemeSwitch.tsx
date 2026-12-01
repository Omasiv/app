import { Badge, NavigationList, RowButton, Segmented } from "@omasiv/components";
import { paletteColors, type PaletteName, type Scheme, type ThemeMode } from "@omasiv/theme";
import { useThemeMode } from "@omasiv/theme/web";

const MODES: { value: ThemeMode; label: string }[] = [
  { value: "system", label: "System" },
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
];

const PALETTES: { value: PaletteName; label: string }[] = [
  { value: "default", label: "Default" },
  { value: "paper", label: "Paper" },
  { value: "slate", label: "Slate" },
  { value: "contrast", label: "Contrast" },
];

const SCHEMES: Scheme[] = ["light", "dark"];

/** One half of a palette's preview: the palette's panel with a title, a line and an accent. */
function Half({ palette, scheme }: { palette: PaletteName; scheme: Scheme }) {
  const c = paletteColors(palette, scheme);
  return (
    <span className="ts-half" style={{ background: c.panel, color: c.text }}>
      <span className="ts-bar ts-title" style={{ background: c.text }} />
      <span className="ts-bar" style={{ background: c.muted }} />
      <span className="ts-pill" style={{ background: c.accent }} />
    </span>
  );
}

/** Light, dark or follow the system, and a colour palette: a 2 by 2 grid, each card split light | dark. */
export function ThemeSwitch() {
  const { mode, setMode, palette, setPalette } = useThemeMode();
  return (
    <>
      <Segmented compact label="Theme" value={mode} options={MODES} onChange={setMode} />
      <NavigationList className="ts-palettes" itemSelector="button" columns={2}>
        {PALETTES.map(({ value, label }) => (
          <div key={value} className="ts-card">
            <RowButton
              appearance="card"
              pressed={palette === value}
              onPress={() => setPalette(value)}
            >
              <span className="ts-split" aria-hidden="true">
                {SCHEMES.map((s) => (
                  <Half key={s} palette={value} scheme={s} />
                ))}
              </span>
              <span className="ts-palette-name">
                {label}
                {palette === value && <Badge state="neutral">Current</Badge>}
              </span>
            </RowButton>
          </div>
        ))}
      </NavigationList>
    </>
  );
}
