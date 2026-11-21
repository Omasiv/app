import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { MergeDialog, TermTable } from "../../src/taxonomy";

const terms = [
  { value: "Go", count: 2, entries: ["a.md", "b.md"], blocked: [] },
  { value: "go", count: 1, entries: ["b.md"], blocked: [] },
];

test("keeps exact spellings visible and selectable", async () => {
  const select = vi.fn();
  render(<TermTable terms={terms} selected={[]} onSelect={select} />);
  await userEvent.setup().click(screen.getByRole("checkbox", { name: "Go" }));
  expect(select).toHaveBeenCalledWith(["Go"]);
  expect(screen.getAllByRole("row")).toHaveLength(3);
});

test("confirms against the listed revision and deduplicates affected entries", async () => {
  const confirm = vi.fn();
  render(
    <MergeDialog
      terms={terms}
      sources={["Go", "go"]}
      target="golang"
      mode="rename"
      base="rev"
      onConfirm={confirm}
    />,
  );
  expect(screen.getByText("2 affected entries")).toBeTruthy();
  expect((screen.getByRole("button", { name: "Rename term" }) as HTMLButtonElement).disabled).toBe(
    true,
  );
});

test("confirms a valid merge with the scope the user reviewed", async () => {
  const confirm = vi.fn();
  render(
    <MergeDialog
      terms={terms}
      sources={["Go"]}
      target="go"
      mode="merge"
      base="listed-rev"
      onConfirm={confirm}
    />,
  );
  const user = userEvent.setup();
  await user.tab();
  await user.keyboard("{Enter}");
  expect(confirm).toHaveBeenCalledWith({ sources: ["Go"], target: "go", base: "listed-rev" });
});

import { Taxonomies, termFields } from "../../src/taxonomy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import type { Collection } from "@pressroom/bridge";

function tagged() {
  const seed = sampleSeed();
  const posts = seed.schemas!.site1.collections[0];
  posts.fields.push({ name: "tags", label: "Tags", type: "list", of: "string" });
  seed.entries!.site1["content/posts/hello.md"].fields.tags = ["Go", "writing"];
  seed.entries!.site1["content/posts/older.md"].fields.tags = ["go"];
  return {
    bridge: createFakeBridge(seed),
    collections: seed.schemas!.site1.collections as Collection[],
  };
}

test("only fields that hold terms are offered", () => {
  const { collections } = tagged();
  expect(termFields(collections[0]).map((f) => f.name)).toEqual(["tags"]);
  expect(termFields(collections[1])).toEqual([]);
});

test("the Taxonomies screen lists terms with counts and renames one as a draft", async () => {
  const { bridge, collections } = tagged();
  const changed = vi.fn();
  renderScreen(
    <Taxonomies
      bridge={bridge}
      siteId="site1"
      collections={collections}
      onChanged={changed}
      onOpenDrafts={() => {}}
    />,
  );
  const user = userEvent.setup();
  await user.click(await screen.findByRole("checkbox", { name: "writing" }));
  await user.type(screen.getByLabelText(/new name/i), "essays");
  await user.click(await screen.findByRole("button", { name: "Rename term" }));
  expect(await screen.findByText(/renamed as a draft/i)).toBeTruthy();
  expect(changed).toHaveBeenCalled();
});

test("the filter narrows the terms, and a picked term stays listed", async () => {
  const { bridge, collections } = tagged();
  renderScreen(
    <Taxonomies bridge={bridge} siteId="site1" collections={collections} onOpenDrafts={() => {}} />,
  );
  const user = userEvent.setup();
  await screen.findByRole("checkbox", { name: "writing" });
  const all = screen.getAllByRole("checkbox").length;
  await user.click(screen.getByRole("checkbox", { name: "writing" }));
  await user.type(screen.getByRole("searchbox", { name: "Filter terms" }), "zzzz");
  expect(screen.getAllByRole("checkbox")).toHaveLength(1);
  await user.clear(screen.getByRole("searchbox", { name: "Filter terms" }));
  expect(screen.getAllByRole("checkbox")).toHaveLength(all);
});

test("merging needs an existing term and says how many entries it touches", async () => {
  const { bridge, collections } = tagged();
  renderScreen(
    <Taxonomies bridge={bridge} siteId="site1" collections={collections} onOpenDrafts={() => {}} />,
  );
  const user = userEvent.setup();
  await user.click(await screen.findByRole("checkbox", { name: "go" }));
  await user.type(screen.getByLabelText(/new name/i), "Go");
  expect(await screen.findByRole("heading", { name: "Merge terms" })).toBeTruthy();
  expect(screen.getByText("1 affected entry")).toBeTruthy();
});

test("a site with no term fields says so", async () => {
  renderScreen(
    <Taxonomies
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      collections={sampleSeed().schemas!.site1.collections as Collection[]}
      onOpenDrafts={() => {}}
    />,
  );
  expect(await screen.findByText(/no collection has a tags or category field/i)).toBeTruthy();
});
