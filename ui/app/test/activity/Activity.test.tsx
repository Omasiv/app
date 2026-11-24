import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { ActivityRow, CloneProgress, globalSearchSources } from "../../src/activity";
import { parseQuery, wanted } from "@pressroom/palette";
import { createFakeBridge } from "../support/fakeBridge";

test("renders clone progress and activity rows", () => {
  render(
    <>
      <CloneProgress progress={{ operationId: "op", phase: "cloning" }} />
      <ul>
        <ActivityRow item={{ id: "e", siteId: "s", at: "2026-11-20", kind: "save" }} />
      </ul>
    </>,
  );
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
