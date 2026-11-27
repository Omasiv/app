import { describe, expect, it } from "vitest";
import { noteReferencePath, resolveNoteLink } from "../../src/notes/noteSource";
import type { LibraryNote } from "@pressroom/bridge";

const current: LibraryNote = {
  id: "abc123",
  title: "Renamed",
  body: "",
  tags: [],
  revision: "r",
  created: "",
  updated: "",
};

describe("Library note links", () => {
  it("keeps note links stable when the title changes", () => {
    expect(noteReferencePath(current.id, false)).toBe("abc123.md");
    expect(resolveNoteLink("abc123.md", current)).toEqual({ kind: "note", id: "abc123" });
    expect(current.title).toBe("Renamed");
  });

  it("resolves scratchpad note links and saved item references", () => {
    expect(noteReferencePath("a1", true)).toBe("notes/a1.md");
    expect(resolveNoteLink("notes/a1.md", "scratchpad")).toEqual({ kind: "note", id: "a1" });
    expect(resolveNoteLink("saved/abc123/index.md", "scratchpad")).toEqual({
      kind: "saved",
      id: "abc123",
    });
  });

  it("rejects unsafe or unknown relative paths visibly", () => {
    expect(resolveNoteLink("../secret.md", current)).toBeNull();
    expect(resolveNoteLink("https://example.com", current)).toBeNull();
  });
});
