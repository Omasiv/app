import type { ReactElement } from "react";
import { render } from "@testing-library/react";
import { CommandProvider } from "@pressroom/commands";
import type { PreferenceStore } from "@pressroom/theme";
import { ThemeProvider } from "@pressroom/theme/web";

const store: PreferenceStore = { get: () => "light", set: () => {} };

/** Renders a screen on its own, with the theme and the command registry App normally provides. */
export function renderScreen(ui: ReactElement) {
  return render(ui, {
    wrapper: ({ children }) => (
      <ThemeProvider store={store}>
        <CommandProvider>{children}</CommandProvider>
      </ThemeProvider>
    ),
  });
}
