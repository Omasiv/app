import { expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderScreen } from "../support/render";
import { LinkCard } from "../../src/reader/LinkCard";
import { VideoAttachment } from "../../src/reader/AudioPlayer";

it("shows link host, tags, score and discussion count with distinct reading actions", async () => {
  const onArticle = vi.fn();
  const onDiscussion = vi.fn();
  const user = userEvent.setup();
  renderScreen(
    <LinkCard
      url="https://www.article.test/post"
      comments="https://lobste.rs/s/abc"
      tags={["web", "go"]}
      votes={12}
      replies={1}
      onArticle={onArticle}
      onDiscussion={onDiscussion}
    />,
  );
  expect(screen.getByText("article.test")).toBeTruthy();
  expect(screen.getByText("votes").textContent).toBe("12 votes");
  expect(screen.getByText("comment").textContent).toBe("1 comment");
  expect(within(screen.getByRole("list", { name: "Tags" })).getAllByRole("listitem")).toHaveLength(
    2,
  );
  await user.click(screen.getByRole("button", { name: "Read the article" }));
  await user.click(screen.getByRole("button", { name: "Discussion on lobste.rs" }));
  expect(onArticle).toHaveBeenCalledOnce();
  expect(onDiscussion).toHaveBeenCalledOnce();
});
it("keeps self posts on their discussion and hides unknown counts", () => {
  renderScreen(
    <LinkCard
      url="https://tildes.net/a"
      comments="https://tildes.net/a"
      tags={[]}
      votes={0}
      replies={0}
      onArticle={() => {}}
      onDiscussion={() => {}}
    />,
  );
  expect(screen.queryByRole("button", { name: "Read the article" })).toBeNull();
  expect(screen.queryByRole("list", { name: "Tags" })).toBeNull();
  expect(screen.queryByText(/votes|comments/)).toBeNull();
  expect(screen.getByRole("button", { name: "Discussion on tildes.net" })).toBeTruthy();
});
it("offers video controls without preloading the attachment and upgrades its poster", () => {
  renderScreen(
    <VideoAttachment
      title="Episode"
      enclosure={{
        url: "https://show.test/a.mp4",
        type: "video/mp4",
        image: "http://show.test/cover.jpg",
        bytes: 123,
        seconds: 90,
      }}
    />,
  );
  const video = screen.getByRole("region", { name: "Player: Episode" }).querySelector("video")!;
  expect(video.controls).toBe(true);
  expect(video.preload).toBe("none");
  expect(video.poster).toBe("https://show.test/cover.jpg");
  expect(video.src).toBe("https://show.test/a.mp4");
});
