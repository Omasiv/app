import { useId, type ReactNode } from "react";
import { Button, Dialog, Notice } from "@omasiv/components";
import { OfflineNote } from "../sync/OfflineNote";
import { useOnline } from "../sync/useOnline";

const DEFAULT_FOOT_NOTE = "Stored in the keychain on this device.";

/** One numbered step of the add dialog: what to do, then its field or link. `done` turns the number green. */
export function AddStep({
  n,
  title,
  done = false,
  children,
}: {
  n: number;
  title: string;
  done?: boolean;
  children: ReactNode;
}) {
  const titleId = useId();
  return (
    <section className="svc-step" aria-labelledby={titleId}>
      <span className={done ? "svc-num svc-num-done" : "svc-num"} aria-hidden="true">
        {n}
      </span>
      <div className="svc-step-body">
        <b id={titleId} className="svc-step-title">
          {title}
        </b>
        {children}
      </div>
    </section>
  );
}

/** The fields that can be left empty, folded under "Optional details". `summary` names them in the closed line. */
export function AddMore({ summary, children }: { summary?: string; children: ReactNode }) {
  return (
    <details className="svc-more">
      <summary>
        Optional details {summary && <span className="svc-more-sum">{summary}</span>}
      </summary>
      <div className="svc-more-body">{children}</div>
    </details>
  );
}

export interface AddDialogProps {
  open: boolean;
  /** "Add a Bluesky account", "Add storage". */
  title: string;
  /** One line on what the service needs. */
  description: string;
  /** The primary action: "Add account", "Sign in", "Connect". */
  primaryLabel: string;
  primaryDisabled?: boolean;
  busy?: boolean;
  error?: string;
  /** The form's submit; Enter in a field calls it. */
  onSubmit(): void;
  /** Cancel, Esc, and the close after success. */
  onClose(): void;
  /** The service's fields, or its waiting state. */
  children: ReactNode;
  /** The footer's left note: where the details are kept. */
  footNote?: string;
  /** Content width in px; the design's 460 by default. Wider for dialogs with more to read side by side. */
  width?: number;
  /** What needs a connection, e.g. "Adding this account". Set for dialogs that reach the network: offline, the note shows and the primary action is off. */
  needs?: string;
}

/** The add dialog's one frame, shared by every service: title, one line, fields, Cancel and the primary action. */
export function AddDialog(p: AddDialogProps) {
  const online = useOnline();
  const offline = !!p.needs && !online;
  return (
    <Dialog
      open={p.open}
      onOpenChange={(open) => {
        if (!open) p.onClose();
      }}
      title={p.title}
      description={p.description}
      width={p.width ?? 460}
      actions={
        <>
          <span className="svc-foot-note">{p.footNote ?? DEFAULT_FOOT_NOTE}</span>
          <Button onPress={p.onClose}>Cancel</Button>
          <Button
            variant="primary"
            type="submit"
            form="add-service-form"
            disabled={p.primaryDisabled || p.busy || offline}
          >
            {p.primaryLabel}
          </Button>
        </>
      }
    >
      <form
        id="add-service-form"
        className="svc-add-form"
        onSubmit={(e) => {
          e.preventDefault();
          if (!p.primaryDisabled && !p.busy && !offline) p.onSubmit();
        }}
      >
        {p.needs && <OfflineNote online={online} needs={p.needs} />}
        {p.children}
        {p.error && <Notice kind="error">{p.error}</Notice>}
      </form>
    </Dialog>
  );
}
