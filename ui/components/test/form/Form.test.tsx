import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import {
  Button,
  ColorField,
  Checkbox,
  Field,
  RadioGroup,
  Segmented,
  Select,
  Switch,
  TextArea,
  TextField,
  Tooltip,
} from "../../src";
import { size } from "@omasiv/theme";
import { renderThemed } from "../support/render";

describe("Checkbox", () => {
  it("with a null label shows the box alone: no empty label, and it is named by aria-label", () => {
    renderThemed(
      <Checkbox checked={false} onChange={() => {}} label={null} aria-label="Remove field" />,
    );
    const box = screen.getByRole("checkbox", { name: "Remove field" });
    const row = box.closest("label") as HTMLElement;
    expect(row.textContent).toBe("");
    expect(row.children).toHaveLength(1);
  });
  it("is a labelled checkbox that reports changes", async () => {
    const onChange = vi.fn();
    renderThemed(
      <Checkbox
        checked={false}
        onChange={onChange}
        label="Sign commits"
        description="Uses your key."
      />,
    );
    const cb = screen.getByRole("checkbox", { name: "Sign commits" });
    expect(screen.getByText("Uses your key.")).toBeTruthy();
    await userEvent.click(cb);
    expect(onChange).toHaveBeenCalledWith(true);
  });
  it("does nothing when disabled", async () => {
    const onChange = vi.fn();
    renderThemed(<Checkbox checked onChange={onChange} label="On" disabled />);
    await userEvent.click(screen.getByRole("checkbox", { name: "On" }));
    expect(onChange).not.toHaveBeenCalled();
  });
});

describe("Switch", () => {
  it("is a switch with its state", async () => {
    function S() {
      const [on, setOn] = useState(false);
      return <Switch checked={on} onChange={setOn} label="Auto sync" />;
    }
    renderThemed(<S />);
    const sw = screen.getByRole("switch", { name: "Auto sync" });
    expect(sw.getAttribute("aria-checked")).toBe("false");
    await userEvent.click(sw);
    expect(sw.getAttribute("aria-checked")).toBe("true");
  });

  it("clicking the visible label toggles it too", async () => {
    function S() {
      const [on, setOn] = useState(false);
      return (
        <Switch
          checked={on}
          onChange={setOn}
          label="Post to Fediverse"
          visible="Post after publishing"
        />
      );
    }
    renderThemed(<S />);
    const sw = screen.getByRole("switch", { name: "Post to Fediverse" });
    await userEvent.click(screen.getByText("Post after publishing"));
    expect(sw.getAttribute("aria-checked")).toBe("true");
  });
});

describe("TextField changed", () => {
  it("takes the accent edge when changed, and the error colour wins", () => {
    // Each variant is its own atomic class, so the classes tell the states apart.
    const classes = () => screen.getByRole("textbox", { name: "Folder" }).className;
    const plain = renderThemed(<TextField label="Folder" value="a" onChange={() => {}} />);
    const base = classes();
    plain.unmount();
    const edited = renderThemed(<TextField label="Folder" value="a" onChange={() => {}} changed />);
    const changed = classes();
    edited.unmount();
    renderThemed(
      <TextField label="Folder" value="a" onChange={() => {}} changed error="Needs a token" />,
    );
    expect(changed).not.toBe(base);
    expect(classes()).not.toBe(changed);
  });
});

