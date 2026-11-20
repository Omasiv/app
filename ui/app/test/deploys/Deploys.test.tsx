import { expect, test, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Deploys } from "../../src/deploys";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

test("says how to link a host when none is linked", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  const onSettings = vi.fn();
  renderScreen(<Deploys bridge={b} siteId={site.id} onSettings={onSettings} />);
  await userEvent.click(await screen.findByRole("button", { name: /Link Cloudflare in Settings/ }));
  expect(onSettings).toHaveBeenCalled();
});

test("lists builds and shows a build log when one is opened", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  await b.saveDeployHostToken("good-token");
  await b.linkDeployHost(site.id, { host: "cloudflare-pages", accountId: "acc1", project: "blog" });
  renderScreen(<Deploys bridge={b} siteId={site.id} onSettings={() => {}} now={() => Date.parse("2026-11-21T11:00:00Z")} />);
  expect(await screen.findByText("Publish: Hello")).toBeTruthy();
  expect(screen.getByText(/Failed at the build step/)).toBeTruthy();
  expect(screen.getByText("Earlier")).toBeTruthy();
  await userEvent.click(screen.getByText("Publish: Hello"));
  expect((await screen.findByLabelText("Build log")).textContent).toMatch(/build failed/);
});
