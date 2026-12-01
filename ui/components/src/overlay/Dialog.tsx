import { useEffect, useRef, type ReactNode } from "react";
import { View } from "@tamagui/core";
import { Dialog as TDialog } from "@tamagui/dialog";
import { currentFocus, restoreFocus } from "./web/focus";

export interface DialogProps {
  open: boolean;
  onOpenChange(open: boolean): void;
  title: ReactNode;
  description?: ReactNode;
  /** Buttons, right-aligned under the body. */
  actions?: ReactNode;
  /** A confirmation (e.g. delete): announced as an alert, and the backdrop doesn't close it. */
  alert?: boolean;
  /** Which action an alert starts on: "first" (Cancel, by convention) or "last" (the one Enter confirms). */
  focusAction?: "first" | "last";
  children?: ReactNode;
  /** Names the dialog for screen readers without showing the title (e.g. the command palette). */
  titleHidden?: boolean;
  /** Content width in px; 420 by default. */
  width?: number;
  /** Called after it has closed and given focus back, e.g. to open something else. */
  onClosed?(): void;
  /** Disable focus restoration when closing to a destination that manages its own focus. */
  restoreFocusOnClose?: boolean;
  /** Panel padding; "none" for content that draws its own (the palette). */
  padding?: "default" | "none";
  /** "full" fills the window but a small margin (the image editor); it draws no padding, so its content lays itself out. */
  size?: "default" | "full";
  /** "top" pins the top edge a fixed distance from the window top, so content that changes height (the command palette) grows downward instead of moving. */
  placement?: "center" | "top";
  /** Maximum height for a compact picker; defaults to 90vh. */
  maxHeight?: string;
  /** Multi-step flows begin on their focusable heading rather than the first control. */
  initialFocus?: "heading";
}

// Visually hidden but read by screen readers.
const hidden = {
  position: "absolute",
  width: 1,
  height: 1,
  overflow: "hidden",
  clipPath: "inset(50%)",
  whiteSpace: "nowrap",
} as const;

/** A modal panel on a dim scrim. Escape closes it; focus is trapped inside and returns on close. */
export function Dialog({
  open,
  onOpenChange,
  title,
  description,
  actions,
  alert,
  focusAction = "first",
  children,
  titleHidden,
  width = 420,
  padding = "default",
  size = "default",
  placement = "center",
  maxHeight = "90vh",
  initialFocus,
  onClosed,
  restoreFocusOnClose = true,
}: DialogProps) {
  const full = size === "full";
  const bare = full || padding === "none";
  // Tamagui returns focus only to its own Trigger; this dialog is opened from anywhere, so put focus back ourselves.
  const opener = useRef<HTMLElement | null>(null);
  const panel = useRef<HTMLElement | null>(null);
  const wasOpen = useRef(false);
  const closed = useRef(onClosed);
  closed.current = onClosed;
  const restoreOnUnmount = useRef(restoreFocusOnClose);
  restoreOnUnmount.current = restoreFocusOnClose;
  useEffect(
    () => () => {
      if (wasOpen.current && restoreOnUnmount.current) restoreFocus(opener.current);
    },
    [],
  );
  useEffect(() => {
    if (open) {
      wasOpen.current = true;
      opener.current = currentFocus();
      return;
    }
    if (!wasOpen.current) return;
    wasOpen.current = false;
    const notifyClosed = () => closed.current?.();
    if (restoreFocusOnClose) restoreFocus(opener.current, notifyClosed);
    else notifyClosed();
    opener.current = null;
  }, [open, restoreFocusOnClose]);
  return (
    <TDialog modal open={open} onOpenChange={onOpenChange}>
      <TDialog.Portal
        {...(placement === "top" ? { justifyContent: "flex-start", paddingTop: "14vh" } : {})}
      >
        <TDialog.Overlay key="scrim" testID="dialog-scrim" backgroundColor="$scrim" />
        <TDialog.Content
          ref={(element) => {
            panel.current = element as HTMLElement | null;
          }}
          key="content"
          role={alert ? "alertdialog" : "dialog"}
          onPointerDownOutside={(d) => (alert ? d.cancel() : undefined)}
          onCloseAutoFocus={(d) => d.cancel()}
          onOpenAutoFocus={(d) => {
            const box = panel.current;
            if (initialFocus === "heading") {
              const heading = box?.querySelector<HTMLElement>(
                'h1[tabindex="-1"], h2[tabindex="-1"], [data-step-heading]',
              );
              if (heading) {
                d.cancel();
                heading.focus();
                return;
              }
            }
            // A confirmation with nothing to type in starts on its first action, by convention the
            // safe one (Cancel), so Enter never confirms something destructive by accident. A caller
            // whose Enter is the confirm asks for "last" instead.
            if (!alert || !box || box.querySelector("input, textarea, select")) return;
            const actions = box.querySelectorAll<HTMLElement>("[data-dialog-actions] button");
            const target = focusAction === "last" ? actions[actions.length - 1] : actions[0];
            if (!target) return;
            d.cancel();
            target.focus();
          }}
          backgroundColor="$panel"
          borderRadius="panel"
          borderWidth={1}
          borderColor="$hair"
          boxShadow="var(--float)"
          padding={bare ? 0 : "4"}
          gap={bare ? 0 : "2"}
          overflow="hidden"
          flexDirection="column"
          width={full ? undefined : width}
          style={
            full
              ? {
                  width: "94vw",
                  height: "94vh",
                  maxWidth: "94vw",
                }
              : {
                  maxWidth: "90%",
                  maxHeight,
                }
          }
        >
          <TDialog.Title
            fontFamily="body"
            fontSize={18}
            fontWeight="600"
            color="$text"
            margin={0}
            {...(titleHidden ? hidden : {})}
          >
            {title}
          </TDialog.Title>
          {description != null && (
            <TDialog.Description fontFamily="body" fontSize={13} color="$muted" margin={0}>
              {description}
            </TDialog.Description>
          )}
          {full || bare ? (
            children
          ) : (
            // Long content scrolls inside the dialog; the title and actions stay in view.
            <View flexShrink={1} minHeight={0} overflow="scroll" data-dialog-body="">
              {children}
            </View>
          )}
          {actions != null && (
            <View
              data-dialog-actions=""
              flexDirection="row"
              justifyContent="flex-end"
              gap="2"
              marginTop="3"
              paddingTop="3"
              borderTopWidth={1}
              borderTopColor="$hair"
            >
              {actions}
            </View>
          )}
        </TDialog.Content>
      </TDialog.Portal>
    </TDialog>
  );
}
