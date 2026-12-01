import type { ReactNode } from "react";
import { Button, Dialog, Notice } from "@omasiv/components";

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
}

/** The add dialog's one frame, shared by every service: title, one line, fields, Cancel and the primary action. */
export function AddDialog(p: AddDialogProps) {
  return (
    <Dialog
      open={p.open}
      onOpenChange={(open) => {
        if (!open) p.onClose();
      }}
      title={p.title}
      description={p.description}
      actions={
        <>
          <Button onPress={p.onClose}>Cancel</Button>
          <Button
            variant="primary"
            type="submit"
            form="add-service-form"
            disabled={p.primaryDisabled || p.busy}
          >
            {p.primaryLabel}
          </Button>
        </>
      }
    >
      <form
        id="add-service-form"
        onSubmit={(e) => {
          e.preventDefault();
          if (!p.primaryDisabled && !p.busy) p.onSubmit();
        }}
      >
        {p.children}
        {p.error && <Notice kind="error">{p.error}</Notice>}
      </form>
    </Dialog>
  );
}
