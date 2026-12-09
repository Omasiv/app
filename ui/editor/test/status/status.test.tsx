import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { EDITOR_PREF_DEFAULTS } from "../../src/editor/editorPrefs";
import { readingStats } from "../../src/status/stats";
import { StatusLine } from "../../src/status/StatusLine";

describe("readingStats", () => {
  it("counts words the way the core does: runs of non-space", () => {
    expect(readingStats("one two\n\nthree\tfour  five").words).toBe(5);
    expect(readingStats("").words).toBe(0);
    expect(readingStats("   \n ").words).toBe(0);
  });
  it("reads at 200 words a minute, rounded up, at least one minute", () => {
    expect(readingStats("w ".repeat(1)).minutes).toBe(1);
    expect(readingStats("w ".repeat(200)).minutes).toBe(1);
    expect(readingStats("w ".repeat(201)).minutes).toBe(2);
    expect(readingStats("").minutes).toBe(1);
  });
  it("counts characters without line breaks", () => {
    expect(readingStats("ab\ncd").characters).toBe(4);
  });
});

describe("StatusLine", () => {
  it("drops a count the editor's settings switch off", () => {
    const prefs = { ...EDITOR_PREF_DEFAULTS, showWords: false };
    render(<StatusLine body="hello" prefs={prefs} />);
    expect(screen.getByRole("status").textContent).toBe("1 min read");
  });
  it("shows words and reading time, with thousands separators", () => {
    render(<StatusLine body={"w ".repeat(1500)} />);
    expect(screen.getByRole("status").textContent).toBe("1,500 words · 8 min read");
  });
  it("says 1 word in the singular", () => {
    render(<StatusLine body="hello" />);
    expect(screen.getByRole("status").textContent).toBe("1 word · 1 min read");
  });
  it("adds a note, like the save state, after the counts", () => {
    render(<StatusLine body="a b" note="Saved to draft" />);
    expect(screen.getByRole("status").textContent).toBe("2 words · 1 min read · Saved to draft");
  });
});
