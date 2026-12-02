import { expect, test } from "vitest";
import type { Bridge, EditorPayload, EditorResult, ImageEditorBridge } from "@omasiv/bridge";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

// Type-level: these literals only compile once the contract exists (tsc is the red step).
const payload: EditorPayload = {
  kind: "file",
  siteId: "s1",
  name: "a.png",
  mime: "image/png",
  data: "AAAA",
};
const stored: EditorPayload = {
  kind: "stored",
  siteId: "s1",
  itemId: "git:static/a.jpg",
  target: "default",
  key: undefined,
  name: "a.jpg",
  mime: "image/jpeg",
};
const used: EditorResult = {
  kind: "used",
  edited: { name: "a.png", mime: "image/png", data: "AAAA" },
};
const contract: ImageEditorBridge | undefined = undefined;
const optional: Bridge["imageEditor"] = contract;

test("the fake bridge has no image editor, so the editor falls back to a dialog", () => {
  const bridge = createFakeBridge(sampleSeed());
  expect(bridge.imageEditor).toBeUndefined();
  expect(optional).toBeUndefined();
  expect([payload.kind, stored.kind, used.kind]).toEqual(["file", "stored", "used"]);
});
