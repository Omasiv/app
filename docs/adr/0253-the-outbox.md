# 0253: Cross-posts go through one Outbox, at the top of Activity, and go on in the background

- Status: accepted
- Date: 2026-12-27
- Deciders: the user (chose the top of Activity, background sending with a Live Activity, and sharing the queue through
  CloudKit)
- Supersedes: none. Amends ADR 0123 (the Activity page is not only history), ADR 0199 (decision 3: the sheet no longer
  waits for the posts) and ADR 0028 (decision 3: a post's link is no longer its own commit).
- Related: 0003, 0011, 0104, 0109, 0110, 0122, 0197, 0204, 0209;
  [design](../superpowers/specs/2026-12-27-outbox-design.md); Pressroom ADR 0061 (its Outbox)

## Context

The publish sheet sends an entry's cross-posts one after the other and stays open until all have answered
(`CrossPublishSheet.send`). A failure is shown there and kept nowhere. There is no way to send many entries, or a backlog.

Each service's `Post` sends the post and commits its link in one call, so 100 posts are 100 commits on the publish branch,
and a build for each on a host that builds every push.

When Micropub or dev.to makes a post but its link is not saved, the core returns the address to pass back as `remembered`.
The shell always passes an empty one, so posting again can make a second post.

Pressroom has a durable queue for each site, reached from a pill on a collection's list. Its notifications cannot open it,
because it is a dialog with no address.

An app on iOS is suspended soon after it leaves the screen. A Live Activity gives it no time. Since iOS 26
`BGContinuedProcessingTask` does: it starts from the user's action, has network access, must report progress, and the
system shows its Live Activity (the iOS 27.1 SDK, `BGTask.h` and `BGTaskRequest.h`). It does not exist on macOS.

## Decision

1. **One queue.** Every cross-post is a job in one queue, over all sites and all the user's devices (9). `core/outbox`
   keeps it in `outbox.json` under the data directory, with texts, states and post addresses, and never a secret. The shell
   runs it: it asks the core what is due, passes the secret for that one send, and waits. It sends one post at a time.
2. **Its place is the top of Activity:** Going Out and Needs You, above the days. They hold unfinished work only; a
   finished post becomes an event in the history. The Activity tab and sidebar row have a badge for what needs the user.
   ADR 0123 refused failures pinned on top because old ones would lead the page; these leave when they are dealt with.
3. **The publish sheet closes when the entry is published,** and its posts go on in the queue.
4. **Never twice by itself.** A job is saved as sending before its request leaves. Before each send the site is fetched and
   the service is asked for the entry's post, where it can be (the Fediverse and dev.to); a post that is there is linked. A
   post that may be out is settled the same way, or by Bluesky's fixed key. When it can't be, it becomes "not known", and
   the user decides.
5. **Links are saved in batches.** Sending a post and linking it are separate steps in the core. The address is saved in
   the queue at once. Links are committed together when a run ends or pauses, and every 10 minutes during one.
6. **Pace.** 30 seconds between posts to one account. A rate limit pauses that account only.
7. **Bulk sends are reviewed first.** Cross-Post on selected entries and Catch Up on a service show every text and what is
   left out. The text that was reviewed is the one sent.
8. **Background.** On iPhone and iPad a tap that starts sending starts one continued processing task, with the system's own
   Live Activity. When it ends early the queue pauses until Resume. Without it, and on the Mac, posts go out while the app
   runs.
9. **Shared through CloudKit, with one sender.** Each job is a record in the private database, in the zone of ADR 0122. Its
   id is the same on every device. A device sends a job only after its save of the record as "sending" is accepted, which
   the server refuses when another device changed it first. A device that is gone for 10 minutes loses the job. This
   follows the device's iCloud setting (ADR 0110); without iCloud the other measures of decision 4 remain. A device takes
   only the jobs of sites it has a copy of and accounts it can sign in to. Its id is left out of backups, so that a device
   set up from one does not pass for the old one. A record that nothing changed for 90 days is deleted.

## Consequences

- A failure is kept until it is dealt with, and a new account can be given a site's backlog.
- One publish with three destinations makes one link commit, not three.
- The queue is device state that is not wholly replaceable: until its links are saved, losing the file loses the addresses
  of posts already made. This is a deviation from "File over App", kept short by decision 5.
- Any device can go on with the queue, stop it, or settle what needs the user.
- With iCloud on but out of reach, posts wait: a device does not send what it can't claim.
- A new CloudKit record type must be deployed to production before a release.
- The system can end background sending at any time. Nothing is lost, but the user must press Resume.
- `Info.plist` gains the task's identifier. No widget extension is needed.
- Revisit trigger: background runs regularly end early or pause on a locked phone, or a post is made twice.

## Alternatives considered

- **Its own page**: a sixth tab on the iPhone, and empty most of the time.
- **A page in each site**: a failure is found only by opening the right site.
- **The queue in the shell**: its rules would be tested through Swift, and written again for another shell.
- **The queue in the site's repository**: shared by devices, but each change of state would be a commit.
- **The queue in the `DeviceState` record**: its merge never refuses, so two devices could both believe they had a job.
- **One device that owns the queue**: nothing goes out while it is away.
- **Links saved only at the end of a run**: fewest commits, but a long run leaves the site without them.
- **A Live Activity of our own**: needs a widget extension and gives no background time.
- **Sending from a server**: there is no backend (ADR 0003).

## Verification

Built on 2026-12-27, with passing tests for the first three. The user's check on a device is still to be made, and the
CloudKit records have only been tested with a stand-in in memory.

- `core/outbox` tests, with time passed in: pace for each account, a rate limit, offline, each reason to leave a job out,
  a job found as sending after a restart, and two queues that share records: a claim that is lost, a device that goes away,
  and a result that arrives late.
- Tests against `testgit`: many links in one commit with every other byte unchanged, and a moved branch that is read again
  without a second post.
- OmasivUI tests: the sections and their words, and the runner: two devices on one set of records, a claim that is lost,
  iCloud out of reach, off or without an account, and a send with no answer.
- The user's check on a device: 10 minutes with the iPhone locked, a cancel from the Live Activity, one real post to each
  service, and two devices with one queue.
