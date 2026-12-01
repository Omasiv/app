import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { renderScreen } from "../support/render";
import userEvent from "@testing-library/user-event";
import { AddSiteFlow } from "../../src/onboarding/AddSiteFlow";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";

function setup(extra: Partial<FakeSeed> = {}) {
  const seed = { ...sampleSeed(), ...extra, sites: [], accounts: [] };
  const b = createFakeBridge(seed);
  const onAdded = vi.fn();
  renderScreen(
    <AddSiteFlow
      bridge={b}
      accounts={[]}
      sites={[]}
      entry="first-run"
      onSignedIn={() => {}}
      onAdded={onAdded}
      onRemoved={() => {}}
      onOpen={() => {}}
    />,
  );
  // A first run opens on the intro: go on to the welcome.
  fireEvent.click(screen.getByRole("button", { name: /get started/i }));
  return { b, onAdded, user: userEvent.setup() };
}

describe("Add site: open a folder", () => {
  it("picks a folder, shows what's in it and adds it as a local site", async () => {
    const { b, onAdded, user } = setup({ pickedFolder: "/Users/me/blog", localSigning: true });
    expect(
      screen.getByText("A site you already have on this computer. No account needed."),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /Open a folder/ }));
    const branch = (await screen.findByRole("combobox", { name: "Branch" })) as HTMLSelectElement;
    expect(branch.value).toBe("main");
    const sign = screen.getByRole("checkbox", { name: /Sign commits/ }) as HTMLInputElement;
    expect(sign.checked).toBe(true);
    expect(
      screen.getByText("Signs the app's commits with your git signing key (GPG or SSH)."),
    ).toBeTruthy();
    await user.selectOptions(branch, "work");
    await user.type(
      screen.getByRole("textbox", { name: /Live address/ }),
      "https://blog.example.com",
    );
    await user.click(screen.getByRole("button", { name: "Add site" }));
    expect(b.calls.find((c) => c.method === "addLocalSite")?.args).toEqual([
      "/Users/me/blog",
      "work",
      true,
    ]);
    await waitFor(() =>
      expect(onAdded).toHaveBeenCalledWith(
        expect.objectContaining({ kind: "local", liveUrl: "https://blog.example.com" }),
      ),
    );
    expect(b.calls.some((c) => c.method === "refreshSiteIcon")).toBe(true);
  });

  it("says why a folder can't be used", async () => {
    const { b, user } = setup({ pickedFolder: "/Users/me/blog", localProbe: { shallow: true } });
    await user.click(screen.getByRole("button", { name: /Open a folder/ }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/shallow clone/);
    expect(screen.queryByRole("button", { name: "Add site" })).toBeNull();
    expect(b.calls.some((c) => c.method === "addLocalSite")).toBe(false);
  });

  it("goes back when no folder is picked", async () => {
    const { user } = setup({ pickedFolder: null });
    await user.click(screen.getByRole("button", { name: /Open a folder/ }));
    expect(await screen.findByRole("button", { name: /Open a folder/ })).toBeTruthy();
  });
});
