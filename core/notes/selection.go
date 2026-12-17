package notes

import (
	"errors"
	"fmt"
	"unicode/utf16"
	"unicode/utf8"
)

var ErrInvalidSelection = errors.New("notes: invalid UTF-16 selection")

// SliceUTF16 returns the half-open range expressed in JavaScript UTF-16 code
// units. A range cannot split a surrogate pair.
func SliceUTF16(body string, start, end int) (string, error) {
	if start < 0 || end < start {
		return "", fmt.Errorf("%w: range %d:%d", ErrInvalidSelection, start, end)
	}
	boundaries := map[int]int{0: 0}
	units := 0
	for byteAt, r := range body {
		units += len(utf16.Encode([]rune{r}))
		boundaries[units] = byteAt + utf8.RuneLen(r)
	}
	begin, ok := boundaries[start]
	if !ok {
		return "", fmt.Errorf(
			"%w: start %d splits a surrogate pair or exceeds body",
			ErrInvalidSelection,
			start,
		)
	}
	finish, ok := boundaries[end]
	if !ok {
		return "", fmt.Errorf(
			"%w: end %d splits a surrogate pair or exceeds body",
			ErrInvalidSelection,
			end,
		)
	}
	return body[begin:finish], nil
}
