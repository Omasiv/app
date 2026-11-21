import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { PreviewLimit, PreviewNeed, PreviewStatus } from "@pressroom/bridge";
import { LivePreview } from "../../src/livepreview/LivePreview";
import { PreviewFrame } from "../../src/livepreview/PreviewFrame";
import { PreviewLimits } from "../../src/livepreview/PreviewLimits";
import { PreviewMissing } from "../../src/livepreview/PreviewMissing";

const hugo: PreviewNeed = {
  name: "Hugo",
  program: "hugo",
  command: "brew install hugo",
  url: "https://gohugo.io/installation/",
};
const pkgs: PreviewNeed = {
  name: "Packages",
  path: "node_modules",
  command: "cd '/w' && npm install",
  url: "https://docs.astro.build/",
};
const large: PreviewLimit = {
  kind: "large",
  text: "3 files over 1 MB are not on this device; the preview will show them missing.",
  count: 3,
  paths: ["static/a.jpg", "static/b.jpg"],
  fetchable: true,
};
const sub: PreviewLimit = {
  kind: "submodule",
  text: "The folder themes/t is a submodule, which this app does not fetch.",
  count: 1,
  paths: ["themes/t"],
  fetchable: false,
};
const status = (over: Partial<PreviewStatus>): PreviewStatus => ({
  state: "ready",
  needs: [],
  limits: [],
  ...over,
});

describe("PreviewFrame", () => {
  it("shows the page in a named frame and says why it is not the entry's page", () => {
    render(
      <PreviewFrame
        url="http://127.0.0.1:4321/posts/a/"
        note="No page address."
        onOpenBrowser={() => {}}
      />,
    );
    expect(screen.getByTitle("Live preview").getAttribute("src")).toBe(
      "http://127.0.0.1:4321/posts/a/",
    );
    expect(screen.getByText("No page address.")).toBeTruthy();
  });
  it("opens the page in the browser and reloads the frame", async () => {
    const onOpenBrowser = vi.fn();
    render(<PreviewFrame url="http://127.0.0.1:4321/" onOpenBrowser={onOpenBrowser} />);
    const frame = screen.getByTitle("Live preview");
    await userEvent.click(screen.getByRole("button", { name: "Open in browser" }));
    expect(onOpenBrowser).toHaveBeenCalledWith("http://127.0.0.1:4321/");
    await userEvent.click(screen.getByRole("button", { name: "Reload" }));
    expect(screen.getByTitle("Live preview")).not.toBe(frame); // a new frame: it loads again
  });
});

