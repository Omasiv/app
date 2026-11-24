import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Busy } from "../loading";

/** What a screen tells the app about its unsaved work. */
export interface DirtySource {
  dirty: boolean;
  /** Names the work in the dialog ("Hello, a post"). */
  label?: string;
  /** Saves it; resolves false when it could not be saved. Absent = it can only be discarded. */
  save?(): Promise<boolean>;
}

interface DirtyApi {
  /** Whether any screen has unsaved work. */
  anyDirty: boolean;
  /**
   * Runs `proceed` now when nothing is unsaved. Otherwise asks: Save draft
   * (then proceed, if every save worked), Discard (proceed), or Cancel (not).
   * `what` says what is about to happen ("Leave this screen").
   */
  confirmIfDirty(proceed: () => void | Promise<void>, what?: string, onCancel?: () => void): void;
}

const none: DirtyApi = { anyDirty: false, confirmIfDirty: (proceed) => void proceed() };
const Ctx = createContext<DirtyApi>(none);
const Register = createContext<((id: string, source: DirtySource | null) => void) | null>(null);

/** Whether anything is unsaved, and a way to ask before something that would lose it. */
export const useDirty = (): DirtyApi => useContext(Ctx);

/**
 * Registers a screen's unsaved work under `id` while it is mounted. Safe
 * without a provider (tests, galleries): then nothing is guarded.
 */
export function useDirtyGuard(id: string, source: DirtySource): void {
  const register = useContext(Register);
  const latest = useRef(source);
  latest.current = source;
  // The registry reads through a stable object, so a new save function each render costs nothing.
  const stable = useMemo<DirtySource>(
    () => ({
      get dirty() {
        return latest.current.dirty;
      },
      get label() {
        return latest.current.label;
      },
      get save() {
        const f = latest.current.save;
        return f ? () => f() : undefined;
      },
    }),
    [],
  );
  useEffect(() => {
    register?.(id, source.dirty ? stable : null);
    return () => register?.(id, null);
  }, [register, id, source.dirty, stable]);
}

interface Asked {
  proceed(): void | Promise<void>;
  what: string;
  onCancel?(): void;
}

/**
 * Desktop only: keeps the window told whether anything is unsaved, and answers
 * its request to close (the red button, ⌘W, ⌘Q) with the same dialog.
 */
export function WindowCloseGuard({
  bridge,
  beforeClose,
}: {
  bridge: {
    setUnsavedChanges?(d: boolean): void;
    onCloseRequested?(cb: () => void): () => void;
    confirmClose?(): void;
  };
  /** Asked once nothing is dirty, before the window closes: call close to go on. */
  beforeClose?(close: () => void): void;
}) {
  const { anyDirty, confirmIfDirty } = useDirty();
  useEffect(() => {
    bridge.setUnsavedChanges?.(anyDirty);
  }, [bridge, anyDirty]);
  useEffect(
    () =>
      bridge.onCloseRequested?.(() =>
        confirmIfDirty(() => {
          const close = () => bridge.confirmClose?.();
          if (beforeClose) beforeClose(close);
          else close();
        }, "Close pressroom"),
      ),
    [bridge, confirmIfDirty, beforeClose],
  );
  return null;
}

/** Holds the registry and shows the one dialog every guarded move uses. */
export function DirtyProvider({
  children,
  onChange,
}: {
  children: ReactNode;
  onChange?(anyDirty: boolean): void;
}) {
  const sources = useRef(new Map<string, DirtySource>());
  const [count, setCount] = useState(0);
  const [asked, setAsked] = useState<Asked | null>(null);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  const register = useCallback((id: string, source: DirtySource | null) => {
    if (source) sources.current.set(id, source);
    else sources.current.delete(id);
    setCount(sources.current.size);
  }, []);
  useEffect(() => {
    onChange?.(count > 0);
  }, [count, onChange]);

  const confirmIfDirty = useCallback(
    (proceed: () => void | Promise<void>, what = "Leave", onCancel?: () => void) => {
      if (sources.current.size === 0) void proceed();
      else {
        setFailed(false);
        setAsked({ proceed, what, onCancel });
      }
    },
    [],
  );
  const api = useMemo<DirtyApi>(
    () => ({ anyDirty: count > 0, confirmIfDirty }),
    [count, confirmIfDirty],
  );

  const labels = [...sources.current.values()].map((s) => s.label).filter(Boolean) as string[];
  const canSave = [...sources.current.values()].every((s) => !!s.save);
  const close = () => {
    setAsked(null);
    setBusy(false);
  };
  const saveThenGo = async () => {
    if (!asked) return;
    setBusy(true);
    setFailed(false);
    let ok = true;
    for (const s of [...sources.current.values()]) {
      if (s.save && !(await s.save().catch(() => false))) ok = false;
    }
    if (!ok) {
      setBusy(false);
      setFailed(true);
      return;
    }
    const go = asked.proceed;
    close();
    await go();
  };
  const discardAndGo = () => {
    if (!asked) return;
    const go = asked.proceed;
    close();
    void go();
  };

  return (
    <Register.Provider value={register}>
      <Ctx.Provider value={api}>
        {children}
        {asked && (
          <div className="md-scrim">
            <div
              role="alertdialog"
              aria-labelledby="pr-leave-title"
              aria-describedby="pr-leave-why"
              className="pr-dialog md-dialog"
            >
              <h3 id="pr-leave-title">You have unsaved changes</h3>
              <p id="pr-leave-why" className="md-hint">
                {asked.what}
                {labels.length > 0
                  ? `: ${labels.join(", ")} ha${labels.length === 1 ? "s" : "ve"} changes that are not saved.`
                  : ": some changes are not saved."}
              </p>
              {failed && (
                <p role="alert" className="pr-error">
                  It could not be saved, so nothing was changed. Fix that, or discard the changes.
                </p>
              )}
              <div className="md-dfoot">
                <button
                  type="button"
                  onClick={() => {
                    const cancelled = asked.onCancel;
                    close();
                    cancelled?.();
                  }}
                  disabled={busy}
                >
                  Cancel
                </button>
                <button type="button" className="pr-danger" onClick={discardAndGo} disabled={busy}>
                  Discard
                </button>
                {canSave && (
                  <button
                    type="button"
                    className="pr-primary"
                    autoFocus
                    onClick={() => void saveThenGo()}
                    disabled={busy}
                  >
                    <Busy busy={!!busy} busyLabel="Saving…" label="Save draft" />
                  </button>
                )}
              </div>
            </div>
          </div>
        )}
      </Ctx.Provider>
    </Register.Provider>
  );
}
