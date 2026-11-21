import { afterEach, describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ConflictDialog } from "../../src/content/ConflictDialog";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { setOnline } from "../support/online";
import { renderScreen } from "../support/render";

afterEach(() => setOnline(true));
const ref = { collection: "posts", path: "content/posts/hello.md" };

async function open() {
  const b = createFakeBridge(sampleSeed());
  const e = await b.getEntry("site1", ref);
  const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Mine" } });
  const onResolved = vi.fn();
  renderScreen(
    <ConflictDialog
      bridge={b}
      siteId="site1"
      draft={draft}
      onResolved={onResolved}
      onCancel={() => {}}
    />,
  );
  await screen.findByLabelText("Published version");
  return { b, draft, onResolved, user: userEvent.setup() };
}

describe("ConflictDialog offline", () => {
  it("choosing a version needs a connection: the buttons are off and the dialog says so", async () => {
    setOnline(false);
    await open();
    expect(screen.getByRole("button", { name: /keep my draft/i })).toHaveProperty("disabled", true);
    expect(screen.getByRole("button", { name: /use the published version/i })).toHaveProperty(
      "disabled",
      true,
    );
    expect(screen.getByRole("note").textContent).toBe(
      "You're offline. Choosing a version needs a connection.",
    );
    expect(screen.getByRole("button", { name: "Cancel" })).toHaveProperty("disabled", false);
  });

  it("an offline failure reads as a connection problem", async () => {
    const { b, user } = await open();
    b.fail("restartDraft", new Error("api: restart draft: dial tcp: no such host [offline]"));
    await user.click(screen.getByRole("button", { name: /keep my draft/i }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "You're offline. Choosing a version needs a connection.",
    );
  });
});