describe("PreviewMissing", () => {
  it("lists what is missing, copies the command and opens the install page", async () => {
    const onCopy = vi.fn();
    const onOpenUrl = vi.fn();
    render(
      <PreviewMissing
        needs={[hugo, pkgs]}
        onCopy={onCopy}
        onOpenUrl={onOpenUrl}
        onCheckAgain={() => {}}
      />,
    );
    const hugoRow = within(screen.getByRole("listitem", { name: "Hugo" }));
    expect(hugoRow.getByText("brew install hugo")).toBeTruthy();
    await userEvent.click(hugoRow.getByRole("button", { name: "Copy command for Hugo" }));
    expect(onCopy).toHaveBeenCalledWith("brew install hugo");
    await userEvent.click(hugoRow.getByRole("button", { name: "Open install page for Hugo" }));
    expect(onOpenUrl).toHaveBeenCalledWith("https://gohugo.io/installation/");
    expect(screen.getByText(/nothing is installed for you/i)).toBeTruthy();
  });
  it("checks again", async () => {
    const onCheckAgain = vi.fn();
    render(
      <PreviewMissing
        needs={[hugo]}
        onCopy={() => {}}
        onOpenUrl={() => {}}
        onCheckAgain={onCheckAgain}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Check again" }));
    expect(onCheckAgain).toHaveBeenCalled();
  });
  it("confirms a copy where the clipboard is not visible", async () => {
    render(
      <PreviewMissing
        needs={[hugo]}
        onCopy={() => {}}
        onOpenUrl={() => {}}
        onCheckAgain={() => {}}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Copy command for Hugo" }));
    expect(screen.getByRole("status").textContent).toMatch(/Copied/);
  });
});

describe("PreviewLimits", () => {
  it("lists each limit with a few of its paths", () => {
    render(<PreviewLimits limits={[large, sub]} onGetComplete={() => {}} />);
    expect(screen.getByText(large.text)).toBeTruthy();
    expect(screen.getByText("static/a.jpg")).toBeTruthy();
    expect(screen.getByText(sub.text)).toBeTruthy();
  });
  it("asks before fetching, and only fetches after the user agrees", async () => {
    const onGetComplete = vi.fn();
    render(<PreviewLimits limits={[large]} onGetComplete={onGetComplete} />);
    await userEvent.click(screen.getByRole("button", { name: "Get the complete site" }));
    expect(onGetComplete).not.toHaveBeenCalled();
    expect(screen.getByText(/downloads 3 files from your host/i)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/downloads 3 files/)).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Get the complete site" }));
    await userEvent.click(screen.getByRole("button", { name: "Download" }));
    expect(onGetComplete).toHaveBeenCalledTimes(1);
  });
  it("has no button when nothing can be fetched, and nothing at all with no limits", () => {
    const { container, rerender } = render(
      <PreviewLimits limits={[sub]} onGetComplete={() => {}} />,
    );
    expect(screen.queryByRole("button", { name: "Get the complete site" })).toBeNull();
    rerender(<PreviewLimits limits={[]} onGetComplete={() => {}} />);
    expect(container.textContent).toBe("");
  });
  it("shows progress and an error while fetching", () => {
    const { rerender } = render(<PreviewLimits limits={[large]} busy onGetComplete={() => {}} />);
    expect(
      (screen.getByRole("button", { name: "Getting the files…" }) as HTMLButtonElement).disabled,
    ).toBe(true);
    rerender(<PreviewLimits limits={[large]} error="no connection" onGetComplete={() => {}} />);
    expect(screen.getByRole("alert").textContent).toMatch(/no connection/);
  });
});

describe("LivePreview", () => {
  const handlers = {
    onStart: vi.fn(),
    onCheckAgain: vi.fn(),
    onCopy: vi.fn(),
    onOpenUrl: vi.fn(),
    onOpenBrowser: vi.fn(),
    onGetComplete: vi.fn(),
  };
  it("stopped: offers to start", async () => {
    const onStart = vi.fn();
    render(
      <LivePreview
        status={status({ state: "stopped" })}
        page={null}
        {...handlers}
        onStart={onStart}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Start preview" }));
    expect(onStart).toHaveBeenCalled();
  });
  it("unavailable: says why, without a start button", () => {
    render(
      <LivePreview
        status={status({
          state: "unavailable",
          message: "A site's generator can't be run on this device.",
        })}
        page={null}
        {...handlers}
      />,
    );
    expect(screen.getByText(/can't be run on this device/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Start preview" })).toBeNull();
  });
  it("missing: shows what to get", () => {
    render(
      <LivePreview
        status={status({ state: "missing", needs: [hugo] })}
        page={null}
        {...handlers}
      />,
    );
    expect(screen.getByRole("listitem", { name: "Hugo" })).toBeTruthy();
  });
  it("starting: shows progress", () => {
    render(<LivePreview status={status({ state: "starting" })} page={null} {...handlers} />);
    expect(screen.getByRole("status").textContent).toMatch(/Starting/);
  });
  it("failed: shows the message and the end of the output, and can try again", async () => {
    const onStart = vi.fn();
    render(
      <LivePreview
        status={status({ state: "failed", message: "exit status 1", log: "Error: bad config" })}
        page={null}
        {...handlers}
        onStart={onStart}
      />,
    );
    expect(screen.getByText("exit status 1")).toBeTruthy();
    expect(screen.getByText(/Error: bad config/)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(onStart).toHaveBeenCalled();
  });
  it("ready: shows the page and the limits", () => {
    render(
      <LivePreview
        status={status({ limits: [large] })}
        page={{ url: "http://127.0.0.1:4321/posts/a/" }}
        {...handlers}
      />,
    );
    expect(screen.getByTitle("Live preview")).toBeTruthy();
    expect(screen.getByText(large.text)).toBeTruthy();
  });
  it("ready but the page is not known yet: waits", () => {
    render(<LivePreview status={status({})} page={null} {...handlers} />);
    expect(screen.queryByTitle("Live preview")).toBeNull();
    expect(screen.getByRole("status").textContent).toMatch(/Loading/);
  });
});
