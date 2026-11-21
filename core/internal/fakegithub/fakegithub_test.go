package fakegithub_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakegithub"
)

func post(t *testing.T, u string, form url.Values) map[string]any {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, u, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFakeIssuesAndKillsTokens(t *testing.T) {
	gh := fakegithub.New(t, "c")
	tokenURL := gh.LoginURL() + "/login/oauth/access_token"
	dc := post(t, gh.LoginURL()+"/login/device/code", url.Values{"client_id": {"c"}})
	poll := url.Values{
		"client_id":   {"c"},
		"device_code": {dc["device_code"].(string)},
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	if got := post(t, tokenURL, poll)["error"]; got != "authorization_pending" {
		t.Fatalf("first poll = %v", got)
	}
	if got := post(t, tokenURL, poll); got["error"] != "slow_down" ||
		got["interval"].(float64) != 10 {
		t.Fatalf("poll too fast = %v", got)
	}
	gh.SetInterval(0)
	dc = post(t, gh.LoginURL()+"/login/device/code", url.Values{"client_id": {"c"}})
	poll.Set("device_code", dc["device_code"].(string))
	var issued []string
	gh.OnToken(func(a string) { issued = append(issued, a) })
	gh.Approve(gh.LastUserCode(), "octocat", 42)
	first := post(t, tokenURL, poll)
	if first["access_token"] != "test-access-1" || first["refresh_token"] != "test-refresh-1" ||
		first["expires_in"].(float64) != 28800 {
		t.Fatalf("token = %v", first)
	}
	refresh := url.Values{
		"client_id":     {"c"},
		"grant_type":    {"refresh_token"},
		"refresh_token": {"test-refresh-1"},
	}
	if second := post(t, tokenURL, refresh); second["access_token"] != "test-access-2" {
		t.Fatalf("refresh = %v", second)
	}
	if again := post(t, tokenURL, refresh); again["error"] != "bad_refresh_token" {
		t.Fatalf("second use of a refresh token = %v", again)
	}
	if len(issued) != 2 || issued[1] != "test-access-2" {
		t.Fatalf("OnToken saw %v", issued)
	}
	if d, p, r, u := gh.Counts(); d != 2 || p != 3 || r != 2 || u != 0 {
		t.Fatalf("Counts = %d %d %d %d", d, p, r, u)
	}
}
