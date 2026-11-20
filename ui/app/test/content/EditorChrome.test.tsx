import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { EntryScreen } from "../../src/content/EntryScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

async function open() {
  const s = sampleSeed();
  const collections = s.schemas!.site1.collections;
  const user = userEvent.setup();
  renderScreen(<EntryScreen bridge={createFakeBridge(s)} siteId="site1" collection={collections[0]} entryRef={{ collection: "posts", path: "content/posts/hello.md" }} collections={collections} onDirty={() => {}} onSaved={() => {}} />);
  await screen.findByText("content/posts/hello.md");
  return user;
}

test("the footer shows the cursor line and, after a save, when it was saved", async () => {
  const user = await open();
  expect(screen.getByText("Ln 1")).toBeTruthy();
  await user.click(await screen.findByRole("textbox", { name: /body/i }));
  await user.keyboard("{Control>}{End}{/Control} more");
  expect(screen.getByText("Not saved yet")).toBeTruthy();
  await user.click(screen.getByRole("button", { name: /save draft/i }));
  expect(await screen.findByText(/^Saved \d/)).toBeTruthy();
});

test("Focus hides the fields and inspector; Inspector hides just the inspector", async () => {
  const user = await open();
  const insp = () => screen.getByLabelText("Inspector", { selector: "aside" });
  await user.click(screen.getByRole("button", { name: "Inspector" }));
  expect(insp().hidden).toBe(true);
  await user.click(screen.getByRole("button", { name: "Inspector" }));
  expect(insp().hidden).toBe(false);
  await user.click(screen.getByRole("button", { name: "Focus" }));
  expect(screen.getByRole("button", { name: "Focus" }).getAttribute("aria-pressed")).toBe("true");
  expect(document.querySelector(".pr-work")!.classList.contains("pr-focus")).toBe(true);
});
