import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Account, Bridge } from "@omasiv/bridge";
import { Settings, isAccountTab, type SettingsTab } from "../../src/settings/Settings";
import { AccountSettings } from "../../src/settings/AccountSettings";
import { renderScreen } from "../support/render";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";

const account: Account = {
  id: "acc1",
  host: "github.com",
  kind: "github",
  username: "octocat",
  label: "octocat@github.com",
  createdAt: "2026-11-17T00:00:00Z",
  auth: "github-app",
  avatarUrl: "https://avatars.example.com/u/42",
};

function seed(): FakeSeed {
  const s = sampleSeed();
  s.accounts = [account];
  s.sites![0].accountId = "acc1";
  s.schemas!.site1.media = [
    { name: "default", input: "static/images", output: "/images", storage: "repo" },
    {
      name: "covers",
      input: "",
      output: "",
      storage: "s3",
      s3: {
        bucket: "covers",
        publicUrl: "https://cdn.example.com",
        endpoint: "https://e.example.com",
      },
    },
  ];
  return s;
}

function Harness({
  bridge,
  start,
  initial,
}: {
  bridge: Bridge;
  start: SettingsTab;
  initial: Account[];
}) {
  const [tab, setTab] = useState(start);
  const [cadence, setCadence] = useState<"frequent" | "balanced" | "relaxed" | "manual">(
    "balanced",
  );
  const [accounts, setAccounts] = useState(initial);
  const [sites, setSites] = useState<Awaited<ReturnType<Bridge["listSites"]>>>([]);
  if (!sites.length) void bridge.listSites().then(setSites);
  if (isAccountTab(tab)) {
    return (
      <AccountSettings
        bridge={bridge}
        site={sites[0]}
        sites={sites}
        accounts={accounts}
        tab={tab}
        onTab={setTab}
        onAccountsChanged={setAccounts}
        onSitesChanged={() => void bridge.listSites().then(setSites)}
        onAddGit={() => {}}
        syncCadence={cadence}
        onSyncCadence={setCadence}
      />
    );
  }
  return (
    <Settings
      bridge={bridge}
      site={sites[0]}
      accounts={accounts}
      tab={tab}
      onTab={setTab}
      onAccountsChanged={setAccounts}
      onSitesChanged={() => void bridge.listSites().then(setSites)}
      onAddGit={() => {}}
      syncCadence={cadence}
      onSyncCadence={setCadence}
    />
  );
}

async function show(tab: SettingsTab, s = seed()) {
  const b = createFakeBridge(s);
  const user = userEvent.setup();
  renderScreen(<Harness bridge={b} start={tab} initial={s.accounts ?? []} />);
  return { b, user };
}

