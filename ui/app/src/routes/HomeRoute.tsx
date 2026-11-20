import { Home } from "../home";
import { useShell } from "../shell/ShellContext";

export function HomeRoute() {
  const { bridge, generation, refresh, siteId, refreshSite, selectSite, go } = useShell();
  return (
    <Home
      bridge={bridge} generation={generation + refresh}
      onOpenSite={(id) => {
        if (id === siteId) void refreshSite(id, true);
        else selectSite(id);
      }}
      onOpenActivity={(item) => {
        if (item.entry) go({ kind: "entry", siteId: item.siteId, ref: item.entry });
        else go({ kind: "drafts", siteId: item.siteId });
      }}
      onAddSite={() => go({ kind: "onboarding", step: "add-site" })}
    />
  );
}
