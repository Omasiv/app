import { useRef, type PointerEvent } from "react";
import {
  Button,
  Chip,
  CloseIcon,
  ColorField,
  IconButton,
  Segmented,
  TextField,
} from "@omasiv/components";
import {
  FILL_MODES,
  MESH_WHERE,
  MODE_LABEL,
  PRESETS,
  firstOf,
  fillCss,
  sameFill,
  type Fill,
  type FillMode,
  type Stop,
} from "./fills";

function Color({
  value,
  label,
  onChange,
}: {
  value: string;
  label: string;
  onChange(v: string): void;
}) {
  return <ColorField label={label} value={value} onChange={onChange} />;
}

/** Background: none, one colour or a gradient, with presets for each. Fills transparency and canvas padding. */
export function BackgroundControl({ fill, onChange }: { fill: Fill; onChange(f: Fill): void }) {
  const setMode = (m: FillMode) => {
    if (m !== fill.mode) onChange(firstOf(m));
  };
  const stops = fill.mode === "linear" || fill.mode === "radial" ? fill.stops : null;
  const setStops = (next: Stop[]) => {
    if (fill.mode === "linear" || fill.mode === "radial") onChange({ ...fill, stops: next });
  };
  // Dragging a stop along the bar moves it: the position is the pointer's share of the bar.
  const bar = useRef<HTMLDivElement>(null);
  const dragging = useRef<number | null>(null);
  const startStop = (i: number) => (e: PointerEvent<HTMLElement>) => {
    e.preventDefault();
    e.currentTarget.setPointerCapture?.(e.pointerId);
    dragging.current = i;
  };
  const moveStop = (e: PointerEvent<HTMLElement>) => {
    const i = dragging.current;
    const r = bar.current?.getBoundingClientRect();
    if (i === null || !r || !r.width || !stops) return;
    const pos = Math.round(Math.min(100, Math.max(0, ((e.clientX - r.left) / r.width) * 100)));
    setStops(stops.map((y, j) => (j === i ? { ...y, pos } : y)));
  };
  const endStop = () => {
    dragging.current = null;
  };
  const presets = fill.mode === "none" ? [] : PRESETS[fill.mode];
  const current = presets.find((p) => sameFill(p.fill, fill));
  return (
    <section aria-label="Background">
      <h4>Background</h4>
      <div className="md-center">
        <Segmented
          compact
          label="Background type"
          value={fill.mode}
          onChange={setMode}
          options={FILL_MODES.map((m) => ({ value: m, label: MODE_LABEL[m] }))}
        />
      </div>
      {presets.length > 0 && (
        <div className="md-gpre" role="radiogroup" aria-label="Background presets">
          {presets.map((p) => (
            <Chip
              key={p.name}
              role="radio"
              checked={sameFill(p.fill, fill)}
              aria-label={p.name}
              title={p.name}
              swatch={fillCss(p.fill)}
              onPress={() => onChange(p.fill)}
            />
          ))}
        </div>
      )}
      {fill.mode !== "none" && <div className="md-gname">{current?.name ?? "Custom"}</div>}
      {fill.mode === "solid" && (
        <Color
          value={fill.color}
          label="Colour"
          onChange={(color) => onChange({ mode: "solid", color })}
        />
      )}
      {stops && (
        <>
          <div
            ref={bar}
            className="md-stops"
            style={{
              background: `linear-gradient(90deg,${[...stops]
                .sort((a, b) => a.pos - b.pos)
                .map((x) => `${x.color} ${x.pos}%`)
                .join(",")})`,
            }}
            aria-hidden="true"
            onPointerMove={moveStop}
            onPointerUp={endStop}
            onPointerCancel={endStop}
          >
            {stops.map((x, i) => (
              <i key={i} style={{ left: `${x.pos}%` }} onPointerDown={startStop(i)}>
                <em style={{ background: x.color }} />
              </i>
            ))}
          </div>
          <ul className="md-stoplist" aria-label="Colour stops">
            {stops.map((x, i) => (
              <li key={i}>
                <span className="md-stopcolor">
                  <Color
                    value={x.color}
                    label={`Stop ${i + 1}`}
                    onChange={(color) =>
                      setStops(stops.map((y, j) => (j === i ? { ...y, color } : y)))
                    }
                  />
                </span>
                <span className="md-stoppos">
                  <TextField
                    label={`Stop ${i + 1} position, percent`}
                    hideLabel
                    size="small"
                    type="number"
                    input={{ min: 0, max: 100 }}
                    value={String(x.pos)}
                    onChange={(v) =>
                      setStops(
                        stops.map((y, j) =>
                          j === i ? { ...y, pos: Math.min(100, Math.max(0, Number(v) || 0)) } : y,
                        ),
                      )
                    }
                  />
                </span>
                <span className="md-muted">%</span>
                {stops.length > 2 && (
                  <IconButton
                    size="small"
                    label={`Remove stop ${i + 1}`}
                    onPress={() => setStops(stops.filter((_, j) => j !== i))}
                  >
                    <CloseIcon />
                  </IconButton>
                )}
              </li>
            ))}
          </ul>
          {stops.length < 8 && (
            <div className="md-addstop">
              <Button
                onPress={() =>
                  setStops([...stops, { color: stops[stops.length - 1]!.color, pos: 100 }])
                }
              >
                + Stop
              </Button>
            </div>
          )}
        </>
      )}
      {fill.mode === "linear" && (
        <label className="md-angle md-centre">
          <span
            className="md-dial"
            style={{ ["--a" as string]: `${fill.angle}deg` }}
            aria-hidden="true"
          >
            <i />
          </span>
          <span className="md-angnum">
            <TextField
              label="Angle in degrees"
              hideLabel
              size="small"
              type="number"
              value={String(fill.angle)}
              onChange={(v) =>
                onChange({ ...fill, angle: ((Math.round(Number(v)) % 360) + 360) % 360 })
              }
            />
          </span>
          <span className="md-muted">degrees</span>
        </label>
      )}
      {fill.mode === "radial" && (
        <div className="md-angle md-centre">
          <span className="md-muted">Centre</span>
          <Segmented
            compact
            label="Gradient centre"
            value={fill.center}
            onChange={(center) => onChange({ ...fill, center })}
            options={(["middle", "top", "corner"] as const).map((c) => ({
              value: c,
              label: c[0]!.toUpperCase() + c.slice(1),
            }))}
          />
        </div>
      )}
      {fill.mode === "mesh" && (
        <ul className="md-stoplist" aria-label="Corner colours">
          {fill.colors.map((c, i) => (
            <li key={i}>
              <Color
                value={c}
                label={`Mesh ${MESH_WHERE[i]}`}
                onChange={(v) =>
                  onChange({
                    mode: "mesh",
                    colors: fill.colors.map((x, j) => (j === i ? v : x)) as [
                      string,
                      string,
                      string,
                      string,
                    ],
                  })
                }
              />
              <span className="md-muted">{MESH_WHERE[i]}</span>
            </li>
          ))}
        </ul>
      )}
      {fill.mode !== "none" && (
        <p className="md-hint md-fillnote">Fills transparent areas and any canvas padding.</p>
      )}
    </section>
  );
}
