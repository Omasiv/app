import type { EntryRef } from "@pressroom/bridge";

export type Screen =
  | { kind: "loading" }
  /** Every site with its counts, and activity across them. */
  | { kind: "home" }
  | { kind: "onboarding"; step: "sign-in" | "add-site"; /** Started from Settings: go back there after signing in. */ fromSettings?: string }
  | { kind: "collection"; siteId: string; collection: string; term?: { field: string; value: string } }
  | { kind: "entry"; siteId: string; ref: EntryRef }
  | { kind: "new-entry"; siteId: string; collection: string }
  | { kind: "overview"; siteId: string }
  | { kind: "media"; siteId: string }
  | { kind: "taxonomies"; siteId: string }
  | { kind: "drafts"; siteId: string }
  | { kind: "health"; siteId: string }
  | { kind: "file"; siteId: string; name: string }
  /** The account-wide library; siteId is the site the sidebar stays on. */
  | { kind: "library"; siteId: string; item?: string }
  | { kind: "settings"; siteId: string; tab: "git" | "storage" | "site" | "collections" | "feed" | "seo" | "atproto" | "sync" };

/** A move that leaves the current screen, held while the user decides about unsaved changes. */
export type Move = { type: "go"; screen: Screen } | { type: "back" } | { type: "forward" };

export interface NavState {
  screen: Screen;
  /** The screen has unsaved changes. */
  dirty: boolean;
  /** Screens to go back to, oldest first. */
  back: Screen[];
  /** Screens to go forward to, nearest last. */
  forward: Screen[];
  /** A move asked for while dirty; waiting for confirm or cancel. */
  pending?: Move;
}

export type NavAction =
  | Move
  | { type: "replace"; screen: Screen }
  | { type: "setDirty"; dirty: boolean }
  | { type: "confirmLeave" }
  | { type: "cancelLeave" };

const HISTORY = 50;

export const initialNav: NavState = { screen: { kind: "loading" }, dirty: false, back: [], forward: [] };

const sameScreen = (a: Screen, b: Screen) => JSON.stringify(a) === JSON.stringify(b);
const clean = (s: NavState): NavState => {
  const { pending: _, ...rest } = s;
  return { ...rest, dirty: false };
};

/** Applies a move, ignoring unsaved changes. */
function move(state: NavState, m: Move): NavState {
  const s = clean(state);
  switch (m.type) {
    case "go":
      return { ...s, screen: m.screen, back: [...s.back, s.screen].slice(-HISTORY), forward: [] };
    case "back": {
      const to = s.back[s.back.length - 1];
      return to ? { ...s, screen: to, back: s.back.slice(0, -1), forward: [...s.forward, s.screen] } : state;
    }
    case "forward": {
      const to = s.forward[s.forward.length - 1];
      return to ? { ...s, screen: to, forward: s.forward.slice(0, -1), back: [...s.back, s.screen].slice(-HISTORY) } : state;
    }
  }
}

export function navReducer(state: NavState, action: NavAction): NavState {
  switch (action.type) {
    case "go":
    case "back":
    case "forward": {
      if (action.type === "go" && sameScreen(state.screen, action.screen)) return state;
      if (action.type === "back" && state.back.length === 0) return state;
      if (action.type === "forward" && state.forward.length === 0) return state;
      if (state.dirty) return { ...state, pending: action };
      return move(state, action);
    }
    case "replace":
      return { ...clean(state), screen: action.screen };
    case "setDirty":
      return state.dirty === action.dirty ? state : { ...state, dirty: action.dirty };
    case "confirmLeave":
      return state.pending ? move(state, state.pending) : state;
    case "cancelLeave": {
      const { pending: _, ...rest } = state;
      return rest;
    }
  }
}
