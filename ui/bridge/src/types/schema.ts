export type FieldType =
  | "string"
  | "text"
  | "markdown"
  | "number"
  | "boolean"
  | "date"
  | "datetime"
  | "select"
  | "list"
  | "image"
  | "object"
  | "raw"
  | "relation"
  | "ref";
export interface Field {
  name: string;
  label?: string;
  type: FieldType;
  required?: boolean;
  /** Choices of a select, or of a list of selects. */
  options?: string[];
  /** Item type of a list. */
  of?: FieldType;
  /** Sub-fields of an object, or of a list of objects. */
  fields?: Field[];
  /** Image or markdown: the media target new images go to; absent = the default. */
  media?: string;
  /** Relation (or a list of them): the collection the entries are in. The value stored is the entry's repository path. */
  to?: string;
  /** Rules (ADR 0033). Empty values pass all but required. string/text: characters; number: value; list: items. */
  min?: number;
  max?: number;
  /** string: a Go (RE2) expression the whole value must match. */
  pattern?: string;
  /** string or number: no other entry of the collection has the same value. */
  unique?: boolean;
  /** Replaces the default wording of this field's rules. */
  message?: string;
  /** Ref (or a list of them): the data file, a path in the site. The value stored is a key in it. */
  file?: string;
  /** Ref: the top-level key of the file that holds the records; absent = the file itself. */
  key?: string;
}
/** A rule a field's value breaks. */
export interface FieldIssue {
  /** The field's name; "seo.description" inside an object. */
  field: string;
  rule: "required" | "min" | "max" | "pattern" | "unique";
  message: string;
}
/** What testPattern found. */
export interface PatternTest {
  /** The pattern compiles (Go's RE2 syntax). */
  valid: boolean;
  /** The sample matches it as a whole, as the pattern rule treats a value. */
  matches: boolean;
  error?: string;
}
/** One choice for a relation or ref field. */
export interface Option {
  /** What is stored: an entry's path, or a key in a data file. */
  value: string;
  label: string;
}
export type Format = "yaml-frontmatter" | "toml-frontmatter" | "json-frontmatter";
/** A single file's format: a page's frontmatter, or a data file's syntax. */
export type FileFormat = Format | "yaml" | "toml" | "json";

/** One file edited on its own: a page, or a data or config file (or one section of it). */
export interface SchemaFile {
  /** Its name in getFile and saveFile. */
  name: string;
  label?: string;
  path: string;
  /** The top-level key edited (Hugo's params); absent = the whole file. */
  section?: string;
  format: FileFormat;
  fields: Field[];
}

/** A single file opened for editing. */
export interface SiteFile {
  name: string;
  path: string;
  fields: Record<string, unknown>;
  keys: string[];
  /** Pages only. */
  body: string;
  format: FileFormat;
  source: "main" | "draft";
  /** Pass back in FileEdit.base. */
  base: string;
  /** false: the site doesn't have the file yet; saving creates it. */
  exists: boolean;
  readOnly: boolean;
  /** Why it's read-only. */
  why?: string;
  /** The draft's name when source is "draft". */
  draft?: string;
  /** The publish branch as read: restartDraft's seenMain when the file changed there since the draft began. */
  mainRev: string;
  notes?: string[];
}

export interface FileEdit {
  name: string;
  base: string;
  fields: Record<string, unknown>;
  delete?: string[];
  /** Pages only; left out = unchanged. */
  body?: string;
}

/** Values already used for a field across a collection, most used first. */
export interface FieldValues {
  field: string;
  values: string[];
}

export interface Collection {
  name: string;
  label?: string;
  /** The sidebar icon (one of COLLECTION_ICONS); absent = chosen from the name. */
  icon?: string;
  path: string;
  /** Pattern for new files, e.g. "{slug}.md". */
  filename: string;
  /** Page address rule, e.g. "/posts/{slug}/"; tokens {slug} {year} {month} {day}. */
  url?: string;
  /** Inferred rule shown while `url` is empty; never saved. */
  urlGuess?: string;
  format: Format;
  fields: Field[];
  /** How the entry list is set up; absent = the tags as columns. Same shape as Pages CMS's view. */
  view?: ListView;
}
/** An entry list's setup: the columns, what can be sorted by, what search matches, and the opening order. */
export interface ListView {
  /** Columns shown, in order; absent = the tags. */
  fields?: string[];
  /** Columns a reader may sort by; absent = all. */
  sort?: string[];
  /** Fields the search box matches, besides the title. */
  search?: string[];
  /** The order the list opens in, until a reader changes it. */
  default?: { sort?: string; order?: "asc" | "desc" };
}
/** One collection as the user left it; was is its name when the editor opened (absent = new). */
export interface CollectionEdit {
  was?: string;
  collection: Collection;
}
export type SchemaSource = "omasiv.yml" | ".pages.yml" | "decap" | "inferred";
export interface Schema {
  source: SchemaSource;
  /** The config file read; absent when inferred. */
  sourcePath?: string;
  /** Site generator detected; only when inferred. */
  generator?: string;
  collections: Collection[];
  /** Single files: pages (an About page) and data or config files. */
  files: SchemaFile[];
  /** Where images go, the first being the default; absent when the site has no media folder known. */
  media?: Media[];
  /** Things skipped or not understood, to show the user. */
  warnings?: string[];
  /** Set when this upload bound the target to a storage identity. */
  boundTo?: string;
}
export interface Media {
  /** Target name fields refer to; "default" when the config names none. */
  name: string;
  /** Repo folder, e.g. "static/images"; "" for S3. */
  input: string;
  /** Public path prefix pages use, e.g. "/images". */
  output: string;
  storage: "repo" | "s3";
  maxWidth?: number;
  /** Guessed from the site's folders, not configured. */
  inferred?: boolean;
  /** S3 storage: the bucket; the endpoint, when the config names one (it picks which storage identities fit). */
  s3?: { bucket: string; publicUrl: string; endpoint?: string; prefix?: string };
}
