import { useCallback, useMemo, useRef, useState } from "react";
import { useLocation, useNavigate, useNavigationType } from "react-router";
import { parseScreen, screenPath } from "./routes";
import type { Screen } from "./nav";

/** A move that leaves the current screen, held while the user decides about unsaved changes. */
export type Move = { type: "go"; screen: Screen } | { type: "back" } | { type: "forward" };

export type NavAction =
  | Move
  | { type: "replace"; screen: Screen }
  | { type: "setDirty"; dirty: boolean }
  | { type: "confirmLeave" }
  | { type: "cancelLeave" };

export interface NavState {
  screen: Screen;
  /** The screen has unsaved changes. */
  dirty: boolean;
  canBack: boolean;
  canForward: boolean;
  /** How the app got here: replaces are the app's own (landing in a site), the rest are the user's. */
  how: "PUSH" | "POP" | "REPLACE";
  /** A move asked for while dirty; waiting for confirm or cancel. */
  pending?: Move;
}

const same = (a: Screen, b: Screen) => JSON.stringify(a) === JSON.stringify(b);

/**
 * Where the app is, from the router's address, plus the unsaved-changes guard: a move away from a
 * dirty screen is held until it is confirmed or cancelled. The router keeps the history.
 */
export function useNav(): [NavState, (a: NavAction) => void] {
  const location = useLocation();
  const type = useNavigationType();
  const navigate = useNavigate();
  const screen = useMemo(() => parseScreen(location.pathname, location.search), [location.key]); // eslint-disable-line react-hooks/exhaustive-deps

  // Where we are among the entries of this session's history, kept as the router moves.
  const track = useRef({ key: location.key, keys: [location.key], at: 0 });
  const t = track.current;
  if (t.key !== location.key) {
    t.key = location.key;
    if (type === "PUSH") {
      t.keys = [...t.keys.slice(0, t.at + 1), location.key];
      t.at = t.keys.length - 1;
    } else if (type === "REPLACE") t.keys[t.at] = location.key;
    else {
      const i = t.keys.indexOf(location.key);
      if (i >= 0) t.at = i;
    }
  }

  const [dirty, setDirtyState] = useState(false);
  const [pending, setPending] = useState<Move | undefined>();
  const live = useRef({ dirty, screen, navigate, t, pending });
  live.current = { dirty, screen, navigate, t, pending };

  const perform = useCallback((m: Move) => {
    const { navigate: nav, t: tr } = live.current;
    setDirtyState(false);
    setPending(undefined);
    if (m.type === "go") nav(screenPath(m.screen));
    else if (m.type === "back") {
      if (tr.at > 0) nav(-1);
    } else if (tr.at < tr.keys.length - 1) nav(1);
  }, []);

  const dispatch = useCallback(
    (a: NavAction) => {
      const { dirty: d, screen: s, navigate: nav, t: tr } = live.current;
      switch (a.type) {
        case "go":
        case "back":
        case "forward":
          if (a.type === "go" && same(s, a.screen)) return;
          if (a.type === "back" && tr.at === 0) return;
          if (a.type === "forward" && tr.at >= tr.keys.length - 1) return;
          if (d) setPending(a);
          else perform(a);
          return;
        case "replace":
          setDirtyState(false);
          setPending(undefined);
          nav(screenPath(a.screen), { replace: true });
          return;
        case "setDirty":
          setDirtyState(a.dirty);
          return;
        case "confirmLeave":
          if (live.current.pending) perform(live.current.pending);
          return;
        case "cancelLeave":
          setPending(undefined);
          return;
      }
    },
    [perform],
  );

  const canBack = t.at > 0;
  const canForward = t.at < t.keys.length - 1;
  // One object while nothing about the navigation changes, so the Shell's context value holds too.
  const nav = useMemo(
    () => ({ screen, dirty, canBack, canForward, how: type, pending }),
    [screen, dirty, canBack, canForward, type, pending],
  );
  return [nav, dispatch];
}
