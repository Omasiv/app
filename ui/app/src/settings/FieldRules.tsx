import { useEffect, useState } from "react";
import type { Bridge, Field, PatternTest } from "@pressroom/bridge";
import { TextField } from "@pressroom/components";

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
      <TextField
        label={minLabel}
        type="number"
        value={field.min == null ? "" : String(field.min)}
        onChange={(v) => onChange({ ...field, min: num(v) })}
      />
      <TextField
        label={maxLabel}
        type="number"
        value={field.max == null ? "" : String(field.max)}
        onChange={(v) => onChange({ ...field, max: num(v) })}
      />
      {canPattern && (
        <>
          <TextField
            label="Pattern (Go syntax, matches the whole value)"
            value={pattern}
            input={{ spellCheck: false }}
            onChange={(v) => onChange({ ...field, pattern: v || undefined })}
          />
          {pattern && (
            <>
              <TextField label="Try a value" value={sample} onChange={setSample} />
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
        <TextField
          label="Message when it fails"
          value={field.message ?? ""}
          onChange={(v) => onChange({ ...field, message: v || undefined })}
        />
      )}
    </div>
  );
}
