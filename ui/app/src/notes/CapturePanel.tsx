import { formatKeys, usePlatform } from "@omasiv/commands";
import { Button, IconButton, Kbd, Notice, TitleInput, TrashIcon } from "@omasiv/components";
import { errorText, type Bridge } from "@omasiv/bridge";
import { MarkdownEditor } from "@omasiv/editor";
import { useCallback, useEffect, useState, type ReactNode } from "react";

export interface CaptureDraft {
  mode: "note" | "scratchpad";
  title: string;
  body: string;
}

/** Starts a device-only Library in this panel when capture is requested before setup. */
export function LibraryCaptureGate({ bridge, children }: { bridge: Bridge; children: ReactNode }) {
  const [state, setState] = useState<"loading" | "ready" | "unconfigured" | "failed">("loading");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const check = useCallback(async () => {
    setState("loading");
    setError("");
    try {
      const status = await bridge.getLibrary();
      setState(status.set ? "ready" : "unconfigured");
    } catch (cause) {
      setError(errorText(cause));
      setState("failed");
    }
  }, [bridge]);
  useEffect(() => void check(), [check]);
  const start = async () => {
    setBusy(true);
    setError("");
    try {
      await bridge.createLibrary();
      setState("ready");
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  };
  if (state === "ready") return children;
  if (state === "loading") return <p className="pr-status">Checking your Library…</p>;
  return (
    <section className="pr-capture-setup">
      <p>
        {state === "failed"
          ? "Could not check the Library setup. Retry the check before capturing."
          : "Your Library needs a local setup before it can save notes."}
      </p>
      {error && <Notice kind="error">{error}</Notice>}
      {state === "failed" ? (
        <Button disabled={busy} onPress={() => void check()}>
          Retry Library check
        </Button>
      ) : (
        <Button variant="primary" disabled={busy} onPress={() => void start()}>
          Start a library on this device
        </Button>
      )}
    </section>
  );
}

export function CapturePanel({
  initial,
  onChange,
  onSave,
  onDismiss,
  onDiscard,
  saving = false,
  errorMessage = "",
  onError,
  saveKeys,
  formatting = "persistent",
}: {
  initial: CaptureDraft;
  onChange(draft: CaptureDraft): void;
  onSave(draft: CaptureDraft): Promise<void>;
  onDismiss(): void;
  /** A separate discard control, for callers that keep one. The capture window has none: Dismiss does it. */
  onDiscard?(): void;
  saving?: boolean;
  errorMessage?: string;
  onError?(message: string): void;
  /** The key that saves, in command syntax ("$mod+Enter"); shown as a hint on the save button. */
  saveKeys?: string;
  /** "selection": the formatting bar appears only when text is selected. */
  formatting?: "persistent" | "selection";
}) {
  const platform = usePlatform();
  const [title, setTitle] = useState(initial.title);
  const [body, setBody] = useState(initial.body);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const pending = busy || saving;
  const mode = initial.mode;
  const changed = (next: Partial<Pick<CaptureDraft, "title" | "body">>) => {
    const draft = { mode, title: next.title ?? title, body: next.body ?? body };
    if (next.title !== undefined) setTitle(next.title);
    if (next.body !== undefined) setBody(next.body);
    setError("");
    onError?.("");
    onChange(draft);
  };
  const save = async () => {
    setBusy(true);
    setError("");
    onError?.("");
    try {
      await onSave({ mode, title, body });
    } catch (e) {
      const message = e instanceof Error ? e.message : String(e);
      setError(message);
      onError?.(message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="pr-capture-panel" aria-label="Capture editor">
      {(error || errorMessage) && <Notice kind="error">{error || errorMessage}</Notice>}
      {mode === "note" ? (
        <TitleInput
          label="Note title"
          placeholder="Untitled note"
          value={title}
          disabled={pending}
          onChange={(v) => changed({ title: v })}
        />
      ) : (
        <p className="pr-scratchpad-purpose">Add a quick thought to the end of your Scratchpad.</p>
      )}
      <div className="pr-capture-body">
        <MarkdownEditor
          value={body}
          readOnly={pending}
          toolbarPosition="top"
          persistentToolbar={formatting !== "selection"}
          onSubmit={saveKeys && !pending ? () => void save() : undefined}
          onChange={(value) => changed({ body: value })}
          focusEnd={1}
        />
      </div>
      <div className="pr-capture-actions">
        {onDiscard && (
          <IconButton label="Discard draft" danger disabled={pending} onPress={onDiscard}>
            <TrashIcon />
          </IconButton>
        )}
        <span className="pr-capture-spacer" />
        <Button variant="ghost" size="small" disabled={pending} onPress={onDismiss}>
          Dismiss <Kbd>esc</Kbd>
        </Button>
        <Button
          variant="primary"
          size="small"
          disabled={pending || !body.trim()}
          onPress={() => void save()}
        >
          {pending ? "Saving…" : mode === "note" ? "Save note" : "Add"}
          {saveKeys && !pending && (
            <>
              {" "}
              <Kbd aria-hidden>{formatKeys(saveKeys, platform)}</Kbd>
            </>
          )}
        </Button>
      </div>
    </section>
  );
}
