# 0286: The Reader's read marks sync through iCloud

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: none. Changes the part of 0066, 0078, 0147 and 0250 that keeps read marks on the device.
- Related: 0003, 0042, 0066, 0077, 0110, 0122, 0153, 0253, 0285

## Context

Somebody who reads on a Mac and an iPhone sees every article twice. On 2026-12-17 read marks were kept on each device; the user has now found that
annoying and wants them to follow.

A feed's id is a hash of its address and a post's id a hash of its own, so every device has the same ones. The marks had no times: two devices that
disagree about a post could not tell which change was the later one.

## Decision

1. **iCloud carries them**, in the private database and the zone the device state has (ADR 0122): one record of type `ReadMarks` for each feed. They
   follow the iCloud switch in Settings (ADR 0110). Without iCloud they stay on the device.
2. **A mark has a time, and the newest wins**, for a post and for "mark all read" alike. At the same time, read wins. `reader.MergeReadStates` in the core does
   this. It gives the same result in any order, so that another way to carry the marks can use it too.
3. **Marks from before have the time of the feed's last "mark all read"**, or none. What was read on any device is then read on all.
4. **At most 600 marks are kept for each feed**, the newest ones. That is twice the posts a feed keeps.
5. **They are sent three seconds after the last change**, and when the app goes to the background. They are read when the app opens, at CloudKit's
   push, and in a turn in the background before the widgets are written (ADR 0285).
6. **Every mark is on the device first.** A sync that fails is logged, and the next one sends what is missing.

## Consequences

- A post that is read on one device leaves the unread list of the others. One that is open stays open.
- "Mark all read" also covers posts that another device has and this one never showed.
- iCloud holds hashes and times, and no titles or addresses.
- Somebody without iCloud, or with two Apple accounts, still has marks on each device. That is open.
- The record type must be in CloudKit's production database before a release.
- An older build that opens the same data does not know the new marks, and shows those posts as unread.
- Revisit trigger: an app for a system without iCloud, or a request to sync without it.

## Alternatives considered

- **A commit now and then, or when the app closes**: the app would push by itself, against ADR 0003. iOS can stop the app before the push ends. A
  repository that others can read would tell what the user read, and when.
- **Only with a manual sync**: helps only somebody who remembers it on both devices.
- **One record for all feeds**: every mark would send all of them, and two devices would clash more often.

## Verification

`marks_test.go` (core/reader), `TestReaderMergeMarks` (core/bridge), `ReadMarksTests` (OmasivUI). Two real devices are checked by the user.
