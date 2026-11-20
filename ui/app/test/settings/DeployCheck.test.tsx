import { expect, test } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DeployCheck } from "../../src/settings/DeployCheck";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

test("the deploy check can be turned on and off, and says where the marker lives", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  const user = userEvent.setup();
  render(<DeployCheck bridge={b} site={site} />);
  expect(await screen.findByText("static/pressroom-build.json")).toBeTruthy();
  expect(screen.getByText("Off")).toBeTruthy();
  await user.click(screen.getByRole("button", { name: "Turn on" }));
  expect(await screen.findByText("On")).toBeTruthy();
  expect((await b.getBuildMarker(site.id)).on).toBe(true);
  await user.click(screen.getByRole("button", { name: "Turn off" }));
  expect(await screen.findByText("Off")).toBeTruthy();
});