describe("TextField", () => {
  it("is labelled, shows help, and an error as an alert", async () => {
    function T() {
      const [v, setV] = useState("");
      return (
        <TextField
          label="Live site"
          value={v}
          onChange={setV}
          help="Where it's served from."
          error={v === "x" ? "Must start with https://" : undefined}
        />
      );
    }
    renderThemed(<T />);
    const input = screen.getByRole("textbox", { name: "Live site" });
    expect(screen.getByText("Where it's served from.")).toBeTruthy();
    await userEvent.type(input, "x");
    expect(screen.getByRole("alert").textContent).toBe("Must start with https://");
    expect(input.getAttribute("aria-invalid")).toBe("true");
  });
  it("can hide its label and still be named", () => {
    renderThemed(<TextField label="Site name" hideLabel value="" onChange={() => {}} />);
    expect(screen.getByRole("textbox", { name: "Site name" })).toBeTruthy();
  });
  it("calls onEnter and onEscape and still runs the caller's onKeyDown", async () => {
    const onEnter = vi.fn();
    const onEscape = vi.fn();
    const onKeyDown = vi.fn();
    renderThemed(
      <TextField
        label="Feed name"
        value="x"
        onChange={() => {}}
        onEnter={onEnter}
        onEscape={onEscape}
        input={{ onKeyDown }}
      />,
    );
    const input = screen.getByRole("textbox", { name: "Feed name" });
    await userEvent.type(input, "a");
    expect(onEnter).not.toHaveBeenCalled();
    await userEvent.type(input, "{Enter}{Escape}");
    expect(onEnter).toHaveBeenCalledTimes(1);
    expect(onEscape).toHaveBeenCalledTimes(1);
    expect(onKeyDown).toHaveBeenCalledTimes(3);
  });
  it("does not consume prevented or composing keys, and can decline a shortcut", () => {
    const onEnter = vi.fn();
    const onEscape = vi.fn(() => false);
    renderThemed(
      <TextField
        label="Name"
        value="x"
        onChange={() => {}}
        onEnter={onEnter}
        onEscape={onEscape}
      />,
    );
    const input = screen.getByRole("textbox", { name: "Name" });
    fireEvent.keyDown(input, { key: "Enter", isComposing: true });
    fireEvent.keyDown(input, { key: "Escape" });
    expect(onEnter).not.toHaveBeenCalled();
    expect(onEscape).toHaveBeenCalledOnce();
  });
  it("takes a number type, as a spin button that reports text", async () => {
    const onChange = vi.fn();
    renderThemed(<TextField label="Min value" type="number" value="" onChange={onChange} />);
    const input = screen.getByRole("spinbutton", { name: "Min value" });
    await userEvent.type(input, "4");
    expect(onChange).toHaveBeenLastCalledWith("4");
  });
  it("supports the compact size for dense numeric controls", () => {
    renderThemed(
      <TextField label="Position" size="small" type="number" value="42" onChange={() => {}} />,
    );
    expect(screen.getByRole("spinbutton", { name: "Position" })).toBeTruthy();
  });
  it("merges a caller's aria-describedby and aria-invalid with its own", () => {
    renderThemed(
      <TextField
        label="Token"
        value=""
        onChange={() => {}}
        help="Kept in the keychain."
        input={{ "aria-describedby": "token-err", "aria-invalid": true }}
      />,
    );
    const input = screen.getByRole("textbox", { name: "Token" });
    const described = (input.getAttribute("aria-describedby") ?? "").split(" ");
    expect(described).toContain("token-err");
    expect(described).toHaveLength(2);
    expect(input.getAttribute("aria-invalid")).toBe("true");
  });
});

describe("TextArea shortcuts", () => {
  it("handles Escape and Meta/Ctrl+Enter while leaving composing input alone", () => {
    const onEscape = vi.fn();
    const onSubmit = vi.fn();
    renderThemed(
      <TextArea
        label="Note"
        value="text"
        onChange={() => {}}
        onEscape={onEscape}
        onSubmit={onSubmit}
      />,
    );
    const area = screen.getByRole("textbox", { name: "Note" });
    fireEvent.keyDown(area, { key: "Escape", isComposing: true });
    fireEvent.keyDown(area, { key: "Escape" });
    fireEvent.keyDown(area, { key: "Enter", metaKey: true });
    expect(onEscape).toHaveBeenCalledOnce();
    expect(onSubmit).toHaveBeenCalledOnce();
  });
});

describe("ColorField", () => {
  it("keeps an editable hex value and exposes a native colour chooser", async () => {
    const onChange = vi.fn();
    const { container } = renderThemed(
      <ColorField label="Accent" value="#112233" onChange={onChange} />,
    );
    expect(screen.getByRole("textbox", { name: "Accent, hex" }).getAttribute("value")).toBe(
      "#112233",
    );
    expect(container.querySelector('input[type="color"]')).toBeTruthy();
    fireEvent.change(screen.getByRole("textbox", { name: "Accent, hex" }), {
      target: { value: "#445566" },
    });
    expect(onChange).toHaveBeenCalledWith("#445566");
  });
});

