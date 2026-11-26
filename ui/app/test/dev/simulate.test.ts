import { afterEach, expect, test } from "vitest";
import { resetSimulation, simulate, simulation, withSimulation } from "../../src/dev/simulate";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

afterEach(resetSimulation);

test("empties Home without hiding sites or replacing site-scoped activity", async () => {
  const real = createFakeBridge(sampleSeed());
  const bridge = withSimulation(real);
  simulate({ empty: { ...simulation().empty, home: true } });

  expect(await bridge.listSitesWithStats()).toEqual({ sites: [] });
  expect(await bridge.listActivity({ limit: 300 })).toEqual({ items: [], available: true });
  expect(await bridge.listSites()).toHaveLength(1);
  await bridge.listActivity({ siteId: "site1" });
  expect(real.calls.filter((call) => call.method === "listActivity")).toHaveLength(1);
  resetSimulation();
  expect((await bridge.listSitesWithStats()).sites).toHaveLength(1);
});

test("simulates a linked project with no builds without needing a host", async () => {
  const real = createFakeBridge(sampleSeed());
  const bridge = withSimulation(real);
  simulate({ empty: { ...simulation().empty, deploys: true } });

  expect(await bridge.getDeployHistory("site1")).toMatchObject({
    linked: true,
    link: { project: "Example project" },
    runs: [],
  });
  expect(real.calls.some((call) => call.method === "getDeployHistory")).toBe(false);
});

test("still picks, probes, and adds local folders while offline", async () => {
  const folder = "/Users/me/blog";
  const bridge = withSimulation(createFakeBridge({ ...sampleSeed(), pickedFolder: folder }));
  simulate({ offline: true });

  await expect(bridge.listRepositories("acc1")).rejects.toThrow("[offline]");
  expect(await bridge.pickFolder()).toBe(folder);
  const { branch } = await bridge.probeLocalFolder(folder);
  expect(await bridge.addLocalSite(folder, branch, false)).toMatchObject({ kind: "local" });
});
