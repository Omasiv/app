# 0047: Local PDF thumbnails

- Status: accepted (2026-11-21)

## Context

PDF attachments need a recognizable first page in the Media grid, attachment picker and details panel. The existing image endpoint serves editor images.

## Decision

The core reads a PDF by Git path and current revision or by object key in a configured S3 target. S3 uses the bound storage identity and a signed GET. The desktop shell renders a 320 px first-page PNG using Quick Look on macOS or the installed Poppler tool on Linux. It runs two renderers at a time, limits each render to ten seconds and removes temporary files when the render ends. PDF input is limited to 20 MiB.

The interface loads previews near the viewport and keeps a bounded cache in memory. Git previews use the requested revision. The file icon is the fallback for unsupported platforms, missing tools, unavailable objects and rendering failures.

## Consequences

Linux PDF previews require `pdftoppm`. Private S3 previews require object read permission. Other attachment kinds continue to use file icons.
