import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

function seeded() {
  const b = createFakeBridge(sampleSeed());
  b.setHealth({
    issues: [
      {
        check: "seo",
        title: "Hello",
        detail: "No description",
        ref: { collection: "posts", path: "content/posts/hello.md" },
      },
    ],
    entries: 1,
    checkedAt: new Date().toISOString(),
    rev: "r",
    truncated: false,
    skipped: 0,
  });
  return b;
}

function withLinks() {
  const b = seeded();
  const ref = { collection: "posts", path: "content/posts/hello.md" };
  b.setLinks({
    links: [
      {
        ref,
        title: "Hello",
        line: 7,
        bodyLine: 3,
        col: 4,
        text: "x",
        url: "/nope/",
        kind: "internal",
        status: "broken",
        detail: "Entry not found",
      },
    ],
    total: 1,
    unchecked: ["pages"],
    uncheckedExternal: 0,
    checkedAt: new Date().toISOString(),
    rev: "r",
    truncated: false,
  });
  return b;
}

describe("Health flow", () => {
  it("lists broken links first, and opens the entry of a link row", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={withLinks()} />);
    await user.click(await screen.findByRole("button", { name: "Health" }));
    expect((await screen.findByRole("tab", { name: "Links" })).getAttribute("aria-selected")).toBe(
      "true",
    );
    const panel = within(await screen.findByRole("tabpanel"));
    expect(panel.getByText("/nope/")).toBeTruthy();
    await user.click(panel.getByRole("button", { name: "Open at line" }));
    expect(
      await within(screen.getByRole("banner")).findByRole("heading", { level: 1, name: "Hello" }),
    ).toBeTruthy();
  });

  it("goes to Settings > Collections to set a page address", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={withLinks()} />);
    await user.click(await screen.findByRole("button", { name: "Health" }));
    await user.click(await screen.findByRole("button", { name: "Set page address" }));
    expect(
      (await screen.findByRole("tab", { name: "Collections" })).getAttribute("aria-selected"),
    ).toBe("true");
    // The collection's editor opens with its page address in reach (its heading names the collection).
    expect(await screen.findByRole("heading", { name: /^Edit / })).toBeTruthy();
  });

  it("opens from the sidebar and opens an entry from a row", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={seeded()} />);
    await user.click(await screen.findByRole("button", { name: "Health" }));
    const panel = await screen.findByRole("tabpanel");
    await user.click(within(panel).getByRole("button", { name: "Open" }));
    expect(
      await within(screen.getByRole("banner")).findByRole("heading", { level: 1, name: "Hello" }),
    ).toBeTruthy();
  });

  it("opens from the palette", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={seeded()} />);
    await screen.findByRole("banner");
    await screen.findByRole("button", { name: /Hello/ });
    fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
    const input = await screen.findByRole("combobox", { name: "Search or run a command" });
    await waitFor(() => expect(document.activeElement).toBe(input));
    await user.type(input, "health");
    await screen.findByRole("option", { name: /Health/ });
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("group", { name: "Summary" })).toBeTruthy();
  });
});
