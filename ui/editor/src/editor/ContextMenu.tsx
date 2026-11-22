import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import type { EditorView } from "@codemirror/view";
import { blocks, clipboard, inline, type EditAction } from "./actions";

export interface MenuExtra {
  id: string;
  label: string;
  keys?: string;
  run(): void;
}

export interface ContextMenuProps {
  view: EditorView;
  x: number;
  y: number;
  readOnly?: boolean;
  /** The editor's own inserts (image, attachment, reference) when it offers them. */
  inserts: MenuExtra[];
  onClose(): void;
}

type Row =
  | { kind: "item"; a: EditAction | MenuExtra; disabled?: boolean }
  | { kind: "sep" }
  | {
      kind: "sub";
      label: string;
      items: EditAction[];
    };

/** The editor's right-click menu: clipboard, formatting, blocks and inserts, in the app's style. */
export function ContextMenu({ view, x, y, readOnly, inserts, onClose }: ContextMenuProps) {
  const box = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState({ x, y });
  const [sub, setSub] = useState<string | null>(null);
  const empty = view.state.selection.main.empty;
  const extras = new Set<EditAction | MenuExtra>(inserts);

  const rows: Row[] = readOnly
    ? [
        { kind: "item", a: clipboard[1]!, disabled: empty },
        { kind: "item", a: clipboard[3]! },
      ]
    : [
        { kind: "item", a: clipboard[0]!, disabled: empty },
        { kind: "item", a: clipboard[1]!, disabled: empty },
        { kind: "item", a: clipboard[2]! },
        { kind: "sep" },
        ...inline.map((a) => ({ kind: "item" as const, a })),
        { kind: "sub", label: "Turn into", items: blocks },
        ...(inserts.length
          ? [{ kind: "sep" } as Row, ...inserts.map((a) => ({ kind: "item" as const, a }))]
          : []),
        { kind: "sep" },
        { kind: "item", a: clipboard[3]! },
      ];

  // Keep it on screen.
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    const r = el.getBoundingClientRect();
    setPos({
      x: Math.max(8, Math.min(x, window.innerWidth - r.width - 8)),
      y: Math.max(8, Math.min(y, window.innerHeight - r.height - 8)),
    });
    el.querySelector<HTMLElement>("[role=menuitem]:not([disabled])")?.focus();
  }, [x, y]);

  useEffect(() => {
    const away = (e: MouseEvent) => !box.current?.contains(e.target as Node) && onClose();
    const gone = () => onClose();
    document.addEventListener("mousedown", away, true);
    window.addEventListener("blur", gone);
    window.addEventListener("resize", gone);
    document.addEventListener("scroll", gone, true);
    return () => {
      document.removeEventListener("mousedown", away, true);
      window.removeEventListener("blur", gone);
      window.removeEventListener("resize", gone);
      document.removeEventListener("scroll", gone, true);
    };
  }, [onClose]);

  const pick = (a: EditAction | MenuExtra) => {
    onClose();
    if (extras.has(a)) (a as MenuExtra).run();
    else (a as EditAction).run(view);
  };

  // Arrow keys move through the items (into and out of the submenu), Enter picks, Escape closes.
  const onKey = (e: React.KeyboardEvent) => {
    const items = [
      ...(box.current?.querySelectorAll<HTMLElement>("[role=menuitem]:not([disabled])") ?? []),
    ];
    const i = items.indexOf(document.activeElement as HTMLElement);
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      const n = items.length;
      items[(i + (e.key === "ArrowDown" ? 1 : n - 1)) % n]?.focus();
    } else if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      if (sub) setSub(null);
      else {
        onClose();
        view.focus();
      }
    } else if (e.key === "ArrowRight" && (document.activeElement as HTMLElement)?.dataset.sub) {
      e.preventDefault();
      setSub((document.activeElement as HTMLElement).dataset.sub!);
    } else if (e.key === "ArrowLeft" && sub) {
      e.preventDefault();
      setSub(null);
    }
  };

  return (
    <div
      ref={box}
      className="pe-ctxmenu"
      role="menu"
      aria-label="Text"
      style={{ left: pos.x, top: pos.y }}
      onKeyDown={onKey}
      onContextMenu={(e) => e.preventDefault()}
      onMouseDown={(e) => e.preventDefault()}
    >
      {rows.map((r, i) =>
        r.kind === "sep" ? (
          <div key={`s${i}`} className="pe-ctx-sep" role="separator" />
        ) : r.kind === "sub" ? (
          <div
            key={r.label}
            className="pe-ctx-subwrap"
            onMouseEnter={() => setSub(r.label)}
            onMouseLeave={() => setSub(null)}
          >
            <button
              type="button"
              role="menuitem"
              aria-haspopup="menu"
              aria-expanded={sub === r.label}
              data-sub={r.label}
              className="pe-ctx-item"
              onClick={() => setSub(sub === r.label ? null : r.label)}
            >
              <span>{r.label}</span>
              <span className="pe-ctx-keys">›</span>
            </button>
            {sub === r.label && (
              <Submenu label={r.label}>
                {r.items.map((a) => (
                  <button
                    key={a.id}
                    type="button"
                    role="menuitem"
                    className="pe-ctx-item"
                    onClick={() => pick(a)}
                  >
                    <span>{a.label}</span>
                  </button>
                ))}
              </Submenu>
            )}
          </div>
        ) : (
          <button
            key={r.a.id}
            type="button"
            role="menuitem"
            className="pe-ctx-item"
            disabled={r.disabled}
            onClick={() => pick(r.a)}
          >
            <span>{r.a.label}</span>
            {r.a.keys && <span className="pe-ctx-keys">{r.a.keys}</span>}
          </button>
        ),
      )}
    </div>
  );
}

/** A submenu beside its row, moved up or to the other side so all of it stays in the window. */
function Submenu({ label, children }: { label: string; children: ReactNode }) {
  const el = useRef<HTMLDivElement>(null);
  const [shift, setShift] = useState({ up: 0, left: false });
  useLayoutEffect(() => {
    const r = el.current?.getBoundingClientRect();
    if (!r) return;
    setShift({
      up: Math.max(0, r.bottom - (window.innerHeight - 8)),
      left: r.right > window.innerWidth - 8,
    });
  }, []);
  return (
    <div
      ref={el}
      className={`pe-ctxmenu pe-ctx-sub${shift.left ? " left" : ""}`}
      role="menu"
      aria-label={label}
      style={shift.up ? { top: -5 - shift.up } : undefined}
    >
      {children}
    </div>
  );
}
