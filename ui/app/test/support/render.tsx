import type { ReactElement } from "react";
import { render } from "@testing-library/react";
import { CommandProvider } from "@pressroom/commands";

/** Renders a screen on its own, with the command registry App normally provides. */
export function renderScreen(ui: ReactElement) {
  return render(ui, { wrapper: CommandProvider });
}
