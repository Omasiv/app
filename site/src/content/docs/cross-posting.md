---
title: Cross-posting
description: Send a published entry to Bluesky, the fediverse, Micropub and dev.to without posting twice.
order: 7
group: Guides
---

Your site is the original. Cross-posting sends copies that link back to it.

## Where posts can go

- Bluesky, and Standard.site
- The fediverse, through the Mastodon API
- Micropub endpoints
- dev.to, for long-form entries

The fediverse, Micropub, dev.to and Outbox flows have not been validated against real services yet. Try them with an account you can afford to clutter.

## Choose per collection what gets posted

Each destination has a rule per collection: **Never**, **Ask me** or **Always**. When you publish, the dialog lists every destination set to Ask me or Always, with the text it would send. You can edit the text for that entry or skip a destination. Ask me rows start switched off.

A warning, such as a text over the limit or a signed-out account, never blocks the publish.

## The Outbox

Posts go through the Outbox, a queue kept on disk for each site. It paces posts per destination and checks state before every send, so an entry is never posted twice. Bulk sends and Catch up show a plan for you to review before anything is queued.

Rate limits, sign-outs and failures show as visible states. A post that may already have gone out is never retried silently.

The Outbox sends while the app is open and resumes its queue when you launch it again.
