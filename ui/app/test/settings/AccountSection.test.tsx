import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { AtprotoIdentity, FediverseIdentity, SiteSummary } from "@omasiv/bridge";
import { AtprotoIdentities } from "../../src/settings/AtprotoIdentities";
import { FediverseIdentities } from "../../src/settings/FediverseIdentities";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";

const alice: FediverseIdentity = {
  id: "fed1",
  instance: "https://masto.example.com",
  acct: "alice@masto.example.com",
  accountId: "1001",
  displayName: "Alice",
  avatar: "",
  createdAt: "2026-11-21T10:00:00Z",
};
const bsky: AtprotoIdentity = {
  id: "at1",
  handle: "alice.bsky.social",
  did: "did:plc:alice",
  pds: "https://bsky.social",
  createdAt: "2026-11-17T00:00:00Z",
};
const seed = (extra: Partial<FakeSeed> = {}): FakeSeed => ({ ...sampleSeed(), ...extra });
const siteNamed = (
  base: SiteSummary,
  id: string,
  name: string,
  extra: Partial<SiteSummary> = {},
): SiteSummary => ({ ...base, id, name, ...extra });

describe("a service section (Fediverse)", () => {
  it("an empty section shows its empty line and the header Add button, and no form", async () => {
    const b = createFakeBridge(seed());
    render(<FediverseIdentities bridge={b} />);
    expect(await screen.findByRole("heading", { name: "No Fediverse account yet" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add account" })).toBeTruthy();
    expect(screen.queryByLabelText("Server")).toBeNull();
  });

  it("Add opens the dialog with its title, its one line and the Server field, and Escape closes it", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    expect(screen.getByRole("heading", { name: "Add a Fediverse account" })).toBeTruthy();
    expect(screen.getByText("Enter the server your account is on.")).toBeTruthy();
    const field = screen.getByLabelText("Server") as HTMLInputElement;
    expect(field.placeholder).toBe("e.g. mastodon.social");
    expect(screen.getByText(/show a code to paste here instead/i)).toBeTruthy();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByLabelText("Server")).toBeNull());
  });

  it("an account's card holds only the account; adding is a separate row that opens the form below", async () => {
    const b = createFakeBridge(seed({ fediverse: [alice] }));
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    const row = await screen.findByRole("listitem");
    expect(within(row).getByText("alice@masto.example.com")).toBeTruthy();
    expect(within(row).getByText("Alice · https://masto.example.com")).toBeTruthy();
    expect(within(row).getByText("Connected")).toBeTruthy();
    expect(within(row).getByText("Not used by any site yet")).toBeTruthy();
    expect(within(row).queryByLabelText("Server")).toBeNull();
    expect(screen.queryByLabelText("Server")).toBeNull(); // closed until asked
    const user1 = user;
    expect(screen.getByRole("button", { name: "Add account" })).toBeTruthy();
    await user1.click(screen.getByRole("button", { name: "Add account" }));
    const form = screen.getByLabelText("Server");
    expect(row.contains(form)).toBe(false);
    await user1.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByLabelText("Server")).toBeNull();
  });

  it("says which sites use an account, shortening a long list", async () => {
    const b = createFakeBridge(seed({ fediverse: [alice] }));
    const base = (await b.listSites())[0];
    const sites = [
      siteNamed(base, "s1", "Field Notes", { fediverseAcct: alice.acct }),
      siteNamed(base, "s2", "Darkroom", { fediverseAcct: alice.acct }),
      siteNamed(base, "s3", "Recipes", { fediverseAcct: alice.acct }),
      siteNamed(base, "s4", "Travel", { fediverseAcct: alice.acct }),
      siteNamed(base, "s5", "Other", { fediverseAcct: "someone@else.example" }),
    ];
    render(<FediverseIdentities bridge={b} sites={sites} />);
    expect(await screen.findByText("Used by Field Notes, Darkroom and 2 more")).toBeTruthy();
  });

  it("names three sites in full", async () => {
    const b = createFakeBridge(seed({ fediverse: [alice] }));
    const base = (await b.listSites())[0];
    const sites = ["A", "B", "C"].map((n, i) =>
      siteNamed(base, `s${i}`, n, { fediverseAcct: alice.acct }),
    );
    render(<FediverseIdentities bridge={b} sites={sites} />);
    expect(await screen.findByText("Used by A, B and C")).toBeTruthy();
  });

  it("waits for the browser, then lists the account", async () => {
    const b = createFakeBridge(seed());
    const release = b.hold("waitFediverseSignIn");
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText("Server"), "mastodon.social");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findByText("Approve in your browser.")).toBeTruthy();
    expect(screen.getByText(/We opened mastodon\.social in your browser/)).toBeTruthy();
    expect(screen.queryByLabelText("Server")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Open again" }));
    expect(b.calls.filter((c) => c.method === "openUrl")).toHaveLength(2);
    release();
    expect(await screen.findByText("alice@mastodon.social")).toBeTruthy();
    expect(screen.queryByText("Approve in your browser.")).toBeNull();
  });

  it("Cancel while waiting ends the sign-in and brings the form back", async () => {
    const b = createFakeBridge(seed());
    b.hold("waitFediverseSignIn");
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText("Server"), "mastodon.social");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    await screen.findByText("Approve in your browser.");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(b.calls.some((c) => c.method === "cancelFediverseSignIn")).toBe(true);
    expect(((await screen.findByLabelText("Server")) as HTMLInputElement).value).toBe(
      "mastodon.social",
    );
  });

  it("asks for the pasted code when the server shows one", async () => {
    const b = createFakeBridge(seed({ fediverseNeedsCode: true }));
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText("Server"), "other.example");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findByText("Paste the code from your browser.")).toBeTruthy();
    expect(screen.getByText(/other\.example shows a code after you allow access/)).toBeTruthy();
    const submit = screen.getByRole("button", { name: "Submit" }) as HTMLButtonElement;
    expect(submit.disabled).toBe(true);
    await user.type(screen.getByLabelText("Code"), "abc123");
    await user.click(submit);
    expect(await screen.findByText("alice@other.example")).toBeTruthy();
  });

  it("a failed sign-in marks the field with the reason and Sign in tries again", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    const field = await screen.findByLabelText("Server");
    await user.type(field, "nodots");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/address of your server/);
    expect(field.getAttribute("aria-invalid")).toBe("true");
    await user.clear(field);
    await user.type(field, "mastodon.social");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findByText("alice@mastodon.social")).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("closing the dialog while a sign-in waits ends the sign-in, and no row appears later", async () => {
    const b = createFakeBridge(seed());
    b.hold("waitFediverseSignIn");
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText("Server"), "mastodon.social");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    await screen.findByText("Approve in your browser.");
    await user.keyboard("{Escape}");
    await waitFor(() =>
      expect(b.calls.some((c) => c.method === "cancelFediverseSignIn")).toBe(true),
    );
    expect(screen.queryByText("alice@mastodon.social")).toBeNull();
  });

  it("confirms a removal under the row, and Cancel keeps the account", async () => {
    const b = createFakeBridge(seed({ fediverse: [alice] }));
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Remove alice@masto.example.com" }));
    expect(
      await screen.findByText("Remove alice@masto.example.com from this device?"),
    ).toBeTruthy();
    expect(screen.getByText(/Nothing on the server is deleted/)).toBeTruthy();
    expect(b.calls.some((c) => c.method === "removeFediverse")).toBe(false);
    const strip = within(screen.getByRole("group", { name: "Remove alice@masto.example.com" }));
    await user.click(strip.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/from this device\?/)).toBeNull();
    expect(screen.getByText("alice@masto.example.com")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Remove alice@masto.example.com" }));
    await user.click(
      within(screen.getByRole("group", { name: "Remove alice@masto.example.com" })).getByRole(
        "button",
        { name: "Remove" },
      ),
    );
    await waitFor(() => expect(screen.queryByText("alice@masto.example.com")).toBeNull());
    expect(screen.getByRole("heading", { name: "No Fediverse account yet" })).toBeTruthy();
    expect(screen.queryByLabelText("Server")).toBeNull();
  });

  it("an account a site uses can't be removed: the strip names the sites and links to the first", async () => {
    const b = createFakeBridge(seed({ fediverse: [alice] }));
    const base = (await b.listSites())[0];
    const sites = [
      siteNamed(base, "s1", "Field Notes", { fediverseAcct: alice.acct }),
      siteNamed(base, "s2", "Darkroom", { fediverseAcct: alice.acct }),
    ];
    const onOpenSite = vi.fn();
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} sites={sites} onOpenSite={onOpenSite} />);
    await user.click(await screen.findByRole("button", { name: "Remove alice@masto.example.com" }));
    expect(
      await screen.findByText("Field Notes and Darkroom post with this account."),
    ).toBeTruthy();
    expect(screen.getByText(/Pick another account in each site's settings first/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Remove" })).toBeNull(); // nothing to confirm
    await user.click(screen.getByRole("button", { name: "Open Field Notes settings" }));
    expect(onOpenSite).toHaveBeenCalledWith("s1");
    expect(b.calls.some((c) => c.method === "removeFediverse")).toBe(false);
    await user.click(screen.getByRole("button", { name: "OK" }));
    expect(screen.queryByText(/post with this account/)).toBeNull();
  });
});

