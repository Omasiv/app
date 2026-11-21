import { expect } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";

/** Renders the app and opens the first site from Home, where the app starts. */
export async function renderApp(ui: ReactElement) {
  const result = render(ui);
  const main = await screen.findByRole("main");
  await within(main).findAllByRole("list");
  const card = await waitFor(() => {
    const el =
      main.querySelector<HTMLElement>('[data-site="site1"]') ??
      main.querySelector<HTMLElement>("[data-site]");
    if (!el) throw new Error("no site card yet");
    return el;
  });
  await userEvent.setup().click(card);
  // The router commits the move a moment later: wait until Home is gone.
  await waitFor(() => expect(main.querySelector("[data-site]")).toBeNull());
  return result;
}
