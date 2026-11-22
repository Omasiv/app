import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HNThread } from "@pressroom/bridge";
import { HNDiscussion } from "../../src/reader/HNDiscussion";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const thread: HNThread = {
  id: 5,
  title: "T",
  url: "https://a.example/",
  author: "pg",
  points: 79,
  comments: 3,
  at: "2026-11-22T10:00:00Z",
  text: "",
  link: "https://news.ycombinator.com/item?id=5",
  replies: [
    {
      id: 6,
      author: "ann",
      text: "<p>First thought</p>",
      at: "2026-11-22T10:05:00Z",
      replies: [{ id: 7, author: "pg", text: "A reply", at: "2026-11-22T10:06:00Z", replies: [] }],
    },
    { id: 8, author: "", text: "", at: "", removed: true, replies: [] },
  ],
};

describe("HNDiscussion", () => {
  it("shows the thread, and folds a comment with its replies", async () => {
    const b = createFakeBridge({ ...sampleSeed(), hnThreads: { 5: thread } });
    render(<HNDiscussion bridge={b} id={5} onLink={() => {}} />);
    expect(await screen.findByText("First thought")).toBeTruthy();
    expect(screen.getByText("A reply")).toBeTruthy();
    expect(screen.getByText("Removed")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Fold ann's thread" }));
    expect(screen.queryByText("A reply")).toBeNull();
    expect(screen.getByText("· 1 more")).toBeTruthy();
  });

  it("says when the discussion can't be loaded", async () => {
    const b = createFakeBridge(sampleSeed());
    render(<HNDiscussion bridge={b} id={404} onLink={() => {}} />);
    expect((await screen.findByRole("alert")).textContent).toMatch(/Couldn't load the discussion/);
  });
});
