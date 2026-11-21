import { beforeEach, describe, expect, it } from "vitest";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { BulkPlan, Collection } from "@pressroom/bridge";
import { useCommandList } from "@pressroom/commands";
import { EntryList } from "../../src/content/EntryList";
import { resetListMemory } from "../../src/content/list";
import { createFakeBridge, sampleSeed, type FakeBridge } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

type Mode = "auto" | "explicit" | "off";

function seed(bsky: Mode, fedi: Mode) {
  const s = sampleSeed();
  s.atproto = [
    {
      id: "at1",
      handle: "alice.bsky.social",
      did: "did:plc:alice",
      pds: "https://bsky.social",
      createdAt: "2026-11-17T00:00:00Z",
    },
  ];
  s.fediverse = [
    {
      id: "fed1",
      instance: "https://masto.example.com",
      acct: "alice@masto.example.com",
      accountId: "1001",
      displayName: "Alice",
      avatar: "",
      createdAt: "2026-11-21T10:00:00Z",
    },
  ];
  s.blueskySites = {
    site1: {
      did: "did:plc:alice",
      url: "https://blog.example.com",
      key: "bluesky",
      collections: {
        posts: { post: bsky, url: "/posts/{slug}/", template: "{title} {url}", linkCard: true },
      },
    },
  };
  s.fediverseSites = {
    site1: {
      acct: "alice@masto.example.com",
      instance: "https://masto.example.com",
      url: "https://blog.example.com",
      key: "fediverse",
      collections: {
        posts: {
          post: fedi,
          url: "/posts/{slug}/",
          template: "{title}\n\n{url}",
          visibility: "public",
        },
      },
    },
  };
  return s;
}

const posts: Collection = sampleSeed().schemas!.site1.collections[0];
beforeEach(() => resetListMemory());

function show(b: FakeBridge) {
  renderScreen(
    <EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />,
  );
}

async function pickFirst(user: ReturnType<typeof userEvent.setup>) {
  const boxes = await screen.findAllByRole("checkbox", { name: /^Select / });
  await user.click(boxes[0]);
}

