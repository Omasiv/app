import { describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { CleanupEntry, CleanupPlanView } from "@pressroom/bridge";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { CleanupPlanDialog } from "../../src/reader/cleanup";

const feed = (title: string) => ({
  title,
  items: [{ id: "a", title: `${title} post`, published: "2026-11-01T10:00:00Z" }],
});
const feeds: NonNullable<FakeSeed["feeds"]> = {
  "https://down.example/feed": feed("Down Blog"),
  "https://moved.example/feed": feed("Moved Blog"),
  "https://dup.example/feed": feed("Dup Blog"),
  "https://keep.example/feed": feed("Keeper Blog"),
  "https://old.example/feed": feed("Old Blog"),
  "https://bare.example/feed": feed("Bare Blog"),
  "https://gone.example/feed": feed("Gone Blog"),
};
const none = {
  failingSince: "",
  failures: 0,
  status: 0,
  error: "",
  movedTo: "",
  newestPost: "",
  duplicateOf: [],
};
const entry = (o: Partial<CleanupEntry>): CleanupEntry => ({
  sourceId: "",
  title: "",
  url: "",
  action: "remove",
  reason: "",
  newAddress: "",
  keep: "",
  evidence: [],
  review: false,
  problem: "",
  ...o,
});
const plan: CleanupPlanView = {
  id: "p1",
  createdAt: "2026-11-29T10:00:00Z",
  entries: [
    entry({
      sourceId: "src-1",
      title: "Down Blog",
      evidence: [
        {
          ...none,
          kind: "failing",
          failingSince: "2026-10-01T00:00:00Z",
          failures: 6,
          status: 404,
        },
      ],
    }),
    entry({
      sourceId: "src-2",
      title: "Moved Blog",
      action: "replace_address",
      newAddress: "https://moved.example/new.xml",
      url: "https://moved.example/feed",
      evidence: [{ ...none, kind: "moved", movedTo: "https://moved.example/new.xml" }],
    }),
    entry({
      sourceId: "src-3",
      title: "Dup Blog",
      keep: "src-4",
      evidence: [{ ...none, kind: "duplicate", duplicateOf: ["src-4"] }],
    }),
    entry({
      sourceId: "src-5",
      title: "Old Blog",
      review: true,
      evidence: [{ ...none, kind: "stale", newestPost: "2025-01-05T00:00:00Z" }],
    }),
    entry({ sourceId: "src-6", title: "Bare Blog", review: true }),
    entry({ sourceId: "src-7", title: "Gone Blog", problem: "It is no longer failing." }),
  ],
};
const seed = (): FakeSeed => ({
  ...sampleSeed(),
  feeds,
  subscriptions: Object.keys(feeds).map((url) => ({ url })),
  cleanupPlans: [plan],
});
const show = (onClose = vi.fn(), onApplied = vi.fn()) => {
  const b = createFakeBridge(seed());
  renderScreen(
    <CleanupPlanDialog bridge={b} planId="p1" onClose={onClose} onApplied={onApplied} />,
  );
  return { b, onClose, onApplied, user: userEvent.setup() };
};
const box = (name: string) => screen.getByRole("checkbox", { name }) as HTMLInputElement;

describe("CleanupPlanDialog", () => {
  it("shows evidence for each entry", async () => {
    show();
    await screen.findByText("Down Blog");
    expect(screen.getByText(/Failing since 1 Oct 2026/)).toBeTruthy();
    expect(screen.getByText(/6 failed checks/)).toBeTruthy();
    expect(screen.getAllByText(/https:\/\/moved\.example\/new\.xml/).length).toBeGreaterThan(0);
    expect(
      await screen.findByText(/Keeping Keeper Blog \(1 unread post.*\); removing Dup Blog/),
    ).toBeTruthy();
    expect(screen.getByText(/5 Jan 2025/)).toBeTruthy();
    expect(
      screen.getByText("No evidence from the checks — proposed by your assistant."),
    ).toBeTruthy();
  });

  it("pre-checks failing, moved and duplicate but not stale or evidence-free entries", async () => {
    show();
    await screen.findByText("Down Blog");
    expect(box("Down Blog").checked).toBe(true);
    expect(box("Moved Blog").checked).toBe(true);
    expect(box("Dup Blog").checked).toBe(true);
    expect(box("Old Blog").checked).toBe(false);
    expect(box("Bare Blog").checked).toBe(false);
    expect(screen.getByRole("button", { name: "Apply 3" })).toBeTruthy();
  });

  it("entries with a problem are shown but cannot be checked", async () => {
    show();
    await screen.findByText("Gone Blog");
    expect(screen.getByText("It is no longer failing.")).toBeTruthy();
    expect(box("Gone Blog").disabled).toBe(true);
    expect(box("Gone Blog").checked).toBe(false);
  });

  it("replace address entries warn that read marks do not carry over", async () => {
    show();
    await screen.findByText("Moved Blog");
    expect(screen.getByText("Read marks for this feed do not carry over.")).toBeTruthy();
  });

  it("applies only the checked entries and reports skips", async () => {
    const { b, user, onApplied } = show();
    await screen.findByText("Down Blog");
    await user.click(box("Moved Blog"));
    await user.click(box("Dup Blog"));
    await user.click(box("Old Blog"));
    expect(screen.getByRole("button", { name: "Apply 2" })).toBeTruthy();
    // a source removed elsewhere meanwhile becomes a skip
    await b.unsubscribe("src-5");
    await user.click(screen.getByRole("button", { name: "Apply 2" }));
    expect(await screen.findByText(/1 removed, 0 replaced/)).toBeTruthy();
    expect(screen.getByText(/Old Blog: source is no longer subscribed/)).toBeTruthy();
    const urls = (await b.listFeedSources()).map((s) => s.url);
    expect(urls).not.toContain("https://down.example/feed");
    expect(urls).toContain("https://moved.example/feed");
    expect(onApplied).toHaveBeenCalled();
  });

  it("discard removes the plan and the notice", async () => {
    const { b, user, onClose } = show();
    await screen.findByText("Down Blog");
    await user.click(screen.getByRole("button", { name: "Discard plan" }));
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(await b.listCleanupPlans()).toEqual([]);
  });

  it("a replaced address is a new subscription and the old one is gone", async () => {
    const { b, user } = show();
    await screen.findByText("Down Blog");
    const before = (await b.listFeedSources()).find((s) => s.title === "Moved Blog")!;
    await user.click(box("Down Blog"));
    await user.click(box("Dup Blog"));
    await user.click(screen.getByRole("button", { name: "Apply 1" }));
    expect(await screen.findByText(/0 removed, 1 replaced/)).toBeTruthy();
    const after = await b.listFeedSources();
    expect(after.some((s) => s.id === before.id)).toBe(false);
    expect(after.find((s) => s.url === "https://moved.example/new.xml")?.id).not.toBe(before.id);
  });

  it("ignores a slow load for a plan that is no longer shown", async () => {
    const b = createFakeBridge(seed());
    const real = b.getCleanupPlan;
    let release: () => void = () => {};
    const gate = new Promise<void>((r) => (release = r));
    b.getCleanupPlan = async (id) => {
      if (id !== "p1") {
        return { id, createdAt: "", entries: [entry({ sourceId: "x", title: "Only P2" })] };
      }
      const p = await real(id);
      await gate;
      return p;
    };
    const ui = (id: string) => (
      <CleanupPlanDialog bridge={b} planId={id} onClose={() => {}} onApplied={() => {}} />
    );
    const { rerender } = renderScreen(ui("p1"));
    rerender(ui("p2"));
    await screen.findByText("Only P2");
    release();
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.getByText("Only P2")).toBeTruthy();
    expect(screen.queryByText("Down Blog")).toBeNull();
  });
});
