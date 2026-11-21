import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { RepositorySettings } from "../../src/settings/RepositorySettings";

const repos = {
  repositories: [
    {
      fullName: "octocat/notes",
      cloneUrl: "https://github.com/octocat/notes.git",
      htmlUrl: "",
      defaultBranch: "main",
      private: true,
      archived: false,
      canPush: true,
      added: false,
    },
  ],
  installUrl: "",
  truncated: false,
};
const seed = (): FakeSeed => ({ ...sampleSeed(), repositories: repos });

const show = (kind: "library" | "reader", s: FakeSeed = seed()) => {
  const b = createFakeBridge(s);
  renderScreen(<RepositorySettings bridge={b} accounts={s.accounts ?? []} kind={kind} />);
  return { b, user: userEvent.setup() };
};

describe.each([
  ["library", "getLibrary", "library"],
  ["reader", "getReaderRepo", "Reader repository"],
] as const)("RepositorySettings: %s", (kind, getter, noun) => {
  const status = (b: ReturnType<typeof createFakeBridge>) =>
    (b as unknown as Record<string, () => Promise<{ set: boolean; repoUrl: string }>>)[getter]();
  const linked = (): FakeSeed => ({
    ...seed(),
    [kind === "library" ? "library" : "readerRepo"]: {
      repoUrl: "https://github.com/octocat/notes.git",
      branch: "main",
    },
  });

  it("starts on this device, then syncs with a repository", async () => {
    const { b, user } = show(kind);
    await user.click(await screen.findByRole("button", { name: /Start on this device/ }));
    expect(await screen.findByText("On this device only")).toBeTruthy();
    expect((await status(b)).set).toBe(true);

    await user.click(screen.getByRole("button", { name: "Sync with a repository…" }));
    const dialog = await screen.findByRole("dialog", { name: "Pick a repository" });
    await user.click(await within(dialog).findByRole("button", { name: /octocat\/notes/ }));
    await user.click(within(dialog).getByRole("button", { name: "Sync" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(await screen.findByText("github.com/octocat/notes")).toBeTruthy();
    expect((await status(b)).repoUrl).toBe("https://github.com/octocat/notes.git");
    expect(screen.queryByText("On this device only")).toBeNull();
  });

  it("unlinks after asking, keeping the repository on this device", async () => {
    const { b, user } = show(kind, linked());
    await user.click(await screen.findByRole("button", { name: "Unlink" }));
    const dialog = screen.getByRole("alertdialog");
    expect(dialog.textContent).toMatch(
      /stays on this device and keeps working.*Nothing on GitHub is deleted/,
    );
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect((await status(b)).repoUrl).not.toBe("");

    await user.click(screen.getByRole("button", { name: "Unlink" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Unlink" }),
    );
    expect(await screen.findByText("On this device only")).toBeTruthy();
    expect(await status(b)).toMatchObject({ set: true, repoUrl: "" });
  });

  it("removes it from this device after asking, and offers to start again", async () => {
    const { b, user } = show(kind, linked());
    await user.click(await screen.findByRole("button", { name: "Remove from this device" }));
    expect(screen.getByRole("alertdialog").textContent).toMatch(
      /github\.com\/octocat\/notes on GitHub is not touched/,
    );
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", {
        name: "Remove from this device",
      }),
    );
    expect(await screen.findByRole("button", { name: /Start on this device/ })).toBeTruthy();
    expect((await status(b)).set).toBe(false);
  });

  it("warns that removing a device-only repository has no other copy", async () => {
    const { user } = show(kind);
    await user.click(await screen.findByRole("button", { name: /Start on this device/ }));
    await user.click(await screen.findByRole("button", { name: "Remove from this device" }));
    const dialog = screen.getByRole("alertdialog");
    expect(dialog.textContent).toMatch(/no copy anywhere else/);
    const gone = within(dialog).getByRole("button", {
      name: "Remove for good",
    }) as HTMLButtonElement;
    expect(gone.disabled).toBe(true);
    await user.click(within(dialog).getByRole("checkbox"));
    expect(gone.disabled).toBe(false);
  });

  it("says why an unlink failed and stays linked", async () => {
    const { b, user } = show(kind, linked());
    const name = kind === "library" ? "unlinkLibrary" : "unlinkReaderRepo";
    (b as unknown as Record<string, () => Promise<never>>)[name] = () =>
      Promise.reject(new Error("download a.md before unlinking: offline"));
    await user.click(await screen.findByRole("button", { name: "Unlink" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Unlink" }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(/offline/);
    await waitFor(() => expect(screen.getByText("github.com/octocat/notes")).toBeTruthy());
  });
});

describe("the two repositories are separate", () => {
  it("setting up the library does not set up the Reader's", async () => {
    const { b, user } = show("library");
    await user.click(await screen.findByRole("button", { name: /Start on this device/ }));
    await screen.findByText("On this device only");
    expect((await b.getLibrary()).set).toBe(true);
    expect((await b.getReaderRepo()).set).toBe(false);
  });
});
