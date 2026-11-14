# 0006: Frontmatter is edited by patching a key's lines

- Status: accepted (2026-11-14)

## Decision
`core/frontmatter` never re-serialises a frontmatter block. Parsers (`gopkg.in/yaml.v3` nodes, go-toml's `unstable` AST) are used only to decode values and to find which lines each top-level key occupies. An edit splices new lines into the original text, so every byte outside the edited key is untouched.

- **Granularity:** top-level keys. A key's span is its key line through its last value line; blank lines and column-0 comments after it belong to the file, not the key. A nested value is replaced as a whole.
- **Style is kept where it can be.** A one-line scalar keeps its spacing, quote style and inline comment. A list keeps its flow or block form, and items that stay keep their exact text. Anything else (maps, nested lists, multi-line strings, new keys) is written fresh.
- **Strings stay strings.** Text that YAML would read as another type is quoted, including what YAML 1.1 parsers (Hugo, Jekyll) read as booleans or numbers: `yes`, `off`, `1:30`. Dates are returned as their text and written unquoted through `Plain`, or when the key already held a date.
- **Every edit is verified.** The result is re-parsed; unless it reads back as the old fields plus the change, with delimiters and body untouched, the edit fails with `ErrUnsafeEdit` and the document is unchanged.
- **New keys** go at the end of a YAML block, and after the last root pair of a TOML block (at the end they would fall inside a table). A file with no frontmatter gets a YAML block.
- **Line endings and BOM** are taken from the file and preserved.

## Consequences
- Files stay byte-identical apart from the edit (hard rule 5). `TestFixturesRoundTripUnchanged` and `TestFixtureEditsTouchOnlyTheKeySpan` check this over every file in `spec/fixtures`; two fuzz tests check it on arbitrary input.
- Known limits, all reported as errors rather than guessed at:
  - No path edits (`author.name`): set the whole top-level value.
  - TOML: only root `key = value` pairs are editable. Keys defined by a `[table]` header or a dotted key return `ErrUnsupported`. Values are always written on one line.
  - JSON frontmatter is read-only (`ErrReadOnly`).
  - YAML written as a one-line flow mapping, a top-level merge key (`<<`), and a value whose anchor another key uses cannot be edited.
  - A YAML block whose top-level keys are indented cannot take new keys.
- Rewriting a map or a block list drops comments inside it.
- Alias expansion is capped (depth 64, 100,000 values) so a small file cannot expand into a huge one; such a file is a syntax error.
