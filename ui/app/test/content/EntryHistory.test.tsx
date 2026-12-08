import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { EntryHistory } from "../../src/content/EntryHistory";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const ref = { collection: "posts", path: "content/posts/hello.md" };

describe("EntryHistory offline", () => {
  it("says viewing the history needs a connection", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("entryHistory", new Error("api: entry history: dial tcp: no such host [offline]"));
    const entry = await b.getEntry("site1", ref);
    renderScreen(
      <EntryHistory
        bridge={b}
        siteId="site1"
        entry={entry}
        collectionLabel="Posts"
        onRestored={() => {}}
        onClose={() => {}}
      />,
    );
    expect((await screen.findByRole("alert")).textContent).toBe(
      "You're offline. Viewing the history needs a connection.",
    );
  });

  it("says opening or restoring an older version needs a connection", async () => {
    const b = createFakeBridge(sampleSeed());
    const entry = await b.getEntry("site1", ref);
    const user = userEvent.setup();
    renderScreen(
      <EntryHistory
        bridge={b}
        siteId="site1"
        entry={entry}
        collectionLabel="Posts"
        onRestored={() => {}}
        onClose={() => {}}
      />,
    );
    const first = await screen.findAllByRole("button", { name: /\d/ });
    b.fail("getEntryAt", new Error("api: x: connection refused [offline]"));
    await user.click(first[0]);
    expect((await screen.findByRole("alert")).textContent).toBe(
      "You're offline. Opening an older version needs a connection.",
    );
  });
});
