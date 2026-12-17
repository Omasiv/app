# 0071: The library repository

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0066 and 0068 (the Reader's subscriptions, which share the account-level repository pattern), ADR 0068 (no
  read-state sync). In pressroom: `core/api/library.go` (the slot lifecycle: create, set, attach, unlink, remove) and
  `docs/adr/0022-saved-items.md` (the library as a saved-items repository), `0041-device-only-library.md` (a library that
  starts on the device and is attached to a repository later).

## Context

The library is the account's saved items: links, notes and highlights. Pressroom keeps it in a git repository on the device,
so it can be attached to a remote and shared between the account's devices. A library starts on the device, with no remote,
and a remote is added later. The Reader's repository (subscriptions) uses the same lifecycle, so it is built on the same code.

Omasiv had no set-up code for an account-level repository. Sites have their own clone and publishing; the library has none of
that.

## Decision

1. **A slot is one account-level repository on the device:** a setting file, `<dataDir>/<name>.json`, and a bare clone,
   `<dataDir>/<name>/`. The setting records the remote address, the branch and the account, and never a token. The shell passes
   the credential on each call (ADR 0011).
2. **Create makes a device-only repository** with one commit: `README.md` on `main`. It works before any remote exists.
   Creating over an existing one is `alreadyExists`.
3. **Attach gives a device-only repository a remote and pushes its branch.** The remote must not already have that branch: a
   remote that has it is refused. The setting is recorded before the push, and a failed push removes the remote again, so the
   library stays device-only.
4. **Set clones a remote into the slot** on a branch that must exist there. A missing branch is `notFound`, and nothing is left
   on disk.
5. **Unlink removes the remote and keeps the local copy**, which is device-only again. Unlinking a device-only library is
   `invalid`.
6. **Remove deletes a linked library's copy and setting.** A device-only library is refused: its copy may be the only copy of
   its history. To remove one, attach it to a remote first.
7. **The push fix in `repo`.** A push first lists the remote to check that the refs it creates are absent. go-git reports an
   empty remote as an error, so the first push to any empty remote failed. An empty remote now lists no refs. Pushes to remotes
   that already have history are unchanged.
8. **Two new repository helpers in `repo`:** `Init` makes an empty bare repository with no remote, and `OpenLocal` opens a
   repository with or without one. `AddRemote` and `RemoveRemote` change the remote and forget its remote-tracking refs.

## Consequences

- A library exists from the first run, and a remote can be added at any time.
- A device-only library cannot be removed from the app. That is deliberate: the only copy would be lost.
- Attach refuses a remote that already has the branch, so two devices cannot both make the library from scratch. A second
  device sets it from the remote instead.

## Not in this slice

- **Sync.** Fetching and pushing local changes to the remote are the next slice. Until then a linked library is only what
  Attach and Set put there.
- **Saved items, notes, highlights and the scratchpad.** The library is an empty repository with a README; its content comes
  with the saved-items slice.
- **The Reader's repository.** It will use the same slot with its own name and seed; that set-up is a separate slice.
- **Protecting the default branch from pushes** (pressroom's "hold main"). Nothing pushes to the library yet.

## Verification

- `go test ./account`: create makes a device-only library and refuses a second; attach pushes to an empty remote, refuses a
  second attach, and a set on another device reads the same file; a failed attach leaves no remote behind; set refuses a
  missing branch and leaves nothing on disk; unlink keeps the copy; remove refuses a device-only library and removes a linked one.
- `go test ./bridge -run Library`: the same lifecycle through the bridge, with the reply codes (`alreadyExists`, `invalid`,
  `notFound`).
