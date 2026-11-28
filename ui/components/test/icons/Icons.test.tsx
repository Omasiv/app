import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import {
  ArrowDownIcon,
  ArrowUpIcon,
  BoltIcon,
  CheckIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronsUpDownIcon,
  ChevronUpIcon,
  CloseIcon,
  CloudIcon,
  FileIcon,
  FolderIcon,
  GridIcon,
  IconButton,
  InfoIcon,
  ListIcon,
  MoreVerticalIcon,
  PlusIcon,
  RefreshIcon,
  SearchIcon,
  SidebarIcon,
  StarIcon,
  WarnIcon,
} from "../../src";
import { renderThemed } from "../support/render";

const ALL_ICONS = [
  ["ArrowDownIcon", ArrowDownIcon],
  ["ArrowUpIcon", ArrowUpIcon],
  ["BoltIcon", BoltIcon],
  ["CheckIcon", CheckIcon],
  ["ChevronDownIcon", ChevronDownIcon],
  ["ChevronLeftIcon", ChevronLeftIcon],
  ["ChevronRightIcon", ChevronRightIcon],
  ["ChevronsUpDownIcon", ChevronsUpDownIcon],
  ["ChevronUpIcon", ChevronUpIcon],
  ["CloseIcon", CloseIcon],
  ["CloudIcon", CloudIcon],
  ["FileIcon", FileIcon],
  ["FolderIcon", FolderIcon],
  ["GridIcon", GridIcon],
  ["InfoIcon", InfoIcon],
  ["ListIcon", ListIcon],
  ["MoreVerticalIcon", MoreVerticalIcon],
  ["PlusIcon", PlusIcon],
  ["RefreshIcon", RefreshIcon],
  ["SearchIcon", SearchIcon],
  ["SidebarIcon", SidebarIcon],
  ["StarIcon", StarIcon],
  ["WarnIcon", WarnIcon],
] as const;

describe("Icons", () => {
  it("renders every icon with a uniform 24x24 viewBox and stroke-based attributes", () => {
    const { container } = renderThemed(
      <>
        {ALL_ICONS.map(([name, Icon]) => (
          <Icon key={name} />
        ))}
      </>,
    );
    const svgs = container.querySelectorAll("svg");
    expect(svgs).toHaveLength(ALL_ICONS.length);
    for (const svg of svgs) {
      expect(svg.getAttribute("viewBox")).toBe("0 0 24 24");
      expect(svg.getAttribute("width")).toBe("16");
      expect(svg.getAttribute("height")).toBe("16");
      expect(svg.getAttribute("fill")).toBe("none");
      expect(svg.getAttribute("stroke")).toBe("currentColor");
      expect(svg.getAttribute("aria-hidden")).toBe("true");
    }
  });

  it("supports accessible labels and custom sizes", () => {
    renderThemed(<WarnIcon size={20} label="Warning" />);
    const icon = screen.getByRole("img", { name: "Warning" });
    expect(icon.getAttribute("width")).toBe("20");
    expect(icon.getAttribute("height")).toBe("20");
    expect(icon.getAttribute("aria-hidden")).toBeNull();
  });

  it("is automatically sized by IconButton when no explicit size is given", () => {
    renderThemed(
      <>
        <IconButton label="Default">
          <GridIcon />
        </IconButton>
        <IconButton label="Small" size="small">
          <CloseIcon />
        </IconButton>
        <IconButton label="Explicit">
          <ListIcon size={18} />
        </IconButton>
      </>,
    );
    expect(
      screen.getByRole("button", { name: "Default" }).querySelector("svg")?.getAttribute("width"),
    ).toBe("16");
    expect(
      screen.getByRole("button", { name: "Small" }).querySelector("svg")?.getAttribute("width"),
    ).toBe("12");
    expect(
      screen.getByRole("button", { name: "Explicit" }).querySelector("svg")?.getAttribute("width"),
    ).toBe("18");
  });
});
