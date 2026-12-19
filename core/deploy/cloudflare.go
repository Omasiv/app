package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// CloudflareID is the stable ID of the Cloudflare provider. It predates Workers support and stays
// so links and tokens saved earlier keep working (pressroom ADR 0052).
const CloudflareID = "cloudflare-pages"

const cloudflareAPI = "https://api.cloudflare.com/client/v4"

// Cloudflare reads Pages projects and deployments, and Workers scripts and their builds (Workers
// Builds). It only reads. The token needs Pages: Read; for Workers, also Workers Scripts: Read and
// Workers Builds Configuration: Read. Workers are skipped silently when the token lacks them.
//
// Carried over from pressroom ADR 0052, which says these were not checked against a real account:
// the Workers script tag field, and the Workers build-log shape (read tolerantly here).
type Cloudflare struct{ c client }

// NewCloudflare returns the Cloudflare provider. base is "" for the public API; tests pass a fake.
func NewCloudflare(base string) *Cloudflare {
	if base == "" {
		base = cloudflareAPI
	}
	return &Cloudflare{c: newClient(base)}
}

func (cf *Cloudflare) ID() string   { return CloudflareID }
func (cf *Cloudflare) Name() string { return "Cloudflare" }

// cfEnvelope is the wrapper every Cloudflare answer has.
type cfEnvelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	ResultInfo struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

// check turns a failed envelope into an error. Cloudflare reports most failures in the body.
func (e cfEnvelope) check() error {
	if e.Success {
		return nil
	}
	if len(e.Errors) > 0 {
		return &repo.Error{Code: repo.CodeNetwork,
			Err: fmt.Errorf("Cloudflare says: %s (error %d)", e.Errors[0].Message, e.Errors[0].Code)}
	}
	return &repo.Error{Code: repo.CodeNetwork, Err: errors.New("Cloudflare reported a failure")}
}

// ---- IDs ----
//
// A project's ID carries what the other calls need: "pages/<account>/<project>" for a Pages
// project, and "worker/<account>/<tag>" for a Worker, whose builds are keyed by its tag.

const (
	kindPages  = "pages"
	kindWorker = KindWorker
)

type cfRef struct{ kind, account, key string }

func parseCFRef(id string) (cfRef, error) {
	parts := strings.SplitN(id, "/", 3)
	if len(parts) != 3 || parts[2] == "" || (parts[0] != kindPages && parts[0] != kindWorker) {
		return cfRef{}, &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("not a Cloudflare project ID: %q", id)}
	}
	return cfRef{kind: parts[0], account: parts[1], key: parts[2]}, nil
}

// ---- accounts and projects ----

type cfAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (cf *Cloudflare) accounts(ctx context.Context, token string) ([]cfAccount, error) {
	var out struct {
		cfEnvelope
		Result []cfAccount `json:"result"`
	}
	if err := cf.c.getJSON(ctx, token, "/accounts", url.Values{"per_page": {"50"}}, &out); err != nil {
		return nil, err
	}
	if err := out.check(); err != nil {
		return nil, err
	}
	return out.Result, nil
}

