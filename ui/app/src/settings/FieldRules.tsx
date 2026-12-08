import { useEffect, useState } from "react";
import type { Bridge, Field, PatternTest } from "@omasiv/bridge";
import { Disclosure, TextField } from "@omasiv/components";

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
  // The limits that are set: the disclosure names how many, and a field with none starts closed.
  // Required and unique are column settings (shown in the field row), not part of this count.
  const set = [field.min !== undefined, field.max !== undefined, !!field.pattern].filter(
    Boolean,
  ).length;
  // Limits on text count characters; the labels say so. Plain numeric text, so no spin buttons.
  const unit = field.type === "string" || field.type === "text" ? " (characters)" : "";
  const numeric = { inputMode: "numeric" as const };
  return (
    <Disclosure
      framed
      summary={`Rules for ${field.name || "this field"}${set ? ` · ${set} set` : ""}`}
      defaultOpen={set > 0}
    >
      <div className="ss-rules" role="group" aria-label="Rules">
        <TextField
          label={`${minLabel}${unit}`}
          value={field.min == null ? "" : String(field.min)}
          input={numeric}
          onChange={(v) => onChange({ ...field, min: num(v) })}
        />
        <TextField
          label={`${maxLabel}${unit}`}
          value={field.max == null ? "" : String(field.max)}
          input={numeric}
          onChange={(v) => onChange({ ...field, max: num(v) })}
        />
        {canPattern && (
          <div className="ss-full">
            <TextField
              label="Pattern"
              help="A regular expression the whole value must match."
              value={pattern}
              input={{ spellCheck: false }}
              onChange={(v) => onChange({ ...field, pattern: v || undefined })}
            />
          </div>
        )}
        {canPattern && pattern && (
          <div className="ss-full">
            <TextField label="Try a value" value={sample} onChange={setSample} />
            {result && (sample !== "" || !result.valid) && (
              <span role="status" className="ss-status">
                {!result.valid
                  ? `Not a valid pattern: ${result.error ?? ""}`
                  : result.matches
                    ? "Matches"
                    : "Doesn't match"}
              </span>
            )}
          </div>
        )}
        {set > 0 && (
          <div className="ss-full">
            <TextField
              label="Message when it fails"
              value={field.message ?? ""}
              onChange={(v) => onChange({ ...field, message: v || undefined })}
            />
          </div>
        )}
      </div>
    </Disclosure>
  );
}
