import { useRef, useState, type ReactNode } from "react";
import { CodeBlock } from "@omasiv/editor";
import type { ThemeMode } from "@omasiv/theme";
import { ThemeProvider, useThemeMode } from "@omasiv/theme/web";
import {
  Badge,
  StatusBadge,
  Button,
  Panel,
  Checkbox,
  CheckboxGroup,
  Chip,
  Field,
  Fab,
  ChangesBar,
  IconButton,
  RowButton,
  RowHeader,
  Segmented,
  SearchableSelect,
  Select,
  Slider,
  Progress,
  Cover,
  PosterButton,
  FloatingPanel,
  Lightbox,
  ContextMenu,
  Switch,
  Card,
  CardGrid,
  ColorField,
  TagInput,
  Tabs,
  OrderedList,
  PickList,
  StepBars,
  TextArea,
  TitleInput,
  FilePicker,
  MarkdownTextArea,
  RadioGroup,
  TextField,
  Tooltip,
  Dialog,
  DrawerPills,
  WritingFooter,
  Divider,
  Disclosure,
  Kbd,
  ShortcutField,
  ActionBar,
  Menu,
  NavItem,
  NavSection,
  Notice,
  ExpandPill,
  Pill,
  PillBar,
  PillBarDivider,
  Popover,
  SearchPill,
  Sheet,
  Sidebar,
  ToastProvider,
  Toolbar,
  useToast,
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
  TrashIcon,
  CloudIcon,
  FileIcon,
  FolderIcon,
  GridIcon,
  InfoIcon,
  ListIcon,
  MoreVerticalIcon,
  PlusIcon,
  RefreshIcon,
  SearchIcon,
  SidebarIcon,
  StarIcon,
  WarnIcon,
} from "@omasiv/components";
import { CommandProvider, useCommands } from "@omasiv/commands";
import { PaletteProvider, usePalette, usePaletteSource, type PaletteSource } from "@omasiv/palette";

/** Dev-only page showing every component (open /gallery.html under `pnpm dev`). */
export function Gallery() {
  return (
    <ThemeProvider>
      <ToastProvider>
        <CommandProvider>
          <PaletteProvider scope="Field Notes">
            <Page />
          </PaletteProvider>
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>
  );
}

const sampleEntries: PaletteSource = {
  id: "entries",
  title: "Entries",
  items: [
    {
      id: "1",
      title: "Writing in plain text, ten years on",
      subtitle: "Posts",
      badge: { state: "draft", label: "Draft" },
      run: () => {},
    },
    {
      id: "2",
      title: "Why my notes live in git",
      subtitle: "Posts",
      badge: { state: "published", label: "Published" },
      run: () => {},
    },
  ],
};
const sampleSites: PaletteSource = {
  id: "sites",
  title: "Sites",
  prefix: "@",
  emptyQuery: true,
  items: [{ id: "dr", title: "Darkroom", run: () => {} }],
};

/** Sample palette groups and a command for the gallery. */
function PaletteDemo() {
  const { toast } = useToast();
  useCommands([
    { id: "new", title: "New post", keys: "$mod+n", run: () => void toast({ title: "New post" }) },
  ]);
  usePaletteSource(sampleEntries);
  usePaletteSource(sampleSites);
  const { open } = usePalette();
  return <Button onPress={() => open()}>Command palette</Button>;
}

// The action bar floats at the bottom of the window, so it is shown on demand.
function GalleryActionBar() {
  const [on, setOn] = useState(false);
  return (
    <>
      <Button onPress={() => setOn(!on)}>{on ? "Hide action bar" : "Show action bar"}</Button>
      {on && (
        <ActionBar label="Selection" lead="3 selected">
          <Button>Tag</Button>
          <Button variant="danger">Delete</Button>
          <Button variant="primary">Publish 3</Button>
          <Button variant="ghost" onPress={() => setOn(false)}>
            Clear <Kbd>esc</Kbd>
          </Button>
        </ActionBar>
      )}
    </>
  );
}

