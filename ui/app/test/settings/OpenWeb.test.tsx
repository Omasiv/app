import { afterEach, describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type {
  AtprotoIdentity,
  AtprotoSettings,
  BlueskySettings,
  FediverseIdentity,
  FediverseSettings,
} from "@omasiv/bridge";
import { OpenWeb } from "../../src/settings/OpenWeb";
import {
  createFakeBridge,
  sampleSeed,
  type FakeBridge,
  type FakeSeed,
} from "../support/fakeBridge";
import { setOnline } from "../support/online";
import { renderScreen } from "../support/render";

afterEach(() => setOnline(true));

const alice: AtprotoIdentity = {
  id: "at1",
  handle: "alice.bsky.social",
  did: "did:plc:alice",
  pds: "https://bsky.social",
  createdAt: "2026-11-17T00:00:00Z",
};
const masto: FediverseIdentity = {
  id: "fed1",
  instance: "https://masto.example.com",
  acct: "alice@masto.example.com",
  accountId: "1",
  displayName: "Alice",
  avatar: "",
  createdAt: "2026-11-17T00:00:00Z",
};
const URL = "https://blog.example.com";
const std: AtprotoSettings = {
  did: "did:plc:alice",
  publication: "at://did:plc:alice/site.standard.publication/3p",
  url: URL,
  key: "atproto",
  wellKnown: "static/.well-known/site.standard.publication",
  collections: { posts: { publish: "all", url: "/posts/{slug}/" } },
};
const bsky: BlueskySettings = {
  did: "did:plc:alice",
  url: URL,
  key: "bluesky",
  collections: {
    posts: { post: "explicit", url: "/posts/{slug}/", template: "{title} {url}", linkCard: true },
  },
};
const fedi: FediverseSettings = {
  acct: masto.acct,
  instance: masto.instance,
  url: URL,
  key: "fediverse",
  collections: {
    posts: {
      post: "explicit",
      url: "/posts/{slug}/",
      template: "{title} {url}",
      visibility: "public",
    },
  },
};

type Seed = Partial<FakeSeed>;
async function mount(
  extra: Seed = {},
  props: { onOpenServices?: (tab: string) => void; prepare?: (b: FakeBridge) => void } = {},
) {
  const seed = { ...sampleSeed(), ...extra };
  const b = createFakeBridge(seed);
  props.prepare?.(b);
  const site = (await b.listSites())[0];
  const onOpenServices = props.onOpenServices ?? (() => undefined);
  renderScreen(
    <OpenWeb bridge={b} site={site} onChanged={() => undefined} onOpenServices={onOpenServices} />,
  );
  await screen.findByRole("region", { name: "Cross-post" });
  return { b, user: userEvent.setup() };
}
/** Picks a collection's mode in its Never / Ask me / Always control. */
const pickMode = (
  panel: ReturnType<typeof within>,
  coll: string,
  mode: "Never" | "Ask me" | "Always",
) =>
  userEvent.click(
    within(panel.getByRole("radiogroup", { name: `Cross-post mode for ${coll}` })).getByRole(
      "radio",
      { name: mode },
    ),
  );
const row = (name: string) => within(screen.getByRole("group", { name }));
const allOn = (): Seed => ({
  atproto: [alice],
  fediverse: [masto],
  atprotoSites: { site1: std },
  blueskySites: { site1: bsky },
  fediverseSites: { site1: fedi },
});

describe("Open web", () => {
  it("shows every destination Off, with Set up, when nothing is configured", async () => {
    await mount({ atproto: [alice], fediverse: [masto] });
    for (const name of ["Standard.site", "Bluesky", "Fediverse"]) {
      expect(row(name).getByText("Off")).toBeTruthy();
    }
    expect(screen.getByRole("button", { name: "Set up Bluesky" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Set up Fediverse" })).toBeTruthy();
    expect(screen.getByRole("region", { name: "Publish" })).toBeTruthy();
  });

  it("shows every destination folded on one screen when all are on", async () => {
    await mount(allOn());
    expect(await row("Fediverse").findByText("On")).toBeTruthy();
    expect(row("Standard.site").getByText("On")).toBeTruthy();
    // Only the first destination's settings show until another is picked.
    expect(screen.getAllByRole("group", { name: /settings$/ })).toHaveLength(1);
    expect(screen.getByRole("group", { name: "Standard.site settings" })).toBeTruthy();
  });

  it("says what each destination posts as in its pane's header", async () => {
    const { user } = await mount(allOn());
    await user.click(await screen.findByRole("button", { name: "Edit Fediverse" }));
    expect(
      within(screen.getByRole("group", { name: "Fediverse settings" })).getByText(
        /alice@masto\.example\.com · 1 collection/,
      ),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Edit Bluesky" }));
    expect(
      within(screen.getByRole("group", { name: "Bluesky settings" })).getByText(
        /@alice\.bsky\.social · 1 collection/,
      ),
    ).toBeTruthy();
  });

  it("opens one destination at a time", async () => {
    const { user } = await mount(allOn());
    const bskyBtn = await screen.findByRole("button", { name: "Edit Bluesky" });
    expect(bskyBtn.getAttribute("aria-current")).toBeNull();
    await user.click(bskyBtn);
    expect(bskyBtn.getAttribute("aria-current")).toBe("true");
    expect(screen.getByRole("group", { name: "Bluesky settings" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Edit Fediverse" }));
    expect(screen.queryByRole("group", { name: "Bluesky settings" })).toBeNull();
    expect(screen.getByRole("group", { name: "Fediverse settings" })).toBeTruthy();
  });

  it("Catch up reviews what a destination never got, and queues it only on confirm", async () => {
    const { b, user } = await mount(allOn(), { prepare: (x) => x.holdOutbox("site1") });
    await user.click(await screen.findByRole("button", { name: "Edit Bluesky" }));
    await user.click(screen.getByRole("button", { name: "Catch up…" }));
    const review = await screen.findByRole("dialog");
    const go = await within(review).findByRole("button", { name: /^Queue \d+ posts?$/ });
    expect(b.calls.some((c) => c.method === "enqueueCrosspost")).toBe(false);
    await user.click(go);
    await waitFor(() => expect(b.calls.some((c) => c.method === "enqueueCrosspost")).toBe(true));
    expect(await screen.findByText(/Open the Outbox on the entries list/)).toBeTruthy();
  });

  it("offers no Catch up for a destination that is not set up", async () => {
    await mount({ atproto: [alice] });
    expect(screen.queryByRole("button", { name: "Catch up…" })).toBeNull();
  });

  it("turns Bluesky on with Standard.site off", async () => {
    const { b, user } = await mount({ atproto: [alice] });
    await user.click(screen.getByRole("button", { name: "Set up Bluesky" }));
    const panel = within(screen.getByRole("group", { name: "Bluesky settings" }));
    await user.type(panel.getByLabelText("Site address"), URL);
    await pickMode(panel, "posts", "Ask me");
    await user.click(panel.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(row("Bluesky").getByText("On")).toBeTruthy());
    const call = b.calls.find((c) => c.method === "saveBlueskySettings");
    expect(call?.args[1]).toMatchObject({
      identityId: "at1",
      url: URL,
      collections: { posts: { post: "explicit", linkCard: true } },
    });
    expect((await b.listSites())[0].blueskyDid).toBe("did:plc:alice");
    expect(row("Standard.site").getByText("Off")).toBeTruthy();
    expect(b.calls.some((c) => c.method === "enableAtproto")).toBe(false);
  });

  it("sends people with no account to Services", async () => {
    const onOpenServices = vi.fn();
    const { user } = await mount({}, { onOpenServices });
    await user.click(screen.getByRole("button", { name: "Set up Bluesky" }));
    const panel = within(screen.getByRole("group", { name: "Bluesky settings" }));
    expect(panel.getByText(/No Bluesky account on this device/)).toBeTruthy();
    expect(panel.queryByLabelText("Site address")).toBeNull();
    await user.click(panel.getByRole("button", { name: /Sign in in Settings/ }));
    // Bluesky's sign-in opens the Bluesky and Standard.site tab, not the old Services page.
    expect(onOpenServices).toHaveBeenCalledWith("atproto");
  });

  it("previews the post and counts it against the limit", async () => {
    const { user } = await mount(allOn());
    await user.click(await screen.findByRole("button", { name: "Edit Fediverse" }));
    const panel = within(screen.getByRole("group", { name: "Fediverse settings" }));
    const text = panel.getByLabelText("Post text for posts");
    // A link counts as 23 characters, so a short template is far from the limit.
    expect(await panel.findByText(/\/ 500/)).toBeTruthy();
    expect(panel.getByRole("status").textContent).not.toMatch(/✕/);
    // Only the body is cut to fit; a title that is too long on its own still goes over.
    fireEvent.change(text, { target: { value: `${"x".repeat(520)} {url}` } });
    await waitFor(() => expect(panel.getByRole("status").textContent).toMatch(/✕/));
    expect(panel.getByRole("status").className).toMatch(/over/);
    expect(panel.getByText(/over the limit/)).toBeTruthy();
  });

  it("flags a signed-out account on its row and sends you to Services", async () => {
    const onOpenServices = vi.fn();
    const { user } = await mount(
      { ...allOn(), fediverse: [{ ...masto, signedOut: true }] },
      { onOpenServices },
    );
    expect(await row("Fediverse").findByText("Signed out")).toBeTruthy();
    expect(row("Bluesky").queryByText("Signed out")).toBeNull();
    await user.click(row("Fediverse").getByRole("button", { name: "Edit Fediverse" }));
    await user.click(
      within(screen.getByRole("group", { name: "Fediverse settings" })).getByRole("button", {
        name: "Sign in again",
      }),
    );
    expect(onOpenServices).toHaveBeenCalled();
  });

  it("asks before closing a panel with unsaved changes", async () => {
    const { user } = await mount(allOn());
    await user.click(await screen.findByRole("button", { name: "Edit Bluesky" }));
    const panel = within(screen.getByRole("group", { name: "Bluesky settings" }));
    expect(panel.getByRole("button", { name: "Save" })).toHaveProperty("disabled", true);
    expect(panel.queryByRole("button", { name: "Discard" })).toBeNull();
    await pickMode(panel, "posts", "Never");
    expect(panel.getByRole("button", { name: "Save" })).toHaveProperty("disabled", false);
    expect(panel.getByText(/Unsaved changes/)).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Edit Fediverse" }));
    const dialog = within(screen.getByRole("alertdialog"));
    await user.click(dialog.getByRole("button", { name: "Keep editing" }));
    expect(screen.getByRole("group", { name: "Bluesky settings" })).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Edit Fediverse" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Discard changes" }),
    );
    expect(screen.getByRole("group", { name: "Fediverse settings" })).toBeTruthy();
    expect(screen.queryByRole("group", { name: "Bluesky settings" })).toBeNull();
  });

  it("turns Standard.site on and shows the link step once it is", async () => {
    const { b, user } = await mount({ atproto: [alice], blueskySites: { site1: bsky } });
    expect(screen.queryByRole("region", { name: "Link your site to the publication" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Set up Standard.site" }));
    const panel = within(screen.getByRole("group", { name: "Standard.site settings" }));
    await user.type(panel.getByLabelText("Site address"), URL);
    await user.click(panel.getByRole("button", { name: "Turn on Standard.site" }));
    await waitFor(() => expect(row("Standard.site").getByText("On")).toBeTruthy());
    expect(b.calls.some((c) => c.method === "enableAtproto")).toBe(true);
    expect(
      await screen.findByRole("region", { name: "Link your site to the publication" }),
    ).toBeTruthy();
  });

  it("explains the link tag and checks the live site", async () => {
    const { user } = await mount(allOn());
    const panel = within(
      await screen.findByRole("region", { name: "Link your site to the publication" }),
    );
    expect(panel.getByText("/.well-known/site.standard.publication")).toBeTruthy();
    expect(panel.getByText(/<link rel="site\.standard\.document"/)).toBeTruthy();
    await user.click(panel.getByRole("button", { name: "Check live site" }));
    expect((await panel.findByRole("status")).textContent).toMatch(/404/);
  });

  it("turns the fediverse on with a visibility, then off again", async () => {
    const { b, user } = await mount({ fediverse: [masto] });
    await user.click(screen.getByRole("button", { name: "Set up Fediverse" }));
    let panel = within(screen.getByRole("group", { name: "Fediverse settings" }));
    await user.type(panel.getByLabelText("Site address"), URL);
    await pickMode(panel, "posts", "Ask me");
    await user.click(
      within(panel.getByRole("radiogroup", { name: "Visibility for posts posts" })).getByRole(
        "radio",
        { name: "Unlisted" },
      ),
    );
    await user.click(panel.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(row("Fediverse").getByText("On")).toBeTruthy());
    const st = await b.getFediverseSettings("site1");
    expect(st.settings?.collections.posts).toMatchObject({
      post: "explicit",
      visibility: "unlisted",
    });
    expect(st.settings?.url).toBe(URL);
    expect((await b.listSites())[0].fediverseAcct).toBe(masto.acct);
    panel = within(await screen.findByRole("group", { name: "Fediverse settings" }));
    expect(panel.getByText(/1 collection · Unlisted/)).toBeTruthy();
    await user.click(panel.getByRole("button", { name: "Turn off" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Turn off Fediverse" }),
    );
    await waitFor(() => expect(row("Fediverse").getByText("Off")).toBeTruthy());
    expect((await b.listSites())[0].fediverseAcct).toBeUndefined();
  });

  it("shows why saving was refused", async () => {
    const { user } = await mount({ fediverse: [masto] });
    await user.click(screen.getByRole("button", { name: "Set up Fediverse" }));
    const panel = within(screen.getByRole("group", { name: "Fediverse settings" }));
    await user.type(panel.getByLabelText("Site address"), "http://blog.example.com");
    await user.click(panel.getByRole("button", { name: "Save" }));
    const alert = await panel.findByRole("alert");
    expect(alert.textContent).toMatch(/https/);
    // It sits after the collection cards, by the Save button, not above them.
    const follows = (a: Node, b: Node) =>
      !!(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
    expect(follows(panel.getByRole("group", { name: "Collections" }), alert)).toBe(true);
    expect(follows(alert, panel.getByRole("button", { name: "Save" }))).toBe(true);
  });

  it("offers a way out of an invalid settings file", async () => {
    const { user, b } = await mount(
      { fediverse: [masto] },
      {
        prepare: (bridge) =>
          void vi.spyOn(bridge, "getFediverseSettings").mockResolvedValue({
            on: false,
            problem:
              "schema: invalid config: .omasiv/fediverse.yml: url must be the site's https address",
            suggestion: { acct: "", instance: "", url: "", key: "fediverse", collections: {} },
          }),
      },
    );
    expect(row("Fediverse").getByText("Fix needed")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Set up Fediverse" }));
    const panel = within(screen.getByRole("group", { name: "Fediverse settings" }));
    expect(panel.getByText(/settings are invalid/).textContent).toMatch(/https address/);
    await user.click(panel.getByRole("button", { name: "Turn off Fediverse posting" }));
    // The fake has no file to remove, so it reports that; the point is the way out is offered.
    await waitFor(() => expect(b.calls.some((c) => c.method === "disableFediverse")).toBe(true));
  });

  it("turns Standard.site off", async () => {
    const { b, user } = await mount(allOn());
    await user.click(await screen.findByRole("button", { name: "Edit Standard.site" }));
    const panel = within(screen.getByRole("group", { name: "Standard.site settings" }));
    expect((panel.getByLabelText("Name") as HTMLInputElement).value).toBe("octocat/site");
    await user.click(panel.getByRole("button", { name: "Turn off" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", {
        name: "Turn off Standard.site",
      }),
    );
    await waitFor(() => expect(row("Standard.site").getByText("Off")).toBeTruthy());
    expect((await b.listSites())[0].atprotoDid).toBeUndefined();
  });

  it("explains why it can't change anything while offline", async () => {
    setOnline(false);
    const { user } = await mount({ atproto: [alice] });
    await user.click(screen.getByRole("button", { name: "Set up Standard.site" }));
    const panel = within(screen.getByRole("group", { name: "Standard.site settings" }));
    expect(panel.getByRole("note").textContent).toBe(
      "You're offline. Changing the Standard.site settings needs a connection.",
    );
    expect(panel.getByRole("button", { name: "Turn on Standard.site" })).toHaveProperty(
      "disabled",
      true,
    );
  });

  it("offers Never, Ask me and Always per collection, and says what each does", async () => {
    const { user } = await mount({ atproto: [alice], fediverse: [masto] });
    await user.click(screen.getByRole("button", { name: "Set up Bluesky" }));
    const panel = within(screen.getByRole("group", { name: "Bluesky settings" }));
    const card = within(panel.getByRole("region", { name: "posts" }));
    const group = within(panel.getByRole("radiogroup", { name: "Cross-post mode for posts" }));
    expect(group.getAllByRole("radio").map((r) => r.textContent)).toEqual([
      "Never",
      "Ask me",
      "Always",
    ]);
    expect(card.getByText("Never sent")).toBeTruthy();
    await pickMode(panel, "posts", "Always");
    expect(card.getByText("Sent every time you publish")).toBeTruthy();
    expect(panel.getByText(/without asking/)).toBeTruthy();
    await pickMode(panel, "posts", "Ask me");
    expect(card.getByText("Asks each time you publish")).toBeTruthy();
  });

  it("moves between modes with the arrow keys", async () => {
    const { user } = await mount(allOn());
    await user.click(await screen.findByRole("button", { name: "Edit Bluesky" }));
    const panel = within(screen.getByRole("group", { name: "Bluesky settings" }));
    const ask = within(
      panel.getByRole("radiogroup", { name: "Cross-post mode for posts" }),
    ).getByRole("radio", { name: "Ask me" });
    ask.focus();
    await user.keyboard("{ArrowRight}");
    expect(
      within(panel.getByRole("radiogroup", { name: "Cross-post mode for posts" }))
        .getByRole("radio", { name: "Always" })
        .getAttribute("aria-checked"),
    ).toBe("true");
  });

  it("saves Always as the collection's mode and says so on the row", async () => {
    const { b, user } = await mount({ atproto: [alice], fediverse: [masto] });
    await user.click(screen.getByRole("button", { name: "Set up Fediverse" }));
    const panel = within(screen.getByRole("group", { name: "Fediverse settings" }));
    await user.type(panel.getByLabelText("Site address"), URL);
    await pickMode(panel, "posts", "Always");
    await user.click(panel.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(row("Fediverse").getByText("On")).toBeTruthy());
    expect((await b.getFediverseSettings("site1")).settings?.collections.posts.post).toBe("auto");
    expect(
      within(screen.getByRole("group", { name: "Fediverse settings" })).getByText(
        /1 collection · .*posts automatically/,
      ),
    ).toBeTruthy();
  });

  it("describes how each row posts: automatically, on request, or both", async () => {
    const auto = (c: typeof bsky.collections.posts) => ({ ...c, post: "auto" as const });
    await mount({
      ...allOn(),
      blueskySites: { site1: { ...bsky, collections: { posts: auto(bsky.collections.posts) } } },
      fediverseSites: {
        site1: {
          ...fedi,
          collections: {
            posts: auto(fedi.collections.posts as never) as never,
            notes: { ...fedi.collections.posts, post: "explicit" },
          },
        },
      },
    });
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Edit Bluesky" }));
    expect(
      within(screen.getByRole("group", { name: "Bluesky settings" })).getByText(
        /posts automatically/,
      ),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Edit Fediverse" }));
    expect(
      within(screen.getByRole("group", { name: "Fediverse settings" })).getByText(
        /2 collections · .*some automatic/,
      ),
    ).toBeTruthy();
  });

  describe("post text per collection", () => {
    const two = {
      ...allOn(),
      blueskySites: {
        site1: {
          ...bsky,
          collections: {
            posts: bsky.collections.posts,
            notes: { ...bsky.collections.posts, url: "/notes/{slug}/", template: "{title} {url}" },
          },
        },
      },
    };
    const open = async (seed: Seed) => {
      const m = await mount(seed);
      await m.user.click(await screen.findByRole("button", { name: "Edit Bluesky" }));
      return { ...m, panel: within(screen.getByRole("group", { name: "Bluesky settings" })) };
    };

    it("gives each collection its own text and saves them apart", async () => {
      const { b, user, panel } = await open(two);
      await user.click(panel.getByRole("radio", { name: "notes" }));
      fireEvent.change(panel.getByLabelText("Post text for notes"), {
        target: { value: "{body}\n\n{url}" },
      });
      await user.click(panel.getByRole("button", { name: "Save" }));
      await waitFor(async () => {
        const c = (await b.getBlueskySettings("site1")).settings?.collections;
        expect(c?.notes.template).toBe("{body}\n\n{url}");
        expect(c?.posts.template).toBe("{title} {url}");
      });
    });

    it("inserts a value where the cursor is", async () => {
      const { user, panel } = await open(two);
      const box = panel.getByLabelText("Post text for posts") as HTMLTextAreaElement;
      box.focus();
      box.setSelectionRange(5, 5);
      await user.click(panel.getByRole("button", { name: "Insert body in posts" }));
      expect(box.value).toBe("{titl{body}e} {url}");
      await user.click(panel.getByRole("radio", { name: "notes" }));
      expect(panel.getByRole("button", { name: "Insert date in notes" })).toBeTruthy();
    });

    it("previews the body cut to the limit, on the collection's latest entry", async () => {
      const long = "A long sentence about things. ".repeat(20);
      const { panel } = await open({
        ...two,
        entries: {
          site1: {
            "content/posts/long.md": {
              ref: { collection: "posts", path: "content/posts/long.md" },
              slug: "long",
              fields: { title: "Long one", date: "2026-11-01" },
              keys: ["title", "date"],
              body: long,
              format: "yaml-frontmatter",
              source: "main",
              base: "rev1",
              readOnly: false,
            },
          },
        },
      });
      fireEvent.change(panel.getByLabelText("Post text for posts"), {
        target: { value: "{body}\n\n{url}" },
      });
      const prev = within(await screen.findByLabelText("Preview for posts"));
      await waitFor(() => expect(prev.getByText(/using “Long one”/)).toBeTruthy());
      await waitFor(() => expect(prev.getByRole("status").textContent).toMatch(/\d+ \/ 300/));
      const n = Number(/(\d+) \/ 300/.exec(prev.getByRole("status").textContent!)![1]);
      expect(n).toBeLessThanOrEqual(300);
      expect(n).toBeGreaterThan(250);
    });

    it("shows why a text is refused", async () => {
      const { panel } = await open(two);
      fireEvent.change(panel.getByLabelText("Post text for posts"), {
        target: { value: "{nope}" },
      });
      expect(
        await within(await screen.findByLabelText("Preview for posts")).findByRole("alert"),
      ).toBeTruthy();
    });
  });
});
