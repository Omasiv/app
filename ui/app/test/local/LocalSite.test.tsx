import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { errorText, type SiteSummary } from "@pressroom/bridge";
import { SiteSettings } from "../../src/settings/SiteSettings";
import { LIVE_ON_PUSH, LocalDock } from "../../src/local";
import { statusOf } from "../../src/crosspost/words";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const local = (extra: Partial<SiteSummary> = {}): SiteSummary => ({
  id: "loc1",
  name: "blog",
  host: "local",
  repoUrl: "",
  branch: "main",
  lastSync: "2026-11-24T00:00:00Z",
  kind: "local",
  folder: "/Users/me/blog",
  repoDir: "/Users/me/blog",
  ...extra,
});

function settings(site: SiteSummary, picked: string | null = "/Users/me/moved") {
  const b = createFakeBridge({ ...sampleSeed(), sites: [site], pickedFolder: picked });
  const onChanged = vi.fn();
  render(<SiteSettings bridge={b} site={site} accounts={[]} onChanged={onChanged} />);
  return { b, onChanged, user: userEvent.setup() };
}

describe("Local site settings", () => {
  it("shows the folder and branch, and turns signing on", async () => {
    const { b, onChanged, user } = settings(local());
    expect(screen.getByText("/Users/me/blog")).toBeTruthy();
    expect(screen.queryByText(/Read only/)).toBeNull();
    await user.click(screen.getByRole("checkbox", { name: /Sign commits/ }));
    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    expect(b.calls.find((c) => c.method === "setSiteSignCommits")?.args).toEqual(["loc1", true]);
  });

  it("picks another branch", async () => {
    const { b, user } = settings(local());
    await user.selectOptions(await screen.findByRole("combobox", { name: "Branch" }), "work");
    await waitFor(() =>
      expect(b.calls.find((c) => c.method === "setLocalSiteBranch")?.args).toEqual([
        "loc1",
        "work",
      ]),
    );
  });

  it("relocates a folder that moved", async () => {
    const { b, user } = settings(local({ unavailable: "gone" }));
    expect(screen.getByText("The folder /Users/me/blog isn't there any more.")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Choose the folder" }));
    await waitFor(() =>
      expect(b.calls.find((c) => c.method === "relocateLocalSite")?.args).toEqual([
        "loc1",
        "/Users/me/moved",
      ]),
    );
  });
});

describe("Local site status", () => {
  it("says where the site is instead of sync status", () => {
    render(<LocalDock site={local()} />);
    expect(screen.getByRole("status").textContent).toBe("blog · main");
    expect(screen.getByRole("img", { name: "Local folder · /Users/me/blog · main" })).toBeTruthy();
  });
});

describe("Local errors", () => {
  it("are said in plain words", () => {
    expect(
      errorText(new Error("api: publish posts/a: gitsync: uncommitted changes in: a.md, b.md")),
    ).toBe(
      "These files have changes you haven't committed: a.md, b.md. Commit or stash them, then publish again.",
    );
    expect(
      errorText(new Error("api: publish: api: a rebase or merge is in progress in the folder")),
    ).toBe("Finish the rebase or merge in your folder, then publish again.");
    expect(
      errorText(
        new Error(
          "api: list entries x: api: site x: trunk: api: the site's branch is no longer in the repository",
        ),
      ),
    ).toBe("The branch trunk isn't in this repository any more. Pick a branch.");
  });
});

describe("Local cross-posting", () => {
  it("says an Always rule waits for the push", () => {
    const st = statusOf({
      id: "bluesky",
      name: "Bluesky",
      mode: "explicit",
      state: "ready",
      skipped: false,
      willAuto: false,
      liveOnPush: true,
    } as never);
    expect(st.reason).toBe(LIVE_ON_PUSH);
    expect(st.action?.label).toBe("Post to Bluesky…");
  });
});

describe("Removing a local site", () => {
  it("says the folder stays and unpublished drafts go", async () => {
    const { user } = settings(local());
    await user.click(screen.getByRole("button", { name: "Remove this site…" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(dialog.textContent).toMatch(
      "Your folder and its branches stay as they are. Drafts you haven't published are deleted.",
    );
  });
});