function GallerySheet() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onPress={() => setOpen(true)}>Open sheet</Button>
      <Sheet
        open={open}
        onOpenChange={setOpen}
        title="Edit Posts"
        description="content/posts"
        hint="Saving commits the settings file."
        actions={
          <Button variant="primary" onPress={() => setOpen(false)}>
            Done
          </Button>
        }
      >
        <p style={{ padding: 16 }}>The sheet's body scrolls; the header and footer stay put.</p>
      </Sheet>
    </>
  );
}

function GalleryFullDialog() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onPress={() => setOpen(true)}>Open full-screen dialog</Button>
      <Dialog open={open} onOpenChange={setOpen} size="full" title="Edit photo.jpg">
        <div style={{ padding: 16 }}>
          <Button onPress={() => setOpen(false)}>Close</Button>
        </div>
      </Dialog>
    </>
  );
}

function GalleryPicking() {
  const [site, setSite] = useState("");
  return (
    <div style={{ display: "grid", gap: 16, maxWidth: 420 }}>
      <StepBars steps={["Destination", "Fields", "Media & review"]} at={1} />
      <PickList
        label="Sites"
        value={site}
        onChange={setSite}
        items={[
          { value: "blog", label: "Blog", detail: "main" },
          { value: "docs", label: "Docs", detail: "main" },
          { value: "notes", label: "Notes", detail: "work" },
        ]}
      />
    </div>
  );
}

function GalleryTabs() {
  const [v, setV] = useState("general");
  const [section, setSection] = useState("saved");
  return (
    <>
      <div style={{ maxWidth: 320 }}>
        <Tabs
          id="gallery-tabs"
          label="Settings sections"
          value={v}
          onChange={setV}
          tabs={[
            { value: "general", label: "General" },
            { value: "collections", label: "Collections", count: 4 },
            { value: "media", label: "Media" },
            { value: "deploy", label: "Deploy" },
            { value: "publishing", label: "Publishing" },
            { value: "feed", label: "Feed" },
            { value: "seo", label: "SEO" },
          ]}
        />
      </div>
      <Tabs
        id="gallery-library-tabs"
        label="Library sections"
        value={section}
        onChange={setSection}
        navigation
        tabs={[
          { value: "saved", label: "Saved" },
          { value: "notes", label: "Notes" },
        ]}
      />
    </>
  );
}

function GalleryDrawerPills() {
  const [preview, setPreview] = useState(false);
  return (
    <DrawerPills
      pills={[
        {
          icon: "preview",
          label: "Preview",
          title: "Show or hide the preview",
          open: preview,
          onToggle: () => setPreview((value) => !value),
        },
      ]}
    />
  );
}

function GalleryWritingFooter() {
  return (
    <div style={{ position: "relative", minHeight: 120, flex: "1 1 240px" }}>
      <WritingFooter status="Saved">
        <GalleryDrawerPills />
      </WritingFooter>
    </div>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section style={{ display: "flex", flexDirection: "column", gap: 10 }}>
      <h2 style={{ margin: 0, fontSize: 13, color: "var(--faint)" }}>{title}</h2>
      <div style={{ display: "flex", flexWrap: "wrap", gap: 10, alignItems: "center" }}>
        {children}
      </div>
    </section>
  );
}

