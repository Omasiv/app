package bridge

import (
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestDataRecordsAreListedAndAMissingFileIsNamed(t *testing.T) {
	files := readFiles()
	files["data/authors.yml"] = &fstest.MapFile{Data: []byte("sid:\n  name: Sid\nana:\n  name: Ana\n")}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var got []wire.DataRecord
	mustValue(t, DataRecords(dir, "main", "omasiv", "", "", "data/authors.yml", ""), &got)
	if len(got) != 2 || got[0] != (wire.DataRecord{Value: "sid", Label: "Sid"}) {
		t.Fatalf("records = %+v", got)
	}
	if r := DataRecords(dir, "main", "omasiv", "", "", "data/none.yml", ""); r.Code != wire.CodeNotFound {
		t.Fatalf("a missing file: code = %q (%s)", r.Code, r.Message)
	}
	for _, bad := range []string{"", ".", "../x.yml", "/etc/passwd", `data\a.yml`} {
		if r := DataRecords(dir, "main", "omasiv", "", "", bad, ""); r.Code != wire.CodeInvalid {
			t.Errorf("%q: code = %q", bad, r.Code)
		}
	}
}
