import type { ReactNode } from "react";

/** A 16 px stroke icon of the map toolbox. Decorative: the button carries the name. */
function Icon({ children }: { children: ReactNode }) {
  return (
    <svg
      viewBox="0 0 16 16"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {children}
    </svg>
  );
}

export const SearchIcon = () => (
  <Icon>
    <circle cx="7" cy="7" r="4.5" />
    <path d="m10.5 10.5 3 3" />
  </Icon>
);

export const AddIcon = () => (
  <Icon>
    <path d="M8 3v10M3 8h10" />
  </Icon>
);

export const ConnectIcon = () => (
  <Icon>
    <circle cx="3.5" cy="12.5" r="1.8" />
    <circle cx="12.5" cy="3.5" r="1.8" />
    <path d="M5 11l6-6" />
  </Icon>
);

export const ZoomInIcon = () => (
  <Icon>
    <circle cx="7" cy="7" r="4.5" />
    <path d="M10.5 10.5L14 14M7 5v4M5 7h4" />
  </Icon>
);

export const ZoomOutIcon = () => (
  <Icon>
    <circle cx="7" cy="7" r="4.5" />
    <path d="M10.5 10.5L14 14M5 7h4" />
  </Icon>
);

export const FitIcon = () => (
  <Icon>
    <path d="M2.5 6V2.5H6M10 2.5h3.5V6M13.5 10v3.5H10M6 13.5H2.5V10" />
  </Icon>
);

export const RearrangeIcon = () => (
  <Icon>
    <circle cx="8" cy="8" r="1.6" />
    <circle cx="3" cy="3.5" r="1.3" />
    <circle cx="13" cy="4" r="1.3" />
    <circle cx="12" cy="13" r="1.3" />
    <path d="M4 4.3l2.8 2.5M11.8 5l-2.4 2.2M11 12l-1.9-2.8" />
  </Icon>
);

export const RefreshIcon = () => (
  <Icon>
    <path d="M13 8a5 5 0 1 1-1.6-3.7M13 2.5v3h-3" />
  </Icon>
);

export const PanelIcon = () => (
  <Icon>
    <rect x="2" y="3" width="12" height="10" rx="1.5" />
    <path d="M10 3v10" />
  </Icon>
);

export const ExportIcon = () => (
  <Icon>
    <path d="M8 2v8M5 5l3-3 3 3M3 10v3.5h10V10" />
  </Icon>
);

export const FilterIcon = () => (
  <Icon>
    <path d="M2 3h12l-4.5 5.5V13l-3-1.5V8.5z" />
  </Icon>
);

export const DisplayIcon = () => (
  <Icon>
    <path d="M2 4.5h7M12 4.5h2M2 11.5h2M7 11.5h7" />
    <circle cx="10.5" cy="4.5" r="1.5" />
    <circle cx="5.5" cy="11.5" r="1.5" />
  </Icon>
);
