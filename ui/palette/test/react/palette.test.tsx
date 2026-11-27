import { afterEach, describe, expect, it, vi } from "vitest";
import { useMemo, useState, type ReactNode } from "react";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { PreferenceStore } from "@pressroom/theme";
import { ThemeProvider } from "@pressroom/theme/web";
import { CommandProvider, useCommands } from "@pressroom/commands";
import { PaletteProvider, usePaletteSource, type PaletteItem, type PaletteSource } from "../../src";

const store: PreferenceStore = { get: () => "light", set: () => {} };
const openKeys = (el: Element | Document = document.body) =>
  fireEvent.keyDown(el, { key: "k", code: "KeyK", ctrlKey: true });
const item = (title: string, run = vi.fn(), extra: Partial<PaletteItem> = {}): PaletteItem => ({
  id: title,
  title,
  run,
  ...extra,
});

function Source({ source }: { source: PaletteSource }) {
  usePaletteSource(source);
  return null;
}
function Cmds() {
  useCommands([
    { id: "save", title: "Save draft", keys: "$mod+s", run: () => {} },
    { id: "back", title: "Back", keys: "$mod+[", run: () => {} },
  ]);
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

  it("closes on $mod+k again, also from its own search field", async () => {
    render(<Shell />);
    await openPalette();
    openKeys(input());
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    openKeys();
    await screen.findByRole("dialog");
  });

  it("before typing shows actions with their shortcuts and emptyQuery sources only", async () => {
    render(
      <Shell>
        <Source
          source={{ id: "goto", title: "Go to", emptyQuery: true, items: [item("Drafts")] }}
        />
        <Source source={{ id: "entries", title: "Entries", items: [item("Hello")] }} />
      </Shell>,
    );
    await openPalette();
    const actions = group("Actions")!;
    expect(within(actions).getByText("Save draft")).toBeTruthy();
    expect(within(actions).getByText("Ctrl+S")).toBeTruthy();
    expect(within(actions).queryByText("Open command palette")).toBeNull();
    expect(group("Go to")).toBeTruthy();
    expect(group("Entries")).toBeNull();
  });

  it("searches every source, best match first, with matched letters marked", async () => {
    render(
      <Shell>
        <Source source={{ id: "goto", title: "Go to", items: [item("Saved items")] }} />
        <Source
          source={{
            id: "entries",
            title: "Entries",
            items: [item("Save the date"), item("Hello")],
          }}
        />
      </Shell>,
    );
    const user = await openPalette();
    await user.type(input(), "save");
    await waitFor(() => expect(group("Entries")).toBeTruthy());
    const names = screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"));
    // "Saved items" is the loosest match of the three, so its group comes last.
    expect(names[names.length - 1]).toBe("Go to");
    expect(names).toEqual(expect.arrayContaining(["Entries", "Actions", "Go to"]));
    const row = within(group("Entries")!).getByRole("option");
    expect(row.querySelector("mark")?.textContent).toBe("Save");
  });

  it("> shows only actions and @ only sites", async () => {
    render(
      <Shell>
        <Source
          source={{
            id: "sites",
            title: "Sites",
            prefix: "@",
            emptyQuery: true,
            items: [item("Darkroom")],
          }}
        />
        <Source source={{ id: "entries", title: "Entries", items: [item("Back to school")] }} />
      </Shell>,
    );
    const user = await openPalette();
    await user.type(input(), ">back");
    await waitFor(() =>
      expect(screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"))).toEqual([
        "Actions",
      ]),
    );
    await user.clear(input());
    await user.type(input(), "@");
    await waitFor(() =>
      expect(screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"))).toEqual([
        "Sites",
      ]),
    );
  });

  it("arrows move and wrap; Enter runs after the palette has closed; click runs", async () => {
    const seen: boolean[] = [];
    const a = vi.fn(() => void seen.push(screen.queryByRole("dialog") === null));
    const b = vi.fn();
    render(
      <Shell>
        <Source
          source={{
            id: "goto",
            title: "Go to",
            emptyQuery: true,
            items: [item("Alpha", a), item("Beta", b)],
          }}
        />
      </Shell>,
    );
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

  it("shows a keep-open inline panel without consuming editor Enter or arrow keys", async () => {
    const action = item("Capture", vi.fn(), {
      keepOpen: true,
      panel: {
        id: "test.capture",
        title: "Capture a note",
        content: <textarea aria-label="Capture body" />,
      },
    });
    render(
      <Shell>
        <Source source={{ id: "capture", title: "Capture", emptyQuery: true, items: [action] }} />
      </Shell>,
    );
    const user = await openPalette();
    await user.click(screen.getByRole("option", { name: "Capture" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(screen.getByTestId("palette-panel")).toBeTruthy();
    expect(action.run).not.toHaveBeenCalled();
    const body = screen.getByRole("textbox", { name: "Capture body" });
    await user.click(body);
    await user.keyboard("first{Enter}second{ArrowLeft}!");
    expect((body as HTMLTextAreaElement).value).toBe("first\nsecon!d");
    expect(screen.getByRole("dialog")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Back to results" }));
    expect(screen.getByRole("option", { name: "Capture" })).toBeTruthy();
  });

  it("drops a slow answer for an old query and survives a failing source", async () => {
    const slow = vi.fn(
      (q: string) =>
        new Promise<PaletteItem[]>((r) =>
          setTimeout(() => r([item(`old ${q}`)]), q === "a" ? 300 : 0),
        ),
    );
    const broken = () => Promise.reject(new Error("offline"));
    const errors = vi.fn();
    window.addEventListener("unhandledrejection", errors);
    render(
      <Shell>
        <Source source={{ id: "entries", title: "Entries", items: slow }} />
        <Source source={{ id: "x", title: "Broken", items: broken }} />
        <Source source={{ id: "goto", title: "Go to", items: [item("About")] }} />
      </Shell>,
    );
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
    render(
      <Shell>
        <Source
          source={{
            id: "goto",
            title: "Go to",
            emptyQuery: true,
            items: [item("One"), item("Two"), item("Three")],
          }}
        />
      </Shell>,
    );
    const user = await openPalette();
    await user.keyboard("{ArrowUp}"); // last row
    await user.type(input(), "one");
    await waitFor(() => expect(options()).toHaveLength(1));
    expect(selected()).toBe(options()[0]);
  });

  it("a source goes away with its component", async () => {
    function Toggle() {
      const [on, setOn] = useState(true);
      return (
        <>
          {on && (
            <Source
              source={{ id: "goto", title: "Go to", emptyQuery: true, items: [item("Drafts")] }}
            />
          )}
          <button onClick={() => setOn(false)}>drop</button>
        </>
      );
    }
    render(
      <Shell>
        <Toggle />
      </Shell>,
    );
    act(() => screen.getByText("drop").click());
    await openPalette();
    expect(group("Go to")).toBeNull();
  });
  it("a source that throws at once doesn't stop the others", async () => {
    const thrower = () => {
      throw new Error("boom");
    };
    const errors: unknown[] = [];
    const onErr = (e: ErrorEvent) => {
      errors.push(e.error);
      e.preventDefault();
    };
    window.addEventListener("error", onErr);
    render(
      <Shell>
        <Source source={{ id: "x", title: "Broken", items: thrower as never }} />
        <Source source={{ id: "later", title: "Later", items: async () => [item("Hello")] }} />
      </Shell>,
    );
    const user = await openPalette();
    await user.type(input(), "hel");
    await waitFor(() => expect(group("Later")).toBeTruthy());
    window.removeEventListener("error", onErr);
    expect(errors).toEqual([]);
  });

  it("rows from a replaced source don't stay behind", async () => {
    function Swap() {
      const [site, setSite] = useState("a");
      const src = useMemo<PaletteSource>(
        () => ({
          id: "entries",
          title: "Entries",
          items:
            site === "a"
              ? async () => [item("Hello old")]
              : () => new Promise<PaletteItem[]>(() => {}),
        }),
        [site],
      );
      usePaletteSource(src);
      usePaletteSource(
        useMemo(
          () => ({
            id: "goto",
            title: "Go to",
            items: [
              item(
                "Hello place",
                vi.fn(() => setSite("b")),
              ),
            ],
          }),
          [],
        ),
      );
      return null;
    }
    render(
      <Shell>
        <Swap />
      </Shell>,
    );
    const user = await openPalette();
    await user.type(input(), "hello");
    await waitFor(() => expect(group("Entries")?.textContent).toContain("Hello old"));
    // Swap the source while the palette shows its rows.
    act(() => within(group("Go to")!).getByRole("option").click());
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await openPalette(user);
    await user.type(input(), "hello");
    await new Promise((r) => setTimeout(r, 150));
    expect(group("Entries")).toBeNull();
  });
});

it("shows incomplete search as a nonselectable status", async () => {
  const source: PaletteSource = {
    id: "entries",
    title: "Entries",
    ranked: true,
    items: async () => [
      {
        id: "coverage",
        title: "Some sites could not be fully searched",
        status: true,
        run: () => {},
      },
    ],
  };
  render(
    <Shell>
      <Source source={source} />
    </Shell>,
  );
  const user = await openPalette();
  await user.type(input(), "missing");
  expect((await screen.findByRole("status")).textContent).toContain(
    "Some sites could not be fully searched",
  );
  expect(within(group("Entries")!).queryAllByRole("option")).toHaveLength(0);
});

describe("ranking across groups", () => {
  it("puts a title match above entries that only mention the words in their text", async () => {
    render(
      <Shell>
        <Source
          source={{
            id: "entries",
            title: "Entries",
            ranked: true,
            items: async () => [
              {
                id: "e1",
                title: "Learning systems",
                subtitle: "I was\n\nreferred to it",
                run() {},
              },
            ],
          }}
        />
        <Source source={{ id: "editor", title: "Insert", items: [item("Insert reference")] }} />
      </Shell>,
    );
    const user = await openPalette();
    await user.type(input(), "refer");
    await waitFor(() => expect(group("Entries")).toBeTruthy());
    const names = screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"));
    expect(names.indexOf("Insert")).toBeLessThan(names.indexOf("Entries"));
    // The snippet is one line, with the match marked.
    const row = within(group("Entries")!).getByRole("option");
    expect(row.textContent).toContain("I was referred to it");
    expect(row.querySelector("mark")?.textContent).toBe("refer");
  });
});

describe("focus sources", () => {
  const editor = {
    id: "editor",
    title: "Format and insert",
    focus: ".pe-editor-wrap",
    items: [item("Bold"), item("Insert table")],
  };
  it("lead, and show before typing, when the palette opens from their element", async () => {
    render(
      <Shell>
        <div className="pe-editor-wrap">
          <textarea aria-label="text" />
        </div>
        <Source source={editor} />
      </Shell>,
    );
    screen.getByRole("textbox", { name: "text" }).focus();
    openKeys();
    await screen.findByRole("dialog");
    const names = screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"));
    expect(names[0]).toBe("Format and insert");
    await userEvent.setup().type(input(), "b");
    const after = screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"));
    expect(after[0]).toBe("Format and insert");
  });

  it("stay out of the way when the palette opens from elsewhere", async () => {
    render(
      <Shell>
        <Source source={editor} />
      </Shell>,
    );
    await openPalette();
    expect(group("Format and insert")).toBeFalsy();
  });
});
