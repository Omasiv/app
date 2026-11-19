import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import userEvent from "@testing-library/user-event";
import { OverviewCard } from "../../src/overview";

test("shows checked zero health separately from an unknown deploy", async () => {
 const refresh = vi.fn();
 render(<OverviewCard overview={{ rev:"tip", draftCount:2, conflictCount:1, health:{ rev:"old", checkedAt:"2026-11-19T00:00:00Z", issues:0, truncated:false, skipped:0 }, deploy:null }} onRefresh={refresh} />);
 expect(screen.getByText("0 issues")).toBeTruthy();
 expect(screen.getByText("Deploy status unknown")).toBeTruthy();
 expect(screen.getByText(/Older revision/)).toBeTruthy();
 await userEvent.setup().click(screen.getByRole("button",{name:"Refresh status"}));
 expect(refresh).toHaveBeenCalledOnce();
});

test("reports indeterminate clone status", () => {
 render(<OverviewCard progress={{ operationId:"a", phase:"cloning" }} />);
 expect(screen.getByRole("status").textContent).toContain("Cloning");
});
