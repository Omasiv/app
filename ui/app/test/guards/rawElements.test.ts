import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative, sep } from "node:path";
import { describe, expect, it } from "vitest";

/*
 * Raw-element guard: screens build from ui/components (AGENTS.md section 3), so a raw <button>,
 * <input>, dialog, window key listener or onKeyDown in a screen is a sign that a piece is
 * missing. Missing pieces are added to ui/components (with a test and a gallery entry), not
 * hand-rolled in the screen.
 *
 * This test counts those patterns in every .tsx under ui/app/src and ui/editor/src (except the
 * custom surfaces in EXCLUDED: canvases and CodeMirror internals) and compares each count with
 * its allowance in ALLOWED. It fails when:
 *   - a file has more of a pattern than it is allowed (a new raw element: use the library);
 *   - a file has a new file with any raw element that is not in ALLOWED;
 *   - a file has fewer than it is allowed (lower the number in ALLOWED, so it ratchets down);
 *   - an entry in ALLOWED names a file that no longer exists or is excluded.
 *
 * To update after migrating a screen: run the test, lower each reported number to the new count
 * (or delete the entry when it reaches 0), and commit. Never raise a number to make the test
 * pass; a new piece of raw markup belongs in ui/components.
 */

/** The repository root: the nearest folder above the working directory with the pnpm workspace. */
function findRoot(from: string): string {
  for (let dir = from; ; dir = dirname(dir)) {
    if (existsSync(join(dir, "pnpm-workspace.yaml"))) return dir;
    if (dirname(dir) === dir)
      throw new Error("No pnpm-workspace.yaml above the working directory.");
  }
}

const ROOT = findRoot(process.cwd());
const SCANNED_DIRS = ["ui/app/src", "ui/editor/src"];

const PATTERNS = {
  button: "<button",
  input: "<input",
  textarea: "<textarea",
  select: "<select",
  dialog: 'role="dialog"',
  alertdialog: 'role="alertdialog"',
  keydownListener: 'addEventListener("keydown"',
  onKeyDown: "onKeyDown",
} as const;
type Pattern = keyof typeof PATTERNS;

/** Custom surfaces that are not screen pieces: the map canvas, the image canvas, CodeMirror. */
const EXCLUDED: RegExp[] = [
  /^ui\/app\/src\/maps\/MapCanvas\.tsx$/,
  /^ui\/app\/src\/maps\/MapShapes\.tsx$/,
  /^ui\/app\/src\/media\/LiveCanvas\.tsx$/,
  /^ui\/editor\/src\/editor\//,
];

