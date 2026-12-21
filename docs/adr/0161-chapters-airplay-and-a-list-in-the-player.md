# 0161: Chapters, AirPlay and a list in the player

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0154, 0160

## Context

ADR 0154 left chapters out of the first player. Episodes name their chapters in two ways: a Podcasting 2.0 JSON file that
the feed names with `<podcast:chapters url="…"/>`, and chapters inside the audio file, common in `.m4a`. The player had no
way to choose where the sound plays, and Up next sat under the controls. The layout follows Apple's Podcasts, from the
user's screenshots.

## Decision

1. **The core reads `<podcast:chapters>`** into `Enclosure.Chapters`, the address of the file, resolved against the feed.
   It is sent to the shell as `ReaderEnclosure.chapters`.
2. **`ReaderChapters(url)` fetches the chapters file when an episode plays**, over http or https, and returns its chapters
   in order of start. A chapter with `"toc": false` is left out, and so is a second one at the same start. Nothing is
   stored. Images and links of chapters are not used yet.
3. **The shell uses the feed's chapters when there are any, else the audio file's**, which AVFoundation reads.
4. **A row under the controls has AirPlay in the middle and a list button at the right.** The left is kept empty for later.
   AirPlay is the system's route picker.
5. **The list button shows the list in place of the cover.** The cover becomes small, beside the title and the "…" menu.
   Under it is a Chapters card: each chapter's number, title and length ("6m"); the one that plays has a moving waveform
   and the time left in it. Choosing a chapter plays from its start. Under that is the Up next card, which is no longer
   under the controls.
6. **The position bar has a gap where each chapter starts.**
7. The pill shows the episode as before, not the chapter.

## Consequences

- A chapters file is fetched from the podcast's server each time an episode starts, so it knows that someone listens.
- An episode with chapters in neither place has no Chapters card; the list then shows Up next, or says there is nothing.
- `EpisodePlayer` takes a function that reads an episode's chapters, so tests give it their own.
- Revisit trigger: when people ask for chapter images, skipping by chapter, or the chapter in the pill and on the lock screen.

## Alternatives considered

- **Chapters in the "…" menu**: a tap away, and not where Apple's Podcasts puts them.
- **Up next where it was**: two places for what is in and after this episode.

## Verification

- `TestFetchChapters` and `TestParsePodcastEnclosures` (`core/reader`), `TestReaderChapters` (`core/bridge`).
- `chaptersLoadForTheEpisodeThatPlays` and `theBarHasAPartForEachChapter` (`OmasivUITests/PlayerTests`).