// tokenAccounts are the accounts to read: the typed one, else those the token can list. A typed account
// gets its name when the token can list it.
func (cf *Cloudflare) tokenAccounts(ctx context.Context, token, account string) ([]Account, error) {
	as, err := cf.accounts(ctx, token)
	if account != "" {
		for _, a := range as {
			if a.ID == account {
				return []Account{{ID: a.ID, Name: a.Name}}, nil
			}
		}
		return []Account{{ID: account, Name: account}}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(as) == 0 {
		return nil, &repo.Error{Code: repo.CodeInvalid,
			Err: errors.New("this token can't list your Cloudflare accounts; enter the account ID too")}
	}
	out := make([]Account, 0, len(as))
	for _, a := range as {
		out = append(out, Account(a))
	}
	return out, nil
}

func (cf *Cloudflare) Verify(ctx context.Context, token, account string) ([]Account, error) {
	as, err := cf.tokenAccounts(ctx, token, account)
	if err != nil {
		return nil, err
	}
	// A typed account proves nothing about the token, so it is checked by listing its projects.
	if account != "" {
		if _, err := cf.pagesProjects(ctx, token, as[0]); err != nil {
			return nil, err
		}
	}
	return as, nil
}

func (cf *Cloudflare) Projects(ctx context.Context, token, account string) ([]Project, error) {
	as, err := cf.tokenAccounts(ctx, token, account)
	if err != nil {
		return nil, err
	}
	var out []Project
	for _, a := range as {
		pages, err := cf.pagesProjects(ctx, token, a)
		if err != nil {
			return nil, err
		}
		out = append(out, pages...)
		// Workers need their own permissions; a token without them still lists its Pages projects.
		if ws, err := cf.workers(ctx, token, a); err == nil {
			out = append(out, ws...)
		}
	}
	return out, nil
}

type cfPagesProject struct {
	Name      string `json:"name"`
	Subdomain string `json:"subdomain"`
}

// pagesProjects walks the pages of an account's Pages projects. Pages accepts only small page
// sizes, so the default size is used and the pages are walked, up to 20 of them.
func (cf *Cloudflare) pagesProjects(ctx context.Context, token string, account Account) ([]Project, error) {
	var out []Project
	for page := 1; page <= 20; page++ {
		var resp struct {
			cfEnvelope
			Result []cfPagesProject `json:"result"`
		}
		q := url.Values{"page": {strconv.Itoa(page)}}
		if err := cf.c.getJSON(ctx, token, cfAccountPath(account.ID)+"/pages/projects", q, &resp); err != nil {
			return nil, err
		}
		if err := resp.check(); err != nil {
			return nil, err
		}
		for _, p := range resp.Result {
			out = append(out, Project{
				ID:      kindPages + "/" + account.ID + "/" + p.Name,
				Name:    p.Name,
				Account: account.Name,
				URL:     "https://" + p.Subdomain,
			})
		}
		if page >= resp.ResultInfo.TotalPages || len(resp.Result) == 0 {
			break
		}
	}
	return out, nil
}

type cfWorker struct {
	ID  string `json:"id"`
	Tag string `json:"tag"`
}

func (cf *Cloudflare) workers(ctx context.Context, token string, account Account) ([]Project, error) {
	var resp struct {
		cfEnvelope
		Result []cfWorker `json:"result"`
	}
	if err := cf.c.getJSON(ctx, token, cfAccountPath(account.ID)+"/workers/scripts", nil, &resp); err != nil {
		return nil, err
	}
	if err := resp.check(); err != nil {
		return nil, err
	}
	var out []Project
	for _, w := range resp.Result {
		tag := w.Tag
		if tag == "" {
			tag = w.ID // the script name stands in for a missing tag
		}
		out = append(out, Project{
			ID:      kindWorker + "/" + account.ID + "/" + tag,
			Name:    w.ID,
			Account: account.Name,
			Kind:    KindWorker,
		})
	}
	return out, nil
}

func cfAccountPath(account string) string { return "/accounts/" + url.PathEscape(account) }

// ---- builds ----

// cfPagesStage maps Pages' stage names to the shared stage and status. Pages reports the stage it
// is at with a status of its own.
var cfPagesStage = map[string]string{
	"queued":     StageQueue,
	"initialize": StageBuild,
	"clone_repo": StageBuild,
	"build":      StageBuild,
	"deploy":     StageDeploy,
}

func cfPagesStatus(s string) string {
	switch strings.ToLower(s) {
	case "success":
		return StatusSuccess
	case "failure", "failed":
		return StatusFailure
	case "canceled", "cancelled":
		return StatusCancel
	}
	return StatusActive // "active", "idle"
}

func cfPagesTrigger(t string) string {
	switch t {
	case "ad_hoc":
		return TriggerUpload
	case "deploy_hook":
		return TriggerHook
	case "":
		return TriggerUnknown
	}
	return TriggerPush
}

func (cf *Cloudflare) pagesBuilds(ctx context.Context, token, account, project string) ([]Build, error) {
	var resp struct {
		cfEnvelope
		Result []struct {
			ID        string    `json:"id"`
			URL       string    `json:"url"`
			CreatedOn time.Time `json:"created_on"`
			Trigger   struct {
				Type     string `json:"type"`
				Metadata struct {
					Branch     string `json:"branch"`
					CommitHash string `json:"commit_hash"`
					Message    string `json:"commit_message"`
				} `json:"metadata"`
			} `json:"deployment_trigger"`
			LatestStage struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"latest_stage"`
		} `json:"result"`
	}
	path := cfAccountPath(account) + "/pages/projects/" + url.PathEscape(project) + "/deployments"
	if err := cf.c.getJSON(ctx, token, path, nil, &resp); err != nil {
		return nil, err
	}
	if err := resp.check(); err != nil {
		return nil, err
	}
	out := make([]Build, 0, len(resp.Result))
	for _, r := range resp.Result {
		stage, ok := cfPagesStage[r.LatestStage.Name]
		if !ok {
			stage = StageBuild
		}
		out = append(out, Build{
			ID: r.ID, Created: r.CreatedOn, URL: r.URL,
			Trigger: cfPagesTrigger(r.Trigger.Type), Branch: r.Trigger.Metadata.Branch,
			CommitHash: r.Trigger.Metadata.CommitHash, Message: r.Trigger.Metadata.Message,
			Stage: stage, Status: cfPagesStatus(r.LatestStage.Status),
		})
	}
	return out, nil
}

// cfWorkerBuildStatus reads a Workers Build's outcome, then its status when the outcome is unknown.
func cfWorkerBuildStatus(outcome, status string) (stage, st string) {
	switch strings.ToLower(outcome) {
	case "success", "succeeded":
		return StageDeploy, StatusSuccess
	case "failure", "failed", "fail":
		return StageBuild, StatusFailure
	case "canceled", "cancelled":
		return StageBuild, StatusCancel
	}
	switch strings.ToLower(status) {
	case "failed":
		return StageBuild, StatusFailure
	case "canceled", "cancelled":
		return StageBuild, StatusCancel
	case "success", "succeeded", "stopped":
		return StageDeploy, StatusSuccess
	}
	return StageBuild, StatusActive
}

func (cf *Cloudflare) workerBuilds(ctx context.Context, token, account, tag string) ([]Build, error) {
	var resp struct {
		cfEnvelope
		Result []struct {
			UUID         string    `json:"build_uuid"`
			Status       string    `json:"status"`
			BuildOutcome string    `json:"build_outcome"`
			CreatedOn    time.Time `json:"created_on"`
			Trigger      struct {
				Source     string `json:"build_trigger_source"`
				Branch     string `json:"branch"`
				CommitHash string `json:"commit_hash"`
				Message    string `json:"commit_message"`
			} `json:"build_trigger_metadata"`
		} `json:"result"`
	}
	path := cfAccountPath(account) + "/builds/workers/" + url.PathEscape(tag) + "/builds"
	if err := cf.c.getJSON(ctx, token, path, nil, &resp); err != nil {
		return nil, err
	}
	if err := resp.check(); err != nil {
		return nil, err
	}
	out := make([]Build, 0, len(resp.Result))
	for _, r := range resp.Result {
		stage, status := cfWorkerBuildStatus(r.BuildOutcome, r.Status)
		out = append(out, Build{
			ID: r.UUID, Created: r.CreatedOn, Trigger: TriggerPush,
			Branch: r.Trigger.Branch, CommitHash: r.Trigger.CommitHash, Message: r.Trigger.Message,
			Stage: stage, Status: status,
		})
	}
	// Newest first, whatever order the API used.
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out, nil
}

func (cf *Cloudflare) Builds(ctx context.Context, token, project string, limit int) ([]Build, error) {
	ref, err := parseCFRef(project)
	if err != nil {
		return nil, err
	}
	var out []Build
	if ref.kind == kindWorker {
		out, err = cf.workerBuilds(ctx, token, ref.account, ref.key)
	} else {
		out, err = cf.pagesBuilds(ctx, token, ref.account, ref.key)
	}
	if err != nil {
		return nil, err
	}
	// The API takes no page size on this call, so the limit is applied here.
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ---- logs ----

func (cf *Cloudflare) Log(ctx context.Context, token, project, build string, tail int) ([]string, int, error) {
	ref, err := parseCFRef(project)
	if err != nil {
		return nil, 0, err
	}
	var path string
	if ref.kind == kindWorker {
		path = cfAccountPath(ref.account) + "/builds/builds/" + url.PathEscape(build) + "/logs"
	} else {
		path = cfAccountPath(ref.account) + "/pages/projects/" + url.PathEscape(ref.key) +
			"/deployments/" + url.PathEscape(build) + "/history/logs"
	}
	var resp struct {
		cfEnvelope
		Result json.RawMessage `json:"result"`
	}
	if err := cf.c.getJSON(ctx, token, path, nil, &resp); err != nil {
		return nil, 0, err
	}
	if err := resp.check(); err != nil {
		return nil, 0, err
	}
	lines := parseCFLogLines(resp.Result)
	total := len(lines)
	var meta struct {
		Total int `json:"total"`
	}
	if json.Unmarshal(resp.Result, &meta) == nil && meta.Total > total {
		total = meta.Total
	}
	if tail > 0 && len(lines) > tail {
		lines = lines[len(lines)-tail:]
	}
	return lines, total, nil
}

// parseCFLogLines reads a build log tolerantly: a list of lines, or an object holding one under
// lines, data, logs or entries. Each line is a string, a [time, text] pair, or an object with a
// line, message, text or msg field.
func parseCFLogLines(raw json.RawMessage) []string {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil {
			return nil
		}
		for _, k := range []string{"lines", "data", "logs", "entries"} {
			if v, ok := obj[k]; ok && json.Unmarshal(v, &list) == nil {
				break
			}
		}
	}
	var out []string
	for _, item := range list {
		var s string
		if json.Unmarshal(item, &s) == nil {
			out = append(out, s)
			continue
		}
		var pair []any // [timestamp, "text"]
		if json.Unmarshal(item, &pair) == nil {
			for _, v := range pair {
				if text, ok := v.(string); ok && text != "" {
					out = append(out, text)
				}
			}
			continue
		}
		var m map[string]any
		if json.Unmarshal(item, &m) != nil {
			continue
		}
		for _, k := range []string{"line", "message", "text", "msg"} {
			if v, ok := m[k].(string); ok {
				out = append(out, v)
				break
			}
		}
	}
	return out
}
