import { afterEach, expect, it, vi } from "vitest";
import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderScreen } from "../support/render";
import { FloatingPlayer } from "../../src/reader/FloatingPlayer";
import { enqueue, playTrack, showing, stopTrack, unqueue } from "../../src/reader/audioSession";
const first = {
  url: "https://show.test/first.mp3",
  title: "First episode",
  image: "",
  seconds: 100,
  sourceId: "show",
  itemId: "first",
  from: "Show",
};
const next = { ...first, url: "https://show.test/next.mp3", title: "Next episode", itemId: "next" };
class FakeAudio extends EventTarget {
  currentTime = 0;
  duration = 100;
  paused = true;
  playbackRate = 1;
  preload = "";
  src = "";
  play() {
    this.paused = false;
    this.dispatchEvent(new Event("play"));
    return Promise.resolve();
  }
  pause() {
    this.paused = true;
    this.dispatchEvent(new Event("pause"));
  }
  load() {}
  removeAttribute() {
    this.src = "";
  }
}
afterEach(() => {
  act(() => {
    stopTrack();
    unqueue(next.url);
  });
  vi.unstubAllGlobals();
});
it("hides while the episode is open and restores after its header unmounts", () => {
  vi.stubGlobal("Audio", FakeAudio);
  renderScreen(<FloatingPlayer onOpen={() => {}} />);
  expect(screen.queryByRole("region", { name: "Now playing" })).toBeNull();
  act(() => playTrack(first));
  expect(screen.getByText("First episode")).toBeTruthy();
  let undo = () => {};
  act(() => {
    undo = showing(first.url);
  });
  expect(screen.queryByText("First episode")).toBeNull();
  act(() => undo());
  expect(screen.getByText("First episode")).toBeTruthy();
});
it("opens the post, lists the queue, advances Next and closes when stopped", async () => {
  vi.stubGlobal("Audio", FakeAudio);
  const user = userEvent.setup();
  const onOpen = vi.fn();
  renderScreen(<FloatingPlayer onOpen={onOpen} />);
  act(() => {
    playTrack(first);
    enqueue(next);
  });
  await user.click(screen.getByRole("button", { name: /First episode/ }));
  expect(onOpen).toHaveBeenCalledWith("show", "first");
  await user.click(screen.getByRole("button", { name: "Expand" }));
  await user.click(screen.getByRole("button", { name: "Up next, 1 queued" }));
  expect(screen.getByRole("list", { name: "Up next" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Remove Next episode from the queue" })).toBeTruthy();
  await user.keyboard("{Escape}");
  await user.click(screen.getByRole("button", { name: "Next episode" }));
  expect(screen.getByText("Next episode")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Next episode" })).toBeNull();
  await user.click(screen.getByRole("button", { name: "Stop and close" }));
  expect(screen.queryByText("Next episode")).toBeNull();
});
