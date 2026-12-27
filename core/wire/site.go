package wire

// SiteIcon is one icon a live site offers (ADR 0193). Data is the icon's bytes in base64.
type SiteIcon struct {
	URL      string `json:"url"`
	Type     string `json:"type"`
	Size     int    `json:"size"`
	TooLarge bool   `json:"tooLarge"`
	Data     string `json:"data"`
}

// PostTemplatePreview is the post a cross-post template makes, from PostTemplatePreview (ADR 0197). Count is as the
// service counts it, against Limit (0: none). Fields are the collection's own fields the template can use.
type PostTemplatePreview struct {
	Text     string   `json:"text"`
	Count    int      `json:"count"`
	Limit    int      `json:"limit"`
	HasEntry bool     `json:"hasEntry"`
	Entry    string   `json:"entry"`
	Fields   []string `json:"fields"`
}

// CollectionSchema is where a site's collections come from, with them (ADR 0201). Source is "omasiv.yml", ".pages.yml",
// "decap" or "inferred". Collections is the JSON of the list, as CollectionDefinitions returns it and SaveCollections
// takes back as opened. Media are the site's media folder names.
type CollectionSchema struct {
	Source      string   `json:"source"`
	Collections string   `json:"collections"`
	Media       []string `json:"media"`
	// Icons are the sidebar icons a collection can name, in the order a picker shows them (ADR 0203).
	Icons []string `json:"icons"`
}

// MediaSchema is a site's media targets, for the Media settings page (ADR 0202). Source is where the schema comes from,
// as in CollectionSchema. Media is the JSON of the targets, which SaveMediaSettings takes back as opened.
// DefaultMaxWidth is the width pictures are made at most when a target sets none.
type MediaSchema struct {
	Source          string `json:"source"`
	Media           string `json:"media"`
	DefaultMaxWidth int    `json:"defaultMaxWidth"`
}

// PublicSettings is the folder a site serves from its root, for the General settings page (ADR 0211). Folder is it, "."
// for the root; Inferred says omasiv.yml does not set it, and Guess is what it is guessed as. Folders are the site's
// top-level folders, the choices besides the root. Source is where the schema comes from, as in CollectionSchema.
type PublicSettings struct {
	Source   string   `json:"source"`
	Folder   string   `json:"folder"`
	Inferred bool     `json:"inferred"`
	Guess    string   `json:"guess"`
	Folders  []string `json:"folders"`
}

// StandardSiteStatus is a site's Standard.site publishing, for the Open web page (ADR 0206). Settings is what is
// committed when On; Suggestion is what turning it on writes by default. Name and Description are the publication
// record's, read from the account's server, best effort. Account is the DID the publication belongs to; SameAccount
// says the signed-in Bluesky account is that one, which changing or turning it off needs. Problem: the settings file is
// there but can't be read, so it is off until fixed or turned off. Metadata and Credentials are the account's session as it is
// after the read, which can renew it; "" without one.
type StandardSiteStatus struct {
	On          bool                 `json:"on"`
	Settings    StandardSiteSettings `json:"settings"`
	Suggestion  StandardSiteSettings `json:"suggestion"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	SameAccount bool                 `json:"sameAccount"`
	Problem     string               `json:"problem"`
	Metadata    string               `json:"metadata"`
	Credentials string               `json:"credentials"`
}

// StandardSiteSettings is a site's .omasiv/atproto.yml.
type StandardSiteSettings struct {
	DID         string                   `json:"did"`
	Publication string                   `json:"publication"`
	URL         string                   `json:"url"`
	Key         string                   `json:"key"`
	WellKnown   string                   `json:"wellKnown"`
	Collections []StandardSiteCollection `json:"collections"`
}

// StandardSiteCollection is how one collection publishes: all its entries, or those that opt in (explicit).
type StandardSiteCollection struct {
	Name    string `json:"name"`
	Publish string `json:"publish"`
	URL     string `json:"url"`
}

// StandardSiteSaved is Value for StandardSiteSave and StandardSiteDisable: the settings now, and the account's tokens as
// they are now, which the shell stores again. It is set even when the call failed, for the tokens.
type StandardSiteSaved struct {
	Settings    StandardSiteSettings `json:"settings"`
	Metadata    string               `json:"metadata"`
	Credentials string               `json:"credentials"`
}

// StandardSiteLive is whether the deployed site serves the publication's well-known file.
type StandardSiteLive struct {
	URL    string `json:"url"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// PublishRecords is DetailJSON for a publish to a site on Standard.site (ADR 0207): each entry's record, and the
// account's tokens as they are after the calls, which the shell stores again.
type PublishRecords struct {
	Outcomes    []RecordOutcome `json:"outcomes"`
	Metadata    string          `json:"metadata"`
	Credentials string          `json:"credentials"`
}

// RecordOutcome is what happened to one entry's Standard.site record: published (URI is the record), pending (it
// could not be written; Detail says why), signedOut (no account; it waits), or deleted. State is "" when nothing was
// written.
type RecordOutcome struct {
	Collection string `json:"collection"`
	Path       string `json:"path"`
	URI        string `json:"uri"`
	State      string `json:"state"`
	Detail     string `json:"detail"`
}

// StandardSiteEntry is how one published entry stands with the site's Standard.site publication (ADR 0207). On: its
// collection publishes there. Mode is the collection's (all or explicit). Included: the entry goes there. URI is its
// document record's, "" before its first publish there.
type StandardSiteEntry struct {
	On       bool   `json:"on"`
	Mode     string `json:"mode"`
	Included bool   `json:"included"`
	URI      string `json:"uri"`
}

// StandardSiteChosen is Value for StandardSiteChoose: the record's outcome, and the account's tokens as they are now.
// It is set even when the call failed, for the tokens.
type StandardSiteChosen struct {
	Outcome     RecordOutcome `json:"outcome"`
	Metadata    string        `json:"metadata"`
	Credentials string        `json:"credentials"`
}

// PublishBatchDraft is one draft of a batch publish (ADR 0212): its name, the tip the caller read ("" for any) and its
// commit message ("" for the default).
type PublishBatchDraft struct {
	Draft     string `json:"draft"`
	ExpectTip string `json:"expectTip"`
	Message   string `json:"message"`
}
