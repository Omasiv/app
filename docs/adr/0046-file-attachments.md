# 0046: Downloadable file attachments

- Status: accepted (2026-11-20)

## Context

Media lists files alongside images, but the upload endpoints historically accepted only images (ADRs 0014 and 0034).

## Decision

An explicit attachment flag on the existing upload requests accepts PDF, TXT, CSV and ZIP files up to 20 MiB. The core checks the signature or UTF-8 text and preserves the original bytes. S3 receives the corresponding content type. Git paths tracked by LFS are refused after the final filename is chosen.

Files uploaded from an existing entry ride in its draft. Files uploaded from Media go to the publish branch. Object storage uploads happen immediately. The editor inserts a Markdown link after success and can pick a file available to the current entry's draft or the publish branch.

## Consequences

Users use their configured Git or object storage targets. Playback, attachment previews and Git LFS upload are separate work.
