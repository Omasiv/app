package release

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersionsAreInTheOrderTheyWereReleased(t *testing.T) {
	order := []string{"0.0.9", "0.1.0-beta.2", "0.1.0-beta.3", "0.1.0-beta.10", "0.1.0", "0.1.1-beta.1", "0.1.1", "0.10.0", "1.0.0"}
	for i := range order {
		for j := range order {
			a, ok := Parse(order[i])
			b, ok2 := Parse("v" + order[j])
			if !ok || !ok2 {
				t.Fatalf("%s or %s could not be read", order[i], order[j])
			}
			if got := a.After(b); got != (i > j) {
				t.Errorf("%s after %s = %v", order[i], order[j], got)
			}
		}
	}
	for _, bad := range []string{"", "1.0", "0.1.0-beta", "0.1.0-rc.1", "0.1.0 (4)", "a.b.c", "0.1.0.1", "-1.0.0", "0.1.0-beta.-2"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("%q was read as a version", bad)
		}
	}
}

func item(version, asset string, draft bool) string {
	at := "https://github.com/Omasiv/app/releases/"
	flag := "false"
	if draft {
		flag = "true"
	}
	return `{"tag_name":"v` + version + `","draft":` + flag + `,"html_url":"` + at + `tag/v` + version + `","assets":[{"name":"SHA256SUMS","browser_download_url":"` +
		at + `download/v` + version + `/SHA256SUMS"},{"name":"` + asset + `","browser_download_url":"` + at + `download/v` + version + `/` + asset + `"}]}`
}

func serve(t *testing.T, status int, body string) (*httptest.Server, *[]*http.Request) {
	t.Helper()
	var asked []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &asked
}

func TestTheNewestReleaseForThisVersion(t *testing.T) {
	dmg := func(v string) string { return item(v, "omasiv-"+v+"-macos.dmg", false) }
	for _, c := range []struct {
		name, current string
		releases      []string
		want          string
	}{
		{"a beta is told of a newer beta", "0.1.0-beta.2", []string{dmg("0.1.0-beta.3"), dmg("0.1.0-beta.10"), dmg("0.1.0-beta.2")}, "0.1.0-beta.10"},
		{"a beta is told of a release", "0.1.0-beta.2", []string{dmg("0.1.0"), dmg("0.1.0-beta.3")}, "0.1.0"},
		{"a release is not told of a beta", "0.1.0", []string{dmg("0.2.0-beta.1"), dmg("0.1.0")}, ""},
		{"a release is told of a release", "0.1.0", []string{dmg("0.2.0-beta.1"), dmg("0.1.1")}, "0.1.1"},
		{"this is the newest", "0.1.0-beta.3", []string{dmg("0.1.0-beta.3"), dmg("0.0.1-beta.9")}, ""},
		{"no disk image", "0.1.0", []string{item("0.2.0", "omasiv-0.2.0-linux.zip", false)}, ""},
		{"a draft", "0.1.0", []string{item("0.2.0", "omasiv-0.2.0-macos.dmg", true)}, ""},
		{"another kind of tag", "0.1.0", []string{item("nightly", "omasiv-nightly-macos.dmg", false)}, ""},
		{"none", "0.1.0", nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv, _ := serve(t, 200, "["+strings.Join(c.releases, ",")+"]")
			got, err := Check(context.Background(), srv.Client(), srv.URL, c.current)
			if err != nil || got.Version != c.want {
				t.Fatalf("update = %+v, %v, want %q", got, err, c.want)
			}
			if c.want != "" && (got.Download != "https://github.com/Omasiv/app/releases/download/v"+c.want+"/omasiv-"+c.want+"-macos.dmg" ||
				got.Page != "https://github.com/Omasiv/app/releases/tag/v"+c.want) {
				t.Fatalf("addresses = %+v", got)
			}
		})
	}
}

func TestAnAddressElsewhereIsNotOffered(t *testing.T) {
	body := strings.ReplaceAll(item("0.2.0", "omasiv-0.2.0-macos.dmg", false), "https://github.com/Omasiv/", "https://example.com/Omasiv/")
	srv, _ := serve(t, 200, "["+body+"]")
	if got, err := Check(context.Background(), srv.Client(), srv.URL, "0.1.0"); err != nil || got.Version != "" {
		t.Fatalf("update = %+v, %v", got, err)
	}
}

func TestTheCheckSaysOnlyThatItIsOmasiv(t *testing.T) {
	srv, asked := serve(t, 200, "[]")
	if _, err := Check(context.Background(), srv.Client(), srv.URL, "0.1.0-beta.3"); err != nil {
		t.Fatal(err)
	}
	r := (*asked)[0]
	if r.UserAgent() != "Omasiv" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || strings.Contains(r.URL.String(), "beta.3") {
		t.Fatalf("asked %s with %v", r.URL, r.Header)
	}
}

func TestAFailedCheckIsAnError(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
	}{{403, "[]"}, {500, ""}, {200, "<html>"}} {
		srv, _ := serve(t, c.status, c.body)
		if _, err := Check(context.Background(), srv.Client(), srv.URL, "0.1.0"); err == nil {
			t.Errorf("%d %q gave no error", c.status, c.body)
		}
	}
	if _, err := Check(context.Background(), http.DefaultClient, "http://127.0.0.1:0", ""); err == nil {
		t.Error("a build without a version asked")
	}
}
