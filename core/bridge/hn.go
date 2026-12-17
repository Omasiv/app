package bridge

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Omasiv/app/core/clip"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// ReaderHNThread reads a Hacker News story and its comments. input is an item page address
// (https://news.ycombinator.com/item?id=…) or the bare id. Read-only; text is converted to Markdown.
func ReaderHNThread(input string) *Reply {
	id, ok := clip.HNItemID(input)
	if !ok {
		n, err := strconv.Atoi(input)
		if err != nil || n <= 0 {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errNotHNItem})
		}
		id = n
	}
	client := &http.Client{Timeout: 20 * time.Second}
	t, err := clip.HNThreadOf(context.Background(), client, "", id)
	if err != nil {
		return failureReply(err)
	}
	out, err := hnThreadWire(t)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(out)}
}

// hnThreadWire is a thread in its wire shape: comments flattened in reading order, text as Markdown.
func hnThreadWire(t clip.HNThread) (wire.HNThread, error) {
	out := wire.HNThread{
		ID: t.ID, Title: t.Title, URL: t.URL, Author: t.Author, Points: t.Points,
		CommentCount: t.Comments, Link: clip.HNDiscussion(t.ID), Trimmed: t.Trimmed,
		Replies: []wire.HNReply{},
	}
	if !t.At.IsZero() {
		out.At = t.At.UTC().Format(time.RFC3339)
	}
	text, err := clip.HTMLToMarkdown(t.Text)
	if err != nil {
		return wire.HNThread{}, err
	}
	out.Text = text
	out.Replies = append(out.Replies, flattenHN(t.Replies, 1)...)
	return out, nil
}

// flattenHN lists comments in reading order, each with its depth. A comment's text is converted from HN's HTML.
func flattenHN(cs []clip.HNComment, depth int) []wire.HNReply {
	var out []wire.HNReply
	for _, c := range cs {
		text, err := clip.HTMLToMarkdown(c.Text)
		if err != nil {
			text = ""
		}
		row := wire.HNReply{ID: c.ID, Author: c.Author, Text: text, Removed: c.Removed, Depth: depth}
		if !c.At.IsZero() {
			row.At = c.At.UTC().Format(time.RFC3339)
		}
		out = append(out, row)
		out = append(out, flattenHN(c.Replies, depth+1)...)
	}
	return out
}

var errNotHNItem = errors.New("reader: not a Hacker News item address or id")
