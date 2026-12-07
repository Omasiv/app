import { useState, type ReactNode } from "react";
import type { EditorView } from "@codemirror/view";
import { IconButton, PlusIcon, Popover } from "@omasiv/components";
import type { EditAction } from "./actions";

/** Icon paths (24×24) for what the Add menu offers beyond the formatting actions. */
export const ADD_ICONS = {
  media: "M3.5 4.5h17v15h-17zM3.5 16l5-5 4 4 2.5-2.5 5.5 5.5M15 9.5h.01",
  upload: "M12 15V4M7.5 8.5L12 4l4.5 4.5M4 15v5h16v-5",
  attach: "M8 12.5l6.2-6.2a3 3 0 0 1 4.2 4.2L9.2 19a4.5 4.5 0 0 1-6.4-6.4L10 5",
  reference: "M6.5 4h11v16l-5.5-4-5.5 4z",
  table: "M3.5 4.5h17v15h-17zM3.5 9.5h17M3.5 14.5h17M9.5 4.5v15M15 4.5v15",
  divider: "M3 12h18",
} as const;

/** One item of the Add menu. Items the host cannot take are left out by the caller. */
export interface AddItem {
  id: string;
  label: string;
  icon: string;
  run(view: EditorView): void;
}

export interface FormatGroup {
  title: string;
  items: EditAction[];
}

export interface EditorPillProps {
  getView(): EditorView | null;
  /** Formats the selection already has (ids as in the action lists). */
  active: Set<string>;
  groups: FormatGroup[];
  add: AddItem[];
  /** The focus action: absent when the host has no focus mode. */
  focus?: { active: boolean; onToggle(): void };
}

type Menu = "format" | "add";

/** The editor's top-right pill: a Format list, a focus toggle and an Add menu. */
export function EditorPill({ getView, active, groups, add, focus }: EditorPillProps) {
  const [menu, setMenu] = useState<Menu | null>(null);
  const choose = (run: (view: EditorView) => void) => {
    const view = getView();
    setMenu(null);
    if (view) run(view);
    view?.focus();
  };
  const toggle = (m: Menu) => setMenu(menu === m ? null : m);

  return (
    <div className="pe-pill" role="toolbar" aria-label="Editor tools">
      {add.length > 0 && (
        <Popover
          label="Add"
          placement="bottom"
          open={menu === "add"}
          onOpenChange={(open) => setMenu(open ? "add" : null)}
          trigger={
            <IconButton
              label="Add"
              size="small"
              pressed={menu === "add"}
              onPress={() => toggle("add")}
            >
              <PlusIcon size={16} />
            </IconButton>
          }
        >
          <Menu>
            {add.map((a) => (
              <Row key={a.id} icon={a.icon} label={a.label} onPick={() => choose(a.run)} />
            ))}
          </Menu>
        </Popover>
      )}
      <Popover
        label="Format"
        placement="bottom"
        open={menu === "format"}
        onOpenChange={(open) => setMenu(open ? "format" : null)}
        trigger={
          <IconButton
            label="Format"
            size="small"
            pressed={menu === "format"}
            onPress={() => toggle("format")}
          >
            <span className="pe-aa" aria-hidden="true">
              Aa
            </span>
          </IconButton>
        }
      >
        <Menu>
          {groups.map((g) => (
            <section key={g.title} className="pe-menu-group">
              <p className="pe-menu-title">{g.title}</p>
              {g.items.map((a) => (
                <Row
                  key={a.id}
                  icon={a.icon}
                  label={a.label}
                  keys={a.keys}
                  on={active.has(a.id)}
                  onPick={() => choose(a.run)}
                />
              ))}
            </section>
          ))}
        </Menu>
      </Popover>
      {focus && (
        <IconButton label="Focus mode" size="small" pressed={focus.active} onPress={focus.onToggle}>
          <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
            <path
              d="M3 4.5h10M3 11.5h10"
              fill="none"
              stroke="currentColor"
              strokeLinecap="round"
              opacity="0.4"
            />
            <path
              d="M3 8h10"
              fill="none"
              stroke="currentColor"
              strokeLinecap="round"
              strokeWidth="2"
            />
          </svg>
        </IconButton>
      )}
    </div>
  );
}

function Menu({ children }: { children: ReactNode }) {
  return <div className="pe-menu">{children}</div>;
}

function Row({
  icon,
  label,
  keys,
  on,
  onPick,
}: {
  icon?: string;
  label: string;
  keys?: string;
  on?: boolean;
  onPick(): void;
}) {
  return (
    <button
      type="button"
      role="menuitem"
      className={on ? "pe-menu-item on" : "pe-menu-item"}
      aria-pressed={on === undefined ? undefined : on}
      onClick={onPick}
    >
      {icon && (
        <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
          <path d={icon} />
        </svg>
      )}
      <span>{label}</span>
      {keys && <kbd>{keys}</kbd>}
    </button>
  );
}