function Page() {
  const { mode, setMode } = useThemeMode();
  const { toast } = useToast();
  const [q, setQ] = useState("");
  const [sel, setSel] = useState("Field Notes");
  const [dialog, setDialog] = useState<"" | "plain" | "alert" | "confirm">("");
  return (
    <div style={{ display: "flex", minHeight: "100vh", background: "var(--panel)" }}>
      <div style={{ width: 240 }}>
        <Sidebar label="Sites">
          <NavSection title="Library">
            <NavItem label="Home" selected={sel === "Home"} onPress={() => setSel("Home")} />
            <NavItem
              label="Saved"
              count={24}
              selected={sel === "Saved"}
              onPress={() => setSel("Saved")}
            />
          </NavSection>
          <NavSection title="Sites">
            <NavItem
              label="Field Notes"
              count={12}
              selected={sel === "Field Notes"}
              onPress={() => setSel("Field Notes")}
            />
            <NavItem
              label="Darkroom"
              selected={sel === "Darkroom"}
              onPress={() => setSel("Darkroom")}
            />
          </NavSection>
        </Sidebar>
      </div>
      <main style={{ flex: 1, display: "flex", flexDirection: "column", gap: 24, padding: 16 }}>
        <Toolbar
          title="Components"
          trailing={
            <select
              aria-label="Theme"
              value={mode}
              onChange={(e) => setMode(e.target.value as ThemeMode)}
            >
              <option value="system">System</option>
              <option value="light">Light</option>
              <option value="dark">Dark</option>
            </select>
          }
        />
        <Section title="Step bars and pick list">
          <GalleryPicking />
        </Section>
        <Section title="Form">
          <FormSamples />
        </Section>
        <Section title="Buttons">
          <Button>Default</Button>
          <Button variant="primary">Primary</Button>
          <Button variant="danger">Delete</Button>
          <Button variant="ghost">Ghost</Button>
          <Button size="small">Small</Button>
          <Button size="row">Row (28)</Button>
          <Button aria-expanded>Open (expanded)</Button>
          <Button aria-pressed>Pressed</Button>
          <Button disabled>Disabled</Button>
          <Button variant="link">Link</Button>
          <Button variant="heading">Heading</Button>
          <Chip pressed count={12}>
            Not used anywhere
          </Chip>
          <Chip tone="danger" count={2}>
            Missing
          </Chip>
          <Chip tone="warn" count={4}>
            Too large
          </Chip>
          <Chip expanded={false}>+ State</Chip>
          <GalleryTabs />
          <GalleryDrawerPills />
          <GalleryActionBar />
          <GallerySheet />
          <div style={{ width: 320 }}>
            <span>Needs attention</span>
            <Divider />
            <span>Other sites</span>
            <Divider inset={16} />
          </div>
          <div style={{ display: "flex", height: 48, gap: 12 }}>
            <span>Sidebar</span>
            <Divider orientation="vertical" />
            <span>Main</span>
          </div>
          <GalleryFullDialog />
          <Menu
            label="More actions"
            items={[
              { label: "Rename", onSelect: () => {} },
              { label: "Duplicate", onSelect: () => {}, disabled: true, title: "Save first" },
              { label: "Delete", onSelect: () => {}, danger: true },
            ]}
          />
          <Menu
            label="Mark read"
            trigger="Mark read"
            items={[
              { label: "Older than a day", onSelect: () => {} },
              { label: "Everything here", onSelect: () => {} },
            ]}
          />
          <IconButton label="Close">✕</IconButton>
          <IconButton label="Remove (field height)" size="field">
            ✕
          </IconButton>
          <IconButton label="Focus mode" pressed>
            ◎
          </IconButton>
          <IconButton label="Cancel" size="pill" tone="filled">
            ✕
          </IconButton>
          <IconButton label="Done" size="pill" tone="primary">
            ✓
          </IconButton>
          <ChangesBar
            summary="2 changes to save"
            changes={["Add posts", "Rename notes to journal"]}
            onSave={() => {}}
            onDiscard={() => {}}
          />
          <Fab label="Reading settings">Aa</Fab>
          <Fab label="Your quotes (3)" pressed count={3}>
            ❝
          </Fab>
          <div style={{ width: 420 }}>
            <RowHeader columns="minmax(0, 1fr) 54px 54px">
              <span>Site</span>
              <span>Drafts</span>
              <span>Health</span>
            </RowHeader>
            <RowButton aria-label="Open Hello" columns="minmax(0, 1fr) 54px 54px">
              <b>Hello</b>
              <span>3</span>
              <span>ok</span>
            </RowButton>
            <RowButton pressed vertical>
              <strong>Selected card</strong>
              <span>Vertical content stays grouped</span>
            </RowButton>
            <div role="listbox" aria-label="Gallery choices">
              <RowButton role="option" aria-selected tabIndex={-1}>
                Listbox option
              </RowButton>
            </div>
            <div role="radiogroup" aria-label="Preset colours">
              <Chip role="radio" checked aria-label="Dawn" title="Dawn" swatch="#c87b4b" />
            </div>
            <RowButton selected aria-label="Open About" columns="minmax(0, 1fr) 54px 54px">
              <b>About</b>
              <span>0</span>
              <span>2</span>
            </RowButton>
          </div>
        </Section>
        <Section title="Writing footer">
          <GalleryWritingFooter />
        </Section>
        <Section title="Pills and search">
          <Pill>
            <Button variant="ghost" size="small">
              Back
            </Button>
            <Button variant="ghost" size="small">
              Forward
            </Button>
          </Pill>
          <div style={{ width: 280 }}>
            <SearchPill label="Search" value={q} onChange={setQ} shortcut="⌘K" />
          </div>
          <PillBar label="Sample tools">
            <IconButton label="Zoom in">+</IconButton>
            <IconButton label="Zoom out">-</IconButton>
            <PillBarDivider />
            <IconButton label="Refresh">↻</IconButton>
          </PillBar>
          <ExpandPill label="Sample legend" summary={<span aria-hidden="true">● ■ ▲</span>}>
            <p style={{ margin: 0 }}>● Circle: a link</p>
            <p style={{ margin: 0 }}>■ Box: an entry</p>
            <p style={{ margin: "0 0 8px" }}>▲ Triangle: a tag</p>
          </ExpandPill>
          <Kbd>⌘S</Kbd>
          <span style={{ display: "inline-flex", gap: 3 }}>
            <Kbd cap>⌘</Kbd>
            <Kbd cap>⇧</Kbd>
            <Kbd cap>S</Kbd>
          </span>
        </Section>
        <Section title="Code block">
          <CodeBlock
            file="feed.ts"
            code={'const title: string = "Field Notes";\nexport { title };\n'}
          />
        </Section>
        <Section title="Status badges">
          <StatusBadge state="published" detail="Connected to Cloudflare">
            Linked
          </StatusBadge>
          <Button variant="dangerQuiet">Unlink</Button>
        </Section>
        <Section title="Badges">
          <Badge state="published">Published</Badge>
          <Badge state="draft">Draft</Badge>
          <Badge state="new">New</Badge>
          <Badge state="warn">No copy</Badge>
          <Badge state="error">Conflict</Badge>
          <Badge state="neutral" size="md">
            Hugo
          </Badge>
          <Badge state="neutral">Neutral</Badge>
        </Section>
        <Section title="Notices">
          <div style={{ display: "grid", gap: 8, width: 420 }}>
            <Notice kind="info" title="Fetching a fresh copy…">
              The current copy stays until the new one arrives.
            </Notice>
            <Notice kind="warn" title="No saved copy.">
              The site answered HTTP 403.
            </Notice>
            <Notice kind="error" title="Push failed.">
              The remote has newer commits.
            </Notice>
            <Notice
              kind="warn"
              title="This post changed on the published site since your draft began."
              actions={
                <>
                  <Button size="small">Compare</Button>
                  <Button size="small" variant="primary">
                    Keep mine
                  </Button>
                </>
              }
            >
              Choose which version to keep before publishing.
            </Notice>
          </div>
        </Section>
        <Section title="Surfaces">
          <Panel style={{ width: 220 }}>A card</Panel>
          <Panel floating style={{ width: 220 }}>
            A floating panel
          </Panel>
        </Section>
        <Section title="Disclosure">
          <Disclosure summary="Fields (2)">
            <span>Shown when open</span>
          </Disclosure>
          <Disclosure summary="Starts open" defaultOpen>
            <span>Also shown when open</span>
          </Disclosure>
        </Section>
        <Section title="Palette">
          <div style={{ display: "flex", gap: 10, alignItems: "center" }}>
            <PaletteDemo />
            <Kbd>⌘K</Kbd>
          </div>
        </Section>
        <Section title="Overlays">
          <Button onPress={() => setDialog("plain")}>Dialog</Button>
          <Button onPress={() => setDialog("alert")}>Alert dialog</Button>
          <Button onPress={() => setDialog("confirm")}>Confirm (starts on last action)</Button>
          <Popover trigger={<Button>Popover</Button>}>
            <div style={{ padding: 8 }}>Popover content</div>
          </Popover>
          <Popover dark trigger={<Button>Dark popover</Button>}>
            <Button size="small" variant="primary">
              + Add highlight
            </Button>
            <Button size="small" variant="ghost">
              Copy as quote
            </Button>
          </Popover>
        </Section>
        <Section title="Toasts">
          <Button onPress={() => toast({ title: "Synced" })}>Info</Button>
          <Button
            onPress={() =>
              toast({
                title: "Published",
                kind: "success",
                action: { label: "View", onPress: () => {} },
              })
            }
          >
            Success
          </Button>
          <Button onPress={() => toast({ title: "Copy blocked", body: "HTTP 403", kind: "warn" })}>
            Warn
          </Button>
          <Button
            onPress={() =>
              toast({ title: "Push failed", body: "Stays until dismissed", kind: "error" })
            }
          >
            Error
          </Button>
        </Section>
        <Dialog
          open={dialog === "plain"}
          onOpenChange={(o) => !o && setDialog("")}
          title="Rename entry"
          description="The file moves on publish."
          actions={
            <>
              <Button onPress={() => setDialog("")}>Cancel</Button>
              <Button variant="primary" onPress={() => setDialog("")}>
                Rename
              </Button>
            </>
          }
        >
          <input aria-label="Name" defaultValue="hello-world" />
        </Dialog>
        <MediaSamples />
        <Dialog
          alert
          open={dialog === "alert"}
          onOpenChange={(o) => !o && setDialog("")}
          title="Delete “Small web, big feelings”?"
          description="This removes it from your library on every device."
          actions={
            <>
              <Button onPress={() => setDialog("")}>Cancel</Button>
              <Button variant="danger" onPress={() => setDialog("")}>
                Delete
              </Button>
            </>
          }
        />
        <Dialog
          alert
          focusAction="last"
          open={dialog === "confirm"}
          onOpenChange={(o) => !o && setDialog("")}
          title="Discard this draft?"
          description="Enter discards; Escape keeps editing. The last action has focus."
          actions={
            <>
              <Button onPress={() => setDialog("")}>Keep editing</Button>
              <Button variant="danger" onPress={() => setDialog("")}>
                Discard
              </Button>
            </>
          }
        />
      </main>
    </div>
  );
}

