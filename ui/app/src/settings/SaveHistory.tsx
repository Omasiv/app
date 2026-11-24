import { toast } from "@pressroom/components";
import { useState } from "react";
import {
  errorText,
  type Bridge,
  type SaveHistory as Mode,
  type SiteSummary,
} from "@pressroom/bridge";
import { Card, Sec } from "./ss";

const HISTORY: { id: Mode; label: string; description: string }[] = [
  {
    id: "each",
    label: "Keep every save",
    description:
      "Every save becomes a commit on your host, so a file's history shows each change. The default.",
  },
  {
    id: "squash",
    label: "One commit per sync",
    description:
      "Saves that have not been sent yet replace each other, so a sync sends one commit however many saves there were. A tidier history, less detail.",
  },
];

/** Settings > General > How saves are kept: one commit per save, or one per sync. Per site, on this device. */
export function SaveHistory({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const history = site.saveHistory ?? "each";
  const choose = async (mode: Mode) => {
    if (mode === history) return;
    setBusy(true);
    setError("");
    try {
      await bridge.setSaveHistory(site.id, mode);
      onChanged();
    } catch (e) {
      toast({ title: errorText(e), kind: "error" });
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sec
      title="How saves are kept"
      desc={`For ${site.name}, on this device. Saves already sent are never rewritten.`}
    >
      <Card>
        <fieldset
          role="radiogroup"
          aria-label="How saves are kept"
          className="pr-group"
          disabled={busy}
        >
          {HISTORY.map((h) => (
            <label key={h.id} className="pr-radio">
              <input
                type="radio"
                name="save-history"
                checked={history === h.id}
                onChange={() => void choose(h.id)}
              />
              <strong>{h.label}</strong>
              <span className="pr-muted">{h.description}</span>
            </label>
          ))}
          {error && (
            <p role="alert" className="pr-error">
              {error}
            </p>
          )}
        </fieldset>
      </Card>
    </Sec>
  );
}
