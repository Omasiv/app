package notes

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var ErrUnclosedFence = errors.New("notes: close the code fence before extracting")

// Extract validates a JavaScript UTF-16 selection and puts a stable relative
// link, with mark after it, in the place of the passage (ADR 0138). It returns
// the selected Markdown as it was written, and the new body.
func Extract(
	body string,
	start, end int,
	selectedText, noteID, title, mark string,
) (string, string, error) {
	if !validID(noteID) || noteID == ScratchpadID {
		return "", "", fmt.Errorf("%w: invalid extracted note id", ErrInvalidID)
	}
	if !utf8.ValidString(body) {
		return "", "", fmt.Errorf("%w: body is not valid UTF-8", ErrInvalidSelection)
	}
	selected, err := SliceUTF16(body, start, end)
	if err != nil {
		return "", "", err
	}
	if selected != selectedText {
		return "", "", fmt.Errorf(
			"%w: selected text no longer matches the editor range",
			ErrInvalidSelection,
		)
	}
	passage := strings.TrimSpace(selected)
	if passage == "" {
		return "", "", fmt.Errorf("%w: no text is selected", ErrInvalidSelection)
	}
	if hasUnclosedFence(body) {
		return "", "", ErrUnclosedFence
	}
	if strings.TrimSpace(title) == "" {
		title = "Untitled note"
	}
	label := strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "\r", " ", "\n", " ").
		Replace(title)
	link := fmt.Sprintf("[%s](notes/%s.md)", label, noteID)
	if mark != "" {
		link += " " + mark
	}
	before, err := SliceUTF16(body, 0, start)
	if err != nil {
		return "", "", err
	}
	after := body[len(before)+len(selected):]
	at := strings.Index(selected, passage)
	before += selected[:at]
	after = selected[at+len(passage):] + after
	// A link does not work in a block of code, so there the passage stays.
	inCode := hasUnclosedFence(before)
	if fillsLines(before, after) {
		before += "- "
	}
	updated := before + link + after
	if inCode || hasUnclosedFence(updated) {
		updated = appendExtractedLink(body, "- "+link)
	}
	return selected, updated, nil
}

// fillsLines says whether nothing else is on the lines between the two texts.
func fillsLines(before, after string) bool {
	line := before[strings.LastIndexByte(before, '\n')+1:]
	rest, _, _ := strings.Cut(after, "\n")
	return strings.TrimSpace(line) == "" && strings.TrimSpace(rest) == ""
}

func appendExtractedLink(body, link string) string {
	if finalExtractedSection(body) {
		if strings.HasSuffix(body, "\n") {
			return body + link + "\n"
		}
		return body + "\n" + link + "\n"
	}
	separator := "\n\n"
	if strings.HasSuffix(body, "\n\n") {
		separator = ""
	} else if strings.HasSuffix(body, "\n") {
		separator = "\n"
	}
	return body + separator + "## Extracted notes\n\n" + link + "\n"
}

func finalExtractedSection(body string) bool {
	lastHeading, lastTitle := -1, ""
	offset := 0
	for _, line := range strings.SplitAfter(body, "\n") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\n"))
		if strings.HasPrefix(trimmed, "## ") {
			lastHeading, lastTitle = offset, trimmed
		}
		offset += len(line)
	}
	return lastHeading >= 0 && lastTitle == "## Extracted notes"
}

func hasUnclosedFence(body string) bool {
	var fence byte
	fenceLen := 0
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if indent > 3 || len(trimmed) < 3 {
			continue
		}
		mark := trimmed[0]
		if mark != '`' && mark != '~' {
			continue
		}
		n := 0
		for n < len(trimmed) && trimmed[n] == mark {
			n++
		}
		if n < 3 {
			continue
		}
		rest := strings.TrimSpace(trimmed[n:])
		if fence == 0 {
			if mark == '`' && strings.Contains(rest, "`") {
				continue
			}
			fence, fenceLen = mark, n
			continue
		}
		if mark == fence && n >= fenceLen && rest == "" {
			fence, fenceLen = 0, 0
		}
	}
	return fence != 0
}
