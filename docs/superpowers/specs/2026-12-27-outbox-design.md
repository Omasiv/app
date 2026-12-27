# The Outbox: design

- Date: 2026-12-27
- ADR: 0253
- Scope: the Outbox on iPhone, iPad, Mac and Duo, with bulk cross-posting and Catch Up
- Status: approved by the user (2026-12-27)

## Why

Cross-posts go out one after the other while the publish sheet stays open, and a failure is forgotten when the sheet
closes. There is no way to send a backlog to a new account. Pressroom has a queue for this, but hides it: a pill on a
collection's list opens a dialog, and Catch Up in the settings sends you back to that list. The user asked for a better
place than Pressroom's.

## Decided by the user

- The Outbox is the top of the Activity page and covers every site (2026-12-27).
- On iPhone and iPad it goes on sending in the background, with a Live Activity (2026-12-27).
- The design includes links saved in batches, and the fix for possible duplicates (2026-12-27).
- The queue is shared through CloudKit, so that several devices do not send the same post, with other measures that make
  sending safe to repeat (2026-12-27, after the first approval).

## Goals

- Every cross-post goes through one queue that survives a quit.
- What is going out, and what needs the user, is one tap away from anywhere in the app.
- The text that was reviewed is the text that is sent.
- A post that may already be out is never sent again without asking.

## Not in this slice

- Scheduled posts. Notifications (their own item in the parity order). Editing each text in a bulk send.
- Waiting for the site's build before posting. Posts go out right after the publish, as they do now.
- A Live Activity of our own design.

## What the user sees

### Activity

```
Activity                                       [filter]
 GOING OUT · 12 left, about 6 min                [Stop]
   Why I left Medium      Bluesky · crona       Sending
   Map of Helsinki        Mastodon · crona      Waiting
   Show All 12
 NEEDS YOU
   On slow software       dev.to · crona
   Signed out of dev.to                  [Sign In]  [⋯]
 TODAY
   Posted "Tools I use" to Bluesky               [Open]
   Synced crona
```

- **Going Out** lists what is sending, then what is next, five rows at most, with Show All for the rest. Its button is
  Stop, or Resume while the queue is paused. Stop lets the post being sent finish.
- **Needs You** lists what will not go out by itself, each with its reason and its action:

  | State | Reason shown | Actions |
  |---|---|---|
  | Failed | the service's answer | Retry, Remove |
  | Signed out | which account, on the device that queued it | Sign In, Retry, Remove |
  | Not known | "It isn't known whether this was posted. Check the account first." | Post Again, Remove |
  | Left out | why: a draft, deleted, skipped | Retry, Remove |

- A section with nothing in it is not shown. With both empty, the page is as it is today.
- A finished post leaves the section and becomes a row in the history, with Open. A run of posts from one site to one
  service is one row ("Posted 40 posts to Mastodon"), as a run of syncs is.
- The site filter covers these sections too.
- Every device shows the same queue. A post another device is sending says so ("Sending from another device"). Stop, Resume,
  Retry and Remove work from any of them.
- The Activity tab and sidebar row have a badge with the number that need the user. It counts every site.
- The layout is one column everywhere, as ADR 0123 decided: cards on the Mac and iPad, one list on the iPhone and Duo.

### Ways in

- **Publish.** The sheet keeps its rows and texts. Once the entry is published, the sheet closes and the chosen posts go
  into the Outbox. A publish that fails keeps the sheet open, as now.
- **A post's Posted card.** Post queues it. The card says Waiting, Sending or what went wrong.
- **Selected posts.** The selection's buttons gain Cross-Post…
- **Catch Up…** in a service's sheet on the Open web page: every published entry of the collections that post there which
  has no post there yet. It is off while the service has no account on this device.

The last two open the same **review** first. It shows how many posts go where, how long that takes, each text, and what is
left out and why (already posted, skipped, has a draft, signed out, too long). Every row starts ticked and can be
unticked. The button says "Queue 38 Posts". Catch Up sends the oldest first, so the account reads in order.

### In the background

- **iPhone and iPad:** a tap that starts sending also starts one continued processing task for the whole Outbox. The system
  shows its Live Activity; we give it the title, subtitle ("12 of 40") and progress. Waiting between posts counts as
  progress.
- If the system ends the task, or the user cancels it in the Live Activity, the queue pauses and Activity shows Resume.
  We found no documented way to tell the two apart, so both do the same.
- If the system refuses the task, posts go out while the app is open. On leaving, the post being sent is finished and the
  rest go on when the app is open again.
- **Mac:** posts go out while the app runs, also with its window closed. Sleep holds them until the Mac wakes.
- After a quit in the middle of a run, the queue goes on at the next launch. A queue that was paused stays paused.

## Rules

1. **Pace.** 30 seconds between two posts to the same account, also when they come from two sites. Different accounts do
   not wait for each other, so the posts of one publish go out one right after the other.
2. **Rate limits.** A service that says "too many requests" is paused for the time it asks, or 5 minutes when it names
   none. The others go on.
3. **Offline.** A post that could not reach the service at all goes back to waiting.
4. **Checked again before sending.** The site is fetched and the entry read again. If it is gone, has a draft or is
   skipped, it is left out. If it already has its post, the job is done, without a word.
