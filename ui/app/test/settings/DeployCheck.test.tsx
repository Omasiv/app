import { expect, test, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { BuildMarkerCard, LiveAddress } from "../../src/settings/DeployCheck";
import { renderScreen } from "../support/render";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

test("the deploy check can be turned on and off, and says where the marker lives", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  const user = userEvent.setup();
  renderScreen(<BuildMarkerCard bridge={b} site={site} />);
  expect(await screen.findByText("static/pressroom-build.json")).toBeTruthy();
  expect(screen.getByText("Off")).toBeTruthy();
  await user.click(screen.getByRole("switch", { name: "Build marker", checked: false }));
  expect(await screen.findByText("On")).toBeTruthy();
  expect((await b.getBuildMarker(site.id)).on).toBe(true);
  await user.click(screen.getByRole("switch", { name: "Build marker", checked: true }));
  expect(await screen.findByText("Off")).toBeTruthy();
});

test("the live site address is set on this device and falls back to the config's", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  const user = userEvent.setup();
  renderScreen(<LiveAddress bridge={b} site={site} />);
  const field = await screen.findByLabelText("Live site address");
  expect((field as HTMLInputElement).placeholder).toBe("https://example.org/");
  await user.type(field, "https://blog.example.com");
  await user.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByText("Live address saved")).toBeTruthy();
  expect((await b.getBuildMarker(site.id)).siteUrl).toBe("https://blog.example.com");
  expect((await b.listSites())[0]!.liveUrl).toBe("https://blog.example.com");
  await user.clear(field);
  await user.click(screen.getByRole("button", { name: "Save" }));
  await vi.waitFor(async () =>
    expect((await b.getBuildMarker(site.id)).siteUrl).toBe("https://example.org/"),
  );
  await user.type(field, "ftp://nope");
  await user.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByRole("alert")).toBeTruthy();
});
