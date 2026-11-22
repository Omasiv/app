import { describe, expect, it } from "vitest";
import { parseHN } from "../../src/reader/hn";

describe("parseHN", () => {
  it("reads the links and counts hnrss writes", () => {
    const body = `<p>Article URL: <a href="https://eli.example/dft/">https://eli.example/dft/</a></p>
<p>Comments URL: <a href="https://news.ycombinator.com/item?id=50596960">x</a></p>
<p>Points: 35</p><p># Comments: 5</p>`;
    expect(parseHN(body)).toEqual({
      article: "https://eli.example/dft/",
      comments: "https://news.ycombinator.com/item?id=50596960",
      points: 35,
      count: 5,
    });
  });
  it("an Ask HN post has no article: the discussion is the article", () => {
    const h = parseHN("Comments URL: https://news.ycombinator.com/item?id=1 Points: 2");
    expect(h?.article).toBe("https://news.ycombinator.com/item?id=1");
    expect(h?.count).toBeUndefined();
  });
  it("reads the Markdown the reader stores (link text and target both the URL)", () => {
    const body =
      "Article URL: [https://www.noemamag.com/the-mythology-of-conscious-ai/](https://www.noemamag.com/the-mythology-of-conscious-ai/)\n\n" +
      "Comments URL: [https://news.ycombinator.com/item?id=50595537](https://news.ycombinator.com/item?id=50595537)\n\n" +
      "Points: 79\n\n\\# Comments: 160";
    expect(parseHN(body)).toEqual({
      article: "https://www.noemamag.com/the-mythology-of-conscious-ai/",
      comments: "https://news.ycombinator.com/item?id=50595537",
      points: 79,
      count: 160,
    });
  });
  it("is null for an ordinary post", () => {
    expect(parseHN("<p>Hello</p>")).toBeNull();
  });
});
