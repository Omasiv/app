import { useSyncExternalStore } from "react";
import { loadSpeed, loadSpot, saveSpeed, saveSpot } from "./audioMemory";

/** What is loaded in the one player: enough to show it away from its post and to open it again. */
export interface Track {
  url: string;
  title: string;
  image: string;
  seconds: number;
  /** The post it came from, to open it from the floating player. */
  sourceId: string;
  itemId: string;
  /** Where the source is called, for the floating player's second line. */
  from: string;
}

/** Sent on window when an episode is listened to and its post was marked read. */
export const FEED_READ = "pr-feed-read";

/** Past this share of an episode it counts as listened to, and the post is marked read. */
export const PLAYED_AT = 0.9;

export interface Session {
  track: Track | null;
  playing: boolean;
  waiting: boolean;
  at: number;
  length: number;
  speed: number;
  failed: boolean;
  /** What plays after this one, in order. */
  queue: Track[];
  /** Addresses whose post is open on screen, with its own player; the floating one hides then. */
  shown: string[];
}

/**
 * One player for the whole app, kept outside React so it keeps playing when you move to another
 * post, list or screen. Only one thing plays at a time: starting a post stops the last one.
 */
let state: Session = {
  track: null,
  playing: false,
  waiting: false,
  at: 0,
  length: 0,
  speed: loadSpeed(),
  failed: false,
  queue: [],
  shown: [],
};
const played = new Set<string>();
const playedListeners = new Set<(t: Track) => void>();

/** Called once per episode when it is listened to (90% or the end): the app marks its post read. */
export function onPlayed(fn: (t: Track) => void): () => void {
  playedListeners.add(fn);
  return () => playedListeners.delete(fn);
}
function checkPlayed(force = false) {
  const t = state.track;
  if (!t || played.has(t.url)) return;
  if (force || (state.length > 0 && state.at / state.length >= PLAYED_AT)) {
    played.add(t.url);
    playedListeners.forEach((f) => f(t));
  }
}
const listeners = new Set<() => void>();
let el: HTMLAudioElement | null = null;
let lastSaved = 0;
let pendingSeek: number | null = null;

function set(p: Partial<Session>) {
  state = { ...state, ...p };
  listeners.forEach((l) => l());
}

function audio(): HTMLAudioElement {
  if (el) return el;
  const a = new Audio();
  a.preload = "none";
  a.addEventListener("play", () => set({ playing: true }));
  a.addEventListener("playing", () => set({ waiting: false, failed: false }));
  a.addEventListener("waiting", () => set({ waiting: true }));
  a.addEventListener("pause", () => {
    set({ playing: false });
    remember();
  });
  a.addEventListener("ended", () => {
    checkPlayed(true);
    if (state.track) saveSpot(state.track.url, 0, 0);
    const [next, ...rest] = state.queue;
    if (next) {
      set({ queue: rest });
      playTrack(next);
    } else set({ playing: false, at: 0 });
  });
  a.addEventListener("error", () => set({ failed: true, waiting: false, playing: false }));
  a.addEventListener("loadedmetadata", () => {
    if (Number.isFinite(a.duration)) {
      if (pendingSeek !== null) {
        a.currentTime = Math.min(pendingSeek, a.duration);
        set({ at: a.currentTime });
        pendingSeek = null;
      }
      set({ length: a.duration });
    }
  });
  a.addEventListener("timeupdate", () => {
    set({ at: a.currentTime });
    checkPlayed();
    if (Math.abs(a.currentTime - lastSaved) >= 5) {
      lastSaved = a.currentTime;
      remember();
    }
  });
  el = a;
  return a;
}

function remember() {
  if (state.track && el) saveSpot(state.track.url, el.currentTime, state.length);
}

/** Loads a post's file if it isn't the one loaded, picking up where you stopped, and plays it. */
export function playTrack(t: Track): void {
  const a = audio();
  if (state.track?.url !== t.url) {
    remember();
    a.pause();
    a.src = t.url;
    const at = loadSpot(t.url);
    set({ track: t, at, length: t.seconds, failed: false, playing: false, waiting: true });
    pendingSeek = at;
    a.currentTime = at;
  }
  a.playbackRate = state.speed;
  set({ waiting: true, queue: state.queue.filter((q) => q.url !== t.url) });
  mediaSession();
  a.play().catch(() => set({ failed: true, waiting: false }));
}

export function toggle(): void {
  const a = audio();
  if (a.paused) {
    set({ waiting: true });
    a.play().catch(() => set({ failed: true, waiting: false }));
  } else a.pause();
}

export function seek(to: number): void {
  const a = audio();
  const top = Number.isFinite(a.duration) ? a.duration : to;
  const target = Math.min(Math.max(0, to), top);
  if (!Number.isFinite(a.duration)) pendingSeek = target;
  a.currentTime = target;
  set({ at: a.currentTime });
}

export function setSpeed(n: number): void {
  saveSpeed(n);
  if (el) el.playbackRate = n;
  set({ speed: n });
}

/** Adds an episode to the end of the queue (nothing happens when it is playing or queued). */
export function enqueue(t: Track): void {
  if (state.track?.url === t.url || state.queue.some((q) => q.url === t.url)) return;
  set({ queue: [...state.queue, t] });
}
export function unqueue(url: string): void {
  set({ queue: state.queue.filter((q) => q.url !== url) });
}
/** Skips to the next queued episode; with none, stops. */
export function skipNext(): void {
  const [next, ...rest] = state.queue;
  if (next) {
    set({ queue: rest });
    playTrack(next);
  } else stopTrack();
}

/** The system's now-playing panel and media keys (headphones, keyboard, lock screen). */
function mediaSession() {
  const ms = typeof navigator === "undefined" ? undefined : navigator.mediaSession;
  const t = state.track;
  if (!ms || !t) return;
  try {
    ms.metadata = new MediaMetadata({
      title: t.title,
      artist: t.from,
      artwork: t.image ? [{ src: t.image.replace(/^http:\/\//i, "https://") }] : [],
    });
    ms.setActionHandler("play", () => toggle());
    ms.setActionHandler("pause", () => toggle());
    ms.setActionHandler("seekbackward", () => seek(state.at - 15));
    ms.setActionHandler("seekforward", () => seek(state.at + 30));
    ms.setActionHandler("nexttrack", () => skipNext());
    ms.setActionHandler("seekto", (d) => d.seekTime != null && seek(d.seekTime));
  } catch {
    /* an engine without some of these keeps the rest */
  }
}

/** Hides the "can't be played" message (it comes back if playing fails again). */
export function dismissFailure(): void {
  set({ failed: false });
}

/** Stops and unloads: the floating player goes away. */
export function stopTrack(): void {
  remember();
  if (el) {
    el.pause();
    el.removeAttribute("src");
    el.load();
  }
  set({ track: null, playing: false, waiting: false, at: 0, length: 0, failed: false });
  if (typeof navigator !== "undefined" && navigator.mediaSession) {
    navigator.mediaSession.metadata = null;
  }
}

/** A post's own player is on screen for this file (returns the undo). */
export function showing(url: string): () => void {
  set({ shown: [...state.shown, url] });
  return () => {
    const i = state.shown.indexOf(url);
    if (i >= 0) set({ shown: state.shown.filter((_, j) => j !== i) });
  };
}

const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => listeners.delete(l);
};
export const useAudioSession = (): Session => useSyncExternalStore(subscribe, () => state);