5. **Never twice**: see the next section.
6. **Links in batches.** The address of each post is saved in the queue as soon as the service returns it. The links are
   committed to the site together: when the run ends or pauses, and every 10 minutes during a long run. 100 posts to one
   service take about 50 minutes and make about 5 commits, not 100.
7. **A link that can't be saved yet** (offline, the site moved, or the entry now has a draft) stays in the queue and is
   tried again after the next sync or publish. The post is not sent again. The card says Posted.
8. A site that is removed takes its jobs with it, after asking when some are unfinished.

## Never twice

Each measure works without the others.

1. **One job for an entry and a service.** Its id is made from the site, the entry and the service, and is the same on every
   device. Queueing it again while it waits, is being sent or is posted does nothing.
2. **One device sends it.** Each job is one record in the user's private CloudKit database. To send it, a device saves the
   record as sending, and the server refuses the save when another device changed the record first. Only the device whose
   save went through sends the post.
3. **The site is asked.** Its repository is fetched just before the send, for a link another device or person saved.
4. **The service is asked.** On the Fediverse the account's newest 40 posts are searched for the entry's address, and on
   dev.to the account's articles. A post that is there is linked, and none is made. Micropub has no dependable way to ask.
5. **The service refuses a second one.** A Bluesky post has a key made from the entry, so a second replaces the first. A
   Fediverse post carries the same retry key from every device.
6. **A post that may be out** (the app stopped, or no usable answer came) is settled with 4 and 5 at the next try. When they
   can't settle it, for Micropub, or a Fediverse text without the entry's address, it becomes Not known and the user decides.
7. **A device that goes away while sending** holds the job for 10 minutes. Then another may take it, as one that may be out.

The queue follows the device's iCloud setting (ADR 0110). With it off, or with no iCloud account, 2 does not apply, and the
others do. When iCloud is on but can't be reached, posts wait, as they do offline.

A device takes only the jobs whose account it can sign in to. A job that is done or removed stays as a mark for 30 days, so
that a device that was away learns of it. The records hold texts and post addresses, never a secret.

## How it is built

- **`core/outbox`** (new) has the queue, its rules and the review. One file for the device, `outbox.json`, under the data
  directory, written atomically under a lock. It holds the texts, states and post addresses, never tokens. Time is
  passed in, so the rules are tested without waiting.
- **The four services** split their `Post` into sending, which returns the address, and linking, which only changes the
  file. A new step commits many links at once. Their clients gain a typed rate-limit error with the wait.
- **The bridge** gains calls to review, add, read, take the next job, send it, save links, retry, remove, stop and resume.
  Secrets are passed for one send at a time, as now.
- **The shell** has one runner. It asks the core what is due, reads the secret, sends, and sleeps until the next. It owns
  the background task, behind a small protocol so that tests need no system.
- **OmasivSync** keeps the records: a `CrossPost` type in the zone the app already has, saved with the change tag, and
  fetched on the push the app already gets. The core merges what comes in, so its rules are tested without CloudKit.
- **A published entry's Standard.site record** is written again after its Bluesky link is saved, as now. One that fails is
  kept as waiting (ADR 0209).
- **`ActivityEvent`** gains the action `crossPost` and an optional address for Open.

Existing components used: `ActivityRow` and the day cards for the sections, `rowActionStyle()` buttons for the actions,
`formSheet` and `settingsForm` for the review with the ticked rows of Changes to Publish, `BulkButtons` for the selection,
`PostedCard` for a post's state, `StatusNote` for messages. No new look is needed.

## Approaches

1. **Top of Activity** (chosen by the user). One place for every site, with no new tab.
2. **Its own page.** Easy to find on the Mac, but a sixth tab on the iPhone, and empty most of the time.
3. **A page in each site.** Fits the site pages, but a failure is found only by opening the right site.

For the queue: in the core, rather than in the shell, so the rules are tested once and any shell can use them. For links:
in batches, rather than one commit for each post (a build each) or only at the end (a long run would leave the site
without them).
For sharing: one record for each job, rather than the whole queue in the `DeviceState` record, whose merge rules would let
two devices both believe they had a job.

## Known limits

- With iCloud off on a device, a Micropub post can still be made twice by two devices, until its link is saved and synced.
- Two devices that send for one account at the same time can post closer together than 30 seconds, until each has the
  other's change.
- The CloudKit record type must be deployed to production before a release, as `DeviceState` must (ADR 0122).
- The system promises no running time in the background, and a developer reported a task pausing on a locked phone during
  the iOS 26 beta. We could not confirm whether that is fixed.

## Order of work

1. Core: the queue and its rules, the split of the four services, batched links, rate limits, the review, the bridge.
2. The runner, and the two sections in Activity with the badge.
3. The ways in: Publish, the Posted card, selected posts, Catch Up.
4. The background task.
5. The shared records, and the check on two devices: both open with one queue, and one that goes offline while sending.
6. The user's check on a device: a run of 10 minutes with the iPhone locked, one cancelled from the Live Activity, and one
   real post to each service.

## Calls made here, for the user to correct

- Catch Up sends the oldest first.
- After a quit the queue goes on by itself; after a pause it waits for Resume.
- Links are saved every 10 minutes in a long run.
- Queueing 50 or more posts needs no extra tick, unlike Pressroom: the review's button already says the number.
