# File attachments

Users can upload PDFs, plain text, CSVs and ZIP archives to a configured Git or S3 target, browse them in Media, and insert links from the Markdown editor. The app uses the user's storage and credentials.

## Approach

Extend the existing upload requests with an explicit attachment mode. This keeps target selection, naming, conflicts and storage handling in one place while preserving image validation for existing callers. Separate upload endpoints would duplicate the same contracts. A library-only upload would also force authors to publish repository files before linking them from a draft.

## Behavior

- Media offers an Add files action. The editor offers Attach file and Choose attachment, with Markdown links labelled using the original filename or the selected asset's filename. Escape Markdown label syntax and encode link destinations without changing their meaning.
- Repository files uploaded from the editor follow the entry draft and publish or discard with it. Uploads from Media follow its existing direct publish behavior. S3 writes happen immediately and can leave an unused object after discard.
- Only offer existing files that are available to the current entry version. Use the existing media picker URL and draft checks. Keep image fields, image fixes, clipboard image handling and the image editor on the image path.
- Proposed defaults for review are a 20 MiB ceiling, nonempty payloads, and a case-insensitive allowlist of PDF, TXT, CSV and ZIP. Store bytes unchanged. Reject mismatches using PDF and ZIP signatures and UTF-8 text validation for TXT and CSV. Set the S3 Content-Type from the accepted format. Keep the Git LFS guard on the final path.
- Video playback and upload, LFS transport, and attachment previews are separate work.
