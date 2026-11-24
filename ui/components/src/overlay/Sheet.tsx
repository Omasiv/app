import { useEffect, useRef, type ReactNode } from "react";
import { View } from "@tamagui/core";
import { Dialog as TDialog } from "@tamagui/dialog";
import { IconButton } from "../controls/IconButton";
import { currentFocus, restoreFocus } from "./web/focus";

export interface SheetProps {
  open: boolean;
  onOpenChange(open: boolean): void;
  title: ReactNode;
  /** A line under the title (e.g. the folder being edited). */
  description?: ReactNode;
  /** Buttons at the right of the footer. */
  actions?: ReactNode;
  /** Text at the left of the footer, beside the actions. */
  hint?: ReactNode;
  children?: ReactNode;
  /** Panel width in px; 520 by default. */
  width?: number;
  /** Space above the panel in px, e.g. to keep a header in view; 12 by default. */
  top?: number;
  /**
   * Modal (the default) dims the page, traps focus and closes on an outside click. Non-modal
   * leaves the page usable (a header Save) and only Escape or Close closes it.
   */
  modal?: boolean;
}

/** A panel at the right edge with a title, a scrolling body and a footer. Escape closes it. */
export function Sheet({
  open,
  onOpenChange,
  title,
  description,
  actions,
  hint,
  children,
  width = 520,
  top = 12,
  modal = true,
}: SheetProps) {
  const opener = useRef<HTMLElement | null>(null);
  const wasOpen = useRef(false);
  useEffect(() => {
    if (open) {
      wasOpen.current = true;
      opener.current = currentFocus();
      return;
    }
    if (!wasOpen.current) return;
    wasOpen.current = false;
    restoreFocus(opener.current, () => {});
    opener.current = null;
  }, [open]);
  return (
    <TDialog modal={modal} open={open} onOpenChange={onOpenChange}>
      <TDialog.Portal>
        {modal && <TDialog.Overlay key="scrim" testID="sheet-scrim" backgroundColor="$scrim" />}
        <TDialog.Content
          key="content"
          role="dialog"
          onCloseAutoFocus={(d) => d.cancel()}
          {...(modal ? {} : { onInteractOutside: (d: { cancel(): void }) => d.cancel() })}
          position="absolute"
          top={top}
          right={12}
          bottom={12}
          width={width}
          maxWidth="calc(100vw - 24px)"
          padding={0}
          gap={0}
          overflow="hidden"
          backgroundColor="$panel"
          borderRadius="panel"
          borderWidth={1}
          borderColor="$hair"
          boxShadow="var(--float)"
        >
          <View
            flexDirection="row"
            alignItems="flex-start"
            gap="2"
            paddingHorizontal="3"
            paddingTop="3"
            paddingBottom="2"
            borderBottomWidth={1}
            borderColor="$hair"
          >
            <View flex={1} gap="1">
              <TDialog.Title
                fontFamily="body"
                fontSize="title"
                fontWeight="600"
                color="$text"
                margin={0}
              >
                {title}
              </TDialog.Title>
              {description != null && (
                <TDialog.Description fontFamily="body" fontSize={12} color="$muted" margin={0}>
                  {description}
                </TDialog.Description>
              )}
            </View>
            <IconButton label="Close" onPress={() => onOpenChange(false)}>
              ✕
            </IconButton>
          </View>
          <View testID="sheet-body" flex={1} minHeight={0} overflow="scroll">
            {children}
          </View>
          {(actions != null || hint != null) && (
            <View
              data-sheet-actions=""
              flexDirection="row"
              alignItems="center"
              gap="2"
              paddingHorizontal="3"
              paddingVertical="2"
              borderTopWidth={1}
              borderColor="$hair"
            >
              <View flex={1}>{hint}</View>
              {actions}
            </View>
          )}
        </TDialog.Content>
      </TDialog.Portal>
    </TDialog>
  );
}
