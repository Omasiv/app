import { createContext, useContext, useMemo, type ReactNode } from "react";
import { Text, View } from "@tamagui/core";
import { Toast, toast as show, type ToastT } from "@tamagui/toast";
import { Button } from "../controls";

export type ToastKind = "info" | "success" | "warn" | "error";

export interface ToastInput {
  title: string;
  body?: string;
  kind?: ToastKind;
  action?: { label: string; onPress(): void };
}

export interface ToastApi {
  /** Shows a toast; it goes by itself (errors stay twice as long). Returns its id. */
  toast(t: ToastInput): string;
  dismiss(id: string): void;
  dismissAll(): void;
}

const Ctx = createContext<ToastApi | null>(null);

/** Show and dismiss toasts; only inside ToastProvider. */
export function useToast(): ToastApi {
  const v = useContext(Ctx);
  if (!v) throw new Error("useToast needs a ToastProvider");
  return v;
}

const fg = { info: "$blue", success: "$green", warn: "$amber", error: "$red" } as const;
const bg = { info: "$blueBg", success: "$greenBg", warn: "$amberBg", error: "$redBg" } as const;

const glyph = { info: "i", success: "✓", warn: "!", error: "!" } as const;

function Item({ t, index }: { t: ToastT; index: number }) {
  const data = (t.data ?? {}) as { kind?: ToastKind; onAction?: () => void; actionLabel?: string };
  const kind = data.kind ?? "info";
  const close = () => show.dismiss(t.id);
  return (
    <Toast.Item toast={t} index={index}>
      <View
        data-toast=""
        role={kind === "error" ? "alert" : "status"}
        flexDirection="row"
        alignItems="center"
        gap="2"
        maxWidth={420}
        paddingVertical={8}
        paddingLeft={10}
        paddingRight={6}
        backgroundColor="$panel"
        borderRadius={12}
        borderWidth={1}
        borderColor="$hair"
        boxShadow="var(--float)"
      >
        <View
          aria-hidden
          width={20}
          height={20}
          borderRadius={10}
          backgroundColor={bg[kind]}
          alignItems="center"
          justifyContent="center"
          flexShrink={0}
        >
          <Text fontFamily="body" fontSize={11} fontWeight="700" color={fg[kind]}>
            {glyph[kind]}
          </Text>
        </View>
        <View flexShrink={1} gap="1">
          <Text fontFamily="body" fontSize={13} fontWeight="500" color="$text">
            {t.title as ReactNode}
          </Text>
          {t.description != null && (
            <Text fontFamily="body" fontSize={12} color="$muted">
              {t.description as ReactNode}
            </Text>
          )}
        </View>
        {data.onAction && (
          <Button
            size="small"
            onPress={() => {
              data.onAction?.();
              close();
            }}
          >
            {data.actionLabel}
          </Button>
        )}
        <Button size="small" variant="ghost" aria-label="Dismiss" onPress={close}>
          ×
        </Button>
      </View>
    </Toast.Item>
  );
}

/**
 * Shows a toast from anywhere, hooks or not (the stack lives in @tamagui/toast's module store;
 * the app's one ToastProvider draws it). Every toast goes by itself; errors stay longer. Returns its id.
 */
export function toast({ title, body, kind = "info", action }: ToastInput, duration = 4000): string {
  return String(
    show(title, {
      description: body,
      duration: kind === "error" || kind === "warn" ? duration * 2 : duration,
      data: { kind, onAction: action?.onPress, actionLabel: action?.label },
    }),
  );
}

export interface ToastProviderProps {
  children: ReactNode;
  /** ms before non-error toasts go away. */
  duration?: number;
}

/** Holds the toast stack, top centre under the header. Use one per app: @tamagui/toast keeps its toasts in a module-level store, so every provider shows them all. */
export function ToastProvider({ children, duration = 4000 }: ToastProviderProps) {
  const api = useMemo<ToastApi>(
    () => ({
      toast: (t) => toast(t, duration),
      dismiss: (id) => void show.dismiss(id),
      dismissAll: () => void show.dismiss(),
    }),
    [duration],
  );
  return (
    <Ctx.Provider value={api}>
      <Toast position="top-center" duration={duration}>
        {children}
        <Toast.Viewport top={60} left={0} right={0} alignItems="center">
          <Toast.List
            renderItem={({ toast: t, index }) => <Item key={t.id} t={t} index={index} />}
          />
        </Toast.Viewport>
      </Toast>
    </Ctx.Provider>
  );
}
