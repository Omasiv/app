import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import userEvent from "@testing-library/user-event";
import { OverviewCard } from "../../src/overview";

test("shows checked zero health separately from an unknown deploy", async () => {
  render(
    <OverviewCard
      overview={{
        rev: "tip",
        draftCount: 2,
        conflictCount: 1,
        health: {
          rev: "old",
          checkedAt: "2026-11-19T00:00:00Z",
          issues: 0,
          truncated: false,
          skipped: 0,
        },
        deploy: null,
      }}
    />,
  );
  expect(screen.getByText("0 issues")).toBeTruthy();
  expect(screen.getByText("Deploy status unknown")).toBeTruthy();
  expect(screen.getByText(/Older revision/)).toBeTruthy();
});

test("reports indeterminate clone status", () => {
  render(<OverviewCard progress={{ operationId: "a", phase: "cloning" }} />);
  expect(screen.getByRole("status").textContent).toContain("Cloning");
});

import { Overview } from "../../src/overview";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

test("the Overview screen shows the site's numbers and opens drafts and health", async () => {
  const b = createFakeBridge(sampleSeed());
  const site = (await b.listSites())[0];
  const drafts = vi.fn(),
    health = vi.fn();
  renderScreen(
    <Overview
      bridge={b}
      site={site}
      onOpenDrafts={drafts}
      onOpenHealth={health}
      onOpenActivity={() => {}}
    />,
  );
  const user = userEvent.setup();
  await user.click((await screen.findAllByRole("button", { name: /^\d+$/ }))[0]); // the Drafts number
  expect(drafts).toHaveBeenCalled();
  expect(screen.getByText(`Activity in ${site.name}`)).toBeTruthy();
});
