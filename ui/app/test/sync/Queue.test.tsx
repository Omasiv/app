import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { QueueItem, QueueStatus } from "@pressroom/bridge";
import { QueueCount } from "../../src/sync/QueueCount";
import { QueueList } from "../../src/sync/QueueList";
import { QueueRow } from "../../src/sync/QueueRow";

const ref = { collection: "posts", path: "content/posts/a.md" };
const item = (over: Partial<QueueItem> = {}): QueueItem => ({
  id: "save:posts/a",
  kind: "save",
  draft: "posts/a",
  entry: ref,
  title: "Alpha",
  state: "waiting",
  since: "2026-11-19T10:00:00Z",
  ...over,
});
const handlers = () => ({
  onOpen: vi.fn(),
  onRetry: vi.fn(),
  onDiscard: vi.fn(),
  onResolve: vi.fn(),
});
const status = (items: QueueItem[], over: Partial<QueueStatus> = {}): QueueStatus => ({
  items,
  offline: false,
  needsSignIn: false,
  ...over,
});

describe("QueueCount", () => {
  it("shows how many are waiting, and nothing when none are", () => {
    const { container, rerender } = render(<QueueCount count={3} />);
    expect(screen.getByLabelText("3 waiting to sync").textContent).toBe("3");
    rerender(<QueueCount count={0} />);
    expect(container.textContent).toBe("");
  });
  it("says offline when it is, even with nothing waiting", () => {
    render(<QueueCount count={0} offline />);
    expect(screen.getByLabelText("Offline").textContent).toBe("Offline");
  });
  it("caps a big number", () => {
    render(<QueueCount count={250} />);
    expect(screen.getByLabelText("250 waiting to sync").textContent).toBe("99+");
  });
});

describe("QueueRow", () => {
  it("names the entry and what is waiting, and opens it", async () => {
    const h = handlers();
    render(<QueueRow item={item()} {...h} />);
    expect(screen.getByText("Saved on this device, not synced yet")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Open Alpha" }));
    expect(h.onOpen).toHaveBeenCalledWith(ref);
  });
  it("a publish says it will publish when back online", () => {
    render(<QueueRow item={item({ id: "publish:posts/a", kind: "publish" })} {...handlers()} />);
    expect(screen.getByText("Will publish when you're back online")).toBeTruthy();
  });
  it("a blocked or failed item shows why and can be retried", async () => {
    const h = handlers();
    const { rerender } = render(
      <QueueRow
        item={item({
          id: "publish:posts/a",
          kind: "publish",
          state: "blocked",
          reason: "2 things to fix before publishing",
        })}
        {...h}
      />,
    );
    expect(screen.getByText("2 things to fix before publishing")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Retry Alpha" }));
    expect(h.onRetry).toHaveBeenCalledWith("publish:posts/a");
    rerender(<QueueRow item={item({ state: "failed", reason: "repository is busy" })} {...h} />);
    expect(screen.getByText("repository is busy")).toBeTruthy();
  });
  it("a waiting item has no retry", () => {
    render(<QueueRow item={item()} {...handlers()} />);
    expect(screen.queryByRole("button", { name: /Retry/ })).toBeNull();
  });
  it("a save blocked by another device offers mine or theirs", async () => {
    const h = handlers();
    render(
      <QueueRow
        item={item({
          state: "blocked",
          reason: "changed on another device since it was opened here",
        })}
        {...h}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Keep my version of Alpha" }));
    expect(h.onResolve).toHaveBeenLastCalledWith("posts/a", "mine");
    await userEvent.click(
      screen.getByRole("button", { name: "Use the other device's version of Alpha" }),
    );
    expect(h.onResolve).toHaveBeenLastCalledWith("posts/a", "theirs");
  });
  it("a blocked publish has no mine or theirs", () => {
    render(
      <QueueRow item={item({ kind: "publish", state: "blocked", reason: "x" })} {...handlers()} />,
    );
    expect(screen.queryByRole("button", { name: /Keep my version/ })).toBeNull();
  });
  it("asks before throwing away saves, and not before forgetting a publish", async () => {
    const h = handlers();
    const { rerender } = render(<QueueRow item={item()} {...h} />);
    await userEvent.click(screen.getByRole("button", { name: "Discard Alpha" }));
    expect(h.onDiscard).not.toHaveBeenCalled();
    expect(screen.getByText(/Throw away the saves on this device/)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/Throw away/)).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Discard Alpha" }));
    await userEvent.click(screen.getByRole("button", { name: "Throw away" }));
    expect(h.onDiscard).toHaveBeenCalledWith("save:posts/a");
    rerender(<QueueRow item={item({ id: "publish:posts/a", kind: "publish" })} {...h} />);
    await userEvent.click(screen.getByRole("button", { name: "Discard Alpha" }));
    expect(h.onDiscard).toHaveBeenLastCalledWith("publish:posts/a");
  });
});

describe("QueueList", () => {
  it("says everything is synced when nothing waits", () => {
    render(<QueueList status={status([])} onSyncNow={() => {}} {...handlers()} />);
    expect(screen.getByRole("status").textContent).toMatch(/Everything is synced/);
  });
  it("lists the items", () => {
    render(
      <QueueList
        status={status([item(), item({ id: "save:posts/b", draft: "posts/b", title: "Beta" })])}
        onSyncNow={() => {}}
        {...handlers()}
      />,
    );
    const list = within(screen.getByRole("list", { name: "Waiting to sync" }));
    expect(list.getAllByRole("listitem")).toHaveLength(2);
    expect(screen.getByText("2 waiting to sync")).toBeTruthy();
  });
  it("says it is offline, or that sign-in is needed, and can sync now", async () => {
    const onSyncNow = vi.fn();
    const { rerender } = render(
      <QueueList
        status={status([item()], { offline: true, error: "dial tcp: refused" })}
        onSyncNow={onSyncNow}
        {...handlers()}
      />,
    );
    expect(screen.getByText(/You're offline/)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Sync now" }));
    expect(onSyncNow).toHaveBeenCalled();
    rerender(
      <QueueList
        status={status([item()], { needsSignIn: true })}
        onSyncNow={onSyncNow}
        {...handlers()}
      />,
    );
    expect(screen.getByText(/Sign in again/)).toBeTruthy();
  });
  it("shows a loading state and an error", () => {
    const { rerender } = render(<QueueList status={null} onSyncNow={() => {}} {...handlers()} />);
    expect(screen.getByRole("status").textContent).toMatch(/Loading/);
    rerender(
      <QueueList status={null} error="repository is busy" onSyncNow={() => {}} {...handlers()} />,
    );
    expect(screen.getByRole("alert").textContent).toMatch(/repository is busy/);
  });
});
