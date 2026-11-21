import { useState } from "react";
import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MessageField } from "../../src";
import { renderThemed } from "../support/render";

function Harness({ initial = "Publish a.md" }: { initial?: string }) {
  const [v, setV] = useState(initial);
  return <MessageField value={v} onChange={setV} suggested="Publish a.md" />;
}

describe("MessageField", () => {
  it("is a named box holding the message", async () => {
    renderThemed(<Harness />);
    const box = screen.getByRole("textbox", { name: "Commit message" }) as HTMLTextAreaElement;
    expect(box.value).toBe("Publish a.md");
    await userEvent.type(box, " now");
    expect(box.value).toBe("Publish a.md now");
  });
  it("offers the suggestion back only once the text differs from it", async () => {
    renderThemed(<Harness />);
    expect(screen.queryByRole("button", { name: "Use suggested message" })).toBeNull();
    await userEvent.type(screen.getByRole("textbox", { name: "Commit message" }), "!");
    await userEvent.click(screen.getByRole("button", { name: "Use suggested message" }));
    expect(
      (screen.getByRole("textbox", { name: "Commit message" }) as HTMLTextAreaElement).value,
    ).toBe("Publish a.md");
  });
  it("says when the first line is long", () => {
    renderThemed(<MessageField value={"x".repeat(73)} onChange={() => {}} suggested="" />);
    expect(screen.getByText(/first line is long/i)).toBeTruthy();
  });
  it("does not nag about a blank message: it falls back to the suggestion", () => {
    renderThemed(<MessageField value="" onChange={() => {}} suggested="Publish a.md" />);
    expect(screen.getByText(/Leave it empty to use “Publish a.md”/)).toBeTruthy();
  });
});
