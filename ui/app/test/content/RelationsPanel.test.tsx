import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { Field } from "@omasiv/bridge";
import { RelationsPanel } from "../../src/content/panel";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { EntryScreen } from "../../src/content/EntryScreen";
import { renderScreen } from "../support/render";

const fields: Field[] = [
  { name: "title", type: "string" },
  { name: "related", label: "Related", type: "list", of: "relation", to: "posts" },
  { name: "author", label: "Author", type: "ref", file: "data/authors.yml" },
];

test("lists what the entry points to, opens entries and marks missing ones", async () => {
  const b = createFakeBridge(sampleSeed());
  b.setDataRefOptions("data/authors.yml", [{ value: "sid", label: "Sid" }]);
  const posts = await b.relationOptions("site1", "posts");
  const onOpen = vi.fn();
  render(
    <RelationsPanel
      bridge={b}
      siteId="site1"
      fields={fields}
      values={{ related: [posts[0].value, "content/posts/gone.md"], author: "sid" }}
      onOpen={onOpen}
    />,
  );
  await userEvent
    .setup()
    .click(await screen.findByRole("button", { name: `Open ${posts[0].label}` }));
  expect(onOpen).toHaveBeenCalledWith({ collection: "posts", path: posts[0].value });
  expect(screen.getByText("Not found")).toBeTruthy();
  expect(screen.getByText("Sid")).toBeTruthy();
});

test("says so when a collection has no relation fields", () => {
  render(
    <RelationsPanel
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      fields={[{ name: "title", type: "string" }]}
      values={{}}
      onOpen={() => {}}
    />,
  );
  expect(screen.getByText(/no relation fields/i)).toBeTruthy();
});

test("the Info tab opens the properties and history", async () => {
  const s = sampleSeed();
  const b = createFakeBridge(s);
  const collections = s.schemas!.site1.collections;
  const user = userEvent.setup();
  renderScreen(
    <EntryScreen
      bridge={b}
      siteId="site1"
      collection={collections[0]}
      entryRef={{ collection: "posts", path: "content/posts/hello.md" }}
      collections={collections}
      onDirty={() => {}}
      onSaved={() => {}}
    />,
  );
  await screen.findByRole("textbox", { name: /^Title$/ });
  await user.click(screen.getByRole("button", { name: "Preview" }));
  await user.click(await screen.findByRole("button", { name: "Info" }));
  expect(screen.getByRole("button", { name: "Info" }).getAttribute("aria-pressed")).toBe("true");
  expect(await screen.findByRole("region", { name: "Info" })).toBeTruthy();
});
