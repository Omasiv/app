import { createIcon } from "./createIcon";

export const SearchIcon = createIcon(
  "SearchIcon",
  <>
    <circle cx="11" cy="11" r="7" />
    <path d="M20 20l-4-4" />
  </>,
);

export const GridIcon = createIcon(
  "GridIcon",
  <path d="M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z" />,
);

export const ListIcon = createIcon("ListIcon", <path d="M4 6h16M4 12h16M4 18h16" />);

export const PlusIcon = createIcon("PlusIcon", <path d="M12 5v14M5 12h14" />);

export const CloseIcon = createIcon("CloseIcon", <path d="M6 6l12 12M18 6L6 18" />);

export const CheckIcon = createIcon("CheckIcon", <path d="M5 12l5 5 9-10" />);

export const TrashIcon = createIcon(
  "TrashIcon",
  <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />,
);

export const RefreshIcon = createIcon(
  "RefreshIcon",
  <path d="M20 12a8 8 0 0 1-14.3 4.9M4 12a8 8 0 0 1 14.3-4.9M18.5 3v4.5H14M5.5 21v-4.5H10" />,
);

export const WarnIcon = createIcon(
  "WarnIcon",
  <>
    <path d="M12 3l10 18H2z" />
    <path d="M12 10v4M12 17.5v.5" />
  </>,
);

export const InfoIcon = createIcon(
  "InfoIcon",
  <>
    <circle cx="12" cy="12" r="9" />
    <path d="M12 8v5M12 16.5v.5" />
  </>,
);

export const ChevronLeftIcon = createIcon("ChevronLeftIcon", <path d="M15 6l-6 6 6 6" />);

export const ChevronRightIcon = createIcon("ChevronRightIcon", <path d="M9 6l6 6-6 6" />);

export const ChevronDownIcon = createIcon("ChevronDownIcon", <path d="M6 9l6 6 6-6" />);

export const ChevronUpIcon = createIcon("ChevronUpIcon", <path d="M6 15l6-6 6 6" />);

export const ChevronsUpDownIcon = createIcon(
  "ChevronsUpDownIcon",
  <path d="M7 9l5-5 5 5M7 15l5 5 5-5" />,
);

export const ArrowUpIcon = createIcon("ArrowUpIcon", <path d="M12 19V5M6 11l6-6 6 6" />);

export const ArrowDownIcon = createIcon("ArrowDownIcon", <path d="M12 5v14M6 13l6 6 6-6" />);

export const SidebarIcon = createIcon(
  "SidebarIcon",
  <>
    <rect x="3" y="4" width="18" height="16" rx="2.5" />
    <line x1="9" y1="4" x2="9" y2="20" />
  </>,
);

export const FolderIcon = createIcon("FolderIcon", <path d="M3 6h6l2 2h10v11H3z" />);

export const FileIcon = createIcon(
  "FileIcon",
  <>
    <path d="M6 3h9l4 4v14H6z" />
    <path d="M15 3v4h4" />
  </>,
);

export const StarIcon = createIcon(
  "StarIcon",
  <path d="M12 3l2.6 5.6 6.1.7-4.5 4.2 1.2 6L12 16.6 6.6 19.5l1.2-6L3.3 9.3l6.1-.7z" />,
);

export const BoltIcon = createIcon("BoltIcon", <path d="M13 3L5 14h6l-1 7 8-11h-6z" />);

export const CloudIcon = createIcon(
  "CloudIcon",
  <path d="M7 18a5 5 0 0 1-.6-10A6 6 0 0 1 18 9a4.5 4.5 0 0 1-.5 9z" />,
);

export const MoreVerticalIcon = createIcon(
  "MoreVerticalIcon",
  <>
    <circle cx="12" cy="5" r="1.25" fill="currentColor" stroke="none" />
    <circle cx="12" cy="12" r="1.25" fill="currentColor" stroke="none" />
    <circle cx="12" cy="19" r="1.25" fill="currentColor" stroke="none" />
  </>,
);