/** The most each file may have of each pattern. Ratchets down only. */
const ALLOWED: Record<string, Partial<Record<Pattern, number>>> = {
  "ui/app/src/content/DeployStatus.tsx": { button: 1, dialog: 1 },
  "ui/app/src/content/DevtoPost.tsx": { textarea: 1 },
  "ui/app/src/content/EntryHistory.tsx": { button: 1 },
  "ui/app/src/content/EntryList.tsx": { button: 1, input: 2 },
  "ui/app/src/content/EntryScreen.tsx": { button: 1, input: 1, onKeyDown: 1 },
  "ui/app/src/content/FediversePost.tsx": { textarea: 1 },
  "ui/app/src/content/MicropubPost.tsx": { textarea: 1 },
  "ui/app/src/content/NewEntry.tsx": { input: 2 },
  "ui/app/src/content/list/BulkFlow.tsx": { input: 1 },
  "ui/app/src/content/list/EntryCard.tsx": { button: 1 },
  "ui/app/src/content/list/FilterBar.tsx": { input: 3 },
  "ui/app/src/content/panel/LinksPanel.tsx": { button: 1 },
  "ui/app/src/content/panel/PreviewTab.tsx": { button: 2 },
  "ui/app/src/crosspost/CrossPostCards.tsx": { button: 1 },
  "ui/app/src/crosspost/CrossPublishRows.tsx": { textarea: 1 },
  "ui/app/src/deploys/Deploys.tsx": { button: 1 },
  "ui/app/src/drafts/Drafts.tsx": { button: 1 },
  "ui/app/src/health/Health.tsx": { button: 2 },
  "ui/app/src/health/PointTo.tsx": { button: 1 },
  "ui/app/src/held/HeldDialog.tsx": { button: 1, alertdialog: 1 },
  "ui/app/src/held/HeldPill.tsx": { button: 1 },
  "ui/app/src/home/ActivityCard.tsx": { button: 1 },
  "ui/app/src/home/ActivityPane.tsx": { button: 2 },
  "ui/app/src/home/SitesPane.tsx": { input: 1, onKeyDown: 2 },
  "ui/app/src/library/LibraryScreen.tsx": { button: 3, input: 1 },
  "ui/app/src/library/LibrarySetup.tsx": { button: 1 },
  "ui/app/src/library/LibrarySync.tsx": { input: 2 },
  "ui/app/src/library/SavedItemView.tsx": { textarea: 1 },
  "ui/app/src/maps/MapDisplayPanel.tsx": { dialog: 1 },
  "ui/app/src/maps/MapFilterPanel.tsx": { dialog: 1 },
  "ui/app/src/maps/MapToolbox.tsx": { button: 1, onKeyDown: 1 },
  "ui/app/src/media/BackgroundControl.tsx": { button: 1, input: 4 },
  "ui/app/src/media/ImageEditor.tsx": {
    button: 1,
    input: 6,
    dialog: 1,
    alertdialog: 1,
    onKeyDown: 1,
  },
  "ui/app/src/media/MediaDetail.tsx": { button: 1 },
  "ui/app/src/media/MediaGrid.tsx": { button: 1 },
  "ui/app/src/media/MediaLibrary.tsx": {
    button: 3,
    input: 4,
    dialog: 1,
    keydownListener: 2,
  },
  "ui/app/src/media/MediaMetadataFields.tsx": { button: 1, textarea: 1 },
  "ui/app/src/media/MediaPicker.tsx": { button: 2, input: 1 },
  "ui/app/src/media/UploadFlow.tsx": { input: 1 },
  "ui/app/src/notes/CapturePanel.tsx": { input: 1 },
  "ui/app/src/notes/NoteEditor.tsx": { input: 1 },
  "ui/app/src/onboarding/AddSiteFlow.tsx": { button: 2, onKeyDown: 1 },
  "ui/app/src/onboarding/AddSiteProvider.tsx": { dialog: 1 },
  "ui/app/src/outbox/OutboxPill.tsx": { button: 1 },
  "ui/app/src/overview/StatTile.tsx": { button: 1 },
  "ui/app/src/reader/AddFeed.tsx": { input: 1, onKeyDown: 1 },
  "ui/app/src/reader/ExploreScreen.tsx": { button: 2, input: 3 },
  "ui/app/src/reader/FloatingPlayer.tsx": { button: 1 },
  "ui/app/src/reader/HNDiscussion.tsx": { button: 1 },
  "ui/app/src/reader/ManageFeeds.tsx": { button: 1, input: 4, textarea: 1 },
  "ui/app/src/reader/QuoteSaver.tsx": { button: 2, textarea: 1, onKeyDown: 1 },
  "ui/app/src/reader/QuotesDrawer.tsx": { button: 1 },
  "ui/app/src/reader/Reactions.tsx": { textarea: 1 },
  "ui/app/src/reader/ReaderScreen.tsx": { input: 1, onKeyDown: 1 },
  "ui/app/src/reader/ReadingMenu.tsx": { dialog: 1 },
  "ui/app/src/settings/AccountSection.tsx": { input: 2 },
  "ui/app/src/settings/Collections.tsx": { button: 7, input: 10 },
  "ui/app/src/settings/CrossPostPanel.tsx": { button: 2, input: 1, textarea: 1 },
  "ui/app/src/settings/CrossPostSettings.tsx": { button: 1 },
  "ui/app/src/settings/DeployCheck.tsx": { input: 2 },
  "ui/app/src/settings/DeployHost.tsx": { input: 3 },
  "ui/app/src/settings/DestRow.tsx": { button: 1 },
  "ui/app/src/settings/DevtoIdentities.tsx": { input: 2 },
  "ui/app/src/settings/FieldRules.tsx": { input: 5 },
  "ui/app/src/settings/GitIdentities.tsx": { input: 3 },
  "ui/app/src/settings/MediaSettings.tsx": { button: 5, input: 8 },
  "ui/app/src/settings/MicropubIdentities.tsx": { input: 2 },
  "ui/app/src/settings/OpenWeb.tsx": { button: 1 },
  "ui/app/src/settings/RepositorySettings.tsx": { button: 2 },
  "ui/app/src/settings/SaveHistory.tsx": { input: 1 },
  "ui/app/src/settings/SiteIdentity.tsx": { input: 1, onKeyDown: 1 },
  "ui/app/src/settings/StandardSitePanel.tsx": { input: 4 },
  "ui/app/src/settings/StorageForm.tsx": { input: 5 },
  "ui/app/src/settings/StorageIdentities.tsx": { input: 6 },
  "ui/app/src/settings/SyncSettings.tsx": { input: 1 },
  "ui/app/src/shell/Header.tsx": { button: 2 },
  "ui/app/src/shell/Sidebar.tsx": { button: 2 },
  "ui/app/src/taxonomy/Taxonomies.tsx": { input: 2 },
  "ui/app/src/taxonomy/TermTable.tsx": { button: 2 },
  "ui/editor/src/livepreview/LivePreview.tsx": { button: 2 },
  "ui/editor/src/livepreview/PreviewFrame.tsx": { button: 1 },
  "ui/editor/src/livepreview/PreviewLimits.tsx": { button: 3 },
  "ui/editor/src/livepreview/PreviewMissing.tsx": { button: 3 },
  "ui/editor/src/outline/OutlinePanel.tsx": { button: 1 },
  "ui/editor/src/outline/OutlineRail.tsx": { button: 1 },
  "ui/editor/src/references/ReferencePicker.tsx": {
    button: 10,
    input: 1,
    textarea: 1,
    dialog: 1,
    onKeyDown: 1,
  },
};

