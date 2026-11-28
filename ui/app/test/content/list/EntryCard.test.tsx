import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import { renderScreen as render } from "../../support/render";
import userEvent from "@testing-library/user-event";
import type { EntrySummary } from "@pressroom/bridge";
import { EntryCard, ViewToggle } from "../../../src/content/list";

const entry = (over: Partial<EntrySummary> = {}): EntrySummary => ({
  ref: { collection: "posts", path: "content/posts/a.md" },
  slug: "a",
  title: "Alpha",
  date: "2026-11-01",
  hasDraft: false,
  draftOnly: false,
  words: 450,
  fields: { description: "About alpha", tags: ["go", "web", "x", "y"] },
  ...over,
});

describe("EntryCard", () => {
  it("shows the same facts as a row: title, slug, date, saved time and tags", () => {
    render(
      <EntryCard
        entry={entry({ editedAt: new Date(Date.now() - 4 * 60000).toISOString() })}
        onOpen={() => {}}
      />,
    );
    const card = screen.getByRole("button", { name: /Alpha/ });
    expect(card.textContent).toMatch(/2026-11-01/);
    expect(screen.getByText("a.md")).toBeTruthy(); // the file name
    expect(card.textContent).toMatch(/saved 4 minutes ago/);
    expect(card.textContent).toMatch(/go/);
    expect(card.textContent).not.toMatch(/About alpha|words/);
  });
  it("opens the entry", async () => {
    const onOpen = vi.fn();
    render(<EntryCard entry={entry()} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole("button", { name: /Alpha/ }));
    expect(onOpen).toHaveBeenCalledTimes(1);
  });
  it("says whether it is new, a draft, being deleted or moved", () => {
    const { rerender } = render(
      <EntryCard entry={entry({ draftOnly: true, hasDraft: true })} onOpen={() => {}} />,
    );
    expect(screen.getByText("New")).toBeTruthy();
    rerender(<EntryCard entry={entry({ hasDraft: true })} onOpen={() => {}} />);
    expect(screen.getByText("Draft")).toBeTruthy();
    rerender(<EntryCard entry={entry({ hasDraft: true, pending: "delete" })} onOpen={() => {}} />);
    expect(screen.getByText("Deleting")).toBeTruthy();
    rerender(<EntryCard entry={entry({ hasDraft: true, pending: "move" })} onOpen={() => {}} />);
    expect(screen.getByText("Moving")).toBeTruthy();
  });
  it("shows no badge for a published entry", () => {
    render(<EntryCard entry={entry({ fields: {} })} onOpen={() => {}} />);
    expect(screen.queryByText("Draft")).toBeNull();
    expect(screen.queryByText("New")).toBeNull();
  });
  it("shows the image slot it is given and marks the card selected", () => {
    render(
      <EntryCard entry={entry()} onOpen={() => {}} selected image={<img alt="" src="x.png" />} />,
    );
    expect(document.querySelector("img")).toBeTruthy();
    expect(screen.getByRole("button", { name: /Alpha/ }).getAttribute("aria-pressed")).toBe("true");
  });
});

describe("ViewToggle", () => {
  it("is a radiogroup of two checked-state options", async () => {
    const onChange = vi.fn();
    render(<ViewToggle value="list" onChange={onChange} />);
    expect(screen.getByRole("radiogroup", { name: "View" })).toBeTruthy();
    expect(screen.getByRole("radio", { name: "List" }).getAttribute("aria-checked")).toBe("true");
    expect(screen.getByRole("radio", { name: "Cards" }).getAttribute("aria-checked")).toBe(
      "false",
    );
    await userEvent.click(screen.getByRole("radio", { name: "Cards" }));
    expect(onChange).toHaveBeenCalledWith("cards");
  });
  it("does not report a click on the view already shown", async () => {
    const onChange = vi.fn();
    render(<ViewToggle value="cards" onChange={onChange} />);
    await userEvent.click(screen.getByRole("radio", { name: "Cards" }));
    expect(onChange).not.toHaveBeenCalled();
  });
});
