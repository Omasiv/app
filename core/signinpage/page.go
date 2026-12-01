// Package signinpage renders the page a browser lands on after a Bluesky or Fediverse sign-in
// (docs/design/sign-in-callback-pages.html). It is plain HTML from Go templates: no scripts, no
// outside requests and no links, so it needs nothing from the app's UI.
package signinpage

import (
	"html/template"
	"net/http"
)

// Tone colours the status line: ok (green), warn (amber) or bad (red).
type Tone string

const (
	ToneOK   Tone = "ok"
	ToneWarn Tone = "warn"
	ToneBad  Tone = "bad"
)

// Page is one state of the callback page. Who is shown in monospace when set.
type Page struct {
	Status  string // the status line: "Connected", "Cancelled"
	Tone    Tone
	Heading string
	Body    string
	Who     string // an account or server name; "" hides it
	Next    string // the closing line after "You can close this tab." or instead of it
	Close   bool   // whether to show "You can close this tab."
	Code    int    // the HTTP status to send
}

// Write sends p as an HTML page with the given status code.
func Write(w http.ResponseWriter, p Page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	code := p.Code
	if code == 0 {
		code = http.StatusOK
	}
	w.WriteHeader(code)
	_ = pageTemplate.Execute(w, p)
}

// Connected is the page after a Fediverse account is saved: the server is named.
func Connected(heading, server, next string) Page {
	return Page{
		Status: "Connected", Tone: ToneOK, Heading: heading,
		Body: "Your account on " + server + " can now post entries and read replies from this device.",
		Next: next, Close: true, Code: http.StatusOK,
	}
}

// Complete is the page the atproto callback shows: it cannot yet know whether the token exchange
// will succeed, so it says only that the browser step is done.
func Complete() Page {
	return Page{
		Status: "Complete", Tone: ToneOK, Heading: "Bluesky sign-in complete",
		Body: "The browser step is done. omasiv is finishing the sign-in.",
		Next: "Go back to omasiv to see the account.", Close: true, Code: http.StatusOK,
	}
}

// Cancelled is the page when the person said no in the browser.
func Cancelled() Page {
	return Page{
		Status: "Cancelled", Tone: ToneWarn, Heading: "Sign-in was cancelled",
		Body: "Nothing was changed. No account was added to omasiv.",
		Next: "To try again, start the sign-in from omasiv.", Close: true, Code: http.StatusBadRequest,
	}
}

// Failed is the page when the sign-in could not be completed.
func Failed(service string, code int) Page {
	return Page{
		Status: "Didn't finish", Tone: ToneBad, Heading: "The sign-in didn't finish",
		Body: service + " couldn't complete the sign-in. Nothing was saved. The most common cause is a link that was already used or has expired.",
		Next: "Go back to omasiv and start again.", Close: true, Code: code,
	}
}

// Mismatch is the page for a link from an earlier attempt, or from another program.
func Mismatch() Page {
	return Page{
		Status: "Not this sign-in", Tone: ToneWarn, Heading: "This link doesn't match",
		Body: "This page came from a sign-in that omasiv isn't waiting for. The sign-in in the app is still open.",
		Next: "If nothing happens in omasiv, start the sign-in again.", Close: false, Code: http.StatusBadRequest,
	}
}

var pageTemplate = template.Must(template.New("signin").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>omasiv: {{.Heading}}</title>
<style>
  :root { --bg:#F6F1E9; --text:#1E1B26; --muted:#42424F; --faint:#6A6475; --hair:#E3DBCC;
          --accent:#5B54C8; --ok:#1F7A4D; --warn:#8A5A00; --bad:#A3271C; }
  @media (prefers-color-scheme: dark) {
    :root { --bg:#17151F; --text:#F1ECE2; --muted:#9C96AB; --faint:#9C96AB; --hair:#2E2B3A;
            --accent:#A39CFF; --ok:#7BD8A3; --warn:#F2C36B; --bad:#FFA199; }
  }
  * { box-sizing: border-box; }
  html, body { height: 100%; }
  body { margin: 0; background: var(--bg); color: var(--text);
         font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }
  .page { min-height: 100%; padding: 40px 44px 44px; display: flex; flex-direction: column; gap: 22px; max-width: 640px; }
  .mark { width: 34px; height: auto; display: block; color: var(--text); }
  .status { display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600;
            letter-spacing: .02em; text-transform: uppercase; color: var(--muted); }
  .status i { width: 8px; height: 8px; border-radius: 50%; background: currentColor; display: inline-block; }
  .ok { color: var(--ok); } .warn { color: var(--warn); } .bad { color: var(--bad); }
  h1 { font-size: 22px; font-weight: 650; line-height: 1.25; margin: 0; letter-spacing: -.01em; }
  .body { font-size: 15px; line-height: 1.55; color: var(--muted); margin: 0; max-width: 46ch; }
  .who { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 13px; color: var(--text); }
  .next { margin-top: auto; padding-top: 18px; border-top: 1px solid var(--hair); font-size: 13px; color: var(--faint); }
  .next strong { color: var(--text); font-weight: 600; }
</style>
</head>
<body>
<main class="page">
  <svg class="mark" viewBox="0 0 526 451" aria-hidden="true"><path d="M420 195 A198 198 0 1 0 197 420" fill="none" stroke="currentColor" stroke-width="49" stroke-linecap="round"/><path d="M248.5 248.5 H505.5 M248.5 294 H469 M248.5 385 H394 M248.5 430.5 H486.5" fill="none" stroke="var(--faint)" stroke-width="41" stroke-linecap="round"/><path d="M248.5 339.5 H497.5" fill="none" stroke="var(--accent)" stroke-width="41" stroke-linecap="round"/></svg>
  <div class="status {{.Tone}}"><i></i>{{.Status}}</div>
  <h1>{{.Heading}}</h1>
  <p class="body">{{.Body}}{{if .Who}} <span class="who">{{.Who}}</span>{{end}}</p>
  <p class="next">{{if .Close}}<strong>You can close this tab.</strong> {{end}}{{.Next}}</p>
</main>
</body>
</html>
`))