/** Slider, Progress, Cover, PosterButton and FloatingPanel, live. */
function MediaSamples() {
  const [pos, setPos] = useState(35);
  const [panel, setPanel] = useState(false);
  const [zoom, setZoom] = useState("");
  return (
    <Section title="Slider, Progress, Cover, PosterButton, FloatingPanel">
      <div style={{ width: 260 }}>
        <Slider label="Position" value={pos} onChange={setPos} valueText={`${pos} percent`} />
      </div>
      <div style={{ width: 260 }}>
        <Progress value={pos / 100} label="Listened" />
      </div>
      <Cover src="https://picsum.photos/seed/omasiv/88" size={44} />
      <Cover src={undefined} size={44} fallback={<span>♪</span>} />
      <div style={{ width: 200 }}>
        <PosterButton
          image="https://picsum.photos/seed/poster/400/225"
          label="Watch the video"
          onPress={() => {}}
          badge={<span>▶</span>}
        />
      </div>
      <Button onPress={() => setPanel((v) => !v)}>{panel ? "Hide" : "Show"} floating panel</Button>
      <Button onPress={() => setZoom("https://picsum.photos/seed/omasiv/1200/700")}>
        Lightbox
      </Button>
      <Lightbox
        src={zoom}
        alt="Sample"
        caption="Hover text as a caption."
        onClose={() => setZoom("")}
      />
      <ContextMenu
        label="Sample actions"
        items={[
          { label: "Mark as read", onSelect: () => {} },
          { label: "Copy link", onSelect: () => {}, separatorBefore: true },
          { label: "Unfollow…", onSelect: () => {}, danger: true, separatorBefore: true },
        ]}
      >
        <Button>Right-click me</Button>
      </ContextMenu>
      {panel && (
        <FloatingPanel label="Demo" storageKey="pr-gallery-floating" width={280}>
          Drag me anywhere in the window.
        </FloatingPanel>
      )}
    </Section>
  );
}

