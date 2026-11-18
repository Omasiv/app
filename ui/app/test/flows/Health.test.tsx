import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

function seeded() {
  const b = createFakeBridge(sampleSeed());
  b.setHealth({
    issues: [{ check: "seo", title: "Hello", detail: "No description", ref: { collection: "posts", path: "content/posts/hello.md" } }],
    entries: 1, checkedAt: new Date().toISOString(), rev: "r", truncated: false, skipped: 0,
  });
  return b;
}

describe("Health flow", () => {
  it("opens from the sidebar and opens an entry from a row", async () => {
    const user = userEvent.setup();
    render(<App bridge={seeded()} />);
    await user.click(await screen.findByRole("button", { name: "Health" }));
    const panel = await screen.findByRole("tabpanel");
    await user.click(within(panel).getByRole("button", { name: "Open" }));
    expect(await within(screen.getByRole("banner")).findByRole("heading", { level: 1, name: "Hello" })).toBeTruthy();
  });

  it("opens from the palette", async () => {
    const user = userEvent.setup();
    render(<App bridge={seeded()} />);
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
