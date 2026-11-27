import { useEffect, useId, useMemo, useRef, useState, type ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Button, Dialog, Kbd } from "@pressroom/components";
import type { PaletteItem, PalettePanel } from "../search";
import type { ResultGroup } from "../react/useResults";
import { Row } from "./Row";

const Head = styled(View, {
  flexDirection: "row",
  alignItems: "center",
  gap: "3",
  paddingVertical: 14,
  paddingHorizontal: 18,
  backgroundColor: "$glass",
});
const Input = styled(View, {
  flex: 1,
  minWidth: 0,
  borderWidth: 0,
  backgroundColor: "transparent",
  color: "$text",
  fontFamily: "body",
  fontSize: 20,
  outlineWidth: 0,
});
const Scope = styled(Text, {
  fontFamily: "body",
  fontSize: "label",
  color: "$text",
  backgroundColor: "$panel",
  borderRadius: 12,
  paddingHorizontal: 10,
  paddingVertical: 3,
  borderWidth: 1,
  borderColor: "$hair",
  whiteSpace: "nowrap",
});
const Results = styled(View, {
  borderTopWidth: 1,
  borderColor: "$line",
  backgroundColor: "$panel",
  overflow: "scroll",
});

const MIN_RESULTS = 224;
const MAX_RESULTS = 420;
const STEP = 56;
const SHRINK_AFTER = 600;

/**
 * A height for the results that moves rarely: it grows at once to the next step (so nothing is
 * cut), shrinks only after the content has stayed smaller for a while, and never leaves
 * [MIN_RESULTS, MAX_RESULTS]. The palette's top stays put; only its bottom edge moves.
 */
function useSteadyHeight() {
  // The element arrives when the dialog mounts its content, so it is state, not a plain ref.
  const [el, setEl] = useState<HTMLDivElement | null>(null);
  const [height, setHeight] = useState(MIN_RESULTS);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    if (!el) {
      setHeight(MIN_RESULTS); // closed: the next opening starts from the resting height
      return;
    }
    if (typeof ResizeObserver === "undefined") return;
    const settle = () => {
      const want = Math.min(
        MAX_RESULTS,
        Math.max(MIN_RESULTS, Math.ceil(el.offsetHeight / STEP) * STEP),
      );
      clearTimeout(timer.current);
      setHeight((held) => {
        if (want > held) return want;
        if (want < held) timer.current = setTimeout(() => setHeight(want), SHRINK_AFTER);
        return held;
      });
    };
    const watch = new ResizeObserver(settle);
    watch.observe(el);
    settle();
    return () => {
      watch.disconnect();
      clearTimeout(timer.current);
    };
  }, [el]);
  return { setEl, height };
}
const GroupTitle = styled(Text, {
  fontFamily: "body",
  fontSize: "meta",
  fontWeight: "600",
  color: "$faint",
  paddingHorizontal: 10,
  paddingTop: 8,
  paddingBottom: 4,
});
const Foot = styled(View, {
  flexDirection: "row",
  flexWrap: "wrap",
  gap: "3",
  paddingVertical: 9,
  paddingHorizontal: 16,
  borderTopWidth: 1,
  borderColor: "$line",
  backgroundColor: "$panel",
});
const Hint = styled(Text, { fontFamily: "body", fontSize: "label", color: "$muted" });

export interface PaletteProps {
  open: boolean;
  query: string;
  onQuery(q: string): void;
  groups: ResultGroup[];
  scope?: ReactNode;
  onClose(): void;
  onClosed(): void;
  onRun(item: PaletteItem): void;
  panel?: PalettePanel | null;
  onPanelBack(): void;
  restoreFocusOnClose?: boolean;
}

/** The palette panel: search input, grouped results, hints. */
export function Palette({
  open,
  query,
  onQuery,
  groups,
  scope,
  onClose,
  onClosed,
  onRun,
  panel,
  onPanelBack,
  restoreFocusOnClose,
}: PaletteProps) {
  const base = useId();
  const flat = useMemo(() => groups.flatMap((g) => g.rows), [groups]);
  const [sel, setSel] = useState(0);
  // Results changed: keep the selection on a row that exists.
  useEffect(
    () => setSel((s) => (flat.length === 0 ? 0 : Math.min(s, flat.length - 1))),
    [flat.length],
  );
  useEffect(() => {
    if (open) setSel(0);
  }, [open]);
  const steady = useSteadyHeight();
  const optId = (i: number) => `${base}-opt-${i}`;

  const onKey = (e: { key: string; preventDefault(): void }) => {
    if (flat.length === 0) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setSel((s) => (s + 1) % flat.length);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setSel((s) => (s - 1 + flat.length) % flat.length);
    } else if (e.key === "Enter") {
      e.preventDefault();
      const r = flat[sel];
      if (r) onRun(r.item);
    }
  };

  let index = -1;
  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title="Command palette"
      titleHidden
      width={660}
      padding="none"
      onClosed={onClosed}
      restoreFocusOnClose={restoreFocusOnClose}
      placement="top"
    >
      {panel ? (
        <>
          <Head>
            <Button size="small" onPress={onPanelBack} aria-label="Back to results">
              Back
            </Button>
            <Text fontSize="label" color="$text">
              {panel.title}
            </Text>
          </Head>
          <View data-testid="palette-panel" padding={12} backgroundColor="$panel">
            {panel.content}
          </View>
        </>
      ) : (
        <>
          <Head>
            <Input
              render={
                <input
                  role="combobox"
                  aria-label="Search or run a command"
                  aria-expanded={flat.length > 0}
                  aria-controls={`${base}-list`}
                  aria-activedescendant={flat.length ? optId(sel) : undefined}
                  aria-autocomplete="list"
                  autoComplete="off"
                  spellCheck={false}
                  value={query}
                  placeholder="Search or run a command"
                  onChange={(e) => {
                    onQuery(e.target.value);
                    setSel(0);
                  }}
                  onKeyDown={onKey}
                />
              }
            />
            {scope != null && <Scope>{scope}</Scope>}
          </Head>
          <Results
            height={steady.height}
            render={<div id={`${base}-list`} role="listbox" aria-label="Results" />}
          >
            <div ref={steady.setEl} style={{ padding: 6 }}>
              {groups.map((g) => (
                <View key={g.source.id} role="group" aria-label={g.source.title}>
                  <GroupTitle aria-hidden>{g.source.title}</GroupTitle>
                  {g.notice && <Text role="status">{g.notice}</Text>}
                  {g.rows.map((r) => {
                    index++;
                    const i = index;
                    return (
                      <Row
                        key={r.item.id}
                        id={optId(i)}
                        ranked={r}
                        selected={i === sel}
                        onHover={() => setSel(i)}
                        onRun={() => onRun(r.item)}
                      />
                    );
                  })}
                </View>
              ))}
            </div>
          </Results>
          <Foot>
            <Hint>
              <Kbd>↑↓</Kbd> move
            </Hint>
            <Hint>
              <Kbd>↵</Kbd> open
            </Hint>
            <Hint>
              <Kbd>&gt;</Kbd> actions
            </Hint>
            <Hint>
              <Kbd>@</Kbd> sites
            </Hint>
            <Hint>
              <Kbd>#</Kbd> tags
            </Hint>
          </Foot>
        </>
      )}
    </Dialog>
  );
}
