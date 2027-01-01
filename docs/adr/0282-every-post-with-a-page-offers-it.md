# 0282: Every Reader post with a page offers it under its text

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: ADR 0148 in one point: that only a short post offers the text of its page (its decision 6)
- Related: 0069 (readable copies), 0148 (the Reader's screens)

## Context

"Read the whole page here" was under a post of 120 words or fewer. Many feeds send a longer summary. For those the action was only in the bar, and on
the iPhone only in ⋯, where it was not found.

## Decision

**The button is under every post that has a page to read**, however long its text is. It goes when the page is shown. A post that is a picture with next to no
text, such as a comic, still has none, as its page has nothing more to read. A feed set to "Always read the whole page" gets it by itself, as before.

## Consequences

- A feed that sends its whole text shows a button that adds nothing. The app can't tell a whole text from a long summary.

## Alternatives considered

- **Guessing from the text's end**, such as "…" or "Read more": wrong in both directions.
- **A higher limit**: moves the problem to longer summaries.

## Verification

By reading `PostView.content`. None automated: the rule is one condition in the view.
