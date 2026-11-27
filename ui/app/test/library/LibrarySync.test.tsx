import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import type { LibrarySyncState } from "@pressroom/bridge";
import { LibrarySync } from "../../src/library/LibrarySync";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const conflict: LibrarySyncState = {
  pending: 2,
  revision: "r1",
  conflicts: [
    {
      path: "scratchpad.md",
      local: "local text",
      remote: "remote text",
      localDeleted: false,
      remoteDeleted: false,
    },
  ],
};

describe("LibrarySync", () => {
  it("requires an explicit whole-file choice before resolution", async () => {
    const bridge = createFakeBridge({
      ...sampleSeed(),
      library: { repoUrl: "https://example.com/library.git", branch: "main" },
    });
    vi.spyOn(bridge, "getLibrarySyncState").mockResolvedValue(conflict);
    const resolve = vi
      .spyOn(bridge, "resolveLibraryFiles")
      .mockResolvedValue({ pending: 1, revision: "r2", conflicts: [] });
    renderScreen(<LibrarySync bridge={bridge} />);
    fireEvent.click(screen.getByRole("button", { name: "Library sync" }));
    expect(await screen.findByText("scratchpad.md")).toBeTruthy();
    const apply = screen.getByRole("button", { name: "Apply file choices" });
    expect(apply).toHaveProperty("disabled", true);
    fireEvent.click(screen.getByLabelText(/Keep local/));
    expect(apply).toHaveProperty("disabled", false);
    fireEvent.click(apply);
    await waitFor(() =>
      expect(resolve).toHaveBeenCalledWith("r1", [{ path: "scratchpad.md", choice: "local" }]),
    );
  });
});
