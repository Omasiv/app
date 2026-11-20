package media

import "testing"

func TestAttachment(t *testing.T) {
	for _, tt := range []struct{ name, data, mime string }{
		{"notes.TXT", "hello", "text/plain; charset=utf-8"},
		{"report.pdf", "%PDF-1.7", "application/pdf"},
		{"report.pdf", "hello", ""},
		{"script.html", "<script>", ""},
		{"empty.csv", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Attachment(tt.name, []byte(tt.data))
			if tt.mime == "" {
				if err == nil {
					t.Fatal("accepted invalid attachment")
				}
				return
			}
			if err != nil || got.MIME != tt.mime || string(got.Data) != tt.data {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
