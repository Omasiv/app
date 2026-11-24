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
  /** Shows a toast; errors stay until dismissed. Returns its id. */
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
        alignItems="flex-start"
        gap="2"
        width={340}
        padding="3"
        backgroundColor={bg[kind]}
        borderRadius="panel"
        borderWidth={1}
        borderColor={fg[kind]}
        boxShadow="var(--float)"
      >
        <View flex={1} gap="1">
          <Text fontFamily="body" fontSize="body" fontWeight="600" color={fg[kind]}>
            {t.title as ReactNode}
          </Text>
          {t.description != null && (
            <Text fontFamily="body" fontSize={12} color="$text">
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
 * the app's one ToastProvider draws it). Errors stay until dismissed. Returns its id.
 */
export function toast({ title, body, kind = "info", action }: ToastInput, duration = 5000): string {
  return String(
    show(title, {
      description: body,
      duration: kind === "error" ? Infinity : duration,
      data: { kind, onAction: action?.onPress, actionLabel: action?.label },
    }),
  );
}

export interface ToastProviderProps {
  children: ReactNode;
  /** ms before non-error toasts go away. */
  duration?: number;
}

/** Holds the toast stack, bottom-right. Use one per app: @tamagui/toast keeps its toasts in a module-level store, so every provider shows them all. */
export function ToastProvider({ children, duration = 5000 }: ToastProviderProps) {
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
      <Toast position="bottom-right" duration={duration}>
        {children}
        <Toast.Viewport>
          <Toast.List
            renderItem={({ toast: t, index }) => <Item key={t.id} t={t} index={index} />}
          />
        </Toast.Viewport>
      </Toast>
    </Ctx.Provider>
  );
}
