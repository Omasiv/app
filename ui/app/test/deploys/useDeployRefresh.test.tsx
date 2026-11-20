import { expect, test, vi } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { useDeployRefresh } from "../../src/deploys";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

test("asks the host once and tells the screen to read again when a site was checked", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  await b.saveDeployHostToken("cloudflare-pages", "good-token");
  await b.linkDeployHost(site.id, { host: "cloudflare-pages", accountId: "acc1", project: "blog" });
  const spy = vi.spyOn(b, "refreshDeployStatus");
  const changed = vi.fn();
  renderHook(() => useDeployRefresh(b, "", 0, false, changed));
  await waitFor(() => expect(changed).toHaveBeenCalledTimes(1));
  expect(spy).toHaveBeenCalledWith("");
});

test("does nothing for a site without a hosting project", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0]!;
  const changed = vi.fn();
  const spy = vi.spyOn(b, "refreshDeployStatus");
  renderHook(() => useDeployRefresh(b, site.id, 0, false, changed));
  await waitFor(() => expect(spy).toHaveBeenCalled());
  await Promise.resolve();
  expect(changed).not.toHaveBeenCalled();
});
