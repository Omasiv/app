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

const num = (v: string): number | undefined =>
  v.trim() === "" || Number.isNaN(Number(v)) ? undefined : Number(v);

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
    const t = setTimeout(
      () =>
        void bridge.testPattern(pattern, sample).then(
          (r) => live && setResult(r),
          () => {},
        ),
      200,
    );
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [bridge, pattern, sample]);

  const [minLabel, maxLabel] = LABELS[field.type] ?? [];
  const canPattern = field.type === "string";
  if (!minLabel) return null;
  const has =
    field.required ||
    field.min !== undefined ||
    field.max !== undefined ||
    !!field.pattern ||
    field.unique;
  return (
    <div className="ss-rules" role="group" aria-label="Rules">
      <label>
        {minLabel}{" "}
        <input
          className="ss-inp"
          type="number"
          value={field.min ?? ""}
          onChange={(e) => onChange({ ...field, min: num(e.target.value) })}
        />
      </label>
      <label>
        {maxLabel}{" "}
        <input
          className="ss-inp"
          type="number"
          value={field.max ?? ""}
          onChange={(e) => onChange({ ...field, max: num(e.target.value) })}
        />
      </label>
      {canPattern && (
        <>
          <label>
            Pattern (Go syntax, matches the whole value){" "}
            <input
              className="ss-inp m"
              value={pattern}
              spellCheck={false}
              onChange={(e) => onChange({ ...field, pattern: e.target.value || undefined })}
            />
          </label>
          {pattern && (
            <>
              <label>
                Try a value{" "}
                <input
                  className="ss-inp"
                  value={sample}
                  onChange={(e) => setSample(e.target.value)}
                />
              </label>
              {result && (sample !== "" || !result.valid) && (
                <span role="status">
                  {!result.valid
                    ? `Not a valid pattern: ${result.error ?? ""}`
                    : result.matches
                      ? "Matches"
                      : "Doesn't match"}
                </span>
              )}
            </>
          )}
        </>
      )}
      {has && (
        <label>
          Message when it fails{" "}
          <input
            className="ss-inp"
            value={field.message ?? ""}
            onChange={(e) => onChange({ ...field, message: e.target.value || undefined })}
          />
        </label>
      )}
    </div>
  );
}
