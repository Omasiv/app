import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { BlueskyDialog } from "../../src/content/BlueskyDialog";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

test("enforces the character limit and posts the edited text from the dialog actions", async () => {
  const bridge = createFakeBridge(sampleSeed());
  const entryRef = { collection: "posts", path: "posts/hello.md" };
  const posted = { uri: "at://example/post/1", cid: "example", url: "https://bsky.app/post/1" };
  vi.spyOn(bridge, "previewBlueskyPost").mockResolvedValue({
    text: "Too long",
    link: "https://example.com/hello",
    title: "Hello",
    description: "",
    limit: 4,
  });
  const post = vi.spyOn(bridge, "postToBluesky").mockResolvedValue(posted);
  const onDone = vi.fn();
  renderScreen(
    <BlueskyDialog
      bridge={bridge}
      siteId="s1"
      entryRef={entryRef}
      onDone={onDone}
      onCancel={vi.fn()}
    />,
  );

  const user = userEvent.setup();
  const text = await screen.findByRole("textbox", { name: "Post text" });
  const submit = screen.getByRole("button", { name: "Post" });
  expect(submit).toHaveProperty("disabled", true);
  await user.click(screen.getByRole("radio", { name: "Nothing" }));
  await user.clear(text);
  await user.type(text, "Hi👍🏽");
  expect(screen.getByText("3 / 4")).toBeTruthy();
  await user.click(submit);
  expect(post).toHaveBeenCalledWith("s1", entryRef, {
    text: "Hi👍🏽",
    linkCard: false,
    images: false,
  });
  await waitFor(() => expect(onDone).toHaveBeenCalledWith(posted));
});
