import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("startup", () => {
  it("lands on Home with the sites listed, not on a site", async () => {
    render(<App bridge={createFakeBridge(sampleSeed())} />);
    const main = await screen.findByRole("main");
    await screen.findByRole("list", {}, { timeout: 2000 }).catch(() => null);
    expect(main.querySelector('[data-site="site1"]')).not.toBeNull();
    expect(screen.queryByRole("heading", { name: "Posts" })).toBeNull();
  });
});
