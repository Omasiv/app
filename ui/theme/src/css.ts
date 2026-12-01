import {
  fontSize,
  fonts,
  paletteColors,
  radius,
  shadows,
  space,
  type PaletteName,
  type Scheme,
} from "./tokens";

const kebab = (s: string) => s.replace(/[A-Z]/g, (m) => "-" + m.toLowerCase());

/**
 * The tokens as CSS custom properties for the stylesheets that predate
 * Tamagui: the design names (--panel, --hair, …) and the legacy names the
 * current CSS uses (--color-bg, --space-3, …).
 */
export function cssVariables(scheme: Scheme, palette: PaletteName = "default"): string {
  const c = paletteColors(palette, scheme);
  const vars: Record<string, string | number> = {};
  for (const [k, v] of Object.entries(c)) vars[`--${kebab(k)}`] = v;
  for (const [k, v] of Object.entries(shadows[scheme])) vars[`--${k}`] = v;
  Object.assign(vars, {
    "--color-bg": c.panel,
    "--color-surface": c.panel,
    "--color-text": c.text,
    "--color-muted": c.muted,
    "--color-border": c.line,
    "--color-accent": c.accent,
    "--color-accent-text": c.accentInk,
    "--color-danger": c.red,
    "--color-success": c.green,
    "--color-danger-bg": c.redBg,
    "--color-warning": c.amber,
    "--color-warning-bg": c.amberBg,
    "--color-focus": c.accent,
    "--radius-1": `${radius.input / 2}px`,
    "--radius-2": `${radius.input}px`,
    "--radius-panel": `${radius.panel}px`,
    "--radius-pill": `${radius.pill}px`,
    "--font-ui": fonts.ui,
    "--font-reading": fonts.reading,
    "--font-mono": fonts.mono,
    "--text-sm": `${fontSize.meta + 2}px`,
    "--text-md": `${fontSize.body + 2}px`,
    "--text-lg": `${fontSize.page}px`,
    "--text-xl": `${fontSize.display - 2}px`,
  });
  for (const [k, v] of Object.entries(space)) vars[`--space-${k}`] = `${v}px`;
  return Object.entries(vars)
    .map(([k, v]) => `${k}: ${v};`)
    .join("\n");
}
