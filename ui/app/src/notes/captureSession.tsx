import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { errorText } from "@pressroom/bridge";
import type { CaptureDraft } from "./CapturePanel";

interface CaptureSession {
  draft: CaptureDraft | null;
  saving: boolean;
  error: string;
  change(draft: CaptureDraft): void;
  discard(): boolean;
  save(draft: CaptureDraft, operation: () => Promise<void>): Promise<void>;
  setError(error: string): void;
}

const CaptureSessionContext = createContext<CaptureSession | null>(null);

/** Keeps resumable palette captures alive while the Home and Site route frames remount. */
export function CaptureSessionProvider({ children }: { children: ReactNode }) {
  const [draft, setDraft] = useState<CaptureDraft | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setErrorState] = useState("");
  const savingRef = useRef(false);

  const change = useCallback((next: CaptureDraft) => {
    setDraft(next);
    setErrorState("");
  }, []);
  const discard = useCallback(() => {
    if (savingRef.current) return false;
    setDraft(null);
    setErrorState("");
    return true;
  }, []);
  const setError = useCallback((next: string) => setErrorState(next), []);
  const save = useCallback(async (submitted: CaptureDraft, operation: () => Promise<void>) => {
    if (savingRef.current) throw new Error("A capture save is already in progress.");
    savingRef.current = true;
    setSaving(true);
    setErrorState("");
    try {
      await operation();
      setDraft((current) =>
        current &&
        current.mode === submitted.mode &&
        current.title === submitted.title &&
        current.body === submitted.body
          ? null
          : current,
      );
      setErrorState("");
    } catch (cause) {
      setErrorState(errorText(cause));
      throw cause;
    } finally {
      savingRef.current = false;
      setSaving(false);
    }
  }, []);
  const value = useMemo(
    () => ({ draft, saving, error, change, discard, save, setError }),
    [draft, saving, error, change, discard, save, setError],
  );
  return <CaptureSessionContext.Provider value={value}>{children}</CaptureSessionContext.Provider>;
}

export function useCaptureSession(): CaptureSession {
  const value = useContext(CaptureSessionContext);
  if (!value) throw new Error("useCaptureSession outside CaptureSessionProvider");
  return value;
}
