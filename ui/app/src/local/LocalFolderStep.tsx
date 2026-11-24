import { useEffect, useState } from "react";
import { errorText, type Bridge, type LocalFolder, type SiteSummary } from "@pressroom/bridge";
import { LoadingLine } from "../loading";
import { SIGN_HELP, SIGN_LABEL, refusal } from "./words";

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
      {(error || why) && (
        <p role="alert" className="pr-error">
          {error || why}
        </p>
      )}
      {probe && !why && (
        <>
          <label className="pr-field">
            <span>Name</span>
            <input value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label className="pr-field">
            <span>Live address (optional)</span>
            <input
              value={live}
              onChange={(e) => setLive(e.target.value)}
              placeholder="https://example.com"
              spellCheck={false}
              inputMode="url"
            />
            <small className="pr-muted">
              Where the site is deployed. Its icon is shown in your site list.
            </small>
          </label>
          {liveBad && (
            <p role="alert" className="as-bad">
              The live address must start with https:// or http://.
            </p>
          )}
          <label>
            Branch{" "}
            <select aria-label="Branch" value={branch} onChange={(e) => setBranch(e.target.value)}>
              {probe.branches.map((b) => (
                <option key={b} value={b}>
                  {b}
                </option>
              ))}
            </select>
          </label>
          <label>
            <input type="checkbox" checked={sign} onChange={(e) => setSign(e.target.checked)} />{" "}
            {SIGN_LABEL}
          </label>
          <p className="pr-muted">{SIGN_HELP}</p>
          <p className="pr-muted">
            Publishing commits to this branch in your folder. Push it with your own git when you
            want it live.
          </p>
        </>
      )}
      <div className="as-actions">
        {probe && !why && (
          <button
            type="button"
            className="pr-primary"
            disabled={busy || liveBad || !name.trim()}
            onClick={() => void add()}
          >
            Add site
          </button>
        )}
        <button type="button" onClick={onBack}>
          Back
        </button>
      </div>
    </section>
  );
}
