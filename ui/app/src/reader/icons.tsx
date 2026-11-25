const PATHS = {
  globe:
    "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3z",
  text: "M5 6h14M5 10h14M5 14h14M5 18h9",
  rss: "M5 11a8 8 0 0 1 8 8M5 5a14 14 0 0 1 14 14M6 18h.01",
  search: "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM20 20l-4-4",
  check: "M5 12l5 5 9-10",
  refresh: "M20 12a8 8 0 0 1-14 5.3M4 12a8 8 0 0 1 14-5.3M18 3v4h-4M6 21v-4h4",
  plus: "M12 5v14M5 12h14",
  close: "M6 6l12 12M18 6L6 18",
  open: "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6",
  star: "M12 3l2.8 5.8 6.2.9-4.5 4.4 1 6.2L12 17.4 6.5 20.3l1-6.2L3 9.7l6.2-.9z",
  reply: "M9 7L4 12l5 5M4 12h10a6 6 0 0 1 6 6v1",
  like: "M12 20s-8-4.7-8-11a4.5 4.5 0 0 1 8-2.8A4.5 4.5 0 0 1 20 9c0 6.3-8 11-8 11z",
  bookmark: "M6 3h12v18l-6-4-6 4z",
  quote: "M4 20h4L19 9l-4-4L4 16z",
  warn: "M12 3l10 18H2zM12 10v4M12 17.5v.5",
  mail: "M4 6h16v12H4zM4 7l8 6 8-6",
  sliders: "M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0M14 4v4M8 10v4M16 16v4",
  link: "M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1",
  folder: "M3 6h6l2 2h10v11H3z",
  library: "M5 4h4v16H5zM11 4h4v16h-4zM17 6l3 .8-3.5 13.2-3-.8",
  bluesky:
    "M12 12C10.5 9 7.5 5.500 5 4.500 3 3.700 3 5 3 6.300c0 1 .5 4.500 1 5.200.7 1 2.500 1.300 4 1.100-2.500.5-3.200 2.300-1.500 4 2.600 2.600 4-1 4.500-2.200.5 1.200 1.900 4.800 4.500 2.200 1.700-1.700 1-3.500-1.500-4 1.500.2 3.300-.1 4-1.100.5-.7 1-4.200 1-5.200C21 5 21 3.700 19 4.500c-2.500 1-5.500 4.500-7 7.500z",
  standard: "M6 3h9l4 4v14H6zM14 3v5h5M9 12h7M9 15h7M9 18h4",
  device: "M4 5h16v11H4zM2 19h20",
  comment: "M4 5h16v11H9l-5 4z",
  play: "M7 4l13 8-13 8z",
  pause: "M8 5v14M16 5v14",
  skip: "M6 5l9 7-9 7zM18 5v14",
  back15: "M4 12a8 8 0 1 0 3-6.2M4 4v5h5",
  fwd30: "M20 12a8 8 0 1 1-3-6.2M20 4v5h-5",
  headphones: "M4 15v-3a8 8 0 0 1 16 0v3M4 15h3v5H5a1 1 0 0 1-1-1zM20 15h-3v5h2a1 1 0 0 0 1-1z",
  list: "M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01",
  copy: "M9 9h11v11H9zM5 15V4h11",
  trash: "M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3",
  paste: "M9 4h6v3H9zM7 5H5v16h14V5h-2M9 12h6M9 16h4",
  prev: "M15 6l-6 6 6 6",
  next: "M9 6l6 6-6 6",
  expand: "M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5",
  shrink: "M9 4v5H4M15 4v5h5M9 20v-5H4M15 20v-5h5",
} as const;

export type IconName = keyof typeof PATHS;

/** A small stroked icon from the design's set; decorative unless it has a label. */
export function Icon({ name, label }: { name: IconName; label?: string }) {
  return (
    <svg
      className="ctl-svg"
      viewBox="0 0 24 24"
      aria-hidden={label ? undefined : true}
      aria-label={label}
      role={label ? "img" : undefined}
    >
      <path d={PATHS[name]} />
    </svg>
  );
}
