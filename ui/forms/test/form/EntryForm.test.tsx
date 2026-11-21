import { describe, expect, it } from "vitest";
import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Field } from "@pressroom/bridge";
import { EntryForm } from "../../src/form/EntryForm";

const fields: Field[] = [
  { name: "title", label: "Title", type: "string", required: true },
  { name: "summary", type: "text" },
  { name: "count", type: "number" },
  { name: "draft", type: "boolean" },
  { name: "date", type: "date" },
  { name: "updated", type: "datetime" },
  { name: "kind", type: "select", options: ["note", "essay"] },
  { name: "tags", type: "list", of: "string" },
  { name: "cover", type: "image" },
  { name: "author", type: "object", fields: [{ name: "name", type: "string" }] },
  { name: "links", type: "list", of: "object", fields: [{ name: "url", type: "string" }] },
  { name: "extra", type: "raw" },
  { name: "body", type: "markdown" },
];

const values = {
  title: "Hello",
  summary: "Short",
  count: 2,
  draft: false,
  date: "2026-01-05",
  updated: "2026-01-05T10:00:00Z",
  kind: "note",
  tags: ["a"],
  cover: "/img/a.jpg",
  author: { name: "Sam" },
  links: [{ url: "https://a.example" }],
  extra: { x: [1, 2] },
  legacy: "kept",
};
const keys = [...Object.keys(values)];

function Harness({
  initial = values,
  readOnly = false,
  onValues,
}: {
  initial?: Record<string, unknown>;
  readOnly?: boolean;
  onValues?: (v: Record<string, unknown>) => void;
}) {
  const [v, setV] = useState<Record<string, unknown>>(initial);
  return (
    <EntryForm
      fields={fields}
      values={v}
      keys={keys}
      readOnly={readOnly}
      onChange={(n) => {
        setV(n);
        onValues?.(n);
      }}
    />
  );
}

describe("EntryForm", () => {
  it("renders a control per field type", () => {
    render(<Harness />);
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello");
    expect(screen.getByLabelText(/^Title/).getAttribute("aria-required")).toBe("true");
    expect(screen.getByLabelText("summary").tagName).toBe("TEXTAREA");
    expect((screen.getByLabelText("count") as HTMLInputElement).type).toBe("number");
    expect((screen.getByLabelText("draft") as HTMLInputElement).type).toBe("checkbox");
    expect((screen.getByLabelText("date") as HTMLInputElement).type).toBe("date");
    expect((screen.getByLabelText("updated") as HTMLInputElement).value).toBe(
      "2026-01-05T10:00:00Z",
    );
    expect(screen.getByLabelText("kind").tagName).toBe("SELECT");
    expect(screen.getByRole("button", { name: "Remove a" })).toBeTruthy();
    expect((screen.getByLabelText("cover") as HTMLInputElement).value).toBe("/img/a.jpg");
    expect((screen.getByLabelText("name") as HTMLInputElement).value).toBe("Sam");
    expect((screen.getByLabelText("url") as HTMLInputElement).value).toBe("https://a.example");
    expect(screen.getByText(/"x"/)).toBeTruthy(); // raw: read-only JSON
    expect(screen.queryByLabelText("body")).toBeNull(); // the editor owns the body
    expect(screen.getByText("legacy").closest("dl")).toBeTruthy(); // unknown key, read-only
  });

  it("an edit changes only that field", async () => {
    let last: Record<string, unknown> = {};
    const user = userEvent.setup();
    render(<Harness onValues={(v) => (last = v)} />);
    await user.type(screen.getByLabelText(/^Title/), "!");
    expect(last).toEqual({ ...values, title: "Hello!" });
  });

  it("dates stay text", async () => {
    let last: Record<string, unknown> = {};
    const user = userEvent.setup();
    render(<Harness onValues={(v) => (last = v)} />);
    const d = screen.getByLabelText("date") as HTMLInputElement;
    await user.clear(d);
    await user.type(d, "2026-02-01");
    expect(last.date).toBe("2026-02-01");
  });

  it("a date that is not ISO shows as text, untouched", () => {
    render(<Harness initial={{ ...values, date: "Jan 5" }} />);
    const d = screen.getByLabelText("date") as HTMLInputElement;
    expect(d.type).toBe("text");
    expect(d.value).toBe("Jan 5");
  });

  it("tags add and remove; an empty number clears the field", async () => {
    let last: Record<string, unknown> = {};
    const user = userEvent.setup();
    render(<Harness onValues={(v) => (last = v)} />);
    await user.type(screen.getByLabelText("Add to tags"), "b{Enter}");
    expect(last.tags).toEqual(["a", "b"]);
    await user.click(screen.getByRole("button", { name: "Remove a" }));
    expect(last.tags).toEqual(["b"]);
    await user.clear(screen.getByLabelText("count"));
    expect(last.count).toBeUndefined();
    await user.type(screen.getByLabelText("count"), "7");
    expect(last.count).toBe(7);
    await user.click(screen.getByLabelText("draft"));
    expect(last.draft).toBe(true);
  });

  it("read-only disables every control", () => {
    render(<Harness readOnly />);
    for (const el of document.querySelectorAll("input, select, textarea, button")) {
      expect((el as HTMLInputElement).disabled, el.outerHTML).toBe(true);
    }
  });
});
