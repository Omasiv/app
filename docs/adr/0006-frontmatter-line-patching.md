# 0006: Frontmatter is edited by patching a key's lines

- Status: accepted (2026-11-14, revised 2026-11-15 after review)

## Decision
`core/frontmatter` never re-serialises a frontmatter block. Parsers (`gopkg.in/yaml.v3` nodes, go-toml's `unstable` AST) are used only to decode values and to find which lines each top-level key occupies. An edit splices new lines into the original text, so every byte outside the edited key is untouched.

- **Granularity:** top-level keys. A nested value is replaced as a whole.
- **Where a key ends:** at the last line of its value, taken from the parser where it says (TOML expression range, the closing quote of a quoted YAML string), not from how lines look. Blank lines, comments and a closing `...` after the value belong to the file, not the key. Under a YAML block scalar (`|`, `>`), a `#` line indented deeper than the scalar's key is text and stays with it.
- **Lines are counted the parser's way.** For YAML that means a lone `\r`, U+0085, U+2028 and U+2029 end a line too. If our lines and the parser's disagree, the block is a syntax error; a key's position is never guessed.
- **Style is kept where it can be.** A one-line scalar keeps its spacing, quote style and inline comment. A list keeps its flow or block form when it is written the usual way, and items that stay keep their exact text. Anything else (maps, nested lists, multi-line strings, new keys) is written fresh.
- **Setting a key to the value it already has changes nothing,** so a caller can set every field of a form on save.
- **Strings stay strings.** Text that some YAML parser in use would read as another type is quoted, as a value and as a key: what yaml.v3 guards against (`yes`, `off`, `1:30`), plus what Ruby's parser (Jekyll) reads differently: booleans and null in any letter case, grouped numbers (`1,000`, `1_000`) and `:symbols`.
- **Dates** are returned as their source text and written unquoted through `Plain`, or when the key already held a date. Dates inside a TOML array table come back normalised to RFC 3339.
- **Numbers:** floats are written without an exponent where possible. A whole float is written as an integer (callers in JavaScript only have floats) unless the key already held a float.
- **Every edit is verified.** The result is re-parsed; unless it reads back as the old fields plus the change, with delimiters and body untouched, the edit fails with `ErrUnsafeEdit` and the document is unchanged.
- **New keys** go at the end of a YAML block, and after the last root pair of a TOML block (at the end they would fall inside a table). A file with no frontmatter gets a YAML block.
- **Line endings and BOM** are taken from the file and preserved. `SetBody` adds a line ending after a closing delimiter that had none.

## Consequences
- Files stay byte-identical apart from the edit (hard rule 5). What checks it:
  - `TestFixturesRoundTripUnchanged`: every file in `spec/fixtures` survives parse and write unchanged.
  - `TestSpanEndsByHand`: where keys end, written out by hand. This is the independent check on the span code.
  - `TestFixtureEditsTouchOnlyTheKeySpan`: edits and deletes every editable key of every fixture. It trusts the span code, so it proves edits stay inside spans, not that spans are right.
  - `FuzzParse` and `FuzzSetTitle`: no panics, an unedited file is unchanged, and an edit reads back as the old fields plus the change. They do not check comments or untouched lines.
- The verification compares values as JSON. It cannot see comments, key order inside a rewritten map, or `1` versus `1.0`; those rest on the span and encoding rules above and their tests.
- Known limits, reported as errors rather than guessed at:
  - No path edits (`author.name`): set the whole top-level value.
  - TOML: only root `key = value` pairs are editable. Keys defined by a `[table]` header or a dotted key return `ErrUnsupported`. Values are always written on one line.
  - JSON frontmatter is read-only (`ErrReadOnly`).
  - YAML written as a one-line flow mapping, a top-level merge key (`<<`), and a value whose anchor another key uses cannot be edited.
  - A YAML block whose top-level keys are indented cannot take new keys.
  - Some edits next to a `|+` block scalar are refused.
- Known rough edges, not errors:
  - Rewriting a map sorts its keys and drops comments inside it; rewriting a block list drops comment lines between items.
  - A flow list written over several lines, or holding an unquoted apostrophe, becomes a block list when edited.
  - An opening line that is not exactly `---` or `+++` (for example `--- # note`) is not recognised, so the file reads as having no frontmatter.
  - Line endings for new lines come from the opening delimiter; a block with mixed endings stays mixed.
- Alias expansion is capped (depth 64, 100,000 values) so a small file cannot expand into a huge one; such a file is a syntax error.
- `go-toml/v2/unstable` has no compatibility promise. The pinned version (v2.4.3) covers it; re-run the TOML tests on any upgrade.
