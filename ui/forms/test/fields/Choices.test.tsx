import { describe, expect, it } from "vitest";
import { useState } from "react";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Field, Option } from "@pressroom/bridge";
import { EntryForm } from "../../src/form/EntryForm";
import { ChoicesContext, choiceKey } from "../../src/fields/choices";

const series: Option[] = [
  { value: "content/series/go.md", label: "Go series" },
  { value: "content/series/rust.md", label: "Rust series" },
];
const people: Option[] = [
  { value: "sid", label: "Sid" },
  { value: "ana", label: "Ana" },
  { value: "lee", label: "Lee" },
];
const choices = { relation: { series }, ref: { [choiceKey("data/authors.yml", "")]: people } };

const fields: Field[] = [
  { name: "series", label: "Series", type: "relation", to: "series" },
  { name: "related", label: "Related", type: "list", of: "relation", to: "series" },
  { name: "author", label: "Author", type: "ref", file: "data/authors.yml" },
  { name: "editors", label: "Editors", type: "list", of: "ref", file: "data/authors.yml" },
];

function Harness({
  initial = {},
  readOnly = false,
  seen,
}: {
  initial?: Record<string, unknown>;
  readOnly?: boolean;
  seen?: (v: Record<string, unknown>) => void;
}) {
  const [v, setV] = useState<Record<string, unknown>>(initial);
  return (
    <ChoicesContext.Provider value={choices}>
      <EntryForm
        fields={fields}
        values={v}
        keys={Object.keys(initial)}
        readOnly={readOnly}
        onChange={(n) => {
          setV(n);
          seen?.(n);
        }}
      />
    </ChoicesContext.Provider>
  );
}

describe("relation and ref fields", () => {
  it("a relation is a select of the target's entries that stores the path", async () => {
    let last: Record<string, unknown> = {};
    render(<Harness seen={(v) => (last = v)} />);
    const sel = screen.getByLabelText("Series") as HTMLSelectElement;
    expect(Array.from(sel.options).map((o) => o.text)).toEqual(["—", "Go series", "Rust series"]);
    await userEvent.selectOptions(sel, "Rust series");
    expect(last.series).toBe("content/series/rust.md");
    await userEvent.selectOptions(sel, "—");
    expect(last.series).toBeUndefined();
  });
  it("a ref is a select of the data file's records that stores the key", async () => {
    let last: Record<string, unknown> = {};
    render(<Harness seen={(v) => (last = v)} />);
    await userEvent.selectOptions(screen.getByLabelText("Author"), "Ana");
    expect(last.author).toBe("ana");
  });
  it("a value with no matching choice stays visible and marked missing", () => {
    render(<Harness initial={{ series: "content/series/gone.md" }} />);
    const sel = screen.getByLabelText("Series") as HTMLSelectElement;
    expect(sel.value).toBe("content/series/gone.md");
    expect(Array.from(sel.options).map((o) => o.text)).toContain(
      "content/series/gone.md (missing)",
    );
  });
  it("a list shows its values as chips, adds from what is left, and removes", async () => {
    let last: Record<string, unknown> = {};
    render(<Harness initial={{ editors: ["sid", "ghost"] }} seen={(v) => (last = v)} />);
    const chips = within(screen.getByRole("group", { name: "Editors" }));
    expect(chips.getByText("Sid")).toBeTruthy();
    expect(chips.getByText("ghost (missing)")).toBeTruthy();
    const add = screen.getByLabelText("Add to Editors") as HTMLSelectElement;
    expect(Array.from(add.options).map((o) => o.text)).toEqual(["Add…", "Ana", "Lee"]); // Sid is already there
    await userEvent.selectOptions(add, "Lee");
    expect(last.editors).toEqual(["sid", "ghost", "lee"]);
    await userEvent.click(screen.getByRole("button", { name: "Remove Sid" }));
    expect(last.editors).toEqual(["ghost", "lee"]);
  });
  it("a list of relations works the same way", async () => {
    let last: Record<string, unknown> = {};
    render(<Harness seen={(v) => (last = v)} />);
    await userEvent.selectOptions(screen.getByLabelText("Add to Related"), "Go series");
    expect(last.related).toEqual(["content/series/go.md"]);
  });
  it("is disabled when read-only, and without options it says nothing is there to choose", () => {
    const { unmount } = render(<Harness readOnly initial={{ editors: ["sid"] }} />);
    expect((screen.getByLabelText("Series") as HTMLSelectElement).disabled).toBe(true);
    expect((screen.getByRole("button", { name: "Remove Sid" }) as HTMLButtonElement).disabled).toBe(
      true,
    );
    unmount();
    render(
      <EntryForm fields={[fields[0]]} values={{}} keys={[]} readOnly={false} onChange={() => {}} />,
    );
    expect(screen.getByText("No choices yet")).toBeTruthy();
  });
});
