import type { CaptureBridge } from "@omasiv/bridge";

export interface FakeCaptureOptions {
  /** Shortcuts another app already holds: recording one of them fails. */
  taken?: string[];
  /** The stored key at start. */
  shortcut?: string;
  /** The stored problem at start, as the shell reports it. */
  problem?: string;
}

export interface FakeCapture extends CaptureBridge {
  /** Tells every listener a capture was saved, as the shell does after Saved(). */
  emitScratchpadChanged(): void;
  /** How many times the window was asked to hide. */
  hideCount(): number;
  /** The last unsaved-text flag the window reported. */
  dirty(): boolean;
}

/** An in-memory capture bridge: a key that can be taken, and a save that tells listeners. */
export function createFakeCapture(options: FakeCaptureOptions = {}): FakeCapture {
  const taken = new Set(options.taken ?? []);
  let shortcut = options.shortcut ?? "";
  let problem = options.problem ?? "";
  const listeners = new Set<() => void>();
  const emit = () => listeners.forEach((listener) => listener());
  let hides = 0;
  let dirtyNow = false;
  return {
    shortcut: async () => shortcut,
    problem: async () => problem,
    setShortcut: async (accel) => {
      if (!accel.includes("+")) throw new Error(`${accel} needs a modifier and a key`);
      if (taken.has(accel)) throw new Error(`${accel} is already used by another app`);
      shortcut = accel;
      problem = "";
    },
    clearShortcut: async () => {
      shortcut = "";
      problem = "";
    },
    hide: async () => {
      hides++;
    },
    saved: async () => emit(),
    setDirty: async (dirty) => {
      dirtyNow = dirty;
    },
    onScratchpadChanged: (callback) => {
      listeners.add(callback);
      return () => {
        listeners.delete(callback);
      };
    },
    emitScratchpadChanged: emit,
    hideCount: () => hides,
    dirty: () => dirtyNow,
  };
}
