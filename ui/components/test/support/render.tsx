import type { ReactElement } from "react";
import { render } from "@testing-library/react";
import type { PreferenceStore } from "@pressroom/theme";
import { ThemeProvider } from "@pressroom/theme/web";

/** Renders inside ThemeProvider with the scheme fixed. */
export function renderThemed(ui: ReactElement, opts: { scheme?: "light" | "dark" } = {}) {
  const store: PreferenceStore = { get: () => opts.scheme ?? "light", set: () => {} };
  return render(<ThemeProvider store={store}>{ui}</ThemeProvider>);
}

/** Computed CSS of an element, following var() chains and turning rgb() into hex. */
export function css(el: Element, prop: string): string {
  const cs = getComputedStyle(el);
  let v = cs.getPropertyValue(prop).trim();
  for (let i = 0; i < 10; i++) {
    const m = v.match(/^var\((--[\w-]+)(?:,\s*(.*))?\)$/);
    if (!m) break;
    v = cs.getPropertyValue(m[1]).trim() || (m[2] ?? "");
  }
  const rgb = v.match(/^rgba?\((\d+),\s*(\d+),\s*(\d+)/);
  if (rgb)
    return (
      "#" +
      rgb
        .slice(1, 4)
        .map((n) => Number(n).toString(16).padStart(2, "0"))
        .join("")
    );
  return v.toLowerCase();
}