describe("RadioGroup", () => {
  it("is a named group of radios, one checked, that reports the picked value", async () => {
    function Sample() {
      const [v, setV] = useState<"rows" | "cards">("rows");
      return (
        <RadioGroup<"rows" | "cards">
          label="View"
          value={v}
          onChange={setV}
          options={[
            { value: "rows", label: "Rows", description: "One line each." },
            { value: "cards", label: "Cards" },
          ]}
        />
      );
    }
    renderThemed(<Sample />);
    const group = screen.getByRole("radiogroup", { name: "View" });
    expect(group).toBeTruthy();
    const rows = screen.getByRole("radio", { name: "Rows" }) as HTMLInputElement;
    const cards = screen.getByRole("radio", { name: "Cards" }) as HTMLInputElement;
    expect(rows.checked).toBe(true);
    expect(rows.getAttribute("aria-describedby")).toBeTruthy();
    await userEvent.click(cards);
    expect(cards.checked).toBe(true);
    expect(rows.checked).toBe(false);
  });
  it("disables one option, or all of them", () => {
    renderThemed(
      <RadioGroup
        label="Sync"
        value="a"
        onChange={() => {}}
        disabled
        options={[
          { value: "a", label: "A" },
          { value: "b", label: "B" },
        ]}
      />,
    );
    expect((screen.getByRole("radio", { name: "A" }) as HTMLInputElement).disabled).toBe(true);
    expect((screen.getByRole("radio", { name: "B" }) as HTMLInputElement).disabled).toBe(true);
  });
});

describe("TextArea", () => {
  it("keeps line breaks in a labelled multiline field", async () => {
    function Sample() {
      const [note, setNote] = useState("");
      return <TextArea label="Note" value={note} onChange={setNote} rows={2} />;
    }
    renderThemed(<Sample />);
    const input = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note" });
    await userEvent.type(input, "First{Enter}Second");
    expect(input.value).toBe("First\nSecond");
  });
  it("read-only shows the text, can be selected, and does not change", async () => {
    const onChange = vi.fn();
    renderThemed(<TextArea label="Article" value="# Hi" onChange={onChange} readOnly mono />);
    const input = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Article" });
    expect(input.readOnly).toBe(true);
    await userEvent.type(input, "x");
    expect(input.value).toBe("# Hi");
    expect(onChange).not.toHaveBeenCalled();
  });
  it("names its help text and shows a footer on the same row", () => {
    renderThemed(
      <TextArea
        label="Post"
        value=""
        onChange={() => {}}
        help="Plain text."
        footer={<span>0 / 500</span>}
      />,
    );
    const input = screen.getByRole("textbox", { name: "Post" });
    expect(input.getAttribute("aria-describedby")).toBeTruthy();
    expect(screen.getByText("Plain text.")).toBeTruthy();
    expect(screen.getByText("0 / 500")).toBeTruthy();
  });
  it("grows with its text up to maxRows, then scrolls", async () => {
    const ref = { current: null as HTMLTextAreaElement | null };
    function Grow() {
      const [value, setValue] = useState("");
      return (
        <TextArea
          label="Post"
          value={value}
          onChange={setValue}
          rows={2}
          maxRows={4}
          inputRef={ref}
        />
      );
    }
    renderThemed(<Grow />);
    const el = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Post" });
    // jsdom has no layout: the content height is stubbed.
    const scroll = vi.spyOn(HTMLTextAreaElement.prototype, "scrollHeight", "get");
    scroll.mockReturnValue(40);
    await userEvent.type(el, "a");
    expect(ref.current).toBe(el);
    // The content height plus the 1px borders (border-box sizing).
    expect(el.style.height).toBe("42px");
    expect(el.style.overflowY).toBe("hidden");
    scroll.mockReturnValue(500);
    await userEvent.type(el, "b");
    expect(el.style.overflowY).toBe("auto");
    // Capped at maxRows x line height (20px fallback, no padding in jsdom) plus the borders: 80 + 2.
    expect(el.style.height).toBe("82px");
    scroll.mockRestore();
  });
});

describe("Select", () => {
  it("picks an option", async () => {
    const onChange = vi.fn();
    renderThemed(
      <Select
        label="Branch"
        value="main"
        onChange={onChange}
        options={[
          { value: "main", label: "main" },
          { value: "work", label: "work" },
        ]}
      />,
    );
    await userEvent.selectOptions(screen.getByRole("combobox", { name: "Branch" }), "work");
    expect(onChange).toHaveBeenCalledWith("work");
  });
});

