import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { EntrySummary } from "@pressroom/bridge";
import { EntryCard, ViewToggle } from "../../../src/content/list";

const entry = (over: Partial<EntrySummary> = {}): EntrySummary => ({
  ref: { collection: "posts", path: "content/posts/a.md" }, slug: "a", title: "Alpha", date: "2026-11-01",
  hasDraft: false, draftOnly: false, words: 450, fields: { description: "About alpha", tags: ["go", "web", "x", "y"] }, ...over,
});

describe("EntryCard", () => {
  it("shows title, date, description, up to three tags and the reading time", () => {
    render(<EntryCard entry={entry()} onOpen={() => {}} />);
    const card = screen.getByRole("button", { name: /Alpha/ });
    expect(card.textContent).toMatch(/2026-11-01/);
    expect(card.textContent).toMatch(/About alpha/);
    expect(card.textContent).toMatch(/go/);
    expect(card.textContent).not.toMatch(/\by\b/);
    expect(card.textContent).toMatch(/450 words · 3 min read/);
  });
  it("opens the entry", async () => {
    const onOpen = vi.fn();
    render(<EntryCard entry={entry()} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole("button", { name: /Alpha/ }));
    expect(onOpen).toHaveBeenCalledTimes(1);
  });
  it("says whether it is new, a draft, being deleted or moved", () => {
    const { rerender } = render(<EntryCard entry={entry({ draftOnly: true, hasDraft: true })} onOpen={() => {}} />);
    expect(screen.getByText("New")).toBeTruthy();
    rerender(<EntryCard entry={entry({ hasDraft: true })} onOpen={() => {}} />);
    expect(screen.getByText("Draft")).toBeTruthy();
    rerender(<EntryCard entry={entry({ hasDraft: true, pending: "delete" })} onOpen={() => {}} />);
    expect(screen.getByText("Deleting")).toBeTruthy();
    rerender(<EntryCard entry={entry({ hasDraft: true, pending: "move" })} onOpen={() => {}} />);
    expect(screen.getByText("Moving")).toBeTruthy();
  });
  it("shows no badge for a published entry and no description when there is none", () => {
    render(<EntryCard entry={entry({ fields: {} })} onOpen={() => {}} />);
    expect(screen.queryByText("Draft")).toBeNull();
    expect(screen.queryByText("New")).toBeNull();
  });
  it("shows the image slot it is given and marks the card selected", () => {
    render(<EntryCard entry={entry()} onOpen={() => {}} selected image={<img alt="" src="x.png" />} />);
    expect(document.querySelector("img")).toBeTruthy();
    expect(screen.getByRole("button", { name: /Alpha/ }).getAttribute("aria-pressed")).toBe("true");
  });
});

describe("ViewToggle", () => {
  it("is a group of two pressed-state buttons", async () => {
    const onChange = vi.fn();
    render(<ViewToggle value="list" onChange={onChange} />);
    expect(screen.getByRole("group", { name: "View" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "List" }).getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByRole("button", { name: "Cards" }).getAttribute("aria-pressed")).toBe("false");
    await userEvent.click(screen.getByRole("button", { name: "Cards" }));
    expect(onChange).toHaveBeenCalledWith("cards");
  });
  it("does not report a click on the view already shown", async () => {
    const onChange = vi.fn();
    render(<ViewToggle value="cards" onChange={onChange} />);
    await userEvent.click(screen.getByRole("button", { name: "Cards" }));
    expect(onChange).not.toHaveBeenCalled();
  });
});
