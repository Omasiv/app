import { useEffect, useState } from "react";
import type { Bridge, Field, PatternTest } from "@pressroom/bridge";

const LABELS: Record<string, [string, string]> = {
  string: ["Min length", "Max length"],
  text: ["Min length", "Max length"],
  number: ["Min value", "Max value"],
  list: ["Min items", "Max items"],
};

export interface FieldRulesProps {
  bridge: Bridge;
  field: Field;
  onChange(f: Field): void;
}

const num = (v: string): number | undefined => (v.trim() === "" || Number.isNaN(Number(v)) ? undefined : Number(v));

/** The rules of one field (ADR 0033): limits for its type, a pattern with a tester, unique, and the message shown when it fails. */
export function FieldRules({ bridge, field, onChange }: FieldRulesProps) {
  const [sample, setSample] = useState("");
  const [result, setResult] = useState<PatternTest | null>(null);
  const pattern = field.pattern ?? "";
  useEffect(() => {
    if (!pattern) {
      setResult(null);
      return;
    }
    let live = true;
    const t = setTimeout(() => void bridge.testPattern(pattern, sample).then((r) => live && setResult(r), () => {}), 200);
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [bridge, pattern, sample]);

  const [minLabel, maxLabel] = LABELS[field.type] ?? [];
  const canPattern = field.type === "string";
  const canUnique = field.type === "string" || field.type === "number";
  if (!minLabel && !canUnique) return null;
  const has = field.required || field.min !== undefined || field.max !== undefined || !!field.pattern || field.unique;
  return (
    <div className="pr-field-rules" role="group" aria-label="Rules">
      <label>{minLabel} <input type="number" value={field.min ?? ""} onChange={(e) => onChange({ ...field, min: num(e.target.value) })} /></label>
      <label>{maxLabel} <input type="number" value={field.max ?? ""} onChange={(e) => onChange({ ...field, max: num(e.target.value) })} /></label>
      {canPattern && (
        <>
          <label>Pattern (Go syntax, matches the whole value) <input value={pattern} spellCheck={false} onChange={(e) => onChange({ ...field, pattern: e.target.value || undefined })} /></label>
          {pattern && (
            <>
              <label>Try a value <input value={sample} onChange={(e) => setSample(e.target.value)} /></label>
              {result && (sample !== "" || !result.valid) && (
                <span role="status">{!result.valid ? `Not a valid pattern: ${result.error ?? ""}` : result.matches ? "Matches" : "Doesn't match"}</span>
              )}
            </>
          )}
        </>
      )}
      {canUnique && (
        <label><input type="checkbox" checked={!!field.unique} onChange={(e) => onChange({ ...field, unique: e.target.checked || undefined })} /> Unique: no other entry has the same value</label>
      )}
      {has && <label>Message when it fails <input value={field.message ?? ""} onChange={(e) => onChange({ ...field, message: e.target.value || undefined })} /></label>}
    </div>
  );
}