describe("Segmented", () => {
  it("is a radio group", async () => {
    const onChange = vi.fn();
    renderThemed(
      <Segmented
        label="How saves are kept"
        value="each"
        onChange={onChange}
        options={[
          { value: "each", label: "Keep every save" },
          { value: "squash", label: "One commit per sync" },
        ]}
      />,
    );
    expect(screen.getByRole("radiogroup", { name: "How saves are kept" })).toBeTruthy();
    expect(
      screen.getByRole("radio", { name: "Keep every save" }).getAttribute("aria-checked"),
    ).toBe("true");
    await userEvent.click(screen.getByRole("radio", { name: "One commit per sync" }));
    expect(onChange).toHaveBeenCalledWith("squash");
  });
});

describe("Segmented compact", () => {
  it("is a row of radio buttons", async () => {
    const onChange = vi.fn();
    renderThemed(
      <Segmented
        compact
        label="Theme"
        value="light"
        onChange={onChange}
        options={[
          { value: "light", label: "Light" },
          { value: "dark", label: "Dark" },
        ]}
      />,
    );
    await userEvent.click(screen.getByRole("radio", { name: "Dark" }));
    expect(onChange).toHaveBeenCalledWith("dark");
  });
});

describe("Segmented suffix", () => {
  it("puts a count beside its label on one line, not under it", () => {
    renderThemed(
      <Segmented
        compact
        label="Kind"
        value="all"
        onChange={() => {}}
        options={[{ value: "all", label: "All", suffix: 9 }]}
      />,
    );
    const s = getComputedStyle(screen.getByRole("radio", { name: "All" }));
    expect(s.flexDirection).toBe("row");
    expect(s.whiteSpace).toBe("nowrap");
  });
});

describe("Segmented icon-only options", () => {
  it("show just the icon, still named by the label, with the label on hover", () => {
    renderThemed(
      <Segmented
        compact
        label="Layout"
        value="grid"
        onChange={() => {}}
        options={[
          { value: "grid", label: "Cards", icon: <svg aria-hidden="true" />, iconOnly: true },
          { value: "list", label: "Rows", icon: <svg aria-hidden="true" />, iconOnly: true },
        ]}
      />,
    );
    const cards = screen.getByRole("radio", { name: "Cards" });
    expect(cards.textContent).toBe("");
    expect(cards.getAttribute("title")).toBe("Cards");
  });
});

describe("Segmented tall", () => {
  it("is one radio group at pill height, with the chosen option marked", () => {
    renderThemed(
      <Segmented
        compact
        tall
        label="View"
        value="rows"
        onChange={() => {}}
        options={[
          { value: "rows", label: "Rows", icon: <svg aria-hidden="true" />, iconOnly: true },
          { value: "cards", label: "Cards", icon: <svg aria-hidden="true" />, iconOnly: true },
        ]}
      />,
    );
    expect(screen.getAllByRole("radiogroup")).toHaveLength(1);
    expect(screen.getByRole("radio", { name: "Rows" }).getAttribute("aria-checked")).toBe("true");
    expect(screen.getByRole("radio", { name: "Cards" }).getAttribute("aria-checked")).toBe("false");
  });
});

describe("Segmented fill", () => {
  it("spans its row, each option an equal share", () => {
    renderThemed(
      <Segmented
        compact
        fill
        label="Theme"
        value="light"
        onChange={() => {}}
        options={[
          { value: "light", label: "Light" },
          { value: "dark", label: "Dark" },
        ]}
      />,
    );
    const g = getComputedStyle(screen.getByRole("radiogroup", { name: "Theme" }));
    expect(g.alignSelf).toBe("stretch");
    expect(getComputedStyle(screen.getByRole("radio", { name: "Dark" })).flexGrow).toBe("1");
  });
});

