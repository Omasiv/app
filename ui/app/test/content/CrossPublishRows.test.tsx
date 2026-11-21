import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { CrossPreview } from "@pressroom/bridge";
import { CrossPublishRows } from "../../src/crosspost";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const prev = (o: Partial<CrossPreview> = {}): CrossPreview => ({
  dest: "bluesky",
  name: "Bluesky",
  mode: "auto",
  text: "Hello https://x/",
  count: 16,
  limit: 300,
  warnings: [],
  skipped: false,
  ...o,
});

function show(
  previews: CrossPreview[],
  over: Partial<React.ComponentProps<typeof CrossPublishRows>> = {},
) {
  const props = {
    bridge: createFakeBridge(sampleSeed()),
    previews,
    edits: {},
    asks: [],
    onEdit: vi.fn(),
    onAsk: vi.fn(),
    onSkip: vi.fn(),
    onSignIn: vi.fn(),
    ...over,
  };
  renderScreen(<CrossPublishRows {...props} />);
  return props;
}

describe("the publish rows", () => {
  it("shows nothing without destinations", () => {
    show([]);
    expect(screen.queryByText("Cross-post this entry")).toBeNull();
  });

  it("shows the text, its count, and the rule in words", () => {
    show([prev(), prev({ dest: "fediverse", name: "Fediverse", mode: "explicit" })]);
    expect(screen.getAllByText("16 / 300")).toHaveLength(2);
    expect(screen.getByText("Always")).toBeTruthy();
    expect(screen.getByText("Ask me")).toBeTruthy();
  });

  it("signed out offers Sign in and says the entry still publishes", async () => {
    const user = userEvent.setup();
    const p = show([prev({ blocked: "signedout" })]);
    expect(screen.getByText(/your entry still publishes/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(p.onSignIn).toHaveBeenCalled();
  });

  it("a whole article names the draft and has no text box", () => {
    show([
      prev({
        dest: "devto",
        name: "dev.to",
        text: "My article",
        limit: 0,
        whole: true,
        warnings: ["2 shortcodes (gallery, aside) won't render"],
      }),
    ]);
    expect(screen.getByText("My article")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Edit for this entry" })).toBeNull();
    expect(screen.getByText(/shortcodes/)).toBeTruthy();
  });

  it("an edited text over the limit warns on its row", async () => {
    show([prev()], { edits: { bluesky: "x".repeat(341) } });
    expect(await screen.findByText(/41 over the limit/)).toBeTruthy();
  });

  it("a skipped row says so and does not warn", () => {
    show([prev({ skipped: true, blocked: "signedout" })]);
    expect(screen.getByText("Skipped for this entry.")).toBeTruthy();
    expect(screen.queryByText(/Signed out/)).toBeNull();
  });
});
