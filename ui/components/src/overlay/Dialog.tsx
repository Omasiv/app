import { useEffect, useRef, type ReactNode } from "react";
import { View } from "@tamagui/core";
import { Dialog as TDialog } from "@tamagui/dialog";

export interface DialogProps {
  open: boolean;
  onOpenChange(open: boolean): void;
  title: string;
  description?: ReactNode;
  /** Buttons, right-aligned under the body. */
  actions?: ReactNode;
  /** A confirmation (e.g. delete): announced as an alert, and the backdrop doesn't close it. */
  alert?: boolean;
  children?: ReactNode;
}

/** A modal panel on a dim scrim. Escape closes it; focus is trapped inside and returns on close. */
export function Dialog({ open, onOpenChange, title, description, actions, alert, children }: DialogProps) {
  // Tamagui returns focus only to its own Trigger; this dialog is opened from anywhere, so put focus back ourselves.
  const opener = useRef<HTMLElement | null>(null);
  useEffect(() => {
    if (typeof document === "undefined") return;
    if (open) {
      opener.current = document.activeElement as HTMLElement | null;
      return;
    }
    const el = opener.current;
    opener.current = null;
    if (el?.isConnected) requestAnimationFrame(() => el.focus());
  }, [open]);
  return (
    <TDialog modal open={open} onOpenChange={onOpenChange}>
      <TDialog.Portal>
        <TDialog.Overlay
          key="scrim"
          testID="dialog-scrim"
          backgroundColor="rgba(30,30,28,0.28)"
          onPress={alert ? undefined : () => onOpenChange(false)}
        />
        <TDialog.Content
          key="content"
          {...({ role: alert ? "alertdialog" : "dialog" } as object)}
          onPointerDownOutside={(d) => (alert ? d.cancel() : undefined)}
          onCloseAutoFocus={(d) => d.cancel()}
          backgroundColor="$panel"
          borderRadius="panel"
          borderWidth={1}
          borderColor="$hair"
          boxShadow="var(--float)"
          padding="4"
          gap="2"
          width={420}
          maxWidth="90%"
        >
          <TDialog.Title fontFamily="body" fontSize="title" fontWeight="600" color="$text" margin={0}>
            {title}
          </TDialog.Title>
          {description != null && (
            <TDialog.Description fontFamily="body" fontSize={12} color="$muted" margin={0}>
              {description}
            </TDialog.Description>
          )}
          {children}
          {actions != null && (
            <View flexDirection="row" justifyContent="flex-end" gap="2" marginTop="2">
              {actions}
            </View>
          )}
        </TDialog.Content>
      </TDialog.Portal>
    </TDialog>
  );
}

