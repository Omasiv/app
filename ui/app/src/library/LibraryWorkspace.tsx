import { Button, Notice } from "@pressroom/components";
import { errorText, type Account, type Bridge, type LibraryStatus } from "@pressroom/bridge";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { PageHeader } from "../shell/PageHeader";
import { LibrarySetup } from "./LibrarySetup";
import { LibrarySync } from "./LibrarySync";
import { LibraryTabs, libraryTabScreen, type LibraryTab } from "./LibraryTabs";

export function LibraryWorkspace({
  bridge,
  accounts,
  tab,
  onNavigate,
  children,
}: {
  bridge: Bridge;
  accounts: Account[];
  tab: LibraryTab;
  onNavigate(screen: import("../shell/nav").Screen): void;
  children: ReactNode;
}) {
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [error, setError] = useState("");
  const read = useCallback(() => {
    setError("");
    void bridge.getLibrary().then(setStatus, (e) => setError(errorText(e)));
  }, [bridge]);
  useEffect(read, [read]);

  if (!status)
    return error ? (
      <Notice kind="error">
        {error} <Button onPress={read}>Retry</Button>
      </Notice>
    ) : (
      <p className="pr-status">Loading the Library…</p>
    );
  if (!status.set) return <LibrarySetup bridge={bridge} accounts={accounts} onSet={setStatus} />;

  return (
    <>
      <PageHeader title="Library" actions={<LibrarySync bridge={bridge} />} />
      <div className="lib-section-nav">
        <LibraryTabs value={tab} onChange={(next) => onNavigate(libraryTabScreen(next))} />
      </div>
      {children}
    </>
  );
}
