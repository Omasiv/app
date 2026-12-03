import { useState } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import type { PreferenceStore } from "@omasiv/theme";
import { ThemeProvider } from "@omasiv/theme/web";
import { ToastProvider } from "@omasiv/components";
import { CommandProvider } from "@omasiv/commands";
import type { Bridge } from "@omasiv/bridge";
import { withSimulation } from "./dev/simulate";
import { Shell } from "./shell/Shell";
import { appRoutes } from "./routes";

export interface AppProps {
  bridge: Bridge;
  /** Per-device preferences (theme); the shell's store. */
  preferences?: PreferenceStore;
  /** A debug build: adds the Developer tools screen (⌘⇧D). */
  dev?: boolean;
}

/** The whole app, themed. The providers and the router; the shell lives in shell/Shell.tsx. */
export function App({ bridge: raw, preferences, dev = false }: AppProps) {
  // Debug builds can pretend to be offline, empty or failing (Developer tools).
  const [bridge] = useState(() => (dev ? withSimulation(raw) : raw));
  // A memory router: the desktop window has no address bar, but every screen still has an address (ADR 0038).
  const [router] = useState(() =>
    createMemoryRouter(appRoutes(<Shell bridge={bridge} preferences={preferences} dev={dev} />), {
      initialEntries: ["/loading"],
    }),
  );
  return (
    <ThemeProvider store={preferences}>
      <ToastProvider>
        <CommandProvider>
          <RouterProvider router={router} />
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>
  );
}