describe("Segmented options", () => {
  it("can disable one option, and arrows move the choice", async () => {
    function S() {
      const [v, setV] = useState("a");
      return (
        <Segmented
          compact
          label="Show"
          value={v}
          onChange={setV}
          options={[
            { value: "a", label: "Edited", suffix: "12" },
            { value: "b", label: "Original" },
            { value: "c", label: "Compare", disabled: true, title: "Needs the same shape" },
          ]}
        />
      );
    }
    renderThemed(<S />);
    expect(screen.getByText("12")).toBeTruthy();
    // The suffix is shown but not part of the name.
    expect(screen.getByRole("radio", { name: "Edited" })).toBeTruthy();
    const cmp = screen.getByRole("radio", { name: "Compare" }) as HTMLButtonElement;
    expect(cmp.disabled).toBe(true);
    expect(cmp.title).toBe("Needs the same shape");
    screen.getByRole("radio", { name: "Edited" }).focus();
    await userEvent.keyboard("{ArrowRight}");
    expect(screen.getByRole("radio", { name: "Original" }).getAttribute("aria-checked")).toBe(
      "true",
    );
    await userEvent.keyboard("{ArrowRight}");
    // Skips the disabled one and wraps.
    expect(screen.getByRole("radio", { name: "Edited" }).getAttribute("aria-checked")).toBe("true");
  });
});

describe("Field", () => {
  it("shows a label, the control, help and an action", () => {
    renderThemed(
      <Field label="Icon" help="From the favicon." action={<button type="button">Refresh</button>}>
        <span>img</span>
      </Field>,
    );
    expect(screen.getByText("Icon")).toBeTruthy();
    expect(screen.getByText("From the favicon.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Refresh" })).toBeTruthy();
  });
});

describe("Tooltip", () => {
  it("names its trigger and shows on hover", async () => {
    renderThemed(
      <Tooltip content="No description">
        <span>!</span>
      </Tooltip>,
    );
    const t = screen.getByRole("img", { name: "No description" });
    await userEvent.hover(t);
    expect(screen.getAllByText("No description").length).toBeGreaterThan(0);
    await userEvent.unhover(t);
  });
});

it("a compact Segmented is as tall as a default Button, so they align in a row", () => {
  renderThemed(
    <>
      <Segmented
        compact
        label="Layout"
        value="a"
        onChange={() => {}}
        options={[{ value: "a", label: "A" }]}
      />
      <Button>Add</Button>
    </>,
  );
  const pill = screen.getByRole("radio");
  // The track pads its pills by 2 px a side.
  expect(parseFloat(getComputedStyle(pill).height) + 2 * 2).toBe(size.button);
});

it("a bare Select retains its accessible name and compact size without a label wrapper", async () => {
  const onChange = vi.fn();
  const { container } = renderThemed(
    <Select bare label="Collection" size="small" value="posts" onChange={onChange}>
      <optgroup label="Content">
        <option value="posts">Posts</option>
        <option value="pages">Pages</option>
      </optgroup>
    </Select>,
  );
  const select = screen.getByRole("combobox", { name: "Collection" });
  expect(container.querySelector("label")).toBeNull();
  expect(getComputedStyle(select).height).toBe("24px");
  await userEvent.selectOptions(select, "pages");
  expect(onChange).toHaveBeenCalledWith("pages");
});

it.each([
  // The clamp keeps half the label's measured width (0 in jsdom) plus an 8px gap from each edge.
  [0, 12, 20, 8, "translate(-50%, 6px)"],
  [1020, 200, 220, 1016, "translate(-50%, calc(-100% - 6px))"],
])(
  "Tooltip flips and clamps at horizontal position %s",
  async (x, top, bottom, left, transform) => {
    const { container } = renderThemed(
      <Tooltip content="Positioned">
        <span>?</span>
      </Tooltip>,
    );
    const trigger = screen.getByRole("img", { name: "Positioned" });
    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
      left: x,
      right: x + 10,
      top,
      bottom,
      width: 10,
      height: bottom - top,
      x,
      y: top,
      toJSON: () => ({}),
    });
    await userEvent.hover(trigger);
    fireEvent.mouseMove(trigger, { clientX: x });
    const bubble = screen.getByText("Positioned").parentElement!;
    expect(container.contains(bubble)).toBe(false);
    expect(bubble.style.left).toBe(`${left}px`);
    expect(bubble.style.top).toBe(`${top < 56 ? bottom : top}px`);
    expect(getComputedStyle(bubble).transform).toBe(transform);
  },
);
