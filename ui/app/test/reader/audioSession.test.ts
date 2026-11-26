import { afterEach, expect, it, vi } from "vitest";

const instances: FakeAudio[] = [];
class FakeAudio extends EventTarget {
  constructor() {
    super();
    instances.push(this);
  }
  currentTime = 0;
  duration = Number.NaN;
  paused = true;
  playbackRate = 1;
  preload = "";
  src = "";
  play() {
    this.paused = false;
    return Promise.resolve();
  }
  pause() {
    this.paused = true;
    this.dispatchEvent(new Event("pause"));
  }
  load() {}
  removeAttribute(name: string) {
    if (name === "src") this.src = "";
  }
}

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
  instances.length = 0;
});

it("keeps a seek made before metadata instead of restoring the older resume point", async () => {
  vi.stubGlobal("Audio", FakeAudio);
  localStorage.setItem(
    "pr-reader-audio-spots",
    JSON.stringify({ "https://example.test/episode.mp3": { at: 30, saved: Date.now() } }),
  );
  const session = await import("../../src/reader/audioSession");
  session.playTrack({
    url: "https://example.test/episode.mp3",
    title: "Episode",
    image: "",
    seconds: 0,
    sourceId: "source",
    itemId: "item",
    from: "Show",
  });
  session.seek(75);
  const player = instances[0]!;
  player.duration = 120;
  player.dispatchEvent(new Event("loadedmetadata"));
  expect(player.currentTime).toBe(75);
  session.stopTrack();
});

it("resumes, replaces the current file, advances a deduplicated queue and reports listening once", async () => {
  vi.resetModules();
  vi.stubGlobal("Audio", FakeAudio);
  const session = await import("../../src/reader/audioSession");
  const track = (id: string) => ({
    url: `https://example.test/${id}.mp3`,
    title: id,
    image: "",
    seconds: 100,
    sourceId: "source",
    itemId: id,
    from: "Show",
  });
  const first = track("first");
  const second = track("second");
  localStorage.setItem(
    "pr-reader-audio-spots",
    JSON.stringify({ [first.url]: { at: 35, saved: 1 } }),
  );
  const played = vi.fn();
  const undo = session.onPlayed(played);
  session.playTrack(first);
  const player = instances[0]!;
  player.duration = 100;
  player.dispatchEvent(new Event("loadedmetadata"));
  expect(player.currentTime).toBe(35);
  session.enqueue(first);
  session.enqueue(second);
  session.enqueue(second);
  player.currentTime = 89;
  player.dispatchEvent(new Event("timeupdate"));
  expect(played).not.toHaveBeenCalled();
  player.currentTime = 90;
  player.dispatchEvent(new Event("timeupdate"));
  player.dispatchEvent(new Event("timeupdate"));
  expect(played).toHaveBeenCalledExactlyOnceWith(first);
  player.dispatchEvent(new Event("ended"));
  expect(player.src).toBe(second.url);
  player.dispatchEvent(new Event("ended"));
  expect(played).toHaveBeenCalledTimes(2);
  expect(played).toHaveBeenLastCalledWith(second);
  // A duplicate queue item would restart second on this second ended event.
  expect(player.currentTime).toBe(0);
  session.stopTrack();
  expect(player.paused).toBe(true);
  expect(player.src).toBe("");
  undo();
});
