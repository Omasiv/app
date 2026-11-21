import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ActivityRow, CloneProgress, SiteCard, globalSearchSources } from "../../src/activity";
import { parseQuery, wanted } from "@pressroom/palette";
import { createFakeBridge } from "../support/fakeBridge";

test("renders unavailable site status and clone progress", () => {
  render(
    <>
      <SiteCard
        item={{
          site: { id: "s", name: "Site", host: "host", repoUrl: "", branch: "main", lastSync: "" },
          overview: null,
        }}
        onOpen={vi.fn()}
      />
      <CloneProgress progress={{ operationId: "op", phase: "cloning" }} />
      <ul>
        <ActivityRow item={{ id: "e", siteId: "s", at: "2026-11-20", kind: "save" }} />
      </ul>
    </>,
  );
  expect(screen.getByText("Counts unavailable")).toBeTruthy();
  expect(screen.getByRole("status").textContent).toContain("Cloning repository");
  expect(screen.getByText("Saved draft")).toBeTruthy();
});

test("tag prefix selects the tag search source", () => {
  const sources = globalSearchSources(createFakeBridge(), {
    openEntry: vi.fn(),
    openSite: vi.fn(),
    openTag: vi.fn(),
  });
  const query = parseQuery("# go");
  expect(query).toEqual({ prefix: "#", text: "go" });
  expect(
    sources.filter((source) => wanted(source, query.prefix)).map((source) => source.id),
  ).toEqual(["global-tags"]);
});

test("site card invokes its navigation callback", async () => {
  const open = vi.fn();
  render(
    <SiteCard
      item={{
        site: { id: "s", name: "Site", host: "host", repoUrl: "", branch: "main", lastSync: "" },
        overview: null,
      }}
      onOpen={open}
    />,
  );
  await userEvent.setup().click(screen.getByRole("button", { name: "Site" }));
  expect(open).toHaveBeenCalledWith("s");
});
