import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, CrossDest, EntryCrosspost } from "@pressroom/bridge";
import { CrossPostCards } from "../../src/crosspost";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const ref = { collection: "posts", path: "content/posts/hello.md" };
const dest = (o: Partial<CrossDest>): CrossDest => ({
  id: "bluesky",
  name: "Bluesky",
  mode: "explicit",
  state: "ready",
  skipped: false,
  willAuto: false,
  ...o,
});

/** A bridge whose entry has exactly these destinations. */
function bridgeWith(list: CrossDest[], over: Partial<Bridge> = {}): Bridge {
  const b = createFakeBridge(sampleSeed());
  const out: EntryCrosspost = { key: "crosspost", destinations: list };
  return Object.assign(b, { getEntryCrosspost: async () => out }, over) as Bridge;
}

function show(b: Bridge, p: Partial<React.ComponentProps<typeof CrossPostCards>> = {}) {
  const props = { onSkip: vi.fn(), onOpenServices: vi.fn(), onChanged: vi.fn(), ...p };
  renderScreen(
    <CrossPostCards bridge={b} siteId="site1" entryRef={ref} draftInProgress={false} {...props} />,
  );
  return props;
}
const card = async (name: string) => within(await screen.findByRole("listitem", { name }));

describe("the entry's cross-post cards", () => {
  it("shows one card per destination with a status word and a mark", async () => {
    show(
      bridgeWith([
        dest({ state: "posted", post: { url: "https://bsky.app/p/1" } }),
        dest({ id: "fediverse", name: "Fediverse", state: "signedout" }),
        dest({ id: "micropub", name: "Micropub", mode: "off", state: "off" }),
      ]),
    );
    expect((await card("Bluesky")).getByText("Posted")).toBeTruthy();
    expect((await card("Bluesky")).getByText("bsky.app/…/1").getAttribute("title")).toBe(
      "https://bsky.app/p/1",
    );
    expect((await card("Fediverse")).getByText("Signed out")).toBeTruthy();
    expect(screen.queryByRole("listitem", { name: "Micropub" })).toBeNull();
    expect(screen.getByText("1 posted, 1 needs you")).toBeTruthy();
  });

  it("signed out offers Sign in and retry, which opens Services and posts nothing", async () => {
    const post = vi.fn();
    const user = userEvent.setup();
    const p = show(bridgeWith([dest({ state: "signedout" })], { postToBluesky: post }));
    await user.click((await card("Bluesky")).getByRole("button", { name: "Sign in and retry" }));
    expect(p.onOpenServices).toHaveBeenCalled();
    expect(post).not.toHaveBeenCalled();
  });

  it("Post to… opens the destination's dialog, and a post updates the panel", async () => {
    const user = userEvent.setup();
    const b = createFakeBridge(
      (() => {
        const s = sampleSeed();
        s.atproto = [
          {
            id: "at1",
            handle: "a.bsky.social",
            did: "did:plc:a",
            pds: "https://bsky.social",
            createdAt: "2026-11-17T00:00:00Z",
          },
        ];
        s.blueskySites = {
          site1: {
            did: "did:plc:a",
            url: "https://blog.example.com",
            key: "bluesky",
            collections: {
              posts: {
                post: "explicit",
                url: "/posts/{slug}/",
                template: "{title} {url}",
                linkCard: true,
              },
            },
          },
        };
        return s;
      })(),
    );
    const p = show(b);
    await user.click((await card("Bluesky")).getByRole("button", { name: "Post to Bluesky…" }));
    await user.click(await screen.findByRole("button", { name: "Post" }));
    expect(await screen.findByText(/Posted to Bluesky: https:\/\/bsky.app\//)).toBeTruthy();
    expect(p.onChanged).toHaveBeenCalled();
    await waitFor(async () => expect((await card("Bluesky")).getByText("Posted")).toBeTruthy());
  });

  it("a post whose link was not saved offers Save the link", async () => {
    const save = vi.fn(async () => ({ url: "https://m/1" }));
    const user = userEvent.setup();
    show(
      bridgeWith(
        [
          dest({
            id: "fediverse",
            name: "Fediverse",
            state: "posted",
            post: { url: "https://m/1" },
            linkUnsaved: true,
          }),
        ],
        { postEntryToFediverse: save as never },
      ),
    );
    const c = await card("Fediverse");
    expect(c.getByText(/won't post again/)).toBeTruthy();
    await user.click(c.getByRole("button", { name: "Save the link" }));
    expect(save).toHaveBeenCalledWith("site1", ref, { text: "", visibility: "" });
  });

  it("a dev.to article with shortcodes says it needs a look", async () => {
    show(
      bridgeWith([dest({ id: "devto", name: "dev.to" })], {
        previewDevtoArticle: async () => ({
          title: "T",
          markdown: "m",
          canonicalUrl: "https://x",
          publish: false,
          warnings: ["gallery", "aside"],
        }),
      }),
    );
    const c = await card("dev.to");
    expect(c.getByText("Needs a look")).toBeTruthy();
    expect(c.getByRole("button", { name: "Review and post…" })).toBeTruthy();
  });

  it("Skip and Un-skip ask the screen to save the skip", async () => {
    const user = userEvent.setup();
    const p = show(
      bridgeWith([dest({}), dest({ id: "fediverse", name: "Fediverse", skipped: true })]),
    );
    await user.click((await card("Bluesky")).getByRole("button", { name: "Skip" }));
    expect(p.onSkip).toHaveBeenCalledWith("bluesky", true);
    await user.click((await card("Fediverse")).getByRole("button", { name: "Un-skip" }));
    expect(p.onSkip).toHaveBeenCalledWith("fediverse", false);
  });

  it("with unpublished changes it says so and holds the posting actions", async () => {
    show(bridgeWith([dest({})]), { draftInProgress: true });
    expect(
      await screen.findByText(
        (_, el) => el?.tagName === "P" && /use the published version/i.test(el.textContent ?? ""),
      ),
    ).toBeTruthy();
    const btn = (await card("Bluesky")).getByRole("button", { name: "Post to Bluesky…" });
    expect((btn as HTMLButtonElement).disabled).toBe(true);
  });

  it("offline it says nothing is sent and holds the posting actions", async () => {
    const b = bridgeWith([dest({})]);
    vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    show(b);
    expect(await screen.findByText(/Nothing is sent while offline/)).toBeTruthy();
    const btn = (await card("Bluesky")).getByRole("button", { name: "Post to Bluesky…" });
    expect((btn as HTMLButtonElement).disabled).toBe(true);
    vi.restoreAllMocks();
  });

  it("shows nothing when no destination posts", async () => {
    show(bridgeWith([dest({ mode: "off", state: "off" })]));
    await waitFor(() => expect(screen.queryByText("Cross-posts")).toBeNull());
  });

  it("removes a post's link after asking, and the entry can be posted again", async () => {
    let posted = true;
    const calls: string[] = [];
    const b = bridgeWith([], {
      getEntryCrosspost: async () => ({
        key: "crosspost",
        destinations: [
          posted ? dest({ state: "posted", post: { url: "https://bsky.app/p/1" } }) : dest({}),
        ],
      }),
      unlinkCrosspost: async (_s: string, _r: unknown, d: string) => {
        calls.push(d);
        posted = false;
      },
    });
    show(b);
    const user = userEvent.setup();
    await user.click(
      (await card("Bluesky")).getByRole("button", { name: "Remove the Bluesky link" }),
    );
    expect(calls).toEqual([]); // it asks first
    await user.click((await card("Bluesky")).getByRole("button", { name: "Remove link" }));
    await waitFor(() => expect(calls).toEqual(["bluesky"]));
    expect(await screen.findByText(/Removed the Bluesky link/)).toBeTruthy();
    expect((await card("Bluesky")).getByText("Not posted")).toBeTruthy();
  });
});
