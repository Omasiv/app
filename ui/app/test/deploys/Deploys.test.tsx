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
  await userEvent.click(await screen.findByRole("button", { name: /Link a host in Settings/ }));
  expect(onSettings).toHaveBeenCalled();
});

test("lists builds and shows a build log when one is opened", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  await b.saveDeployHostToken("cloudflare-pages", "good-token");
  await b.linkDeployHost(site.id, { host: "cloudflare-pages", accountId: "acc1", project: "blog" });
  renderScreen(
    <Deploys
      bridge={b}
      siteId={site.id}
      onSettings={() => {}}
      now={() => Date.parse("2026-11-21T11:00:00Z")}
    />,
  );
  expect(await screen.findByText("Publish: Hello")).toBeTruthy();
  expect(screen.getByText(/Failed at the build step/)).toBeTruthy();
  expect(screen.getByText("Earlier")).toBeTruthy();
  await userEvent.click(screen.getByText("Publish: Hello"));
  expect((await screen.findByLabelText(/^Build log for abc1234/)).textContent).toMatch(
    /build failed/,
  );
  expect(screen.getByText(/Line 2: Error: build failed/)).toBeTruthy(); // the summary above the log
  expect(screen.getByRole("button", { name: "Jump to error" })).toBeTruthy();
  const wrap = screen.getByRole("button", { name: /Wrap lines.*On/ });
  expect(wrap.getAttribute("aria-pressed")).toBe("true");
  const log = screen.getByLabelText(/^Build log for abc1234/);
  expect(log.classList.contains("lg-nowrap")).toBe(false);
  await userEvent.click(wrap);
  expect(screen.getByRole("button", { name: /Wrap lines.*Off/ }).getAttribute("aria-pressed")).toBe(
    "false",
  );
  expect(log.classList.contains("lg-nowrap")).toBe(true);
});

test("a log that fails to load can be loaded again, and the build is unaffected", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  await b.saveDeployHostToken("cloudflare-pages", "good-token");
  await b.linkDeployHost(site.id, { host: "cloudflare-pages", accountId: "acc1", project: "blog" });
  const real = b.deployLog.bind(b);
  const spy = vi.spyOn(b, "deployLog").mockRejectedValueOnce(new Error("timed out"));
  renderScreen(
    <Deploys
      bridge={b}
      siteId={site.id}
      onSettings={() => {}}
      now={() => Date.parse("2026-11-21T11:00:00Z")}
    />,
  );
  await userEvent.click(await screen.findByText("Publish: Hello"));
  expect((await screen.findByRole("alert")).textContent).toMatch(/log didn't load.*timed out/);
  spy.mockImplementation(real);
  await userEvent.click(screen.getByRole("button", { name: "Load again" }));
  expect(await screen.findByLabelText(/^Build log for abc1234/)).toBeTruthy();
});
