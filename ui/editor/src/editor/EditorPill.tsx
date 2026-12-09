import { useState, type ReactNode } from "react";
import type { EditorView } from "@codemirror/view";
import {
  Field,
  FocusIcon,
  IconButton,
  PlusIcon,
  SearchableSelect,
  Select,
  SettingsIcon,
  Switch,
  type IconProps,
} from "@omasiv/components";
import type { ComponentType } from "react";
import type { EditAction } from "./actions";
import { Menu, PillMenu } from "./PillMenu";
import {
  fontOptions,
  LINE_NUMBER_OPTIONS,
  SIZE_OPTIONS,
  type EditorPrefs,
  type FontFamily,
  type LineNumbers,
} from "./editorPrefs";

/** One item of the Add menu. Items the host cannot take are left out by the caller. */
export interface AddItem {
  id: string;
  label: string;
  icon: ComponentType<IconProps>;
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
  /** The editor's own settings, behind the cog; absent when the host does not set them. */
  settings?: {
    prefs: EditorPrefs;
    onChange(next: EditorPrefs): void;
    /** The fonts installed on this computer; the picker offers them after the built-in faces. */
    fonts?: readonly string[];
  };
}

type Menu = "format" | "add" | "settings";

/** The editor's top-right pill: a Format list, a focus toggle and an Add menu. */
export function EditorPill({ getView, active, groups, add, focus, settings }: EditorPillProps) {
  const [menu, setMenu] = useState<Menu | null>(null);
  const choose = (run: (view: EditorView) => void) => {
    const view = getView();
    setMenu(null);
    if (view) run(view);
    view?.focus();
  };
  const pillMenu = (m: Menu, label: string, trigger: ReactNode, body: ReactNode) => (
    <PillMenu
      label={label}
      open={menu === m}
      onOpenChange={(open) => setMenu(open ? m : null)}
      trigger={trigger}
    >
      {body}
    </PillMenu>
  );

  return (
    <div className="pe-pill" role="toolbar" aria-label="Editor tools">
      {add.length > 0 &&
        pillMenu(
          "add",
          "Add",
          <PlusIcon size={16} />,
          add.map((a) => (
            <Row key={a.id} icon={a.icon} label={a.label} onPick={() => choose(a.run)} />
          )),
        )}
      {pillMenu(
        "format",
        "Format",
        <span className="pe-aa" aria-hidden="true">
          Aa
        </span>,
        groups.map((g) => (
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
        )),
      )}
      {focus && (
        <IconButton label="Focus mode" size="small" pressed={focus.active} onPress={focus.onToggle}>
          <FocusIcon />
        </IconButton>
      )}
      {settings && (
        <PillMenu
          label="Editor settings"
          open={menu === "settings"}
          onOpenChange={(open) => setMenu(open ? "settings" : null)}
          trigger={<SettingsIcon size={16} />}
        >
          <div className="pe-settings">
            <div className="pe-menu-group">
              <p className="pe-settings-title">Font</p>
              <div className="pe-font-pills">
                <div className="pe-font-size">
                  <Select
                    label="Font size"
                    hideLabel
                    size="compact"
                    value={String(settings.prefs.size)}
                    onChange={(v) => settings.onChange({ ...settings.prefs, size: Number(v) })}
                    options={SIZE_OPTIONS}
                  />
                </div>
                <div className="pe-font-family">
                  <SearchableSelect
                    label="Font family"
                    fill
                    value={settings.prefs.family}
                    onChange={(v) =>
                      settings.onChange({ ...settings.prefs, family: v as FontFamily })
                    }
                    options={fontOptions(settings.fonts ?? [])}
                  />
                </div>
              </div>
            </div>
            <div className="pe-menu-group">
              <p className="pe-settings-title">Editing</p>
              <Field label="Spell check" divider={false} flushLabel strongLabel controlsEnd dense>
                <Switch
                  label="Spell check"
                  hideLabel
                  checked={settings.prefs.spellcheck}
                  onChange={(spellcheck) => settings.onChange({ ...settings.prefs, spellcheck })}
                />
              </Field>
              <Field label="Line numbers" divider={false} flushLabel strongLabel controlsEnd dense>
                <Select
                  label="Line numbers"
                  hideLabel
                  size="compact"
                  value={settings.prefs.lineNumbers}
                  onChange={(v) =>
                    settings.onChange({ ...settings.prefs, lineNumbers: v as LineNumbers })
                  }
                  options={LINE_NUMBER_OPTIONS}
                />
              </Field>
              <Field label="Wrap lines" divider={false} flushLabel strongLabel controlsEnd dense>
                <Switch
                  label="Wrap lines"
                  hideLabel
                  checked={settings.prefs.wrap}
                  onChange={(wrap) => settings.onChange({ ...settings.prefs, wrap })}
                />
              </Field>
            </div>
            <div className="pe-menu-group">
              <p className="pe-settings-title">Focus mode</p>
              <Field
                label="Dim other paragraphs"
                divider={false}
                flushLabel
                strongLabel
                controlsEnd
                dense
              >
                <Switch
                  label="Dim other paragraphs"
                  hideLabel
                  checked={settings.prefs.dimOthers}
                  onChange={(dimOthers) => settings.onChange({ ...settings.prefs, dimOthers })}
                />
              </Field>
            </div>
            <div className="pe-menu-group">
              <p className="pe-settings-title">Status line</p>
              <Field label="Word count" divider={false} flushLabel strongLabel controlsEnd dense>
                <Switch
                  label="Word count"
                  hideLabel
                  checked={settings.prefs.showWords}
                  onChange={(showWords) => settings.onChange({ ...settings.prefs, showWords })}
                />
              </Field>
              <Field label="Reading time" divider={false} flushLabel strongLabel controlsEnd dense>
                <Switch
                  label="Reading time"
                  hideLabel
                  checked={settings.prefs.showReadingTime}
                  onChange={(showReadingTime) =>
                    settings.onChange({ ...settings.prefs, showReadingTime })
                  }
                />
              </Field>
            </div>
          </div>
        </PillMenu>
      )}
    </div>
  );
}

function Row({
  icon: Icon,
  label,
  keys,
  on,
  onPick,
}: {
  icon?: ComponentType<IconProps>;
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
      {Icon && <Icon className="pe-icon" />}
      <span>{label}</span>
      {keys && <kbd>{keys}</kbd>}
    </button>
  );
}
