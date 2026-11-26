import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, SiteSummary } from "@pressroom/bridge";
import { EntryForm, SuggestionsContext } from "@pressroom/forms";
import { FileScreen } from "../../src/files/FileScreen";
import { Drafts } from "../../src/drafts/Drafts";
import { Seo } from "../../src/settings/Seo";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("Single files", () => {
  it("edits the site's settings as a draft and publishes them", async () => {
    const s = sampleSeed();
    const b = createFakeBridge(s);
    const file = s.schemas!.site1.files[0];
    const user = userEvent.setup();
    renderScreen(<FileScreen bridge={b} siteId="site1" file={file} onDirty={() => {}} />);
    const title = await screen.findByLabelText("Title");
    expect((title as HTMLInputElement).value).toBe("My blog");
    await user.clear(title);
    await user.type(title, "Our blog");
    await user.click(screen.getByRole("button", { name: "Save draft" }));
    expect(await screen.findByText("Draft saved")).toBeTruthy();
    const ds = await b.listDrafts("site1");
    expect(ds[0]).toMatchObject({ file: "site", title: "Site" });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await waitFor(() =>
      expect(screen.getByRole("status", { name: "" }).textContent).toBe("Published"),
    );
    expect((await b.getFile("site1", "site")).fields.title).toBe("Our blog");
    expect(await b.listDrafts("site1")).toHaveLength(0);
  });

  it("offline: a file's publish waits for a connection and is not reported as published", async () => {
    const s = sampleSeed();
    const b = createFakeBridge(s);
    const file = s.schemas!.site1.files[0];
    const user = userEvent.setup();
    renderScreen(<FileScreen bridge={b} siteId="site1" file={file} onDirty={() => {}} />);
    const title = await screen.findByLabelText("Title");
    await user.clear(title);
    await user.type(title, "Offline blog");
    await user.click(screen.getByRole("button", { name: "Save draft" }));
    expect(await screen.findByText("Draft saved")).toBeTruthy();
    b.setOffline(true);
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await waitFor(() =>
      expect(screen.getByRole("status", { name: "" }).textContent).toBe(
        "Will publish when you're back online",
      ),
    );
    expect(await b.listDrafts("site1")).toHaveLength(1); // still a draft: nothing went live
    expect(await b.queueCount("site1")).toBe(1);
  });

  it("creates a page the site doesn't have yet", async () => {
    const s = sampleSeed();
    const b = createFakeBridge(s);
    const user = userEvent.setup();
    renderScreen(
      <FileScreen bridge={b} siteId="site1" file={s.schemas!.site1.files[1]} onDirty={() => {}} />,
    );
    expect(await screen.findByText(/saving creates it/)).toBeTruthy();
    await user.type(screen.getByLabelText("Title"), "About us");
    await user.click(screen.getByRole("button", { name: "Save draft" }));
    expect(await screen.findByText("Draft saved")).toBeTruthy();
    expect((await b.listDrafts("site1"))[0]).toMatchObject({ file: "about", action: "create" });
  });

  it("opens a file's draft from the drafts list", async () => {
    const b = createFakeBridge(sampleSeed());
    const f = await b.getFile("site1", "site");
    await b.saveFile("site1", { name: "site", base: f.base, fields: { title: "X" } });
    const opened: string[] = [];
    const user = userEvent.setup();
    render(
      <Drafts
        bridge={b}
        siteId="site1"
        onOpen={() => {}}
        onOpenFile={(n) => opened.push(n)}
        onChanged={() => {}}
      />,
    );
    await user.click(await screen.findByRole("button", { name: /Site/ }));
    expect(opened).toEqual(["site"]);
  });
});

describe("Suggestions", () => {
  it("offers values already used and keeps their spelling", async () => {
    function Form() {
      const [v, setV] = useState<Record<string, unknown>>({ tags: ["go"] });
      return (
        <SuggestionsContext.Provider value={{ tags: ["Git", "go", "rust"] }}>
          <EntryForm
            fields={[{ name: "tags", label: "Tags", type: "list", of: "string" }]}
            values={v}
            keys={["tags"]}
            readOnly={false}
            onChange={setV}
          />
          <output>{JSON.stringify(v.tags)}</output>
        </SuggestionsContext.Provider>
      );
    }
    const user = userEvent.setup();
    const { container } = render(<Form />);
    const options = [...container.querySelectorAll("datalist option")].map((o) =>
      o.getAttribute("value"),
    );
    expect(options).toEqual(["Git", "rust"]);
    await user.type(screen.getByLabelText("Add to Tags"), "git{Enter}");
    expect(screen.getByText('["go","Git"]')).toBeTruthy();
  });

  it("the fake reports the collection's values", async () => {
    const s = sampleSeed();
    s.schemas!.site1.collections[0].fields.push({ name: "tags", type: "list", of: "string" });
    s.entries!.site1["content/posts/hello.md"].fields.tags = ["go", "git"];
    s.entries!.site1["content/posts/older.md"].fields.tags = ["go"];
    const b = createFakeBridge(s);
    expect(await b.suggestValues("site1", "posts")).toContainEqual({
      field: "tags",
      values: ["go", "git"],
    });
  });
});