/** The form primitives, live. */
/** FilePicker: a Button of the screen's own opens the system dialog. */
function FileChooser() {
  const input = useRef<HTMLInputElement>(null);
  const [names, setNames] = useState<string[]>([]);
  return (
    <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
      <Button onPress={() => input.current?.click()}>Choose files…</Button>
      <FilePicker
        label="Choose files"
        multiple
        inputRef={input}
        onFiles={(files) => setNames(files.map((f) => f.name))}
      />
      <span>{names.length ? names.join(", ") : "Nothing chosen"}</span>
    </div>
  );
}

function FormSamples() {
  const [on, setOn] = useState(true);
  const [sw, setSw] = useState(false);
  const [tags, setTags] = useState(["go", "web"]);
  const [view, setView] = useState<"rows" | "cards">("rows");
  const [text, setText] = useState("https://example.com");
  const [note, setNote] = useState("");
  const [markdown, setMarkdown] = useState("## Notes\n\nSome **bold** text.\n- one\n- two");
  const [branch, setBranch] = useState("main");
  const [installedFont, setInstalledFont] = useState("Charter");
  const [mode, setMode] = useState<"each" | "squash">("each");
  const [picked, setPicked] = useState<string[]>(["b"]);
  const [shortcut, setShortcut] = useState("Cmd+Alt+J");
  const [columns, setColumns] = useState(["Date", "Tags", "Summary"]);
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16, width: 520 }}>
      <ShortcutField
        label="Capture shortcut"
        help="Press a key with a modifier to record it."
        value={shortcut}
        onRecord={setShortcut}
        onClear={() => setShortcut("")}
      />
      <Checkbox
        checked={on}
        onChange={setOn}
        label="Sign commits"
        description="Uses your git signing key."
      />
      <Switch checked={sw} onChange={setSw} label="Auto sync" />
      <OrderedList
        label="Columns in the entry list"
        items={columns.map((label) => ({ id: label, label }))}
        minItems={1}
        onReorder={(from, to) => {
          const next = [...columns];
          const [moved] = next.splice(from, 1);
          next.splice(to, 0, moved);
          setColumns(next);
        }}
        onRemove={(id) => setColumns(columns.filter((c) => c !== id))}
      />
      <Checkbox
        checked={on}
        onChange={setOn}
        label="Entry (with a sample, aligned in a fixed slot)"
        sample={<span aria-hidden="true">●</span>}
      />
      <CheckboxGroup
        aria-label="Group with range selection"
        selectAllLabel="Select all"
        items={["Alpha", "Bravo", "Charlie", "Delta"].map((label) => ({ id: label, label }))}
        value={picked}
        onChange={setPicked}
      />
      <div style={{ display: "flex", gap: 6 }}>
        <Chip check pressed>
          Selected site
        </Chip>
        <Chip check>Other site</Chip>
      </div>
      <TagInput label="Tags" value={tags} onChange={setTags} help="Press Enter or a comma." />
      <CardGrid label="Sample cards" min={200}>
        <Card openLabel="Open sample" onOpen={() => {}}>
          <strong>Sample card</strong>
          <span>Hairline border, no shadow</span>
        </Card>
      </CardGrid>
      <TextField
        label="Live site"
        value={text}
        onChange={setText}
        help="Where the site is served from."
        error={/^https?:\/\//.test(text) ? undefined : "Must start with https:// or http://"}
      />
      <TextField
        label="Trimmed on Enter"
        value={text}
        onChange={setText}
        help="Press Enter: the spaces at either end go."
        onEnter={() => setText((t) => t.trim())}
      />
      <TextField label="Min value" type="number" value="3" onChange={() => {}} />
      <ColorField label="Background colour" value="#6ca7be" onChange={() => {}} />
      <TitleInput label="Title" value={text} onChange={setText} placeholder="Untitled" />
      <FileChooser />
      <TextArea label="Note" value={note} onChange={setNote} rows={2} />
      <TextArea
        label="Grows with its text (2 to 6 rows)"
        value={note}
        onChange={setNote}
        rows={2}
        maxRows={6}
        help="Grows as you type, then scrolls."
        footer={<span>{note.length} characters</span>}
      />
      <MarkdownTextArea
        label="Markdown (Cmd/Ctrl+B, +I, +K; Enter continues a list)"
        value={markdown}
        onChange={setMarkdown}
        rows={5}
        maxRows={12}
        help="Plain text with Markdown marks."
        footer={<span>{markdown.length} characters</span>}
      />
      <TextArea
        label="Read-only, monospace"
        value={"# Hello\n\nA preview of the post, which can't be edited here."}
        onChange={() => {}}
        readOnly
        mono
        rows={5}
      />
      <Select
        label="Branch"
        value={branch}
        onChange={setBranch}
        options={["main", "work", "dev"].map((b) => ({ value: b, label: b }))}
      />
      <SearchableSelect
        label="Font"
        value={installedFont}
        onChange={setInstalledFont}
        options={["Avenir Next", "Charter", "Georgia", "Palatino"].map((f) => ({
          value: f,
          label: f,
          style: { fontFamily: `'${f}', serif` },
        }))}
      />
      <RadioGroup
        label="Branch to publish from"
        value={branch}
        onChange={setBranch}
        options={[
          { value: "main", label: "main", description: "The branch your site is built from." },
          { value: "work", label: "work" },
          { value: "dev", label: "dev", disabled: true },
        ]}
      />
      <Select
        bare
        label="Filter by tag"
        size="pill"
        value={branch}
        onChange={setBranch}
        options={["main", "work", "dev"].map((b) => ({ value: b, label: b }))}
      />
      <Segmented<"rows" | "cards">
        compact
        tall
        label="List view"
        value={view}
        onChange={setView}
        options={[
          { value: "rows", label: "Rows", icon: <span aria-hidden="true">≡</span>, iconOnly: true },
          {
            value: "cards",
            label: "Cards",
            icon: <span aria-hidden="true">▦</span>,
            iconOnly: true,
          },
        ]}
      />
      <Segmented<"each" | "squash">
        label="How saves are kept"
        value={mode}
        onChange={setMode}
        options={[
          { value: "each", label: "Keep every save", description: "Every save is a commit." },
          { value: "squash", label: "One commit per sync", description: "Saves fold together." },
        ]}
      />
      <Panel>
        <Field label="Name">
          <TextField label="Site name" hideLabel value="Crona" onChange={() => {}} />
        </Field>
        <Field
          label="Icon"
          help="From the live site's favicon."
          action={<Button size="small">Refresh</Button>}
        >
          <Tooltip content="No icon yet">
            <span>?</span>
          </Tooltip>
        </Field>
      </Panel>
      <Section title="Icons">
        <div style={{ display: "flex", flexWrap: "wrap", gap: 12, alignItems: "center" }}>
          <SearchIcon />
          <GridIcon />
          <ListIcon />
          <PlusIcon />
          <CloseIcon />
          <TrashIcon />
          <CheckIcon />
          <RefreshIcon />
          <WarnIcon />
          <InfoIcon />
          <ChevronLeftIcon />
          <ChevronRightIcon />
          <ChevronDownIcon />
          <ChevronUpIcon />
          <ChevronsUpDownIcon />
          <ArrowUpIcon />
          <ArrowDownIcon />
          <SidebarIcon />
          <FolderIcon />
          <FileIcon />
          <StarIcon />
          <BoltIcon />
          <CloudIcon />
          <MoreVerticalIcon />
        </div>
      </Section>
    </div>
  );
}