describe("the list's Outbox and bulk cross-post", () => {
  it("the Outbox pill is always there on a site that cross-posts, and opens an empty queue", async () => {
    const user = userEvent.setup();
    show(createFakeBridge(seed("explicit", "off")));
    await user.click(await screen.findByRole("button", { name: "Outbox" }));
    const box = await screen.findByRole("dialog", { name: "Outbox" });
    expect(await within(box).findByText("Nothing queued.")).toBeTruthy();
  });

  it("shows no Outbox pill or status chips on a site that cross-posts nowhere", async () => {
    show(createFakeBridge(seed("off", "off")));
    await screen.findAllByRole("checkbox", { name: /^Select / });
    expect(screen.queryByRole("button", { name: /^Outbox/ })).toBeNull();
    expect(screen.queryByLabelText(/^Bluesky:/)).toBeNull();
  });

  it("Cross-post… reviews the posts, queues them, and the Outbox lists them", async () => {
    const b = createFakeBridge(seed("explicit", "off"));
    b.holdOutbox("site1");
    const user = userEvent.setup();
    show(b);
    await pickFirst(user);
    await user.click(await screen.findByRole("button", { name: "Cross-post…" }));
    const review = await screen.findByRole("dialog");
    expect(await within(review).findByText(/1 post to Bluesky/)).toBeTruthy();
    expect(b.calls.some((c) => c.method === "enqueueCrosspost")).toBe(false); // nothing sent yet
    await user.click(within(review).getByRole("button", { name: "Queue 1 post" }));
    const box = await screen.findByRole("dialog", { name: "Outbox" });
    expect(await within(box).findByText("Waiting")).toBeTruthy();
    expect(within(box).getByRole("button", { name: "Stop" })).toBeTruthy();
  });

  it("a send that goes out reads Posted, and a failed one can be retried", async () => {
    const b = createFakeBridge(seed("explicit", "off"));
    const first = (await b.listEntries("site1", "posts")).entries[0];
    b.holdOutbox("site1");
    await b.enqueueCrosspost("site1", [{ ref: first.ref, dest: "bluesky", title: first.title }]);
    b.fail("postToBluesky", new Error("the service said no"), 1);
    await b.runOutbox("site1");
    const user = userEvent.setup();
    show(b);
    await user.click(await screen.findByRole("button", { name: /^Outbox/ }));
    const box = await screen.findByRole("dialog", { name: "Outbox" });
    expect(within(box).getByText(/the service said no/)).toBeTruthy();
    b.holdOutbox("site1", false); // from here the queue sends as it is asked to
    await user.click(within(box).getByRole("button", { name: "Retry" }));
    expect(await within(box).findByText("Posted")).toBeTruthy();
    await user.click(within(box).getByRole("button", { name: "Clear finished" }));
    expect(await within(box).findByText("Nothing queued.")).toBeTruthy();
  });

  it("sending 50 or more posts asks for a tick first", async () => {
    const b = createFakeBridge(seed("explicit", "off"));
    const plan: BulkPlan = {
      send: Array.from({ length: 50 }, (_, i) => ({
        ref: { collection: "posts", path: `content/posts/x${i}.md` },
        title: `X ${i}`,
        dest: "bluesky",
        name: "Bluesky",
        text: `X ${i}`,
        count: 3,
        limit: 300,
        warnings: [],
      })),
      posted: 0,
      skipped: 0,
      drafts: 0,
      signedOut: 0,
      needEdit: 0,
      seconds: 1500,
    };
    b.planCrosspost = async () => plan;
    const user = userEvent.setup();
    show(b);
    await pickFirst(user);
    await user.click(await screen.findByRole("button", { name: "Cross-post…" }));
    const review = await screen.findByRole("dialog");
    const go = await within(review).findByRole("button", { name: "Queue 50 posts" });
    expect((go as HTMLButtonElement).disabled).toBe(true);
    await user.click(within(review).getByRole("checkbox", { name: "Send 50 posts" }));
    expect((go as HTMLButtonElement).disabled).toBe(false);
  });

  it("Skip cross-post on selected… (⌘K) saves a skip into each selected entry, and un-skipping removes it", async () => {
    const b = createFakeBridge(seed("explicit", "off"));
    const user = userEvent.setup();
    let list: ReturnType<typeof useCommandList> = [];
    const Probe = () => {
      list = useCommandList();
      return null;
    };
    renderScreen(
      <>
        <Probe />
        <EntryList
          bridge={b}
          siteId="site1"
          collection={posts}
          onOpen={() => {}}
          onNew={() => {}}
        />
      </>,
    );
    const openSkip = async () => {
      await waitFor(() =>
        expect(list.find((c) => c.id === "list.skip-cross-post-selected")).toBeDefined(),
      );
      act(() => list.find((c) => c.id === "list.skip-cross-post-selected")?.run());
    };
    await pickFirst(user);
    await openSkip();
    const flow = await screen.findByRole("dialog");
    await user.selectOptions(within(flow).getByLabelText("Destination"), "Bluesky");
    await user.click(within(flow).getByRole("button", { name: "Apply" }));
    expect(await within(flow).findByText(/1 done/)).toBeTruthy();
    const first = (await b.listEntries("site1", "posts")).entries[0];
    expect((await b.getEntry("site1", first.ref)).fields.crosspost).toEqual({ bluesky: false });
    await user.click(within(flow).getByRole("button", { name: "Close" }));
    expect(await screen.findByText("Draft")).toBeTruthy();

    await pickFirst(user);
    await openSkip();
    const again = await screen.findByRole("dialog");
    await user.selectOptions(within(again).getByLabelText("Destination"), "Bluesky");
    await user.selectOptions(within(again).getByLabelText("What to do"), "unskip");
    await user.click(within(again).getByRole("button", { name: "Apply" }));
    expect(await within(again).findByText(/1 done/)).toBeTruthy();
    expect((await b.getEntry("site1", first.ref)).fields.crosspost).toBeUndefined();
  });

  it("⌘K has Cross-post selected…, enabled only with a selection", async () => {
    const b = createFakeBridge(seed("explicit", "off"));
    let list: ReturnType<typeof useCommandList> = [];
    const Probe = () => {
      list = useCommandList();
      return null;
    };
    renderScreen(
      <>
        <Probe />
        <EntryList
          bridge={b}
          siteId="site1"
          collection={posts}
          onOpen={() => {}}
          onNew={() => {}}
        />
      </>,
    );
    const cmd = () => list.find((c) => c.id === "list.cross-post-selected");
    await screen.findAllByRole("checkbox", { name: /^Select / });
    expect(cmd()).toBeUndefined(); // a disabled command is not listed
    await pickFirst(userEvent.setup());
    await waitFor(() => expect(cmd()).toBeDefined());
    act(() => cmd()?.run());
    expect(await screen.findByRole("dialog", { name: "Cross-post" })).toBeTruthy();
  });

  it("no Cross-post… button when the site cross-posts nowhere", async () => {
    show(createFakeBridge(seed("off", "off")));
    await pickFirst(userEvent.setup());
    expect(screen.queryByRole("button", { name: "Cross-post…" })).toBeNull();
  });
});
