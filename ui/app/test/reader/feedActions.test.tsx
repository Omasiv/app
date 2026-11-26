import { expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ContextMenu } from "@pressroom/components";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { feedMenu, FeedActionHost, READER_CHANGED } from "../../src/reader/feedActions";

it("runs a feed's sidebar menu actions and confirms unfollow", async () => {
  const b = createFakeBridge({
    ...sampleSeed(),
    feeds: {
      "https://show.test/rss": {
        title: "Show",
        items: [{ id: "one", title: "One", content: "Text", published: "2026-11-20T10:00:00Z" }],
      },
    },
    subscriptions: [{ url: "https://show.test/rss" }],
  });
  let source = (await b.listFeedSources())[0]!;
  source = { ...source, siteUrl: "https://show.test/" };
  const user = userEvent.setup();
  const open = vi.spyOn(b, "openUrl").mockResolvedValue();
  const refresh = vi.spyOn(b, "refreshFeeds");
  const changed = vi.fn();
  window.addEventListener(READER_CHANGED, changed);
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
  const view = renderScreen(
    <>
      <FeedActionHost bridge={b} />
      <ContextMenu label="Show actions" items={feedMenu(source)}>
        <button>Show feed</button>
      </ContextMenu>
    </>,
  );
  const choose = async (name: string) => {
    fireEvent.contextMenu(screen.getByRole("button", { name: "Show feed" }));
    await user.click(screen.getByRole("menuitem", { name }));
  };
  try {
    await choose("Mark all as read");
    await waitFor(async () => expect((await b.listFeedSources())[0]!.unread).toBe(0));
    await choose("Refresh");
    await waitFor(() => expect(refresh).toHaveBeenCalledWith([source.id]));
    await choose("Pause checking");
    await waitFor(async () => expect((await b.listFeedSources())[0]!.options.paused).toBe(true));
    source = { ...source, options: { ...source.options, paused: true } };
    view.rerender(
      <>
        <FeedActionHost bridge={b} />
        <ContextMenu label="Show actions" items={feedMenu(source)}>
          <button>Show feed</button>
        </ContextMenu>
      </>,
    );
    await choose("Resume checking");
    await waitFor(async () => expect((await b.listFeedSources())[0]!.options.paused).toBe(false));
    await choose("Open website");
    expect(open).toHaveBeenCalledWith("https://show.test/");
    await choose("Copy feed address");
    expect(writeText).toHaveBeenCalledWith(source.url);
    await choose("Unfollow…");
    await user.click(screen.getByRole("button", { name: "Keep" }));
    expect(await b.listFeedSources()).toHaveLength(1);
    await choose("Unfollow…");
    await user.click(screen.getByRole("button", { name: "Unfollow" }));
    await waitFor(async () => expect(await b.listFeedSources()).toHaveLength(0));
    expect(changed).toHaveBeenCalled();
  } finally {
    window.removeEventListener(READER_CHANGED, changed);
  }
});
