import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { FediverseIdentity } from "@pressroom/bridge";
import { FediverseIdentities } from "../../src/settings/FediverseIdentities";
import { SiteFediverse } from "../../src/settings/SiteFediverse";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";

const alice: FediverseIdentity = {
  id: "fed1", instance: "https://masto.example.com", acct: "alice@masto.example.com", accountId: "1001", displayName: "Alice", avatar: "", createdAt: "2026-11-21T10:00:00Z",
};

function seed(extra: Partial<FakeSeed> = {}): FakeSeed {
  return { ...sampleSeed(), ...extra };
}

describe("FediverseIdentities", () => {
  it("signs in with a server address and lists the account", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await screen.findByText(/no fediverse accounts yet/i);
    await user.type(screen.getByLabelText(/^server/i), "mastodon.social");
    await user.click(screen.getByRole("button", { name: /^sign in$/i }));
    expect(await screen.findByText("alice@mastodon.social")).toBeTruthy();
    expect(b.calls.some((c) => c.method === "openUrl")).toBe(true);
  });

  it("asks for the pasted code when the server needs it", async () => {
    const b = createFakeBridge(seed({ fediverseNeedsCode: true }));
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.type(await screen.findByLabelText(/^server/i), "other.example");
    await user.click(screen.getByRole("button", { name: /^sign in$/i }));
    const code = await screen.findByLabelText(/^code/i);
    await user.type(code, "abc123");
    await user.click(screen.getByRole("button", { name: /finish sign-in/i }));
    expect(await screen.findByText("alice@other.example")).toBeTruthy();
  });

  it("cancels a sign-in that finishes starting after the screen was closed", async () => {
    const b = createFakeBridge(seed());
    const release = b.hold("startFediverseSignIn");
    const user = userEvent.setup();
    const { unmount } = render(<FediverseIdentities bridge={b} />);
    await user.type(await screen.findByLabelText(/^server/i), "mastodon.social");
    await user.click(screen.getByRole("button", { name: /^sign in$/i }));
    unmount();
    release();
    await waitFor(() => expect(b.calls.some((c) => c.method === "cancelFediverseSignIn")).toBe(true));
  });

  it("shows why signing in failed", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.type(await screen.findByLabelText(/^server/i), "nodots");
    await user.click(screen.getByRole("button", { name: /^sign in$/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/address of your server/);
  });

  it("refuses removing an account a site posts as", async () => {
    const s = seed({ fediverse: [alice] });
    s.sites![0].fediverseAcct = alice.acct;
    const b = createFakeBridge(s);
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} sites={await b.listSites()} />);
    await screen.findByText(alice.acct);
    await user.click(screen.getByRole("button", { name: /remove alice@masto/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/used by a site/);
    expect(screen.getByText(alice.acct)).toBeTruthy();
  });
});

describe("SiteFediverse", () => {
  const show = async (extra: Partial<FakeSeed> = {}) => {
    const b = createFakeBridge(seed(extra));
    const site = (await b.listSites())[0];
    const onChanged = vi.fn();
    const user = userEvent.setup();
    render(<SiteFediverse bridge={b} site={site} onChanged={onChanged} />);
    return { b, user, onChanged, sec: within(await screen.findByRole("region", { name: "Post to the fediverse" })) };
  };

  it("turns posting on for a collection, then off", async () => {
    const { b, user, sec, onChanged } = await show({ fediverse: [alice] });
    await user.click(await sec.findByRole("switch", { name: "Post to the fediverse" }));
    await user.type(await sec.findByLabelText(/site address/i), "https://blog.example.com");
    await user.selectOptions(sec.getByLabelText("Post posts"), "explicit");
    await user.selectOptions(sec.getByLabelText("Visibility for posts"), "unlisted");
    await user.click(sec.getByRole("button", { name: /turn on fediverse posting/i }));
    expect(await sec.findByText(/as alice@masto.example.com/)).toBeTruthy();
    const st = await b.getFediverseSettings("site1");
    expect(st.settings?.collections.posts).toMatchObject({ post: "explicit", visibility: "unlisted" });
    expect(st.settings?.url).toBe("https://blog.example.com");
    expect(onChanged).toHaveBeenCalled();
    expect((await b.listSites())[0].fediverseAcct).toBe(alice.acct);

    await user.click(sec.getByRole("switch", { name: "Post to the fediverse" }));
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Turn off posting" }));
    await waitFor(() => expect(sec.getByRole("switch", { name: "Post to the fediverse" }).getAttribute("aria-checked")).toBe("false"));
    expect((await b.listSites())[0].fediverseAcct).toBeUndefined();
  });

  it("needs a signed-in account and a site address", async () => {
    const { sec } = await show();
    const toggle = await sec.findByRole("switch", { name: "Post to the fediverse" });
    expect(toggle.hasAttribute("disabled")).toBe(true);
    expect(sec.getByText(/sign in with a fediverse account/i)).toBeTruthy();
  });

  it("shows the error when the address is not https", async () => {
    const { user, sec } = await show({ fediverse: [alice] });
    await user.click(await sec.findByRole("switch", { name: "Post to the fediverse" }));
    await user.type(await sec.findByLabelText(/site address/i), "http://blog.example.com");
    await user.click(sec.getByRole("button", { name: /turn on fediverse posting/i }));
    expect((await sec.findByRole("alert")).textContent).toMatch(/https/);
  });

  it("offers to turn off an invalid settings file", async () => {
    const b = createFakeBridge(seed({ fediverse: [alice] }));
    vi.spyOn(b, "getFediverseSettings").mockResolvedValue({
      on: false, problem: "schema: invalid config: .pressroom/fediverse.yml: url must be the site's https address",
      suggestion: { acct: "", instance: "", url: "", key: "fediverse", collections: {} },
    });
    const site = (await b.listSites())[0];
    render(<SiteFediverse bridge={b} site={site} onChanged={() => {}} />);
    expect((await screen.findByText(/settings are invalid/i)).textContent).toMatch(/https address/);
    expect(screen.getByRole("button", { name: /turn off fediverse posting/i })).toBeTruthy();
  });
});