describe("SEO", () => {
  function Harness({ bridge }: { bridge: Bridge }) {
    const [site, setSite] = useState<SiteSummary>();
    if (!site) void bridge.listSites().then((s) => setSite(s[0]));
    return site ? <Seo bridge={bridge} site={site} /> : null;
  }

  it("adds robots.txt and sharing tags, and fields to a collection", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<Harness bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add robots.txt" }));
    expect(await screen.findByRole("status")).toBeTruthy();
    expect((await b.getSeo("site1")).robots.state).toBe("own");
    await user.click(
      screen.getByRole("button", {
        name: "Add sharing tags",
      }),
    );
    await waitFor(async () => expect((await b.getSeo("site1")).social.state).toBe("own"));
    await user.click(screen.getByRole("button", { name: "Add the fields to posts" }));
    await waitFor(async () => {
      const posts = (await b.getSchema("site1")).collections.find((c) => c.name === "posts")!;
      expect(posts.fields.map((f) => f.name)).toEqual(
        expect.arrayContaining(["description", "images"]),
      );
    });
  });

  it("refuses a stale save", async () => {
    const b = createFakeBridge(sampleSeed());
    const st = await b.getSeo("site1");
    await b.saveSeo("site1", st.key, { robots: true });
    await expect(b.saveSeo("site1", st.key, { social: true })).rejects.toThrow(/changed/);
  });
});

describe("File draft conflicts", () => {
  it("keeps the draft when the file changed on the published site", async () => {
    const s = sampleSeed();
    const b = createFakeBridge(s);
    const f = await b.getFile("site1", "site");
    await b.saveFile("site1", { name: "site", base: f.base, fields: { title: "Mine" } });
    b.editMainElsewhere("site1", "hugo.toml", { title: "Theirs" });
    const user = userEvent.setup();
    renderScreen(
      <FileScreen bridge={b} siteId="site1" file={s.schemas!.site1.files[0]} onDirty={() => {}} />,
    );
    await user.click(await screen.findByRole("button", { name: "Publish" }));
    const dlg = await screen.findByRole("alertdialog");
    expect(dlg.textContent).toMatch(/changed on the published site/);
    await user.click(within(dlg).getByRole("button", { name: "Keep my draft" }));
    expect(await screen.findByText(/Your draft is kept/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await waitFor(async () => expect((await b.getFile("site1", "site")).fields.title).toBe("Mine"));
  });
});

it("adds missing SEO fields to every collection in one save", async () => {
  const seed = sampleSeed();
  const posts = seed.schemas!.site1.collections[0]!;
  seed.schemas!.site1.collections.push({
    ...structuredClone(posts),
    name: "notes",
    label: "Notes",
  });
  const b = createFakeBridge(seed);
  const status = await b.getSeo("site1");
  status.fields.push({ ...structuredClone(status.fields[0]!), collection: "notes" });
  const getSeo = vi.spyOn(b, "getSeo").mockResolvedValue(status);
  const save = vi.spyOn(b, "saveCollections");
  render(<Seo bridge={b} site={(await b.listSites())[0]!} />);
  await userEvent.click(await screen.findByRole("button", { name: "Add to all 2" }));
  await waitFor(() => expect(save).toHaveBeenCalledOnce());
  for (const collection of (await b.getSchema("site1")).collections.filter((c) =>
    ["posts", "notes"].includes(c.name),
  )) {
    expect(collection.fields.map((f) => f.name)).toEqual(
      expect.arrayContaining(["description", "images"]),
    );
  }
  expect(getSeo).toHaveBeenCalledTimes(2);
});

it("requires an Eleventy site address before enabling its sitemap", async () => {
  const b = createFakeBridge(sampleSeed());
  const status = await b.getSeo("site1");
  vi.spyOn(b, "getSeo").mockResolvedValue({
    ...status,
    generator: "eleventy",
    siteUrl: "",
    sitemap: { ...status.sitemap, state: "off" },
  });
  const save = vi.spyOn(b, "saveSeo");
  render(<Seo bridge={b} site={{ ...(await b.listSites())[0]!, liveUrl: undefined }} />);
  const toggle = await screen.findByRole<HTMLButtonElement>("switch", { name: "Sitemap" });
  expect(toggle.disabled).toBe(true);
  await userEvent.type(
    screen.getByRole("textbox", { name: "Site address" }),
    "https://example.com",
  );
  expect(toggle.disabled).toBe(false);
  await userEvent.click(toggle);
  expect(save).toHaveBeenCalledWith("site1", status.key, {
    sitemap: true,
    siteUrl: "https://example.com",
  });
});
