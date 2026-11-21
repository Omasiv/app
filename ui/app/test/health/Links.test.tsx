import { describe, expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HealthReport, Link, LinkReport } from "@pressroom/bridge";
import { Health } from "../../src/health";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const NOW = Date.parse("2026-11-18T12:00:00Z");
const ref = (p: string) => ({ collection: "posts", path: p });
const health: HealthReport = {
  issues: [],
  entries: 12,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
  skipped: 0,
};
const link = (over: Partial<Link> = {}): Link => ({
  ref: ref("content/posts/alpha.md"),
  title: "Alpha",
  line: 12,
  bodyLine: 9,
  col: 4,
  text: "the guide",
  url: "/posts/gone/",
  kind: "internal",
  status: "broken",
  detail: "Entry not found",
  ...over,
});
const linkReport = (links: Link[], over: Partial<LinkReport> = {}): LinkReport => ({
  links,
  total: 1904,
  unchecked: [],
  uncheckedExternal: 0,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
  ...over,
});
const LINKS: Link[] = [
  link(),
  link({ url: "/posts/hidden/", ignored: true }),
  link({
    url: "/posts/other/#nope",
    status: "anchor",
    detail: "Heading #nope not found",
    line: 20,
    bodyLine: 17,
  }),
  link({
    url: "https://old.test/",
    kind: "external",
    status: "moved",
    detail: "Moved permanently",
    to: "https://new.test/",
  }),
  link({ url: "https://down.test/", kind: "external", status: "unreachable", detail: "Timed out" }),
  link({
    url: "https://wall.test/",
    kind: "external",
    status: "unknown",
    detail: "Can't tell (403)",
  }),
  link({ url: "https://gone.test/", kind: "external", status: "broken", detail: "404" }),
];

function setup(report: LinkReport = linkReport(LINKS), onSettings = vi.fn()) {
  const b = createFakeBridge(sampleSeed());
  b.setHealth(health);
  b.setLinks(report);
  const onOpen = vi.fn();
  renderScreen(
    <Health bridge={b} siteId="site1" onOpen={onOpen} onSettings={onSettings} now={() => NOW} />,
  );
  return { b, onOpen, onSettings, user: userEvent.setup() };
}

describe("Links tab", () => {
  it("counts broken links and missing headings in the first tile, ignored ones left out", async () => {
    const { user } = setup();
    const tiles = await screen.findByRole("group", { name: "Summary" });
    const tile = within(tiles).getAllByRole("button")[0];
    expect(tile.textContent).toMatch(/Broken links/);
    expect(tile.textContent).toMatch(/3/); // 2 broken + 1 anchor; ignored, moved, unreachable, unknown not counted
    expect(tile.getAttribute("aria-pressed")).toBe("true"); // Links is the default tab: it has rows
    await user.click(screen.getByRole("tab", { name: "SEO" }));
    await user.click(tile);
    expect(screen.getByRole("tab", { name: "Links" }).getAttribute("aria-selected")).toBe("true");
  });

  it("groups rows by status and shows entry, line, text, URL and detail", async () => {
    const { user, onOpen } = setup();
    const panel = within(await screen.findByRole("tabpanel"));
    for (const h of ["Links to entries that don't exist", "External links failing"]) {
      expect(panel.getByRole("heading", { name: h })).toBeTruthy();
    }
    const row = panel
      .getAllByRole("listitem")
      .find((r) => /\/posts\/gone\//.test(r.textContent ?? ""))!;
    for (const t of ["Alpha", "Line 12", "the guide", "/posts/gone/", "Entry not found"])
      expect(within(row).getByText(t)).toBeTruthy();
    await user.click(within(row).getByRole("button", { name: "Open at line" }));
    expect(onOpen.mock.calls[0][0]).toEqual(ref("content/posts/alpha.md"));
  });

  it("hides an ignored link, and shows it again from the Ignored toggle", async () => {
    const { b, user } = setup();
    const panel = within(await screen.findByRole("tabpanel"));
    expect(panel.queryByText("/posts/hidden/")).toBeNull();
    await user.click(panel.getByRole("button", { name: "Ignored (1)" }));
    const row = panel
      .getAllByRole("listitem")
      .find((r) => /\/posts\/hidden\//.test(r.textContent ?? ""))!;
    await user.click(within(row).getByRole("button", { name: "Unignore" }));
    await vi.waitFor(() =>
      expect(
        b.calls.some(
          (c) => c.method === "ignoreLink" && c.args[1] === "/posts/hidden/" && c.args[2] === false,
        ),
      ).toBe(true),
    );
    await vi.waitFor(() =>
      expect(screen.queryByRole("button", { name: "Ignored (1)" })).toBeNull(),
    );

    const gone = (await screen.findAllByRole("listitem")).find((r) =>
      /\/posts\/gone\//.test(r.textContent ?? ""),
    )!;
    await user.click(within(gone).getByRole("button", { name: "Ignore" }));
    expect(
      b.calls.some(
        (c) => c.method === "ignoreLink" && c.args[1] === "/posts/gone/" && c.args[2] === true,
      ),
    ).toBe(true);
    await vi.waitFor(() =>
      expect(screen.getByRole("button", { name: "Ignored (1)" })).toBeTruthy(),
    );
  });

  it("rechecks an external link over the network and an internal one by running the check again", async () => {
    const { b, user } = setup();
    const panel = within(await screen.findByRole("tabpanel"));
    const ext = panel.getAllByRole("listitem").find((r) => /gone\.test/.test(r.textContent ?? ""))!;
    await user.click(within(ext).getByRole("button", { name: "Recheck" }));
    await vi.waitFor(() =>
      expect(
        b.calls.some((c) => c.method === "recheckLink" && c.args[1] === "https://gone.test/"),
      ).toBe(true),
    );
    const before = b.calls.filter((c) => c.method === "checkLinks").length;
    const internal = panel
      .getAllByRole("listitem")
      .find((r) => /\/posts\/gone\//.test(r.textContent ?? ""))!;
    await user.click(within(internal).getByRole("button", { name: "Recheck" }));
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "checkLinks").length).toBeGreaterThan(before),
    );
    expect(b.calls.filter((c) => c.method === "recheckLink")).toHaveLength(1);
  });

  it("says which collections it cannot check and goes to the page address setting", async () => {
    const { user, onSettings } = setup(linkReport([], { unchecked: ["pages"] }));
    expect(await screen.findByText("Can't check links to Pages yet")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Set page address" }));
    expect(onSettings).toHaveBeenCalled();
  });

  it("counts external links not checked yet, and says when they were last checked", async () => {
    setup(linkReport([], { uncheckedExternal: 12 }));
    expect(await screen.findByText("12 external links haven't been checked yet.")).toBeTruthy();
    expect(screen.queryByText(/minutes ago/)).toBeNull();
  });

  it("shows when external links were last checked", async () => {
    setup(linkReport([link()], { externalAt: "2026-11-18T11:50:00Z" }));
    expect(await screen.findByText("10 minutes ago")).toBeTruthy();
  });

  it("puts the link count in the footer", async () => {
    setup();
    expect(await screen.findByText("Checked just now · 12 entries · 1,904 links")).toBeTruthy();
  });

  it("starts on another tab when there are no link rows", async () => {
    setup(linkReport([link({ ignored: true })]));
    await screen.findByRole("tab", { name: "Links" });
    expect(screen.getByRole("tab", { name: "Links" }).getAttribute("aria-selected")).toBe("false");
  });
});
