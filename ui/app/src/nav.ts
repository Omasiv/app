import type { EntryRef } from "@pressroom/bridge";

export type Screen =
  | { kind: "loading" }
  | { kind: "onboarding"; step: "sign-in" | "add-site" }
  | { kind: "collection"; siteId: string; collection: string }
  | { kind: "entry"; siteId: string; ref: EntryRef }
  | { kind: "new-entry"; siteId: string; collection: string }
  | { kind: "drafts"; siteId: string };

export interface NavState {
  screen: Screen;
  /** The screen has unsaved changes. */
  dirty: boolean;
  /** Where the user asked to go while dirty; waiting for confirm or cancel. */
  pending?: Screen;
}

export type NavAction =
  | { type: "go"; screen: Screen }
  | { type: "replace"; screen: Screen }
  | { type: "setDirty"; dirty: boolean }
  | { type: "confirmLeave" }
  | { type: "cancelLeave" };

export const initialNav: NavState = { screen: { kind: "loading" }, dirty: false };

const sameScreen = (a: Screen, b: Screen) => JSON.stringify(a) === JSON.stringify(b);

export function navReducer(state: NavState, action: NavAction): NavState {
  switch (action.type) {
    case "go":
      if (sameScreen(state.screen, action.screen)) return state;
      if (state.dirty) return { ...state, pending: action.screen };
      return { screen: action.screen, dirty: false };
    case "replace":
      return { screen: action.screen, dirty: false };
    case "setDirty":
      return state.dirty === action.dirty ? state : { ...state, dirty: action.dirty };
    case "confirmLeave":
      return state.pending ? { screen: state.pending, dirty: false } : state;
    case "cancelLeave": {
      const { pending: _, ...rest } = state;
      return rest;
    }
  }
}
