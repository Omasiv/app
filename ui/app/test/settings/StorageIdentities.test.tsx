import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { StorageIdentity } from "@omasiv/bridge";
import { StorageIdentities } from "../../src/settings/StorageIdentities";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";

const r2: StorageIdentity = {
  id: "st1",
  label: "My R2 account",
  kind: "s3",
  endpoint: "https://acc.r2.cloudflarestorage.com",
  region: "auto",
  accessKeyHint: "9f3a",
  createdAt: "2026-11-01T00:00:00Z",
};
const seed = (extra: Partial<FakeSeed> = {}): FakeSeed => ({ ...sampleSeed(), ...extra });

describe("object storage (Settings > Services)", () => {
  it("an empty section shows its empty line and the header Add storage button, and no form", async () => {
    const b = createFakeBridge(seed());
    render(<StorageIdentities bridge={b} />);
    expect(await screen.findByRole("heading", { name: "No object storage yet" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add storage" })).toBeTruthy();
    expect(screen.queryByLabelText("Endpoint")).toBeNull();
  });

  it("a storage's card holds only the storage; Add storage opens the dialog, and Cancel closes it", async () => {
    const b = createFakeBridge(seed({ storage: [r2] }));
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} />);
    const row = await screen.findByRole("listitem");
    expect(within(row).getByText("My R2 account")).toBeTruthy();
    expect(within(row).getByText("acc.r2.cloudflarestorage.com")).toBeTruthy();
    expect(within(row).getByText("Region auto · Key ending 9f3a")).toBeTruthy();
    expect(within(row).getByText("Not used by any site yet")).toBeTruthy();
    expect(screen.queryByLabelText("Endpoint")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Add storage" }));
    const dialog = within(screen.getByRole("dialog"));
    expect(dialog.getByRole("heading", { name: "Add storage" })).toBeTruthy();
    expect(row.contains(dialog.getByLabelText("Endpoint"))).toBe(false);
    await user.click(dialog.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByLabelText("Endpoint")).toBeNull();
  });

  it("adds a storage and shows it as a row", async () => {
    const b = createFakeBridge(seed({ storage: [r2] }));
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add storage" }));
    const dialog = within(await screen.findByRole("dialog"));
    // The dialog's focus trap moves focus to its first field a moment after it opens; typing before
    // that lands in the wrong field.
    await waitFor(() => expect(document.activeElement).toBe(dialog.getByLabelText("Provider")));
    await user.type(await dialog.findByLabelText("Label"), "Backups");
    await user.type(dialog.getByLabelText("Endpoint"), "https://s3.example.com");
    await user.type(dialog.getByLabelText("Access key"), "AKIAXXXX1234");
    await user.type(dialog.getByLabelText("Secret"), "shh");
    await user.click(dialog.getByRole("button", { name: "Add storage" }));
    expect(await screen.findByText("Backups")).toBeTruthy();
    expect(screen.getAllByRole("listitem")).toHaveLength(2);
  });

  it("a provider fills the endpoint and region; R2 waits for the account ID before Add", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add storage" }));
    const dialog = within(await screen.findByRole("dialog"));
    const add = () => dialog.getByRole("button", { name: "Add storage" }) as HTMLButtonElement;
    // The dialog's focus trap moves focus to its first field a moment after it opens; typing before
    // that lands in the wrong field.
    await waitFor(() => expect(document.activeElement).toBe(dialog.getByLabelText("Provider")));
    await user.type(await dialog.findByLabelText("Label"), "Backups");
    await user.type(dialog.getByLabelText("Access key"), "AKIAXXXX1234");
    await user.type(dialog.getByLabelText("Secret"), "shh");

    await user.selectOptions(dialog.getByLabelText("Provider"), "Cloudflare R2");
    expect((dialog.getByLabelText("Endpoint") as HTMLInputElement).value).toBe(
      "https://<account>.r2.cloudflarestorage.com",
    );
    await waitFor(() => expect(add().disabled).toBe(true));
    await user.clear(dialog.getByLabelText("Endpoint"));
    await user.type(dialog.getByLabelText("Endpoint"), "https://acc.r2.cloudflarestorage.com");
    await waitFor(() => expect(add().disabled).toBe(false));
    await user.selectOptions(dialog.getByLabelText("Provider"), "Backblaze B2");
    expect((dialog.getByLabelText("Endpoint") as HTMLInputElement).value).toBe(
      "https://s3.us-west-004.backblazeb2.com",
    );
    expect((dialog.getByLabelText("Region") as HTMLInputElement).value).toBe("us-west-004");
  });

  it("the Add storage dialog closes after a storage is added", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add storage" }));
    // Let the focus trap settle on the first field before typing (see the tests above).
    await waitFor(() => expect(document.activeElement).toBe(screen.getByLabelText("Provider")));
    await user.type(screen.getByLabelText("Label"), "Backups");
    await user.type(screen.getByLabelText("Endpoint"), "https://s3.example.com");
    await user.type(screen.getByLabelText("Access key"), "AKIAXXXX1234");
    await user.type(screen.getByLabelText("Secret"), "shh");
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add storage" }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("names the sites that use a storage", async () => {
    const s = seed({ storage: [r2] });
    s.sites![0].storageBindings = { default: "st1" };
    const b = createFakeBridge(s);
    render(<StorageIdentities bridge={b} sites={await b.listSites()} />);
    expect(await screen.findByText(`Used by ${s.sites![0].name}`)).toBeTruthy();
  });

  it("confirms a removal under the row; Cancel keeps it; confirming removes it", async () => {
    const b = createFakeBridge(seed({ storage: [r2] }));
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Remove My R2 account" }));
    expect(await screen.findByText("Remove My R2 account from this device?")).toBeTruthy();
    expect(screen.getByText(/Nothing in the bucket is deleted/)).toBeTruthy();
    const strip = () => within(screen.getByRole("group", { name: "Remove My R2 account" }));
    await user.click(strip().getByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/from this device\?/)).toBeNull();
    await user.click(screen.getByRole("button", { name: "Remove My R2 account" }));
    await user.click(strip().getByRole("button", { name: "Remove" }));
    await waitFor(() => expect(screen.queryByText("My R2 account")).toBeNull());
    expect(screen.getByRole("heading", { name: "No object storage yet" })).toBeTruthy();
  });

  it("a storage a site uses can't be removed: the strip names the sites", async () => {
    const s = seed({ storage: [r2] });
    s.sites![0].storageBindings = { default: "st1" };
    const b = createFakeBridge(s);
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} sites={await b.listSites()} />);
    await user.click(await screen.findByRole("button", { name: "Remove My R2 account" }));
    expect(await screen.findByText(`${s.sites![0].name} uses this storage.`)).toBeTruthy();
    expect(
      screen.getByText(/Pick another storage in each site's Settings > Media first/),
    ).toBeTruthy();
    expect(b.calls.some((c) => c.method === "removeStorage")).toBe(false);
  });

  it("edits a storage under its row and tests the connection", async () => {
    const b = createFakeBridge(seed({ storage: [r2] }));
    const user = userEvent.setup();
    render(<StorageIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Edit My R2 account" }));
    const form = within(await screen.findByRole("dialog", { name: "Edit My R2 account" }));
    const label = form.getByLabelText("Label");
    await user.clear(label);
    await user.type(label, "Media bucket");
    await user.type(form.getByLabelText("Bucket"), "refused");
    await user.click(form.getByRole("button", { name: "Test connection My R2 account" }));
    expect(await form.findByText(/access denied/)).toBeTruthy();
    expect(form.getByText("Failed")).toBeTruthy();
    await user.click(form.getByRole("button", { name: "Save" }));
    expect(await screen.findByText("Media bucket")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
