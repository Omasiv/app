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
