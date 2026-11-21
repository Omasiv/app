import { afterEach, describe, expect, it } from "vitest";
import { screen, within } from "@testing-library/react";
import type { HealthReport, Link, LinkReport } from "@pressroom/bridge";
import { Health } from "../../src/health";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { setOnline } from "../support/online";
import { renderScreen } from "../support/render";

afterEach(() => setOnline(true));

const NOW = Date.parse("2026-11-18T12:00:00Z");
const ref = { collection: "posts", path: "content/posts/alpha.md" };
const health: HealthReport = {
  issues: [],
  entries: 12,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
  skipped: 0,
};
const link = (over: Partial<Link>): Link => ({
  ref,
  title: "Alpha",
  line: 12,
  bodyLine: 9,
  col: 4,
  text: "x",
  url: "/posts/gone/",
  kind: "internal",
  status: "broken",
  detail: "Entry not found",
  ...over,
});
const report: LinkReport = {
  links: [
    link({}),
    link({ url: "https://gone.test/", kind: "external", status: "broken", detail: "404" }),
  ],
  total: 2,
  unchecked: [],
  uncheckedExternal: 0,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
};

async function offlineHealth() {
  setOnline(false);
  const b = createFakeBridge(sampleSeed());
  b.setHealth(health);
  b.setLinks(report);
  renderScreen(<Health bridge={b} siteId="site1" onOpen={() => {}} now={() => NOW} />);
  return within(await screen.findByRole("tabpanel"));
}

describe("Health offline", () => {
  it("the external check is off and says why; internal links are still checked", async () => {
    const panel = await offlineHealth();
    expect(await panel.findByRole("button", { name: "Check external links" })).toHaveProperty(
      "disabled",
      true,
    );
    expect(panel.getByRole("note").textContent).toBe(
      "You're offline. Checking external links needs a connection.",
    );
    expect(panel.getByText("/posts/gone/")).toBeTruthy(); // the offline pass still lists broken internal links
  });

  it("Recheck and Use Wayback copy need a connection for an external link, not for an internal one", async () => {
    const panel = await offlineHealth();
    const rows = panel.getAllByRole("listitem");
    const internal = rows.find((r) => /\/posts\/gone\//.test(r.textContent ?? ""))!;
    const external = rows.find((r) => /gone\.test/.test(r.textContent ?? ""))!;
    expect(within(internal).getByRole("button", { name: "Recheck" })).toHaveProperty(
      "disabled",
      false,
    );
    expect(within(external).getByRole("button", { name: "Recheck" })).toHaveProperty(
      "disabled",
      true,
    );
    expect(within(external).getByRole("button", { name: "Use Wayback copy" })).toHaveProperty(
      "disabled",
      true,
    );
  });
});
