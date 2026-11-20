import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";

/** Renders the app and opens the first site from Home, where the app starts. */
export async function renderApp(ui: ReactElement) {
  const result = render(ui);
  const main = await screen.findByRole("main");
  await within(main).findAllByRole("list");
  const card = await waitFor(() => {
    const el = main.querySelector<HTMLElement>(".pr-site-open");
    if (!el) throw new Error("no site card yet");
    return el;
  });
  await userEvent.setup().click(card);
  return result;
}