function walk(dir: string, out: string[]): string[] {
  for (const name of readdirSync(dir)) {
    const full = join(dir, name);
    if (statSync(full).isDirectory()) walk(full, out);
    else if (name.endsWith(".tsx")) out.push(full);
  }
  return out;
}

const rel = (full: string) => relative(ROOT, full).split(sep).join("/");

/** Counts of every pattern in each scanned file (zeros included), keyed by repo-relative path. */
function scan(): Map<string, Record<Pattern, number>> {
  const counts = new Map<string, Record<Pattern, number>>();
  for (const dir of SCANNED_DIRS) {
    for (const file of walk(join(ROOT, dir), [])) {
      const path = rel(file);
      if (EXCLUDED.some((re) => re.test(path))) continue;
      const text = readFileSync(file, "utf8");
      const row = {} as Record<Pattern, number>;
      for (const key of Object.keys(PATTERNS) as Pattern[])
        row[key] = text.split(PATTERNS[key]).length - 1;
      counts.set(path, row);
    }
  }
  return counts;
}

describe("raw elements in screens", () => {
  const counts = scan();

  it("no screen has more raw elements than its allowance, and new files start at zero", () => {
    const problems: string[] = [];
    for (const [path, row] of counts) {
      const allowed = ALLOWED[path] ?? {};
      for (const key of Object.keys(PATTERNS) as Pattern[]) {
        const have = row[key];
        const may = allowed[key] ?? 0;
        if (have > may)
          problems.push(
            `${path}: ${have} x ${PATTERNS[key]} (allowed ${may}). Use the piece in ui/components instead.`,
          );
      }
    }
    expect(problems).toEqual([]);
  });

  it("allowances only go down: lower any number the file no longer reaches", () => {
    const problems: string[] = [];
    for (const [path, allowed] of Object.entries(ALLOWED)) {
      const row = counts.get(path);
      if (!row) {
        problems.push(`${path}: listed, but not scanned (deleted or excluded). Remove the entry.`);
        continue;
      }
      for (const key of Object.keys(allowed) as Pattern[]) {
        const may = allowed[key] ?? 0;
        if (row[key] < may)
          problems.push(
            `${path}: ${row[key]} x ${PATTERNS[key]} but allowed ${may}. Lower the number to ${row[key]}${row[key] === 0 ? " (or remove it)" : ""}.`,
          );
      }
    }
    expect(problems).toEqual([]);
  });
});
