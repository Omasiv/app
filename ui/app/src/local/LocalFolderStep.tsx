import { Button, Checkbox, Notice, Select, TextField } from "@omasiv/components";
import { useEffect, useState } from "react";
import { errorText, type Bridge, type LocalFolder, type SiteSummary } from "@omasiv/bridge";
import { LoadingLine } from "../loading";
import { CancelAction } from "../onboarding/CancelAction";
import { SIGN_HELP, SIGN_LABEL, refusal } from "./words";
import { StepActions } from "../onboarding/StepActions";

/** Add site from a folder: pick it, see what's there, choose the branch and signing, add. */
export function LocalFolderStep({
  bridge,
  onBack,
  onAdded,
}: {
  bridge: Bridge;
  onBack(): void;
  onAdded(site: SiteSummary, extra: { name: string; liveUrl: string }): void;
}) {
  const [folder, setFolder] = useState<string | null>(null);
  const [probe, setProbe] = useState<LocalFolder | null>(null);
  const [branch, setBranch] = useState("");
  const [sign, setSign] = useState(false);
  const [name, setName] = useState("");
  const [live, setLive] = useState("");
  const liveBad = !!live.trim() && !/^https?:\/\/[^\s/]+/.test(live.trim());
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let live = true;
    void (async () => {
      const dir = await bridge.pickFolder().catch(() => null);
      if (!live) return;
      if (!dir) return onBack();
      setFolder(dir);
      setName(dir.split(/[\\/]/).filter(Boolean).pop() ?? "");
      try {
        const f = await bridge.probeLocalFolder(dir);
        if (!live) return;
        setProbe(f);
        setBranch(f.branch);
        setSign(f.signing);
      } catch (e) {
        if (live) setError(errorText(e));
      }
    })();
    return () => {
      live = false;
    };
    // Picks once on arrival; onBack is stable enough for that.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge]);
  const why = probe ? refusal(probe) : "";
  const add = async () => {
    if (!folder) return;
    setBusy(true);
    try {
      onAdded(await bridge.addLocalSite(folder, branch, sign), {
        name: name.trim(),
        liveUrl: live.trim(),
      });
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  return (
    <section className="as-step" aria-labelledby="as-local-title">
      <h1 id="as-local-title" tabIndex={-1} className="as-focus">
        Open a folder
      </h1>
      {folder && <p className="ss-mono">{folder}</p>}
      {!probe && !error && folder && <LoadingLine>Reading the folder…</LoadingLine>}
      {(error || why) && <Notice kind="error">{error || why}</Notice>}
      {probe && !why && (
        <>
          <TextField label="Name" value={name} onChange={setName} />
          <TextField
            label="Live address (optional)"
            value={live}
            onChange={setLive}
            placeholder="https://example.com"
            input={{ spellCheck: false, inputMode: "url" }}
            help="Where the site is deployed. Its icon is shown in your site list."
            error={liveBad ? "The live address must start with https:// or http://." : undefined}
          />
          <Select
            label="Branch"
            value={branch}
            onChange={setBranch}
            options={probe.branches.map((branch) => ({ value: branch, label: branch }))}
          />
          <Checkbox label={SIGN_LABEL} description={SIGN_HELP} checked={sign} onChange={setSign} />
          <p className="pr-muted">
            Publishing commits to this branch in your folder. Push it with your own git when you
            want it live.
          </p>
        </>
      )}
      <StepActions className="as-footer">
        <Button onPress={onBack}>Back</Button>
        <span className="as-end">
          <CancelAction />
          {probe && !why && (
            <Button
              variant="primary"
              disabled={busy || liveBad || !name.trim()}
              onPress={() => void add()}
            >
              Add site
            </Button>
          )}
        </span>
      </StepActions>
    </section>
  );
}
