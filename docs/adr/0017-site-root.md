# 0017: Sites in a folder of a repository

- Status: accepted (2026-11-17)

## Context

In a monorepo the site is one folder among many (`apps/blog`), and one repository may hold several sites. Until now a site was the whole repository, and a repository could be added once.

## Decision

**A site has an optional root: its folder in the repository.** It is chosen when the site is added. It can't be changed later; to change it, remove the site and add it again.

**gitsync does the scoping** (`Options.Root`). Every path the Repo takes or returns is relative to the root:
- `FS` shows only that folder;
- file reads, change files, `Touch` paths and publish overrides are prefixed;
- draft `Touched` paths and conflict paths are given back relative to the root.

Nothing above gitsync knows about roots. So every config, collection, media, atproto and well-known path is relative to the site's folder, exactly as if the folder were the repository.

**Several sites may share a repository** if their folders don't overlap. A folder may not equal or contain another site's folder, and the whole repository overlaps everything. Each site in a folder keeps its drafts on `<prefix>/roots/<root>/drafts/...`, so the sites never see each other's drafts. Each site keeps its own clone.

**Git LFS rules** are read from every `.gitattributes` between the repository root and the image's folder, the nearest one deciding, as in git. A repository-wide rule applies to the site unless the site overrides it.

**The site's view starts at the folder's own tree** (not `fs.Sub`), so files left out of the partial clone can still be stat'ed, and nothing outside the folder is reachable.

## Consequences

- Sites in the same repository clone it separately. That is simpler and isolates their locks, but uses more disk. A shared object store can come later if it matters.
- The folder is validated as a plain relative path: no `..`, no dot-folders, no characters git refuses in branch names (it is part of the draft branch name).
