package bridge

import (
	"encoding/json"
	"maps"
	"slices"
	"time"

	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// ReaderMergeMarks merges the read marks that the user's other devices shared, a JSON array of wire.ReaderMarks, into this
// device's, and returns what to send them (ADR 0286). Nothing is asked of the network.
func ReaderMergeMarks(dataDir, marksJSON string) *Reply {
	var in []wire.ReaderMarks
	if err := json.Unmarshal([]byte(marksJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	theirs := map[string]reader.ReadState{}
	for _, one := range in {
		state := reader.ReadState{UpToAt: one.UpToAt, Marks: map[string]reader.Mark{}}
		if one.UpTo != "" {
			var err error
			if state.UpTo, err = time.Parse(time.RFC3339Nano, one.UpTo); err != nil {
				return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
			}
		}
		for _, m := range one.Marks {
			state.Marks[m.ID] = reader.Mark{Read: m.Read, At: m.At}
		}
		theirs[one.SourceID] = state
	}
	changed, send, err := reader.NewStore(dataDir).MergeMarks(theirs)
	if err != nil {
		return failureReply(err)
	}
	out := wire.ReaderMarksMerged{Changed: changed, Send: []wire.ReaderMarks{}}
	for _, id := range slices.Sorted(maps.Keys(send)) {
		one := wire.ReaderMarks{SourceID: id, UpToAt: send[id].UpToAt, Marks: []wire.ReaderMark{}}
		if !send[id].UpTo.IsZero() {
			one.UpTo = send[id].UpTo.UTC().Format(time.RFC3339Nano)
		}
		for _, post := range slices.Sorted(maps.Keys(send[id].Marks)) {
			m := send[id].Marks[post]
			one.Marks = append(one.Marks, wire.ReaderMark{ID: post, Read: m.Read, At: m.At})
		}
		out.Send = append(out.Send, one)
	}
	return &Reply{Value: encode(out)}
}
