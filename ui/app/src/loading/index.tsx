// Loading states, one look across the app (styles in styles/loading.css):
//  - Spinner: when there is nothing to sketch (a dropdown, a button, a one-line wait).
//  - Skeleton and the layout skeletons: when structured data is on its way, so the screen keeps
//    its shape and nothing jumps when it arrives.
//  - Busy: a button's label while it works, with a spinner in front.
import type { CSSProperties, ReactNode } from "react";

/** A small ring. With a label it is announced as a status; without, it is decoration. */
export function Spinner({ label, size = 12 }: { label?: string; size?: number }) {
  const style = { "--pl-size": `${size}px` } as CSSProperties;
  return label ? (
    <span className="pl-spin" role="status" aria-label={label} style={style} />
  ) : (
    <span className="pl-spin" aria-hidden="true" style={style} />
  );
}

/** A spinner with a line of text beside it, for a wait with nothing to sketch. */
export function LoadingLine({ children = "Loading…" }: { children?: ReactNode }) {
  return (
    <p className="pl-line" role="status">
      <Spinner />
      <span>{children}</span>
    </p>
  );
}

/** A button's label while it works: a spinner, then the busy text. */
export function Busy({
  busy,
  label,
  busyLabel,
}: {
  busy: boolean;
  label: ReactNode;
  busyLabel: ReactNode;
}) {
  return busy ? (
    <span className="pl-busy">
      <Spinner />
      {busyLabel}
    </span>
  ) : (
    <>{label}</>
  );
}

/** One shimmering bar or block. w and h are CSS lengths (numbers are px). */
export function Skeleton({
  w = "100%",
  h = 10,
  r,
  className,
}: {
  w?: number | string;
  h?: number | string;
  r?: number | string;
  className?: string;
}) {
  return (
    <span
      className={`pl-skel${className ? ` ${className}` : ""}`}
      aria-hidden="true"
      style={{ width: w, height: h, borderRadius: r }}
    />
  );
}

/** Widths that look like text: varied but stable between renders. */
const widthAt = (i: number, min = 45, spread = 45) => `${min + ((i * 37) % spread)}%`;

/** The wrapper every layout skeleton uses: one status for screen readers, the shapes hidden. */
function Shell({
  label,
  className,
  children,
}: {
  label: string;
  className: string;
  children: ReactNode;
}) {
  return (
    <div className={`pl-shell ${className}`} role="status" aria-busy="true" aria-label={label}>
      {children}
    </div>
  );
}

/** A paragraph of text lines. */
export function SkelLines({ n = 3, label = "Loading" }: { n?: number; label?: string }) {
  return (
    <Shell label={label} className="pl-lines">
      {Array.from({ length: n }, (_, i) => (
        <Skeleton key={i} w={i === n - 1 ? "55%" : widthAt(i, 75, 25)} />
      ))}
    </Shell>
  );
}

/** List rows: an optional tile, a title and a sub-line, an optional trailing pill. */
export function SkelRows({
  n = 5,
  label = "Loading",
  tile = false,
  trail = false,
}: {
  n?: number;
  label?: string;
  tile?: boolean;
  trail?: boolean;
}) {
  return (
    <Shell label={label} className="pl-rows">
      {Array.from({ length: n }, (_, i) => (
        <div className="pl-row" key={i}>
          {tile && <Skeleton w={28} h={28} r={8} />}
          <span className="pl-row-main">
            <Skeleton w={widthAt(i, 35, 35)} h={11} />
            <Skeleton w={widthAt(i + 2, 20, 30)} h={8} />
          </span>
          {trail && <Skeleton w={64} h={22} r={11} />}
        </div>
      ))}
    </Shell>
  );
}

/** Labelled fields: a short label over an input-sized block. */
export function SkelForm({ n = 4, label = "Loading" }: { n?: number; label?: string }) {
  return (
    <Shell label={label} className="pl-form">
      {Array.from({ length: n }, (_, i) => (
        <div className="pl-field" key={i}>
          <Skeleton w={widthAt(i, 18, 18)} h={9} />
          <Skeleton h={30} r={8} />
        </div>
      ))}
    </Shell>
  );
}

/** A settings page: sections, each a heading, a line of help and rows between hairlines. */
export function SkelSettings({
  sections = 2,
  rows = 3,
  label = "Loading settings",
}: {
  sections?: number;
  rows?: number;
  label?: string;
}) {
  return (
    <Shell label={label} className="pl-settings">
      {Array.from({ length: sections }, (_, s) => (
        <section className="pl-sec" key={s}>
          <Skeleton w={widthAt(s, 18, 14)} h={13} />
          <Skeleton w={widthAt(s + 1, 40, 25)} h={9} />
          <div className="pl-group">
            {Array.from({ length: rows }, (_, i) => (
              <div className="pl-row" key={i}>
                <span className="pl-row-main">
                  <Skeleton w={widthAt(i + s, 25, 25)} h={11} />
                  <Skeleton w={widthAt(i + s + 3, 40, 30)} h={8} />
                </span>
                <Skeleton w={120} h={28} r={8} />
              </div>
            ))}
          </div>
        </section>
      ))}
    </Shell>
  );
}

/** The entry editor, a writing page: a title, a line of facts and the body in one column. */
export function SkelEditor({ label = "Loading the entry" }: { label?: string }) {
  return (
    <Shell label={label} className="pl-editor">
      <div className="pl-editor-page">
        <Skeleton w="62%" h={30} r={6} />
        <Skeleton w="28%" h={9} />
        <div className="pl-editor-body">
          {Array.from({ length: 10 }, (_, i) => (
            <Skeleton key={i} w={i % 5 === 4 ? "40%" : widthAt(i, 70, 30)} />
          ))}
        </div>
      </div>
    </Shell>
  );
}

/** Two panes divided by a hairline: a list on the left, an open item on the right (Reader, Library). */
export function SkelSplit({ label = "Loading" }: { label?: string }) {
  return (
    <Shell label={label} className="pl-split">
      <div className="pl-split-side">
        {Array.from({ length: 7 }, (_, i) => (
          <div className="pl-row pl-row-tall" key={i}>
            <span className="pl-row-main">
              <Skeleton w={widthAt(i + 1, 55, 35)} h={12} />
              <Skeleton w={widthAt(i, 25, 30)} h={8} />
            </span>
          </div>
        ))}
      </div>
      <div className="pl-split-main">
        <Skeleton w="55%" h={24} r={6} />
        <Skeleton w="30%" h={9} />
        <div className="pl-editor-body">
          {Array.from({ length: 8 }, (_, i) => (
            <Skeleton key={i} w={i % 4 === 3 ? "45%" : widthAt(i, 70, 30)} />
          ))}
        </div>
      </div>
    </Shell>
  );
}
