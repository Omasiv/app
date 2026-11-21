import { describe, expect, it } from "vitest";
import { countPost, fillTemplate, POST_LIMIT } from "../../src/settings/openWebText";

const entry = {
  title: "Contact sheets, revisited",
  url: "https://webxsid.com/writing/contact-sheets/",
  summary: "Print first, scan second.",
  tags: ["film", "dark room", "#print"],
};

describe("fillTemplate", () => {
  it("fills every token, tags as hashtags", () => {
    expect(fillTemplate("{title}\n\n{summary}\n\n{url} {tags}", entry)).toBe(
      "Contact sheets, revisited\n\nPrint first, scan second.\n\nhttps://webxsid.com/writing/contact-sheets/ #film #darkroom #print",
    );
  });

  it("closes the gaps an empty value leaves", () => {
    expect(fillTemplate("{title}\n\n{summary}\n\n{url}", { ...entry, summary: "" })).toBe(
      "Contact sheets, revisited\n\nhttps://webxsid.com/writing/contact-sheets/",
    );
    expect(fillTemplate("{title} {tags}", { ...entry, tags: [] })).toBe(
      "Contact sheets, revisited",
    );
  });
});

describe("countPost", () => {
  const link = "https://webxsid.com/writing/contact-sheets/";

  it("counts a Bluesky post in graphemes, a link in full", () => {
    // "Hi 👍🏽 " is H, i, a space, one emoji and a space.
    expect(countPost("bluesky", `Hi 👍🏽 ${link}`)).toBe(5 + link.length);
  });

  it("counts every Mastodon link as 23 characters, however long", () => {
    expect(countPost("fediverse", `Hi ${link} and ${link}`)).toBe(3 + 23 + 5 + 23);
    expect(countPost("fediverse", "日本語")).toBe(3);
  });

  it("has each service's limit", () => {
    expect(POST_LIMIT).toEqual({ bluesky: 300, fediverse: 500 });
  });
});
