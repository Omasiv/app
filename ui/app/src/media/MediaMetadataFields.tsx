import type { MediaFocalPoint } from "@pressroom/bridge";
import { Checkbox, Slider } from "@pressroom/components";

interface AltTextEditorProps {
  value: string | null;
  onChange(value: string | null): void;
}

const ALT_HINT = 125;

export function AltTextEditor({ value, onChange }: AltTextEditorProps) {
  return (
    <fieldset className="md-fs">
      <legend>
        Alt text
        {value !== null && (
          <span className={`md-count${value.length > ALT_HINT ? " over" : ""}`}>
            {value.length}/{ALT_HINT}
          </span>
        )}
      </legend>
      <div className="md-check">
        <Checkbox
          label="Use default alt text"
          checked={value !== null}
          onChange={(checked) => onChange(checked ? "" : null)}
        />
      </div>
      {value !== null && (
        <label className="md-field">
          Default alt text{" "}
          <textarea
            rows={3}
            value={value}
            onChange={(event) => onChange(event.currentTarget.value)}
          />
        </label>
      )}
    </fieldset>
  );
}

interface FocalPointPickerProps {
  value: MediaFocalPoint | null;
  onChange(value: MediaFocalPoint | null): void;
  /** The picture, to show what each crop keeps. */
  src?: string | null;
}

const CROPS: Array<[string, number, number, number]> = [
  ["16:9", 112, 63, 1],
  ["1:1", 63, 63, 1.8],
  ["4:5", 52, 65, 2.3],
];

export function FocalPointPicker({ value, onChange, src }: FocalPointPickerProps) {
  const point = value ?? { x: 0.5, y: 0.5 };
  return (
    <fieldset className="md-fs">
      <legend>Focal point</legend>
      <p className="md-hint">
        Click the preview to move the dot, or use the sliders. Crops follow it.
      </p>
      {src && (
        <div className="md-crops">
          {CROPS.map(([label, w, h, zoom]) => (
            <div key={label}>
              <div
                className="md-crop"
                aria-hidden="true"
                style={{
                  width: w,
                  height: h,
                  backgroundImage: `url(${src})`,
                  backgroundSize: zoom === 1 ? "cover" : `${zoom * 100}%`,
                  backgroundPosition: `${point.x * 100}% ${point.y * 100}%`,
                }}
              />
              <small>{label}</small>
            </div>
          ))}
        </div>
      )}
      <div className="md-sliders">
        <label>
          Horizontal position
          <Slider
            label="Horizontal position"
            min={0}
            max={1}
            step={0.01}
            value={point.x}
            onChange={(x) => onChange({ ...point, x })}
          />
        </label>
        <label>
          Vertical position
          <Slider
            label="Vertical position"
            min={0}
            max={1}
            step={0.01}
            value={point.y}
            onChange={(y) => onChange({ ...point, y })}
          />
        </label>
      </div>
      <button
        type="button"
        className="md-link md-clear"
        disabled={!value}
        onClick={() => onChange(null)}
      >
        Clear focal point
      </button>
    </fieldset>
  );
}
