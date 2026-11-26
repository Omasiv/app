import { afterEach, expect, it, vi } from "vitest";
import { loadSpeed, saveSpeed, SPEEDS, loadSpot, saveSpot } from "../../src/reader/audioMemory";

afterEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
});
it("remembers each supported speed and defaults invalid stored speeds", () => {
  expect(loadSpeed()).toBe(1);
  for (const speed of SPEEDS) {
    saveSpeed(speed);
    expect(loadSpeed()).toBe(speed);
  }
  saveSpeed(9);
  expect(loadSpeed()).toBe(1);
});
it("keeps rounded resume spots and forgets the beginning and ending", () => {
  saveSpot("episode", 35.9, 100);
  expect(loadSpot("episode")).toBe(35);
  saveSpot("episode", 9, 100);
  expect(loadSpot("episode")).toBe(0);
  saveSpot("episode", 60, 100);
  saveSpot("episode", 86, 100);
  expect(loadSpot("episode")).toBe(0);
  saveSpot("unknown duration", 100, 0);
  expect(loadSpot("unknown duration")).toBe(100);
});
it("retains the newest sixty episodes and handles malformed storage", () => {
  localStorage.setItem("pr-reader-audio-spots", "broken");
  expect(loadSpot("missing")).toBe(0);
  let now = 0;
  vi.spyOn(Date, "now").mockImplementation(() => ++now);
  for (let i = 0; i < 65; i++) saveSpot(`episode-${i}`, 30, 100);
  expect(Object.keys(JSON.parse(localStorage.getItem("pr-reader-audio-spots")!))).toHaveLength(60);
  expect(loadSpot("episode-4")).toBe(0);
  expect(loadSpot("episode-5")).toBe(30);
  expect(loadSpot("episode-64")).toBe(30);
});
