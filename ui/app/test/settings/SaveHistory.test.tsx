import { describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SaveHistory } from "../../src/settings/SaveHistory";
import { renderScreen } from "../support/render";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("SaveHistory (Settings > General)", () => {
  it("chooses how this site keeps its saves, and says what each does", async () => {
    const b = createFakeBridge(sampleSeed());
    const site = (await b.listSites())[0]!;
    const onChanged = vi.fn();
    renderScreen(<SaveHistory bridge={b} site={site} onChanged={onChanged} />);
    expect(screen.getByRole("radiogroup", { name: "How saves are kept" })).toBeTruthy();
    expect(
      (screen.getByRole("radio", { name: /Keep every save/ }) as HTMLInputElement).checked,
    ).toBe(true);
    await userEvent.click(screen.getByRole("radio", { name: /One commit per sync/ }));
    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    expect(b.calls.find((c) => c.method === "setSaveHistory")?.args).toEqual(["site1", "squash"]);
    expect((await b.listSites())[0]!.saveHistory).toBe("squash");
  });
  it("shows the site's current choice, and a failure to change it", async () => {
    const b = createFakeBridge(sampleSeed());
    await b.setSaveHistory("site1", "squash");
    const site = (await b.listSites())[0]!;
    renderScreen(<SaveHistory bridge={b} site={site} onChanged={() => {}} />);
    expect(
      (screen.getByRole("radio", { name: /One commit per sync/ }) as HTMLInputElement).checked,
    ).toBe(true);
    b.fail("setSaveHistory", new Error("repository is busy"));
    await userEvent.click(screen.getByRole("radio", { name: /Keep every save/ }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/repository is busy/);
  });
});