describe("Settings", () => {
  it("edits a git identity's label and commit author", async () => {
    const { b, user } = await show("git");
    expect(screen.getByText("octocat@github.com")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /edit octocat/i }));
    const form = screen.getByRole("form", { name: /edit octocat/i });
    await user.clear(within(form).getByLabelText(/^label/i));
    await user.type(within(form).getByLabelText(/^label/i), "Personal");
    await user.type(within(form).getByLabelText(/author name/i), "Sam");
    await user.type(within(form).getByLabelText(/author email/i), "sam@example.com");
    await user.click(within(form).getByRole("button", { name: /save/i }));
    expect(await screen.findByText("Personal")).toBeTruthy();
    expect(screen.getByText(/commits as Sam/)).toBeTruthy();
    expect((await b.listAccounts())[0]).toMatchObject({
      label: "Personal",
      authorName: "Sam",
      authorEmail: "sam@example.com",
    });
  });

  it("refuses to remove a git identity a site uses, naming the site", async () => {
    const { user } = await show("git");
    await user.click(screen.getByRole("button", { name: /sign out octocat/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/used by a site: .+/);
    expect(screen.getByText("octocat@github.com")).toBeTruthy();
  });

  it("adds, edits and removes object storage", async () => {
    const { b, user } = await show("storage");
    await user.click(await screen.findByRole("button", { name: "Add storage" }));
    const add = within(screen.getByRole("dialog"));
    await user.type(add.getByLabelText(/^label/i), "My R2");
    await user.type(add.getByLabelText(/^endpoint/i), "https://acc.r2.example.com");
    await user.type(add.getByLabelText(/^access key/i), "AKIA1234");
    await user.type(add.getByLabelText(/^secret/i), "s");
    await user.click(add.getByRole("button", { name: "Add storage" }));
    expect(await screen.findByText("My R2")).toBeTruthy();

    await user.click(screen.getByRole("button", { name: /edit my r2/i }));
    const form = within(await screen.findByRole("dialog", { name: /edit my r2/i }));
    await user.click(form.getByRole("button", { name: "Replace" }));
    await user.type(form.getByLabelText(/new access key/i), "AKIA9999");
    await user.click(form.getByRole("button", { name: /save/i }));
    // A key without a secret is refused, inside the dialog.
    expect((await form.findByRole("alert")).textContent).toMatch(/access key and the secret/);
    await user.type(form.getByLabelText(/new secret/i), "t");
    await user.click(form.getByRole("button", { name: /save/i }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await user.click(await screen.findByRole("button", { name: /edit my r2/i }));
    expect(
      await within(await screen.findByRole("dialog", { name: /edit my r2/i })).findByText(/9999/),
    ).toBeTruthy();
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Cancel" }));

    await user.click(screen.getByRole("button", { name: /remove my r2/i }));
    await user.click(
      within(screen.getByRole("group", { name: /remove my r2/i })).getByRole("button", {
        name: "Remove",
      }),
    );
    await screen.findByRole("heading", { name: /no object storage yet/i });
    expect(await b.listStorage()).toHaveLength(0);
  });

  it("binds a site's S3 target and refuses removing storage in use", async () => {
    const s = seed();
    s.storage = [
      {
        id: "st1",
        label: "E",
        kind: "s3",
        endpoint: "https://e.example.com",
        accessKeyHint: "1234",
        createdAt: "2026-11-17T00:00:00Z",
      },
    ];
    const { b, user } = await show("media", s);
    const select = await screen.findByLabelText(/storage for covers/i);
    await user.selectOptions(select, "st1");
    await screen.findByDisplayValue("E");
    expect((await b.listSites())[0].storageBindings).toEqual({ covers: "st1" });
    expect(screen.queryByLabelText(/storage for default/i)).toBeNull();

    await expect(b.removeStorage("st1")).rejects.toThrow(/used by a site/);
  });

  it("signs in with atproto and refuses removing an account a site uses", async () => {
    const s = seed();
    s.sites![0].atprotoDid = "did:plc:alicebskysocial";
    const { b, user } = await show("atproto", s);
    const atp = within(await screen.findByRole("region", { name: "Bluesky and Standard.site" }));
    await user.click(atp.getByRole("button", { name: "Add account" }));
    const dlg = within(screen.getByRole("dialog"));
    await user.type(dlg.getByLabelText("Bluesky handle"), "@alice.bsky.social");
    await user.click(dlg.getByRole("button", { name: "Continue in browser" }));
    expect(await atp.findByText("@alice.bsky.social")).toBeTruthy();
    expect(b.calls.some((c) => c.method === "openUrl")).toBe(true);
    expect(await atp.findByText(`Used by ${s.sites![0].name}`)).toBeTruthy();
    await user.click(atp.getByRole("button", { name: "Remove @alice.bsky.social" }));
    expect(await atp.findByText(/post with this account|posts with this account/)).toBeTruthy();
    expect(b.calls.some((c) => c.method === "removeAtproto")).toBe(false);
  });
});

describe("Settings validation", () => {
  it("adds a field and a collection, renames one, and saves to omasiv.yml", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    const card = within(sec.getByRole("group", { name: "Collection posts" }));
    const name = card.getAllByLabelText(/^name/i)[0] as HTMLInputElement;
    await user.clear(name);
    await user.type(name, "articles");
    expect(sec.getByText(/doesn't move its files/)).toBeTruthy();
    const addField = sec.getAllByRole("button", { name: "Add field" })[0];
    await user.click(addField);
    const rows = sec.getAllByRole("group").length;
    expect(rows).toBeGreaterThan(0);
    const newField = sec.getByRole("group", { name: /^Field \d+$/ });
    await user.type(within(newField).getByLabelText(/^name/i), "mood");
    await user.selectOptions(within(newField).getByLabelText(/^type/i), "select");
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    expect((await sec.findByRole("alert")).textContent).toMatch(/needs options/);
    await user.type(
      within(sec.getByRole("group", { name: "Field mood" })).getByLabelText(/^options/i),
      "happy, sad",
    );
    // Done saves to the device and returns to the list.
    await user.click(sec.getByRole("button", { name: "Done" }));
    expect((await screen.findAllByText("Collections saved on this device")).length).toBeGreaterThan(
      0,
    );
    await user.click(await sec.findByRole("button", { name: "Add collection" }));
    const fresh = within(sec.getByRole("group", { name: "Collection (new)" }));
    await user.type(fresh.getAllByLabelText(/^name/i)[0], "notes");
    await user.type(fresh.getByLabelText(/^folder/i), "content/notes");
    await user.click(screen.getByRole("button", { name: "Add collection" }));
    await waitFor(async () =>
      expect((await b.getSchema("site1")).collections.map((c) => c.name)).toContain("notes"),
    );
    const saved = await b.getSchema("site1");
    expect(saved.source).toBe("omasiv.yml");
    expect(saved.collections.map((c) => c.name)).toContain("articles");
    expect(saved.collections.map((c) => c.name)).toContain("notes");
    const mood = saved.collections
      .find((c) => c.name === "articles")!
      .fields.find((f) => f.name === "mood");
    expect(mood).toMatchObject({ type: "select", options: ["happy", "sad"] });
    expect(
      (b.calls.filter((c) => c.method === "saveCollections")[0]?.args[2] as { was?: string }[])[0]
        .was,
    ).toBe("posts");
  });

  it("picks a sidebar icon for a collection, or goes back to automatic", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    await user.click(screen.getByRole("button", { name: /^edit posts/i }));
    const card = within(screen.getByRole("group", { name: "Collection posts" }));
    // Nothing chosen: the button shows the automatic icon, which the name gives.
    await user.click(card.getByRole("button", { name: "Sidebar icon: Automatic (pen)" }));
    await user.click(
      within(screen.getByRole("dialog", { name: "Sidebar icon" })).getByRole("radio", {
        name: "Icon: briefcase",
      }),
    );
    expect(card.getByRole("button", { name: "Sidebar icon: briefcase" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    await screen.findByText("Collections saved on this device");
    expect((await b.getSchema("site1")).collections.find((c) => c.name === "posts")?.icon).toBe(
      "briefcase",
    );
    // Saving closed the panel: open it again to go back to automatic.
    await user.click(screen.getByRole("button", { name: /^edit posts/i }));
    const again = within(screen.getByRole("group", { name: "Collection posts" }));
    await user.click(again.getByRole("button", { name: "Sidebar icon: briefcase" }));
    await user.click(
      within(screen.getByRole("dialog", { name: "Sidebar icon" })).getByRole("radio", {
        name: /^Automatic/,
      }),
    );
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    await vi.waitFor(async () =>
      expect(
        (await b.getSchema("site1")).collections.find((c) => c.name === "posts")?.icon,
      ).toBeUndefined(),
    );
  });

  it("sets up relation and ref fields: a target collection, a data file and where its records are", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    await user.click(sec.getAllByRole("button", { name: "Add field" })[0]);
    const rel = within(sec.getByRole("group", { name: /^Field \d+$/ }));
    await user.type(rel.getByLabelText(/^name/i), "series");
    await user.selectOptions(rel.getByLabelText(/^type/i), "relation");
    expect(
      Array.from((rel.getByLabelText(/^collection/i) as HTMLSelectElement).options).map(
        (o) => o.value,
      ),
    ).toEqual(["", "posts", "pages"]);
    await user.selectOptions(rel.getByLabelText(/^collection/i), "pages");
    await user.click(sec.getAllByRole("button", { name: "Add field" })[0]);
    const ref = within(sec.getByRole("group", { name: /^Field \d+$/ }));
    await user.type(ref.getByLabelText(/^name/i), "authors");
    await user.selectOptions(ref.getByLabelText(/^type/i), "list");
    await user.selectOptions(ref.getByLabelText(/^items/i), "ref");
    await user.type(ref.getByLabelText(/^data file/i), "data/authors.yml");
    await user.type(ref.getByLabelText(/^records under/i), "people");
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
    const fields = (await b.getSchema("site1")).collections.find((c) => c.name === "posts")!.fields;
    expect(fields.find((f) => f.name === "series")).toMatchObject({
      type: "relation",
      to: "pages",
    });
    expect(fields.find((f) => f.name === "authors")).toMatchObject({
      type: "list",
      of: "ref",
      file: "data/authors.yml",
      key: "people",
    });
  });

  it("refuses a file name pattern without {slug} and opens that collection", async () => {
    const { user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    await user.click(screen.getByRole("button", { name: /^edit posts/i }));
    const pattern = screen.getByLabelText(/^new file names/i);
    await user.clear(pattern);
    await user.type(pattern, "posts.md");
    // Done refuses the name and keeps the editor open, showing the reason in place.
    await user.click(screen.getByRole("button", { name: "Done" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/needs a token/);
    expect(screen.getByRole("heading", { name: /^Edit / })).toBeTruthy();
  });

  it("sets rules on a field: length, pattern with a tester, unique and a message, and saves them", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    await user.click(sec.getAllByRole("button", { name: "Add field" })[0]);
    const f = within(sec.getByRole("group", { name: /^Field \d+$/ }));
    await user.type(f.getByLabelText(/^name/i), "slug");
    await user.click(f.getByRole("button", { name: /^rules for slug/i }));
    expect(f.queryByLabelText(/^message/i)).toBeNull(); // nothing to explain yet
    await user.type(f.getByLabelText(/^min length/i), "3");
    await user.type(f.getByLabelText(/^max length/i), "40");
    await user.click(f.getByLabelText(/^unique/i));
    await user.click(f.getByLabelText(/^pattern/i));
    await user.paste("[a-z0-9-]+");
    await user.type(f.getByLabelText(/^try a value/i), "ok-slug");
    expect((await f.findByRole("status")).textContent).toBe("Matches");
    await user.clear(f.getByLabelText(/^try a value/i));
    await user.type(f.getByLabelText(/^try a value/i), "No Good");
    await waitFor(() => expect(f.getByRole("status").textContent).toBe("Doesn't match"));
    await user.type(f.getByLabelText(/^message/i), "Lower-case letters, digits and dashes");
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
    const saved = (await b.getSchema("site1")).collections
      .find((c) => c.name === "posts")!
      .fields.find((x) => x.name === "slug");
    expect(saved).toMatchObject({
      type: "string",
      min: 3,
      max: 40,
      unique: true,
      pattern: "[a-z0-9-]+",
      message: "Lower-case letters, digits and dashes",
    });
  });

  it("leaves the body out of the field table, and keeps it when the collection is saved", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    await user.click(screen.getByRole("button", { name: /^edit posts/i }));
    expect(screen.queryByDisplayValue("body")).toBeNull();
    await user.click(screen.getAllByRole("button", { name: "Add field" })[0]);
    await user.type(
      within(screen.getByRole("group", { name: /^Field \d+$/ })).getByLabelText(/^name/i),
      "extra",
    );
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
    const names = (await b.getSchema("site1")).collections
      .find((c) => c.name === "posts")!
      .fields.map((x) => x.name);
    expect(names).toContain("body");
    expect(names).toContain("extra");
  });

  it("shows the rules for the type: items for a list, a value for a number, nothing for a boolean", async () => {
    const { user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    await user.click(sec.getAllByRole("button", { name: "Add field" })[0]);
    const f = within(sec.getByRole("group", { name: /^Field \d+$/ }));
    await user.selectOptions(f.getByLabelText(/^type/i), "list");
    expect(f.getByLabelText(/^min items/i)).toBeTruthy();
    expect(f.queryByLabelText(/^pattern/i)).toBeNull();
    expect(f.queryByLabelText(/^unique/i)).toBeNull();
    await user.selectOptions(f.getByLabelText(/^type/i), "number");
    expect(f.getByLabelText(/^min value/i)).toBeTruthy();
    expect(f.getByLabelText(/^unique/i)).toBeTruthy();
    await user.selectOptions(f.getByLabelText(/^type/i), "boolean");
    expect(f.queryByLabelText(/^min/i)).toBeNull();
    expect(f.queryByLabelText(/^unique/i)).toBeNull();
  });

  it("counts only min, max and pattern in the rules disclosure", async () => {
    const { user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    await user.click(screen.getByRole("button", { name: /^edit posts/i }));
    await user.click(screen.getAllByRole("button", { name: "Add field" })[0]);
    const f = within(screen.getByRole("group", { name: /^Field \d+$/ }));
    await user.type(f.getByLabelText(/^name/i), "title");
    await user.click(f.getByLabelText("Required"));
    const summary = () => f.getByRole("button", { name: /^rules for title/i });
    expect(summary().getAttribute("aria-expanded")).toBe("false");
    expect(summary().textContent).toBe("Rules for title");
    await user.click(f.getByLabelText(/^unique/i));
    expect(summary().getAttribute("aria-expanded")).toBe("false");
    expect(summary().textContent).toBe("Rules for title");
    await user.click(summary());
    await user.type(f.getByLabelText(/^min length/i), "2");
    expect(summary().textContent).toBe("Rules for title · 1 set");
  });

  it("says when a pattern is not valid", async () => {
    const { user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    await user.click(sec.getAllByRole("button", { name: "Add field" })[0]);
    const f = within(sec.getByRole("group", { name: /^Field \d+$/ }));
    await user.click(f.getByRole("button", { name: /^rules for this field/i }));
    await user.click(f.getByLabelText(/^pattern/i));
    await user.paste("[a-");
    await user.type(f.getByLabelText(/^try a value/i), "x");
    expect((await f.findByRole("status")).textContent).toMatch(/^Not a valid pattern/);
  });

  it("drops a field's target when its type changes", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    await user.click(sec.getAllByRole("button", { name: "Add field" })[0]);
    const f = within(sec.getByRole("group", { name: /^Field \d+$/ }));
    await user.type(f.getByLabelText(/^name/i), "x");
    await user.selectOptions(f.getByLabelText(/^type/i), "relation");
    await user.selectOptions(f.getByLabelText(/^collection/i), "pages");
    await user.selectOptions(f.getByLabelText(/^type/i), "string");
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
    const x = (await b.getSchema("site1")).collections
      .find((c) => c.name === "posts")!
      .fields.find((g) => g.name === "x");
    expect(x?.to).toBeUndefined();
  });

  it("shows the guessed page address and saves one the user types", async () => {
    const { b, user } = await show("collections");
    await screen.findByRole("region", { name: "Collections" });
    const sec = screen;
    await user.click(sec.getByRole("button", { name: /^edit posts/i }));
    const card = within(sec.getByRole("group", { name: "Collection posts" }));
    const input = card.getByLabelText(/^page address/i) as HTMLInputElement;
    expect(input.value).toBe("");
    expect(input.placeholder).toBe("Not set"); // the guess is offered below, not shown as if typed
    // The guess sits under the field and fills it when clicked.
    await user.click(card.getByRole("button", { name: /guessed from the folder/i }));
    expect(input.value).toBe("/posts/{slug}/");
    expect(card.queryByRole("button", { name: /guessed from the folder/i })).toBeNull();
    await user.clear(input);
    await user.type(input, "/blog/{{slug}/");
    await user.click(screen.getByRole("button", { name: /^(Done|Add collection)$/ }));
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
    expect((await b.getSchema("site1")).collections[0].url).toBe("/blog/{slug}/");
  });

  it("refuses an author name with angle brackets", async () => {
    const b = createFakeBridge(seed());
    await expect(b.updateAccount("acc1", { authorName: "Sid <sid@example.com>" })).rejects.toThrow(
      /< >/,
    );
  });
});

describe("Remove site", () => {
  it("removes the site from this device", async () => {
    const { b, user } = await show("general");
    await user.click(await screen.findByRole("button", { name: /remove this site/i }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Remove site" }),
    );
    await waitFor(async () => expect(await b.listSites()).toHaveLength(0));
  });

  it("edits the media sources: change one, add an object-storage one, save", async () => {
    const { b, user } = await show("media");
    await user.click(await screen.findByRole("button", { name: "Edit default" }));
    const folder = screen.getByLabelText("Folder (default)");
    await user.clear(folder);
    await user.type(folder, "public/images");
    await user.click(screen.getByRole("button", { name: "Done" }));
    await user.click(screen.getByRole("button", { name: "Add media source" }));
    await user.click(screen.getByRole("radio", { name: "Object storage", checked: false }));
    await user.type(screen.getByLabelText(/^Bucket/), "photos");
    await user.type(screen.getByLabelText(/^Public URL/), "https://cdn.example.com");
    await user.click(screen.getByRole("button", { name: "Done" }));
    await user.click(screen.getByRole("button", { name: "Save changes" }));
    expect(await screen.findByRole("status")).toBeTruthy();
    const media = (await b.getSchema("site1")).media!;
    expect(media[0]).toMatchObject({ name: "default", input: "public/images" });
    expect(media.at(-1)).toMatchObject({
      storage: "s3",
      s3: { bucket: "photos", publicUrl: "https://cdn.example.com" },
    });
  });

  it("cancelling a media source edit puts it back, and cancelling a new one removes it", async () => {
    const { user } = await show("media");
    await user.click(await screen.findByRole("button", { name: "Edit default" }));
    const before = screen.getAllByRole("button", { name: /^Edit / }).length + 1; // the open one has no Edit button
    await user.clear(screen.getByLabelText("Folder (default)"));
    await user.type(screen.getByLabelText("Folder (default)"), "elsewhere");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/elsewhere/)).toBeNull();
    expect(screen.getAllByText(/static\/images/).length).toBeGreaterThan(0);
    await user.click(screen.getByRole("button", { name: "Add media source" }));
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("button", { name: /Edit media2/ })).toBeNull();
    expect(screen.getAllByRole("button", { name: /^Edit / })).toHaveLength(before);
  });
});
