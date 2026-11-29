import type { ReactElement } from "react";
import { render } from "@testing-library/react";
import { CommandProvider } from "@omasiv/commands";
import { PaletteProvider } from "@omasiv/palette";
import type { PreferenceStore } from "@omasiv/theme";
import { ThemeProvider } from "@omasiv/theme/web";
import { ToastProvider } from "@omasiv/components";

const store: PreferenceStore = { get: () => "light", set: () => {} };

/** Renders a screen on its own, with the theme and the command registry App normally provides. */
export function renderScreen(ui: ReactElement) {
  return render(ui, {
    wrapper: ({ children }) => (
      <ThemeProvider store={store}>
        <ToastProvider>
          <CommandProvider>
            <PaletteProvider>{children}</PaletteProvider>
          </CommandProvider>
        </ToastProvider>
      </ThemeProvider>
    ),
  });
}
