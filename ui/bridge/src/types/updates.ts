/** The release channel the app follows for updates. */
export type UpdateChannel = "stable" | "beta";

/**
 * Where the app's updates are now (ADR 0073). "disabled" is a development build, or an updater
 * that could not start; then `error` says why.
 */
export type UpdatePhase =
  "disabled" | "idle" | "checking" | "up-to-date" | "downloading" | "ready" | "error";

/** Everything the About & updates view shows about updates. */
export interface UpdateStatus {
  currentVersion: string;
  channel: UpdateChannel;
  phase: UpdatePhase;
  /** The newer version found, while it downloads and once it is ready. */
  availableVersion?: string;
  /** True when this build checks a release signature before it installs. */
  signed: boolean;
  /** True when checks run on start and daily. Off, only a check the person asks for runs. */
  automatic: boolean;
  /** When the last check finished, as an RFC 3339 time in UTC. */
  lastChecked?: string;
  /** The last failure, kept until a check succeeds. */
  error?: string;
}

/** Desktop only: checks for updates and restarts into a ready one. */
export interface UpdatesBridge {
  status(): Promise<UpdateStatus>;
  /** Starts a check in the background and returns at once. */
  checkNow(): Promise<void>;
  /** Quits the app and starts the new version. Rejects unless an update is ready. */
  restart(): Promise<void>;
  setChannel(channel: UpdateChannel): Promise<void>;
  /** Turns checks on start and daily on or off. A check the person asks for always runs. */
  setAutomatic(on: boolean): Promise<void>;
  /** Calls back with the status after every change. Returns a function that stops listening. */
  onChange(callback: (status: UpdateStatus) => void): () => void;
}
