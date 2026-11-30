import { vi } from "vitest";
import type { UpdateChannel, UpdateStatus, UpdatesBridge } from "@omasiv/bridge";

/**
 * An in-memory updates bridge. The test changes the status with `set`, as the desktop shell
 * would after a check, and every listener hears about it.
 */
export function fakeUpdates(initial: Partial<UpdateStatus> = {}) {
  let status: UpdateStatus = {
    currentVersion: "0.0.2",
    channel: "stable",
    phase: "up-to-date",
    signed: true,
    automatic: true,
    ...initial,
  };
  const listeners = new Set<(s: UpdateStatus) => void>();
  const emit = () => listeners.forEach((l) => l(status));

  const bridge = {
    status: vi.fn(async () => status),
    checkNow: vi.fn(async () => {}),
    restart: vi.fn(async () => {}),
    setChannel: vi.fn(async (c: UpdateChannel) => {
      status = { ...status, channel: c };
      emit();
    }),
    setAutomatic: vi.fn(async (on: boolean) => {
      status = { ...status, automatic: on };
      emit();
    }),
    onChange: vi.fn((cb: (s: UpdateStatus) => void) => {
      listeners.add(cb);
      return () => {
        listeners.delete(cb);
      };
    }),
  };

  return {
    updates: bridge as UpdatesBridge & typeof bridge,
    set(patch: Partial<UpdateStatus>) {
      status = { ...status, ...patch };
      emit();
    },
    listeners: () => listeners.size,
  };
}
