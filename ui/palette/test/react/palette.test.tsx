import { afterEach, describe, expect, it, vi } from "vitest";
import { useState, type ReactNode } from "react";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { PreferenceStore } from "@pressroom/theme";
import { ThemeProvider } from "@pressroom/theme/web";
import { CommandProvider, useCommands } from "@pressroom/commands";
import { PaletteProvider, usePaletteSource, type PaletteItem, type PaletteSource } from "../../src";

const store: PreferenceStore = { get: () => "light", set: () => {} };
const openKeys = (el: Element | Document = document.body) => fireEvent.keyDown(el, { key: "k", code: "KeyK", ctrlKey: true });
const item = (title: string, run = vi.fn(), extra: Partial<PaletteItem> = {}): PaletteItem => ({ id: title, title, run, ...extra });

function Source({ source }: { source: PaletteSource }) {
  usePaletteSource(source);
  return null;
}
function Cmds() {
  useCommands([{ id: "save", title: "Save draft", keys: "$mod+s", run: () => {} }, { id: "back", title: "Back", keys: "$mod+[", run: () => {} }]);
  return null;
}
function Shell({ children }: { children?: ReactNode }) {
  return (
    <ThemeProvider store={store}>
      <CommandProvider>
        <PaletteProvider>
          <button>Before</button>
          <Cmds />
          {children}
        </PaletteProvider>
      </CommandProvider>
    </ThemeProvider>
  );
}
const input = () => screen.getByRole("combobox", { name: "Search or run a command" });
const options = () => screen.queryAllByRole("option");
const selected = () => options().find((o) => o.getAttribute("aria-selected") === "true");
const group = (name: string) => screen.queryByRole("group", { name });

afterEach(() => vi.useRealTimers());

async function openPalette(user = userEvent.setup()) {
  screen.getByText("Before").focus();
  openKeys();
  await screen.findByRole("dialog");
  await waitFor(() => expect(document.activeElement).toBe(input()));
  return user;
}

describe("palette", () => {
  it("opens with $mod+k and closes on Escape, giving focus back", async () => {
    render(<Shell />);
    const user = await openPalette();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(screen.getByText("Before")));
  });

  it("before typing shows actions with their shortcuts and emptyQuery sources only", async () => {
    render(<Shell><Source source={{ id: "goto", title: "Go to", emptyQuery: true, items: [item("Drafts")] }} /><Source source={{ id: "entries", title: "Entries", items: [item("Hello")] }} /></Shell>);
    await openPalette();
    const actions = group("Actions")!;
    expect(within(actions).getByText("Save draft")).toBeTruthy();
    expect(within(actions).getByText("Ctrl+S")).toBeTruthy();
    expect(within(actions).queryByText("Open command palette")).toBeNull();
    expect(group("Go to")).toBeTruthy();
    expect(group("Entries")).toBeNull();
  });

  it("searches every source, entries first, with matched letters marked", async () => {
    render(<Shell><Source source={{ id: "goto", title: "Go to", items: [item("Saved items")] }} /><Source source={{ id: "entries", title: "Entries", items: [item("Save the date"), item("Hello")] }} /></Shell>);
    const user = await openPalette();
    await user.type(input(), "save");
    await waitFor(() => expect(group("Entries")).toBeTruthy());
    const names = screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"));
    expect(names).toEqual(["Entries", "Actions", "Go to"]);
    const row = within(group("Entries")!).getByRole("option");
    expect(row.querySelector("mark")?.textContent).toBe("Save");
  });

  it("> shows only actions and @ only sites", async () => {
    render(<Shell><Source source={{ id: "sites", title: "Sites", prefix: "@", emptyQuery: true, items: [item("Darkroom")] }} /><Source source={{ id: "entries", title: "Entries", items: [item("Back to school")] }} /></Shell>);
    const user = await openPalette();
    await user.type(input(), ">back");
    await waitFor(() => expect(screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"))).toEqual(["Actions"]));
    await user.clear(input());
    await user.type(input(), "@");
    await waitFor(() => expect(screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"))).toEqual(["Sites"]));
  });

  it("arrows move and wrap; Enter runs after the palette has closed; click runs", async () => {
    const seen: boolean[] = [];
    const a = vi.fn(() => void seen.push(screen.queryByRole("dialog") === null));
    const b = vi.fn();
    render(<Shell><Source source={{ id: "goto", title: "Go to", emptyQuery: true, items: [item("Alpha", a), item("Beta", b)] }} /></Shell>);
    const user = await openPalette();
    expect(selected()).toBe(options()[0]);
    await user.keyboard("{ArrowUp}");
    expect(selected()).toBe(options()[options().length - 1]);
    await user.keyboard("{ArrowDown}");
    expect(selected()).toBe(options()[0]);
    expect(input().getAttribute("aria-activedescendant")).toBe(options()[0].id);
    await user.type(input(), "alpha");
    await waitFor(() => expect(options()).toHaveLength(1));
    await user.keyboard("{Enter}");
    await waitFor(() => expect(a).toHaveBeenCalledTimes(1));
    expect(seen).toEqual([true]);
    await openPalette(user);
    await user.type(input(), "beta");
    await user.click(await screen.findByRole("option", { name: /Beta/ }));
    await waitFor(() => expect(b).toHaveBeenCalledTimes(1));
  });

  it("drops a slow answer for an old query and survives a failing source", async () => {
    const slow = vi.fn((q: string) => new Promise<PaletteItem[]>((r) => setTimeout(() => r([item(`old ${q}`)]), q === "a" ? 300 : 0)));
    const broken = () => Promise.reject(new Error("offline"));
    const errors = vi.fn();
    window.addEventListener("unhandledrejection", errors);
    render(<Shell><Source source={{ id: "entries", title: "Entries", items: slow }} /><Source source={{ id: "x", title: "Broken", items: broken }} /><Source source={{ id: "goto", title: "Go to", items: [item("About")] }} /></Shell>);
    const user = await openPalette();
    await user.type(input(), "a");
    await new Promise((r) => setTimeout(r, 120));
    await user.type(input(), "b");
    // Matched letters are in <mark>, so compare the group's text.
    await waitFor(() => expect(group("Entries")?.textContent).toContain("old ab"));
    await new Promise((r) => setTimeout(r, 400));
    expect(group("Entries")?.textContent).not.toMatch(/old a(?!b)/);
    expect(group("Broken")).toBeNull();
    expect(group("Go to")).toBeTruthy();
    expect(errors).not.toHaveBeenCalled();
    window.removeEventListener("unhandledrejection", errors);
  });

  it("keeps a valid selection when results shrink", async () => {
    render(<Shell><Source source={{ id: "goto", title: "Go to", emptyQuery: true, items: [item("One"), item("Two"), item("Three")] }} /></Shell>);
    const user = await openPalette();
    await user.keyboard("{ArrowUp}"); // last row
    await user.type(input(), "one");
    await waitFor(() => expect(options()).toHaveLength(1));
    expect(selected()).toBe(options()[0]);
  });

  it("a source goes away with its component", async () => {
    function Toggle() {
      const [on, setOn] = useState(true);
      return <>{on && <Source source={{ id: "goto", title: "Go to", emptyQuery: true, items: [item("Drafts")] }} />}<button onClick={() => setOn(false)}>drop</button></>;
    }
    render(<Shell><Toggle /></Shell>);
    act(() => screen.getByText("drop").click());
    await openPalette();
    expect(group("Go to")).toBeNull();
  });
});
