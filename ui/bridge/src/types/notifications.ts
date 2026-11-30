/** The things omasiv can notify about (ADR 0074). */
export type NotificationKind = "update" | "crosspost" | "sync";

/** Which kinds may notify, kept per device. */
export interface NotificationPrefs {
  update: boolean;
  crosspost: boolean;
  sync: boolean;
}

/** The Notifications part of Settings: the choices, and whether the OS allows notifications. */
export interface NotificationStatus extends NotificationPrefs {
  /** False until the person allows notifications in the system prompt or System Settings. */
  allowed: boolean;
}

/** Desktop only: notifications when the window is not in front. */
export interface NotificationsBridge {
  status(): Promise<NotificationStatus>;
  setPref(kind: NotificationKind, on: boolean): Promise<void>;
  /** Asks the OS for permission, which may show a prompt. Resolves with the answer. */
  allow(): Promise<boolean>;
  /** The screen a clicked notification named, taken once. "" when there is none. */
  takeOpened(): Promise<string>;
  /** Calls back with the screen a click names. Returns a function that stops listening. */
  onOpened(callback: (target: string) => void): () => void;
}
