import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Field, FieldIssue } from "@pressroom/bridge";
import { EntryForm } from "../../src/form/EntryForm";
import { FieldError } from "../../src/fields/FieldError";
import { ValidationList } from "../../src/fields/ValidationList";

const fields: Field[] = [
  { name: "title", label: "Title", type: "string", required: true },
  { name: "tags", type: "list", of: "string", max: 2 },
  {
    name: "seo",
    type: "object",
    fields: [{ name: "description", label: "Description", type: "text", max: 10 }],
  },
];
const issues: FieldIssue[] = [
  { field: "title", rule: "required", message: "Title is required" },
  { field: "tags", rule: "max", message: "tags has 3 items; at most 2" },
  { field: "seo.description", rule: "max", message: "Description is 14 characters; at most 10" },
];

const form = (over: Partial<Parameters<typeof EntryForm>[0]> = {}) =>
  render(
    <EntryForm
      fields={fields}
      values={{}}
      keys={[]}
      readOnly={false}
      onChange={() => {}}
      issues={issues}
      {...over}
    />,
  );

describe("field errors in the form", () => {
  it("shows each issue under its own field, including inside an object", () => {
    form();
    const title = screen.getByLabelText(/^Title/).closest(".pf-has-error") as HTMLElement;
    expect(within(title).getByText("Title is required")).toBeTruthy();
    const tags = screen
      .getByRole("group", { name: "tags" })
      .closest(".pf-has-error") as HTMLElement;
    expect(within(tags).getByText("tags has 3 items; at most 2")).toBeTruthy();
    const seo = screen.getByRole("group", { name: "seo" });
    expect(within(seo).getByText("Description is 14 characters; at most 10")).toBeTruthy();
    expect(
      screen.getAllByText(/.+/).filter((e) => e.getAttribute("data-field-error") !== null),
    ).toHaveLength(3);
  });

  it("marks a field with an issue as invalid and leaves the others alone", () => {
    form({ issues: [issues[0]] });
    expect(screen.getByLabelText(/^Title/).getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByLabelText(/^Title/).getAttribute("aria-describedby")).toBeTruthy();
    expect(document.querySelectorAll("[data-field-error]")).toHaveLength(1);
  });

  it("shows several issues of one field, and nothing when there are none", () => {
    const { rerender } = form({
      issues: [
        issues[0],
        { field: "title", rule: "min", message: "Title is 1 character; at least 3" },
      ],
    });
    expect(document.querySelectorAll("[data-field-error]")).toHaveLength(2);
    rerender(
      <EntryForm fields={fields} values={{}} keys={[]} readOnly={false} onChange={() => {}} />,
    );
    expect(document.querySelectorAll("[data-field-error]")).toHaveLength(0);
    expect(screen.getByLabelText(/^Title/).getAttribute("aria-invalid")).toBeNull();
  });
});

describe("FieldError", () => {
  it("is a polite live message with an id to describe the field by", () => {
    render(<FieldError id="x-err" messages={["One", "Two"]} />);
    expect(screen.getByText("One").closest("[id='x-err']")).toBeTruthy();
    expect(screen.getByText("Two")).toBeTruthy();
  });
  it("renders nothing without messages", () => {
    const { container } = render(<FieldError id="x" messages={[]} />);
    expect(container.textContent).toBe("");
  });
});

describe("ValidationList", () => {
  it("lists what to fix in an entry and goes to a field", async () => {
    const onGoTo = vi.fn();
    render(<ValidationList issues={issues} onGoTo={onGoTo} />);
    expect(screen.getByText("3 things to fix in this entry")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Go to title" }));
    expect(onGoTo).toHaveBeenCalledWith("title");
    await userEvent.click(screen.getByRole("button", { name: "Go to seo.description" }));
    expect(onGoTo).toHaveBeenLastCalledWith("seo.description");
  });
  it("uses the singular, and shows nothing when all is well", () => {
    const { container, rerender } = render(
      <ValidationList issues={[issues[0]]} onGoTo={() => {}} />,
    );
    expect(screen.getByText("1 thing to fix in this entry")).toBeTruthy();
    rerender(<ValidationList issues={[]} onGoTo={() => {}} />);
    expect(container.textContent).toBe("");
  });
});
