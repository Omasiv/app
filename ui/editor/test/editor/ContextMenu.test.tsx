import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { EditorView } from "@codemirror/view";
import { EditorState } from "@codemirror/state";
import { ContextMenu } from "../../src/editor/ContextMenu";

function viewWith(doc: string, from: number, to: number) {
  return new EditorView({
    parent: document.body.appendChild(document.createElement("div")),
    state: EditorState.create({ doc, selection: { anchor: from, head: to } }),
  });
}

test("the context menu formats the selection and closes", async () => {
  const user = userEvent.setup();
  const view = viewWith("hello world", 0, 5);
  let closed = false;
  render(<ContextMenu view={view} x={10} y={10} inserts={[]} onClose={() => (closed = true)} />);
  await user.click(screen.getByRole("menuitem", { name: /^Bold/ }));
  expect(view.state.doc.toString()).toBe("**hello** world");
  expect(closed).toBe(true);
});

test("cut and copy are off with nothing selected; blocks sit in a submenu", async () => {
  const view = viewWith("line", 2, 2);
  render(<ContextMenu view={view} x={10} y={10} inserts={[]} onClose={() => {}} />);
  expect(screen.getByRole("menuitem", { name: /Cut/ })).toHaveProperty("disabled", true);
  expect(screen.getByRole("menuitem", { name: /Copy/ })).toHaveProperty("disabled", true);
  fireEvent.click(screen.getByRole("menuitem", { name: /Turn into/ }));
  fireEvent.click(screen.getByRole("menuitem", { name: "Quote" }));
  expect(view.state.doc.toString()).toBe("> line");
});
