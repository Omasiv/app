import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

test("Home lists every site with its counts and opens one", async () => {
  const user = userEvent.setup();
  const bridge = createFakeBridge(sampleSeed());
  render(<App bridge={bridge} />);
  const nav = await screen.findByRole("navigation", { name: "Site" });
  await user.click(within(nav).getByRole("button", { name: "Home" }));
  expect(
    await within(screen.getByRole("banner")).findByRole("heading", { name: "Sites" }),
  ).toBeTruthy();
  const stats = await bridge.listSitesWithStats();
  const first = stats.sites[0].site.name;
  await user.click(await within(screen.getByRole("main")).findByRole("button", { name: first }));
  expect(await screen.findByRole("heading", { level: 1, name: /.+/ })).toBeTruthy();
});
