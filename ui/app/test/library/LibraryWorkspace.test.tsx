import { describe, expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Screen } from "../../src/shell/nav";
import { LibraryWorkspace } from "../../src/library/LibraryWorkspace";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("LibraryWorkspace", () => {
  it("shows the selected section in a navigation group and routes section changes", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const onNavigate = vi.fn<(screen: Screen) => void>();
    const user = userEvent.setup();
    renderScreen(
      <LibraryWorkspace bridge={bridge} accounts={[]} tab="notes" onNavigate={onNavigate}>
        <div>Notes content</div>
      </LibraryWorkspace>,
    );
    const nav = await screen.findByRole("group", { name: "Library sections" });
    expect(within(nav).getByRole("button", { name: "Notes" }).getAttribute("aria-current")).toBe(
      "page",
    );
    await user.click(within(nav).getByRole("button", { name: "Saved" }));
    expect(onNavigate).toHaveBeenCalledWith({ kind: "library" });
    expect(screen.getByRole("heading", { name: "Library" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Library sync" })).toBeTruthy();
  });
});
