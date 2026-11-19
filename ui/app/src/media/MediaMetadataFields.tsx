import type { MediaFocalPoint } from "@pressroom/bridge";

interface AltTextEditorProps {
  value: string | null;
  onChange(value: string | null): void;
}

export function AltTextEditor({ value, onChange }: AltTextEditorProps) {
  return (
    <fieldset>
      <legend>Alt text</legend>
      <label>
        <input type="checkbox" checked={value !== null} onChange={(event) => onChange(event.currentTarget.checked ? "" : null)} />
        Use default alt text
      </label>
      {value !== null && (
        <label>Default alt text <input value={value} onChange={(event) => onChange(event.currentTarget.value)} /></label>
      )}
    </fieldset>
  );
}

interface FocalPointPickerProps {
  value: MediaFocalPoint | null;
  onChange(value: MediaFocalPoint | null): void;
}

export function FocalPointPicker({ value, onChange }: FocalPointPickerProps) {
  const point = value ?? { x: 0.5, y: 0.5 };
  return (
    <fieldset>
      <legend>Focal point</legend>
      <label>
        Horizontal position
        <input
          type="range" min={0} max={1} step={0.01} value={point.x}
          onChange={(event) => onChange({ ...point, x: event.currentTarget.valueAsNumber })}
        />
      </label>
      <label>
        Vertical position
        <input
          type="range" min={0} max={1} step={0.01} value={point.y}
          onChange={(event) => onChange({ ...point, y: event.currentTarget.valueAsNumber })}
        />
      </label>
      <button type="button" disabled={!value} onClick={() => onChange(null)}>Clear focal point</button>
    </fieldset>
  );
}
