import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DraftCheck, DraftIssue } from "@pressroom/bridge";
import { FixFirstList } from "../../../src/content/review/FixFirstList";

const ref = (n: string) => ({ collection: "posts", path: `content/posts/${n}.md` });
const issue = (over: Partial<DraftIssue>): DraftIssue => ({
  check: "link",
  ref: ref("a"),
  title: "Alpha",
  detail: "Entry not found",
  line: 4,
  url: "/posts/gone/",
  ...over,
});
const check = (issues: DraftIssue[], entries = 1): DraftCheck => ({ issues, entries });

describe("FixFirstList", () => {
  it("says all is well when nothing needs fixing", () => {
    render(<FixFirstList check={check([], 2)} onOpen={() => {}} />);
    expect(screen.getByRole("status").textContent).toMatch(/Nothing to fix in 2 entries/);
  });
  it("counts what needs fixing and lists it by entry", () => {
    render(
      <FixFirstList
        check={check(
          [
            issue({}),
            issue({
              check: "description",
              detail: "No description",
              line: undefined,
              url: undefined,
            }),
            issue({
              ref: ref("b"),
              title: "Beta",
              check: "relation",
              detail: "Series: x.md not found",
              line: undefined,
              url: undefined,
            }),
          ],
          2,
        )}
        onOpen={() => {}}
      />,
    );
    expect(screen.getByText("3 things to fix before publishing")).toBeTruthy();
    const alpha = within(screen.getByRole("group", { name: "Alpha" }));
    expect(alpha.getAllByRole("listitem")).toHaveLength(2);
    expect(alpha.getByText("/posts/gone/")).toBeTruthy();
    expect(alpha.getByText("Entry not found")).toBeTruthy();
    expect(
      within(screen.getByRole("group", { name: "Beta" })).getByText("Series: x.md not found"),
    ).toBeTruthy();
  });
  it("lists a rule an entry breaks, and opens the entry to fix its fields", async () => {
    const onOpen = vi.fn();
    render(
      <FixFirstList
        check={check([
          issue({
            check: "validation",
            detail: "Title is required",
            line: undefined,
            url: undefined,
          }),
        ])}
        onOpen={onOpen}
      />,
    );
    expect(screen.getByText("Title is required")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Open Alpha to fix the fields" }));
    expect(onOpen).toHaveBeenCalledWith(ref("a"), undefined);
  });
  it("uses the singular for one thing", () => {
    render(<FixFirstList check={check([issue({})])} onOpen={() => {}} />);
    expect(screen.getByText("1 thing to fix before publishing")).toBeTruthy();
  });
  it("opens the entry at the link's line, or without a line for the rest", async () => {
    const onOpen = vi.fn();
    render(
      <FixFirstList
        check={check([
          issue({}),
          issue({
            check: "description",
            detail: "No description",
            line: undefined,
            url: undefined,
          }),
        ])}
        onOpen={onOpen}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Open Alpha at line 4" }));
    expect(onOpen).toHaveBeenLastCalledWith(ref("a"), 4);
    await userEvent.click(
      screen.getByRole("button", { name: "Open Alpha to fix the description" }),
    );
    expect(onOpen).toHaveBeenLastCalledWith(ref("a"), undefined);
  });
  it("shows a check that could not run, and while it runs", () => {
    const { rerender } = render(<FixFirstList check={null} onOpen={() => {}} />);
    expect(screen.getByRole("status").textContent).toMatch(/Checking/);
    rerender(<FixFirstList check={null} error="repository is busy" onOpen={() => {}} />);
    expect(screen.getByRole("alert").textContent).toMatch(/repository is busy/);
  });
});
