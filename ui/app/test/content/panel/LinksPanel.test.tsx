import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { EntryLinks, Link } from "@pressroom/bridge";
import { LinksPanel } from "../../../src/content/panel/LinksPanel";

const ref = (p: string) => ({ collection: "posts", path: `content/posts/${p}.md` });
const link = (over: Partial<Link>): Link => ({
  ref: ref("a"),
  title: "Alpha",
  line: 5,
  bodyLine: 2,
  col: 0,
  text: "to b",
  url: "/posts/b/",
  kind: "internal",
  status: "ok",
  detail: "",
  ...over,
});
const links: EntryLinks = {
  outgoing: [
    link({ target: ref("b"), text: "to b" }),
    link({
      url: "/posts/gone/",
      text: "gone",
      status: "broken",
      detail: "Entry not found",
      line: 7,
      bodyLine: 4,
    }),
    link({
      url: "https://x.test/",
      text: "",
      kind: "external",
      status: "unchecked",
      line: 9,
      bodyLine: 6,
    }),
    link({
      url: "https://y.test/",
      text: "why",
      kind: "external",
      status: "unreachable",
      detail: "timeout",
      line: 10,
      bodyLine: 7,
    }),
  ],
  incoming: [
    link({
      ref: ref("c"),
      title: "Gamma",
      url: "/posts/a/",
      line: 12,
      bodyLine: 3,
      target: ref("a"),
      text: "see a",
    }),
  ],
};

describe("LinksPanel", () => {
  it("lists what the entry links to, with a note on links that are not fine", () => {
    render(<LinksPanel links={links} onOpen={() => {}} onReveal={() => {}} />);
    const out = within(screen.getByRole("region", { name: "Links in this entry" }));
    expect(out.getAllByRole("listitem")).toHaveLength(4);
    expect(out.getByText("Entry not found")).toBeTruthy();
    expect(out.getByText("Not checked yet")).toBeTruthy();
    expect(out.getByText("timeout")).toBeTruthy();
    expect(out.getByText("https://x.test/")).toBeTruthy(); // no text: the address stands in
  });
  it("opens the entry a link reaches, and reveals the line of any link", async () => {
    const onOpen = vi.fn();
    const onReveal = vi.fn();
    render(<LinksPanel links={links} onOpen={onOpen} onReveal={onReveal} />);
    const out = within(screen.getByRole("region", { name: "Links in this entry" }));
    await userEvent.click(out.getByRole("button", { name: "Open to b" }));
    expect(onOpen).toHaveBeenCalledWith(ref("b"));
    await userEvent.click(out.getAllByRole("button", { name: /^Line / })[1]);
    expect(onReveal).toHaveBeenCalledWith(4);
  });
  it("lists the entries that link here, and opens one at the line of its link", async () => {
    const onOpen = vi.fn();
    render(<LinksPanel links={links} onOpen={onOpen} onReveal={() => {}} />);
    const back = within(screen.getByRole("region", { name: "Linked from" }));
    expect(back.getByText("Gamma")).toBeTruthy();
    await userEvent.click(back.getByRole("button", { name: /Gamma/ }));
    expect(onOpen).toHaveBeenCalledWith(ref("c"), 3);
  });
  it("says when there is nothing in a list", () => {
    render(
      <LinksPanel links={{ outgoing: [], incoming: [] }} onOpen={() => {}} onReveal={() => {}} />,
    );
    expect(screen.getByText("No links in this entry")).toBeTruthy();
    expect(screen.getByText("No other entry links here")).toBeTruthy();
  });
  it("shows loading and error states", () => {
    const { rerender } = render(<LinksPanel links={null} onOpen={() => {}} onReveal={() => {}} />);
    expect(screen.getByRole("status").textContent).toMatch(/Loading/);
    rerender(
      <LinksPanel links={null} error="repository is busy" onOpen={() => {}} onReveal={() => {}} />,
    );
    expect(screen.getByRole("alert").textContent).toMatch(/repository is busy/);
  });
  it("notes that it shows the published version", () => {
    render(<LinksPanel links={links} onOpen={() => {}} onReveal={() => {}} />);
    expect(screen.getByText(/published version/i)).toBeTruthy();
  });
});
