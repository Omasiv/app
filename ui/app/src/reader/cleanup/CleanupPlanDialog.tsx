import { Button, Checkbox, Dialog, Notice, Section } from "@pressroom/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type CleanupPlanView,
  type CleanupResult,
  type Subscription,
} from "@pressroom/bridge";
import { evidenceLine, keepLine, NO_CARRY_OVER, NO_EVIDENCE, startsChecked } from "./words";

export interface CleanupPlanDialogProps {
  bridge: Bridge;
  planId: string;
  onClose(): void;
  /** Something changed in the subscriptions or the inbox. */
  onApplied(): void;
}

/** Review a cleanup plan your assistant left: what is wrong with each feed, then apply the ones you tick. */
export function CleanupPlanDialog({ bridge, planId, onClose, onApplied }: CleanupPlanDialogProps) {
  const [plan, setPlan] = useState<CleanupPlanView | null>(null);
  const [subs, setSubs] = useState<Subscription[]>([]);
  const [checked, setChecked] = useState<Set<string>>(new Set());
  const [result, setResult] = useState<CleanupResult | null>(null);
  const [remains, setRemains] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const load = async (live: () => boolean = () => true) => {
    const [p, s] = await Promise.all([bridge.getCleanupPlan(planId), bridge.listFeedSources()]);
    if (!live()) return;
    setSubs(s);
    setPlan(p);
    setChecked(new Set(p.entries.filter(startsChecked).map((e) => e.sourceId)));
  };
  useEffect(() => {
    let live = true;
    load(() => live).catch((e) => live && setError(errorText(e)));
    return () => {
      live = false;
    };
  }, [bridge, planId]); // eslint-disable-line react-hooks/exhaustive-deps

  const find = (id: string) => subs.find((s) => s.id === id);
  const toggle = (id: string, on: boolean) =>
    setChecked((c) => {
      const next = new Set(c);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });
  const ids = (plan?.entries ?? [])
    .filter((e) => !e.problem && checked.has(e.sourceId))
    .map((e) => e.sourceId);

  const apply = async () => {
    setBusy(true);
    setError("");
    try {
      const r = await bridge.applyCleanupPlan(planId, ids);
      setResult(r);
      onApplied();
      try {
        setSubs(await bridge.listFeedSources());
        await bridge.getCleanupPlan(planId);
        setRemains(true);
      } catch {
        setRemains(false);
      }
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const discard = async () => {
    setBusy(true);
    setError("");
    try {
      await bridge.discardCleanupPlan(planId);
      onApplied();
      onClose();
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  const entries = plan?.entries ?? [];
  const groups = [
    { title: "Change address", list: entries.filter((e) => e.action === "replace_address") },
    { title: "Remove", list: entries.filter((e) => e.action !== "replace_address") },
  ].filter((g) => g.list.length > 0);

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && !busy && onClose()}
      title="Cleanup plan from your assistant"
      description="Nothing changes until you apply. Untick anything you want to keep."
      width={640}
      actions={
        result ? (
          <>
            {remains && (
              <Button
                disabled={busy}
                onPress={() =>
                  void load().then(
                    () => setResult(null),
                    (e) => setError(errorText(e)),
                  )
                }
              >
                Keep reviewing
              </Button>
            )}
            <Button variant="primary" onPress={onClose}>
              Done
            </Button>
          </>
        ) : (
          <>
            <Button variant="dangerQuiet" disabled={busy || !plan} onPress={() => void discard()}>
              Discard plan
            </Button>
            <Button disabled={busy} onPress={onClose}>
              Close
            </Button>
            <Button
              variant="primary"
              disabled={busy || ids.length === 0}
              onPress={() => void apply()}
            >
              {`Apply ${ids.length}`}
            </Button>
          </>
        )
      }
    >
      {error && <Notice kind="error">{error}</Notice>}
      {result && (
        <Section title="Done" flush>
          <p>
            {result.removed} removed, {result.replaced} replaced.
          </p>
          {result.skipped.length > 0 && (
            <Notice kind="warn" title="Some entries were skipped">
              <ul>
                {result.skipped.map((s) => (
                  <li key={s.sourceId}>
                    {s.title}: {s.reason}
                  </li>
                ))}
              </ul>
            </Notice>
          )}
        </Section>
      )}
      {!result &&
        groups.map((g) => (
          <Section key={g.title} title={g.title} flush>
            {g.list.map((e) => (
              <div key={e.sourceId} className="rcp-entry">
                <Checkbox
                  label={e.title}
                  checked={!e.problem && checked.has(e.sourceId)}
                  disabled={busy || !!e.problem}
                  onChange={(on) => toggle(e.sourceId, on)}
                />
                <div className="rcp-lines ctl-muted">
                  {e.reason && <p>{e.reason}</p>}
                  {e.problem && <p>{e.problem}</p>}
                  {e.action === "replace_address" && (
                    <>
                      <p>
                        From <span className="ctl-mono">{e.url}</span>
                      </p>
                      <p>
                        To <span className="ctl-mono">{e.newAddress}</span>
                      </p>
                      <p>{NO_CARRY_OVER}</p>
                    </>
                  )}
                  {e.evidence.length === 0 && !e.keep && !e.problem && <p>{NO_EVIDENCE}</p>}
                  {e.keep && <p>{keepLine(e, find)}</p>}
                  {e.evidence
                    .filter((x) => !(e.keep && x.kind === "duplicate"))
                    .map((x, i) => (
                      <p key={i}>{evidenceLine(x, find)}</p>
                    ))}
                </div>
              </div>
            ))}
          </Section>
        ))}
    </Dialog>
  );
}
