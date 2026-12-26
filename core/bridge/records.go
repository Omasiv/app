package bridge

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/wire"
)

// DataRecords lists the records a ref field can point at (ADR 0228): those of the data file at path file in the site,
// under its top-level key, or of the file itself when key is "". It reads the publish branch. Value is a list of
// wire.DataRecord.
func DataRecords(dir, branch, prefix, username, token, file, key string) *Reply {
	if file == "." || !fs.ValidPath(file) || strings.Contains(file, `\`) {
		return &Reply{Code: wire.CodeInvalid, Message: fmt.Sprintf("%q is not a file in the site", file), Path: file}
	}
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if err := st.snap.Ensure(file); err != nil {
		return failureReply(err)
	}
	records, err := content.Records(st.snap.Main, file, key)
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.DataRecord, 0, len(records))
	for _, r := range records {
		out = append(out, wire.DataRecord{Value: r.Value, Label: r.Label})
	}
	return &Reply{Value: encode(out)}
}
