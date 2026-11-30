package updates

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestParsePublicKey(t *testing.T) {
	_, pub := newTestKey(t)
	good := base64.StdEncoding.EncodeToString(pub)

	tests := []struct {
		name    string
		text    string
		want    []byte // nil with no error: no key
		wantErr bool
	}{
		{"blank is no key", "", nil, false},
		{"whitespace is no key", "  \n\t ", nil, false},
		{"valid key", good + "\n", pub, false},
		{"surrounding spaces", "  " + good + "  \n", pub, false},
		{"not base64", "%%%", nil, true},
		{"too short", base64.StdEncoding.EncodeToString([]byte("short")), nil, true},
		{
			"too long",
			base64.StdEncoding.EncodeToString(append(append([]byte{}, pub...), 1)),
			nil,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePublicKey(tt.text)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePublicKey error = %v, wantErr %v", err, tt.wantErr)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("key = %x, want %x", got, tt.want)
			}
		})
	}
}

// The committed publickey.txt must parse. An empty file is valid (unsigned builds); anything else
// has to be a real key, so a bad paste fails the tests rather than the first release.
func TestEmbeddedPublicKeyParses(t *testing.T) {
	if _, err := ParsePublicKey(EmbeddedPublicKey); err != nil {
		t.Fatalf("publickey.txt does not parse: %v", err)
	}
}
