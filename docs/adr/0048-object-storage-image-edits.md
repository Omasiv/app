# 0048: Edit images in object storage

- Status: accepted (2026-11-21)

## Context

The Media image editor could edit repository files. Object storage images already appear in the same library and use a configured target and storage identity.

## Decision

Use the configured target and object key for a signed read of the original. Preview edits through the existing local image processor. Save as a copy uploads a new object using the target's naming and prefix rules. The original stays available at its existing URL. Repository edits retain their existing option to update entry references.

## Consequences

Editing an object requires read access. Saving the copy also requires write access. An object storage edit leaves entry links as they are.