describe("a signed-out fediverse account", () => {
  it("says so, explains what waits, and signs in again with its server", async () => {
    const b = createFakeBridge(seed({ fediverse: [{ ...alice, signedOut: true }] }));
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    const row = await screen.findByRole("listitem");
    expect(within(row).getByText("Signed out")).toBeTruthy();
    expect(within(row).queryByText("Connected")).toBeNull();
    expect(within(row).getByText(/Posts and replies wait until you sign in/)).toBeTruthy();
    await user.click(within(row).getByRole("button", { name: "Sign in again" }));
    await waitFor(() =>
      expect(b.calls.find((c) => c.method === "startFediverseSignIn")?.args[0]).toBe(
        "masto.example.com",
      ),
    );
  });
});

describe("a service section (Bluesky and Standard.site)", () => {
  it("signs in with a handle and lists the account with its DID", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<AtprotoIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    const field = screen.getByLabelText("Bluesky handle") as HTMLInputElement;
    expect(field.placeholder).toBe("e.g. alice.bsky.social");
    await user.type(field, "@alice.bsky.social");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    const row = await screen.findByRole("listitem");
    expect(within(row).getByText("@alice.bsky.social")).toBeTruthy();
    expect(within(row).getByText(/^did:plc:/)).toBeTruthy();
    expect(within(row).getByText("Connected")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add account" })).toBeTruthy();
  });

  it("blocks removing an account a site publishes with", async () => {
    const b = createFakeBridge(seed({ atproto: [bsky] }));
    const base = (await b.listSites())[0];
    const sites = [siteNamed(base, "s1", "Field Notes", { atprotoDid: bsky.did })];
    const user = userEvent.setup();
    render(<AtprotoIdentities bridge={b} sites={sites} />);
    expect(await screen.findByText("Used by Field Notes")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Remove @alice.bsky.social" }));
    expect(await screen.findByText("Field Notes posts with this account.")).toBeTruthy();
    expect(b.calls.some((c) => c.method === "removeAtproto")).toBe(false);
  });

  it("an account that can't like or reply yet says so and signs in again with its handle", async () => {
    const b = createFakeBridge(seed({ atproto: [{ ...bsky, canReact: false }] }));
    const user = userEvent.setup();
    render(<AtprotoIdentities bridge={b} />);
    const row = await screen.findByRole("listitem");
    expect(within(row).getByText("Needs sign-in")).toBeTruthy(); // atproto: the session works, but not for likes and replies
    expect(within(row).getByText(/Sign in again to allow likes and replies/)).toBeTruthy();
    await user.click(within(row).getByRole("button", { name: "Sign in again" }));
    await waitFor(() =>
      expect(b.calls.find((c) => c.method === "startAtprotoSignIn")?.args[0]).toBe(
        "alice.bsky.social",
      ),
    );
  });
});
