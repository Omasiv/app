import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import type { LibrarySyncState } from "@pressroom/bridge";
import { LibrarySync } from "../../src/library/LibrarySync";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("Library note sync", () => {
  it("requires a whole-file choice for a conflicting note and applies that exact path", async () => {
    const bridge = createFakeBridge({
      ...sampleSeed(),
      library: { repoUrl: "https://example.com/library.git", branch: "main" },
    });
    const conflict: LibrarySyncState = {
      pending: 1,
      revision: "notes-view-r1",
      conflicts: [
        {
          path: "notes/0123456789abcdef0123456789abcdef.md",
          local: "# local note\n",
          remote: "# remote note\n",
          localDeleted: false,
          remoteDeleted: false,
        },
      ],
    };
    vi.spyOn(bridge, "getLibrarySyncState").mockResolvedValue(conflict);
    const resolve = vi.spyOn(bridge, "resolveLibraryFiles").mockResolvedValue({
      pending: 0,
      revision: "notes-view-r2",
      conflicts: [],
    });
    renderScreen(<LibrarySync bridge={bridge} />);
    fireEvent.click(screen.getByRole("button", { name: "Library sync" }));
    const dialog = await screen.findByRole("dialog", { name: "Library sync" });
    expect(within(dialog).getByText(conflict.conflicts[0]!.path)).toBeTruthy();
    const apply = within(dialog).getByRole("button", { name: "Apply file choices" });
    expect(apply).toHaveProperty("disabled", true);
    fireEvent.click(within(dialog).getByLabelText(/Use remote/));
    fireEvent.click(apply);
    await waitFor(() =>
      expect(resolve).toHaveBeenCalledWith(conflict.revision, [
        {
          path: conflict.conflicts[0]!.path,
          choice: "remote",
        },
      ]),
    );
  });
});
