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

const HEX = /^#[0-9a-f]{6}$/i;

function Color({
  value,
  label,
  onChange,
}: {
  value: string;
  label: string;
  onChange(v: string): void;
}) {
  return (
    <span className="md-stopc">
      <input
        type="color"
        aria-label={label}
        value={HEX.test(value) ? value : "#000000"}
        onChange={(e) => onChange(e.target.value)}
      />
      <input
        className="md-hex"
        aria-label={`${label}, hex`}
        value={value}
        spellCheck={false}
        onChange={(e) => onChange(e.target.value)}
      />
    </span>
  );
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
  const presets = fill.mode === "none" ? [] : PRESETS[fill.mode];
  const current = presets.find((p) => sameFill(p.fill, fill));
  return (
    <section aria-label="Background">
      <h4>Background</h4>
      <div className="ss-seg" role="radiogroup" aria-label="Background type">
        {FILL_MODES.map((m) => (
          <button
            key={m}
            type="button"
            role="radio"
            aria-checked={fill.mode === m}
            className={fill.mode === m ? "on" : ""}
            onClick={() => setMode(m)}
          >
            {MODE_LABEL[m]}
          </button>
        ))}
      </div>
      {presets.length > 0 && (
        <div className="md-gpre" role="radiogroup" aria-label="Background presets">
          {presets.map((p) => (
            <button
              key={p.name}
              type="button"
              role="radio"
              aria-checked={sameFill(p.fill, fill)}
              aria-label={p.name}
              title={p.name}
              style={{ background: fillCss(p.fill) }}
              onClick={() => onChange(p.fill)}
            />
          ))}
        </div>
      )}
      {fill.mode !== "none" && <div className="md-gname">{current?.name ?? "Custom"}</div>}
      {fill.mode === "none" && (
        <p className="md-hint">
          Transparent areas stay transparent. JPEG has no transparency, so it goes on white.
        </p>
      )}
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
            className="md-stops"
            style={{
              background: `linear-gradient(90deg,${[...stops]
                .sort((a, b) => a.pos - b.pos)
                .map((x) => `${x.color} ${x.pos}%`)
                .join(",")})`,
            }}
            aria-hidden="true"
          >
            {stops.map((x, i) => (
              <i key={i} style={{ left: `${x.pos}%` }}>
                <em style={{ background: x.color }} />
              </i>
            ))}
          </div>
          <ul className="md-stoplist" aria-label="Colour stops">
            {stops.map((x, i) => (
              <li key={i}>
                <Color
                  value={x.color}
                  label={`Stop ${i + 1}`}
                  onChange={(color) =>
                    setStops(stops.map((y, j) => (j === i ? { ...y, color } : y)))
                  }
                />
                <input
                  className="md-pos"
                  type="number"
                  min={0}
                  max={100}
                  aria-label={`Stop ${i + 1} position, percent`}
                  value={x.pos}
                  onChange={(e) =>
                    setStops(
                      stops.map((y, j) =>
                        j === i
                          ? { ...y, pos: Math.min(100, Math.max(0, Number(e.target.value) || 0)) }
                          : y,
                      ),
                    )
                  }
                />
                <span className="md-muted">%</span>
                {stops.length > 2 && (
                  <button
                    type="button"
                    className="md-link"
                    aria-label={`Remove stop ${i + 1}`}
                    onClick={() => setStops(stops.filter((_, j) => j !== i))}
                  >
                    Remove
                  </button>
                )}
              </li>
            ))}
          </ul>
          {stops.length < 8 && (
            <button
              type="button"
              className="ctl-btn sm"
              onClick={() =>
                setStops([...stops, { color: stops[stops.length - 1]!.color, pos: 100 }])
              }
            >
              + Stop
            </button>
          )}
        </>
      )}
      {fill.mode === "linear" && (
        <label className="md-angle">
          <span
            className="md-dial"
            style={{ ["--a" as string]: `${fill.angle}deg` }}
            aria-hidden="true"
          >
            <i />
          </span>
          <input
            type="number"
            aria-label="Angle in degrees"
            value={fill.angle}
            onChange={(e) =>
              onChange({ ...fill, angle: ((Math.round(Number(e.target.value)) % 360) + 360) % 360 })
            }
          />
          <span className="md-muted">degrees</span>
        </label>
      )}
      {fill.mode === "radial" && (
        <div className="md-angle">
          <span className="md-muted">Centre</span>
          <div className="ss-seg" role="radiogroup" aria-label="Gradient centre">
            {(["middle", "top", "corner"] as const).map((c) => (
              <button
                key={c}
                type="button"
                role="radio"
                aria-checked={fill.center === c}
                className={fill.center === c ? "on" : ""}
                onClick={() => onChange({ ...fill, center: c })}
              >
                {c[0]!.toUpperCase() + c.slice(1)}
              </button>
            ))}
          </div>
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
        <p className="md-hint">Fills transparent areas and any canvas padding.</p>
      )}
    </section>
  );
}
